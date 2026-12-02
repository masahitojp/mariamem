package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_maria_close(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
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
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int64
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int64
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1538, 1))))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1444, 4)))
	if v9 != int32(1) {
		v35 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v8 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1196, 4)))
	if v12 == int32(0) {
		v35 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1546, 1))))
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v20 = int32(2)
	goto L6
L5:
	;
	v20 = int32(1)
	goto L6
L6:
	;
	v21 = int32(0)
	v23 = F_flush_pagecache_blocks_with_filter(m, v12, v7+int32(1388), v20, v21, v21)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	if v23 == int32(0) {
		v35 = v2
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v29 = m.G1
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(368))), 0, 4)))
	goto L10
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v35 = v33
	goto L1
L11:
	;
	v39 = F___pthread_mutex_lock(m, int32(27393888))
	mBase = m.M
	goto L13
L12:
	;
	goto L13
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	switch v40 + int32(1) {
	case 0:
		goto L16
	default:
		goto L15
	case 3:
		v55 = v35
		goto L14
	}
L14:
	;
	if v8 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v46 = F_maria_lock_database(m, l0, int32(2))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L7
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = int32(2)
	v55 = v35
	goto L14
L17:
	;
	if v46 == int32(0) {
		v55 = v35
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v50 = m.G1
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(368))), 0, 4)))
	goto L19
L19:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v55 = v54
	goto L14
L20:
	;
	v60 = F___pthread_mutex_lock(m, v7+int32(1780))
	mBase = m.M
	v63 = F___pthread_mutex_lock(m, v7+int32(1672))
	mBase = m.M
	goto L22
L21:
	;
	goto L22
L22:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1358, 1))))
	if v64&int32(1) != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v67 = int32(1456)
	v68, v68__h = base.Simd_p_v128_load64_zero(m, v7, v67)
	v72 = int32(0)
	__sv1, __sv1__h = base.Simd_p_i32x4_add(v68, v68__h, 0xffffffffffffffff, 0xffffffffffffffff)
	base.Simd_p_v128_store64_lane(m, v7, v67, v72, __sv1, __sv1__h)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v74&int32(18) != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v79 = F_end_io_cache(m, l0+int32(808))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L7
	} else {
		goto L29
	}
L27:
	;
	v91 = v55
	goto L28
L28:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1444, 4)))
	v94 = v92 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1444, 4))) = v94
	if v8 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	if v79 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v81 = m.G1
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(368))), 0, 4)))
	goto L33
L31:
	;
	v86 = v55
	goto L32
L32:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v87 & int32(-19)
	v91 = v86
	goto L28
L33:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v86 = v85
	goto L32
L34:
	;
	v98 = int32(27393524)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393524, 0, 4)))
	v102 = l0 + int32(968)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v107 != 0 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	goto L36
L36:
	;
	F_maria_ftparser_call_deinitializer(m, l0)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L7
	} else {
		goto L51
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393524, 0, 4))) = v109
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1192, 4)))
	v115 = l0 + int32(980)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	if v120 != 0 {
		goto L45
	} else {
		goto L46
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4))) = v106
	v109 = v100
	goto L40
L39:
	;
	v109 = v106
	goto L40
L40:
	;
	if v106 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v110
	goto L43
L42:
	;
	goto L43
L43:
	;
	goto L37
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1192, 4))) = v122
	goto L36
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4))) = v119
	v122 = v113
	goto L47
L46:
	;
	v122 = v119
	goto L47
L47:
	;
	if v119 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v123
	goto L50
L49:
	;
	goto L50
L50:
	;
	goto L44
L51:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	F_my_free(m, v128)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L7
	} else {
		goto L52
	}
L52:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1236, 4)))
	m.T0[v131].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L7
	} else {
		goto L53
	}
L53:
	;
	if v94 != 0 {
		v330 = v91
		goto L54
	} else {
		goto L55
	}
L54:
	;
	if v8 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L55:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1396, 4)))
	if v134 < int32(0) {
		v235 = v91
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v239 = int32(18966456)
	v240 = F___pthread_mutex_lock(m, v239)
	mBase = m.M
	v241 = int32(18997688)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4)))
	v244 = F_list_delete(m, v243, v7+int32(1552))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4))) = v244
	v247 = F___pthread_mutex_unlock(m, v239)
	mBase = m.M
	v250 = F_pthread_mutex_destroy(m, v7+int32(1564))
	mBase = m.M
	goto L101
L57:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1535, 1))))
	v138 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1535, 1))) = uint8(v138)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1228, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32) int32)(m, v7)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L7
	} else {
		goto L58
	}
L58:
	;
	if v141 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v143 = m.G1
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(368))), 0, 4)))
	goto L62
L60:
	;
	v148 = v91
	goto L61
L61:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1196, 4)))
	if v149 == int32(0) {
		v169 = v148
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v148 = v147
	goto L61
L63:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 1188, 4)))
	if v171 != 0 {
		goto L71
	} else {
		goto L72
	}
L64:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1546, 1))))
	if v156 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v157 = int32(2)
	goto L67
L66:
	;
	v157 = int32(1)
	goto L67
L67:
	;
	v158 = int32(0)
	v160 = F_flush_pagecache_blocks_with_filter(m, v149, v7+int32(1388), v157, v158, v158)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L7
	} else {
		goto L68
	}
L68:
	;
	if v160 == int32(0) {
		v169 = v148
		goto L63
	} else {
		goto L69
	}
L69:
	;
	v164 = m.G1
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(368))), 0, 4)))
	goto L70
L70:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v169 = v168
	goto L63
L71:
	;
	F__ma_unmap_file(m, l0)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L7
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	if v8 != 0 {
		v201 = v137
		v202 = v169
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L73
L75:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1535, 1))) = uint8(v201)
	F__ma_decrement_open_count(m, l0, int32(0))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L7
	} else {
		goto L91
	}
L76:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1534, 1))))
	if v174 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v137&int32(255) != 0 {
		goto L85
	} else {
		goto L86
	}
L78:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 992, 1))))
	if v175 != 0 {
		goto L77
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 336, 1))))
	if v177&int32(2) != 0 {
		goto L77
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1529, 1))))
	if v180 == int32(0) {
		v201 = v137
		v202 = v169
		goto L75
	} else {
		goto L83
	}
L83:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1546, 1))))
	if v183 != 0 {
		v201 = v137
		v202 = v169
		goto L75
	} else {
		goto L84
	}
L84:
	;
	goto L77
L85:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 332, 4))) = v186 - int32(1)
	goto L87
L86:
	;
	goto L87
L87:
	;
	v190 = int32(0)
	v192 = F__ma_state_info_write(m, v7, int32(1))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L7
	} else {
		goto L88
	}
L88:
	;
	if v192 == int32(0) {
		v201 = v190
		v202 = v169
		goto L75
	} else {
		goto L89
	}
L89:
	;
	v196 = m.G1
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+int32(368))), 0, 4)))
	goto L90
L90:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v201 = v190
	v202 = v200
	goto L75
L91:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1543, 1))))
	if v207 == int32(0) {
		v221 = v202
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1428, 4)))
	if v222 != 0 {
		v235 = v221
		goto L56
	} else {
		goto L97
	}
L93:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1396, 4)))
	v212 = F_my_sync(m, v210, int32(16))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L7
	} else {
		goto L94
	}
L94:
	;
	if v212 == int32(0) {
		v221 = v202
		goto L92
	} else {
		goto L95
	}
L95:
	;
	v216 = m.G1
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(368))), 0, 4)))
	goto L96
L96:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v221 = v220
	goto L92
L97:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1396, 4)))
	v225 = F_my_close(m, v223, int32(0))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L7
	} else {
		goto L98
	}
L98:
	;
	if v225 == int32(0) {
		v235 = v221
		goto L56
	} else {
		goto L99
	}
L99:
	;
	v229 = m.G1
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+int32(368))), 0, 4)))
	goto L100
L100:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v235 = v233
	goto L56
L101:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(1700))), 0, 4)))
	goto L103
L102:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 18, 1))))
	if v259 != 0 {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	goto L105
L105:
	;
	goto L102
L106:
	;
	v265 = int32(0)
	goto L109
L107:
	;
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1396, 4))) = int32(-1)
	if v8 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1120, 4)))
	v271 = v265 + int32(116)
	if v259*int32(116) != v271 {
		v265 = v271
		goto L109
	} else {
		goto L111
	}
L110:
	;
	goto L108
L111:
	;
	goto L110
L112:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1528, 1))))
	if v294&int32(1) != 0 {
		goto L118
	} else {
		goto L119
	}
L113:
	;
	v284 = v7 + int32(1672)
	v285 = F___pthread_mutex_unlock(m, v284)
	mBase = m.M
	F__ma_remove_not_visible_states_with_lock(m, v7, int32(1))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L7
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	F__ma_remove_not_visible_states_with_lock(m, v7, int32(1))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L7
	} else {
		goto L117
	}
L116:
	;
	v289 = F___pthread_mutex_lock(m, v284)
	mBase = m.M
	goto L112
L117:
	;
	goto L112
L118:
	;
	v298 = v294 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1528, 1))) = uint8(v298)
	goto L120
L119:
	;
	goto L120
L120:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1000, 4)))
	if v300 == int32(0) {
		v330 = v235
		goto L54
	} else {
		goto L121
	}
L121:
	;
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 8, 8)))
	if v303 != int64(0) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1000, 4))) = int32(0)
	v330 = v235
	goto L54
L123:
	;
	v306 = int32(16)
	v308 = F_my_malloc(m, v306, v306)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L7
	} else {
		goto L126
	}
L124:
	;
	v321 = v300
	goto L125
L125:
	;
	F_my_free(m, v321)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L7
	} else {
		goto L130
	}
L126:
	;
	if v308 == int32(0) {
		goto L122
	} else {
		goto L127
	}
L127:
	;
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 344, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 8))) = v312
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1000, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 8, 4))) = v314
	v317 = F_my_hash_insert(m, int32(27393952), v308)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L7
	} else {
		goto L128
	}
L128:
	;
	if v317 == int32(0) {
		goto L122
	} else {
		goto L129
	}
L129:
	;
	v321 = v308
	goto L125
L130:
	;
	goto L122
L131:
	;
	v336 = F___pthread_mutex_unlock(m, int32(27393888))
	mBase = m.M
	v339 = F___pthread_mutex_unlock(m, v7+int32(1780))
	mBase = m.M
	goto L133
L132:
	;
	goto L133
L133:
	;
	F_free_maria_share(m, v7)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L7
	} else {
		goto L134
	}
L134:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	F_my_free(m, v342)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L7
	} else {
		goto L135
	}
L135:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	if v345 < int32(0) {
		v359 = v330
		goto L136
	} else {
		goto L137
	}
L136:
	;
	F_delete_dynamic(m, l0+int32(512))
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L7
	} else {
		goto L142
	}
L137:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v348 != 0 {
		v359 = v330
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v350 = F_my_close(m, v345, int32(0))
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L7
	} else {
		goto L139
	}
L139:
	;
	if v350 == int32(0) {
		v359 = v330
		goto L136
	} else {
		goto L140
	}
L140:
	;
	v354 = m.G1
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(368))), 0, 4)))
	goto L141
L141:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	v359 = v358
	goto L136
L142:
	;
	F_my_free(m, l0)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L7
	} else {
		goto L143
	}
L143:
	;
	if v359 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v366 = m.G1
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+int32(368))), 0, 4)))
	goto L147
L145:
	;
	goto L146
L146:
	;
	return v359
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = v359
	goto L146
}
func F_maria_filecopy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int64
	_ = v40
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v59 int64
	_ = v59
	var v67 int32
	_ = v67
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
	var v79 int32
	_ = v79
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	v12 = m.G0
	v14 = v12 - int32(4112)
	m.G0 = v14
	v16 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2868, 4))))
	if base.Ui64(l3) < base.Ui64(v16) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v18 = l3
	goto L3
L2:
	;
	v18 = v16
	goto L3
L3:
	;
	v19 = base.I32_wrap_i64(v18)
	v21 = F_my_malloc(m, v19, int32(65536))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v26 = int32(0)
	v28 = F_my_seek(m, l2, int64(0), v26, v26)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v21 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v32 = v21
	goto L9
L8:
	;
	v32 = v14 + int32(16)
	goto L9
L9:
	;
	if v21 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	m.G0 = v14 + int32(4112)
	return v112
L11:
	;
	if v14+int32(16) != v32 {
		goto L31
	} else {
		goto L32
	}
L12:
	;
	v34 = v19
	goto L14
L13:
	;
	v34 = int32(4096)
	goto L14
L14:
	;
	v35 = base.I64_extend_i32_u(v34)
	if base.Ui64(v35) < base.Ui64(l3) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v40 = l3
	goto L18
L16:
	;
	v59 = l3
	goto L17
L17:
	;
	v67 = base.I32_wrap_i64(v59)
	v69 = F_my_read(m, l2, v32, v67, int32(4))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L4
	} else {
		goto L25
	}
L18:
	;
	v49 = F_my_read(m, l2, v32, v34, int32(4))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L20
	}
L19:
	;
	v59 = v54
	goto L17
L20:
	;
	if v49 != 0 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100852, 4)))
	v52 = F_my_write(m, l1, v32, v34, v51)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	if v52 != 0 {
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v54 = v40 - v35
	if base.Ui64(v35) < base.Ui64(v54) {
		v40 = v54
		goto L18
	} else {
		goto L24
	}
L24:
	;
	goto L19
L25:
	;
	if v69 != 0 {
		goto L11
	} else {
		goto L26
	}
L26:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100852, 4)))
	v72 = F_my_write(m, l1, v32, v67, v71)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	if v72 != 0 {
		goto L11
	} else {
		goto L28
	}
L28:
	;
	v74 = int32(0)
	if v32 == v14+int32(16) {
		v112 = v74
		goto L10
	} else {
		goto L29
	}
L29:
	;
	F_my_free(m, v32)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	v112 = v74
	goto L10
L31:
	;
	F_my_free(m, v32)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L4
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v96 = m.G1
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(368))), 0, 4)))
	goto L35
L34:
	;
	goto L33
L35:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l4
	F__ma_check_print_error(m, l0, int32(8696377), v14)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v112 = int32(1)
	goto L10
}
func F_maria_page_crc_set_normal(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1464, 4)))
	v8 = v6 - int32(4)
	v10 = int32(-3)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = F_crc32_z(m, v11, v4, v8)
	mBase = m.M
	if base.Ui32(v10) <= base.Ui32(v12) {
		v15 = v10
	} else {
		v15 = v12
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v8)), 0, 4))) = v15
	return int32(0)
}
func F_maria_repair_by_sort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int64
	_ = v10
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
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
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v187 int32
	_ = v187
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v222 int32
	_ = v222
	var v238, v238__h uint64
	_, _ = v238, v238__h
	var v264 int32
	_ = v264
	var v281 int32
	_ = v281
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v370 int32
	_ = v370
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v490 int32
	_ = v490
	var v492 int64
	_ = v492
	var v527 int64
	_ = v527
	var v530 int64
	_ = v530
	var v539 int64
	_ = v539
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v602 int32
	_ = v602
	var v611 int32
	_ = v611
	var v639 int32
	_ = v639
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v695 int64
	_ = v695
	var v741 int64
	_ = v741
	var v742 int64
	_ = v742
	var v744 int32
	_ = v744
	var v746 int64
	_ = v746
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v761 int32
	_ = v761
	var v767 int64
	_ = v767
	var v769 int32
	_ = v769
	var v770 int64
	_ = v770
	var v771 int32
	_ = v771
	var v772 int64
	_ = v772
	var v776, v776__h uint64
	_, _ = v776, v776__h
	var v781 int64
	_ = v781
	var v799 int64
	_ = v799
	var v800, v800__h uint64
	_, _ = v800, v800__h
	var v804, v804__h uint64
	_, _ = v804, v804__h
	var v805, v805__h uint64
	_, _ = v805, v805__h
	var v826 int32
	_ = v826
	var v827 int64
	_ = v827
	var v832 int32
	_ = v832
	var v833 int64
	_ = v833
	var v852, v852__h uint64
	_, _ = v852, v852__h
	var v853, v853__h uint64
	_, _ = v853, v853__h
	var v856, v856__h uint64
	_, _ = v856, v856__h
	var v858 int64
	_ = v858
	var v863, v863__h uint64
	_, _ = v863, v863__h
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v879 int64
	_ = v879
	var v916 int32
	_ = v916
	var v923 int64
	_ = v923
	var v962 int32
	_ = v962
	var v964 int64
	_ = v964
	var v968 int32
	_ = v968
	var v1057 int32
	_ = v1057
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1067 int32
	_ = v1067
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1089 int32
	_ = v1089
	var v1092 int32
	_ = v1092
	var v1101 int64
	_ = v1101
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1155 int32
	_ = v1155
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1169 int32
	_ = v1169
	var v1174 int32
	_ = v1174
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1223 int32
	_ = v1223
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1236 int32
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1256 int32
	_ = v1256
	var v1298 int64
	_ = v1298
	var v1302, v1302__h uint64
	_, _ = v1302, v1302__h
	var v1305 int32
	_ = v1305
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1317 int32
	_ = v1317
	var v1319 int32
	_ = v1319
	var v1322 int64
	_ = v1322
	var v1324 int64
	_ = v1324
	var v1325 int64
	_ = v1325
	var v1328 int64
	_ = v1328
	var v1332 int64
	_ = v1332
	var v1333 int64
	_ = v1333
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1346 int32
	_ = v1346
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1352 int64
	_ = v1352
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1360 int32
	_ = v1360
	var v1363 int32
	_ = v1363
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1374 int32
	_ = v1374
	var v1378 int32
	_ = v1378
	var v1382, v1382__h uint64
	_, _ = v1382, v1382__h
	var v1385 int32
	_ = v1385
	var v1391 int32
	_ = v1391
	var v1392 int64
	_ = v1392
	var v1394 int64
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1397 int32
	_ = v1397
	var v1398 int64
	_ = v1398
	var v1400 int32
	_ = v1400
	var v1403 int32
	_ = v1403
	var v1411 int32
	_ = v1411
	var v1417 int32
	_ = v1417
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1453 int64
	_ = v1453
	var v1458 int64
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1460 int64
	_ = v1460
	var v1461 int64
	_ = v1461
	var v1463 int64
	_ = v1463
	var v1466 int64
	_ = v1466
	var v1479 int32
	_ = v1479
	var v1513 int32
	_ = v1513
	var v1516 int32
	_ = v1516
	var v1519 int64
	_ = v1519
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1537 int32
	_ = v1537
	var v1542 int64
	_ = v1542
	var v1545 int32
	_ = v1545
	var v1553 int32
	_ = v1553
	var v1560 int64
	_ = v1560
	var v1591 int32
	_ = v1591
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1598 int32
	_ = v1598
	var v1603 int32
	_ = v1603
	var v1606 int32
	_ = v1606
	var v1610 int32
	_ = v1610
	var v1611 int32
	_ = v1611
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1620 int32
	_ = v1620
	var v1623 int32
	_ = v1623
	var v1626 int32
	_ = v1626
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1644 int32
	_ = v1644
	var v1648 int32
	_ = v1648
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1652 int32
	_ = v1652
	var v1657 int32
	_ = v1657
	var v1662 int32
	_ = v1662
	var v1665 int32
	_ = v1665
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1669 int32
	_ = v1669
	var v1681 int64
	_ = v1681
	var v1716 int32
	_ = v1716
	var v1719 int32
	_ = v1719
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1767 int32
	_ = v1767
	var v1768 int32
	_ = v1768
	var v1769 int32
	_ = v1769
	var v1771 int32
	_ = v1771
	var v1774 int32
	_ = v1774
	var v1775 int32
	_ = v1775
	var v1779 int64
	_ = v1779
	var v1781 int32
	_ = v1781
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1788 int32
	_ = v1788
	var v1789 int32
	_ = v1789
	var v1791 int32
	_ = v1791
	var v1792 int32
	_ = v1792
	var v1795 int32
	_ = v1795
	var v1796 int32
	_ = v1796
	var v1797 int64
	_ = v1797
	var v1801 int32
	_ = v1801
	var v1804 int32
	_ = v1804
	var v1807 int32
	_ = v1807
	var v1810 int32
	_ = v1810
	var v1811 int32
	_ = v1811
	var v1814 int32
	_ = v1814
	var v1815 int32
	_ = v1815
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1824 int32
	_ = v1824
	var v1825 int32
	_ = v1825
	var v1826 int32
	_ = v1826
	var v1827 int32
	_ = v1827
	var v1830 int32
	_ = v1830
	var v1831 int64
	_ = v1831
	var v1835 int64
	_ = v1835
	var v1840 int32
	_ = v1840
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1852 int32
	_ = v1852
	var v1853 int64
	_ = v1853
	var v1854 int32
	_ = v1854
	var v1855 int32
	_ = v1855
	var v1856 int32
	_ = v1856
	var v1866 int32
	_ = v1866
	var v1871 int32
	_ = v1871
	var v1873 int32
	_ = v1873
	var v1875 int32
	_ = v1875
	var v1884 int32
	_ = v1884
	var v1887 int64
	_ = v1887
	var v1922 int32
	_ = v1922
	var v1923 int32
	_ = v1923
	var v1924 int32
	_ = v1924
	var v1925 int32
	_ = v1925
	var v1929 int64
	_ = v1929
	var v1976 int32
	_ = v1976
	var v1977 int32
	_ = v1977
	var v1978 int32
	_ = v1978
	var v1981 int64
	_ = v1981
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1988 int64
	_ = v1988
	var v1995 int32
	_ = v1995
	var v2000 int32
	_ = v2000
	var v2001 int32
	_ = v2001
	var v2006 int32
	_ = v2006
	var v2007 int32
	_ = v2007
	var v2011 int32
	_ = v2011
	var v2012 int32
	_ = v2012
	var v2018 int32
	_ = v2018
	var v2019 int32
	_ = v2019
	var v2024 int32
	_ = v2024
	var v2028 int32
	_ = v2028
	var v2029 int32
	_ = v2029
	var v2033 int32
	_ = v2033
	var v2034 int32
	_ = v2034
	var v2036 int32
	_ = v2036
	var v2037 int32
	_ = v2037
	var v2038 int32
	_ = v2038
	var v2041 int64
	_ = v2041
	var v2044 int32
	_ = v2044
	var v2047 int32
	_ = v2047
	var v2048 int32
	_ = v2048
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2055 int32
	_ = v2055
	var v2056 int32
	_ = v2056
	var v2062 int32
	_ = v2062
	var v2069 int32
	_ = v2069
	var v2107 int32
	_ = v2107
	var v2108 int32
	_ = v2108
	var v2109 int32
	_ = v2109
	var v2110 int32
	_ = v2110
	var v2111 int32
	_ = v2111
	var v2113 int32
	_ = v2113
	var v2114 int32
	_ = v2114
	var v2118 int32
	_ = v2118
	var v2119 int32
	_ = v2119
	var v2120 int32
	_ = v2120
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2125 int32
	_ = v2125
	var v2126 int32
	_ = v2126
	var v2127 int32
	_ = v2127
	var v2136 int32
	_ = v2136
	var v2140 int32
	_ = v2140
	var v2141 int32
	_ = v2141
	var v2147 int32
	_ = v2147
	var v2148 int32
	_ = v2148
	var v2193 int32
	_ = v2193
	var v2195 int32
	_ = v2195
	var v2196 int32
	_ = v2196
	var v2198 int32
	_ = v2198
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2209 int32
	_ = v2209
	var v2214 int32
	_ = v2214
	var v2215 int32
	_ = v2215
	var v2217 int32
	_ = v2217
	var v2220 int32
	_ = v2220
	var v2222 int32
	_ = v2222
	var v2227 int32
	_ = v2227
	var v2228 int32
	_ = v2228
	var v2280 int32
	_ = v2280
	var v2281 int32
	_ = v2281
	var v2282 int32
	_ = v2282
	var v2342 int32
	_ = v2342
	var v2343 int32
	_ = v2343
	var v2376 int32
	_ = v2376
	var v2380 int32
	_ = v2380
	var v2384 int32
	_ = v2384
	var v2388 int32
	_ = v2388
	var v2392 int32
	_ = v2392
	var v2397 int32
	_ = v2397
	var v2398 int64
	_ = v2398
	var v2401 int32
	_ = v2401
	var v2405 int32
	_ = v2405
	var v2407 int32
	_ = v2407
	var v2408 int32
	_ = v2408
	var v2412 int32
	_ = v2412
	var v2413 int32
	_ = v2413
	var v2414 int32
	_ = v2414
	var v2415 int64
	_ = v2415
	var v2416 int32
	_ = v2416
	var v2423 int32
	_ = v2423
	var v2428 int32
	_ = v2428
	var v2429 int32
	_ = v2429
	var v2432 int64
	_ = v2432
	var v2433 int32
	_ = v2433
	var v2442 int32
	_ = v2442
	var v2445 int32
	_ = v2445
	var v2447 int32
	_ = v2447
	var v2449 int64
	_ = v2449
	var v2484 float64
	_ = v2484
	var v2486 int64
	_ = v2486
	var v2489 int64
	_ = v2489
	var v2490 int64
	_ = v2490
	var v2492 int64
	_ = v2492
	var v2495 float64
	_ = v2495
	var v2501 float64
	_ = v2501
	var v2504 float64
	_ = v2504
	var v2506 int32
	_ = v2506
	var v2511 int32
	_ = v2511
	var v2512 int32
	_ = v2512
	var v2514 int32
	_ = v2514
	var v2516 int32
	_ = v2516
	var v2520 int32
	_ = v2520
	var v2567 int32
	_ = v2567
	var v2569 int32
	_ = v2569
	var v2570 float64
	_ = v2570
	var v2575 int32
	_ = v2575
	var v2578 int32
	_ = v2578
	var v2580 int32
	_ = v2580
	var v2582 int64
	_ = v2582
	var v2617 float64
	_ = v2617
	var v2619 int64
	_ = v2619
	var v2620 int64
	_ = v2620
	var v2622 int64
	_ = v2622
	var v2630 float64
	_ = v2630
	var v2633 float64
	_ = v2633
	var v2635 int32
	_ = v2635
	var v2640 int32
	_ = v2640
	var v2641 int32
	_ = v2641
	var v2687 int64
	_ = v2687
	var v2689 int64
	_ = v2689
	var v2694 int32
	_ = v2694
	var v2696 int32
	_ = v2696
	var v2697 int32
	_ = v2697
	var v2698 int32
	_ = v2698
	var v2701 int32
	_ = v2701
	var v2702 int32
	_ = v2702
	var v2708 int32
	_ = v2708
	var v2709 int32
	_ = v2709
	var v2710 int64
	_ = v2710
	var v2712 int32
	_ = v2712
	var v2713 int32
	_ = v2713
	var v2714 int32
	_ = v2714
	var v2717 int32
	_ = v2717
	var v2721 int32
	_ = v2721
	var v2722 int32
	_ = v2722
	var v2726 int32
	_ = v2726
	var v2730 int32
	_ = v2730
	var v2739 int32
	_ = v2739
	var v2740 int32
	_ = v2740
	var v2741 int32
	_ = v2741
	var v2742 int64
	_ = v2742
	var v2746 int32
	_ = v2746
	var v2749 int32
	_ = v2749
	var v2752 int32
	_ = v2752
	var v2753 int32
	_ = v2753
	var v2754 int32
	_ = v2754
	var v2755 int32
	_ = v2755
	var v2759 int32
	_ = v2759
	var v2760 int32
	_ = v2760
	var v2765 int64
	_ = v2765
	var v2775 int32
	_ = v2775
	var v2778 int64
	_ = v2778
	var v2780 int32
	_ = v2780
	var v2781 int32
	_ = v2781
	var v2783 int32
	_ = v2783
	var v2784 int64
	_ = v2784
	var v2785 int64
	_ = v2785
	var v2786 int64
	_ = v2786
	var v2787 int64
	_ = v2787
	var v2788 int64
	_ = v2788
	var v2789 int64
	_ = v2789
	var v2790 int64
	_ = v2790
	var v2791 int32
	_ = v2791
	var v2792 int32
	_ = v2792
	var v2802 int32
	_ = v2802
	var v2808 int32
	_ = v2808
	var v2810 int32
	_ = v2810
	var v2815 int64
	_ = v2815
	var v2818 int32
	_ = v2818
	var v2819 int64
	_ = v2819
	var v2821 int64
	_ = v2821
	var v2827 int32
	_ = v2827
	var v2830 int32
	_ = v2830
	var v2831 int32
	_ = v2831
	var v2837 int32
	_ = v2837
	var v2841 int32
	_ = v2841
	var v2843 int32
	_ = v2843
	var v2848 int64
	_ = v2848
	var v2851 int32
	_ = v2851
	var v2852 int64
	_ = v2852
	var v2854 int64
	_ = v2854
	var v2863 int32
	_ = v2863
	var v2864 int32
	_ = v2864
	var v2873 int32
	_ = v2873
	var v2875 int32
	_ = v2875
	var v2876 int32
	_ = v2876
	var v2877 int32
	_ = v2877
	var v2878 int32
	_ = v2878
	var v2882 int32
	_ = v2882
	var v2885 int32
	_ = v2885
	var v2886 int32
	_ = v2886
	var v2888 int32
	_ = v2888
	var v2894 int64
	_ = v2894
	var v2897 int32
	_ = v2897
	var v2903 int64
	_ = v2903
	var v2904 int32
	_ = v2904
	var v2907 int32
	_ = v2907
	var v2911 int32
	_ = v2911
	var v2912 int32
	_ = v2912
	var v2914 int32
	_ = v2914
	var v2922 int32
	_ = v2922
	var v2923 int32
	_ = v2923
	var v2929 int32
	_ = v2929
	var v2930 int32
	_ = v2930
	var v2933 int32
	_ = v2933
	var v2934 int32
	_ = v2934
	var v2937 int32
	_ = v2937
	var v2941 int32
	_ = v2941
	var v2943 int32
	_ = v2943
	var v2945 int32
	_ = v2945
	var v2947 int32
	_ = v2947
	var v2950 int32
	_ = v2950
	var v2952 int32
	_ = v2952
	var v2955 int32
	_ = v2955
	var v2957 int32
	_ = v2957
	var v2961 int32
	_ = v2961
	var v2964 int32
	_ = v2964
	var v2971 int32
	_ = v2971
	var v2983 int32
	_ = v2983
	var v2985 int32
	_ = v2985
	var v2995 int32
	_ = v2995
	var v2996 int32
	_ = v2996
	var v3005 int32
	_ = v3005
	var v3009 int32
	_ = v3009
	var v3015 int32
	_ = v3015
	var v3028 int32
	_ = v3028
	var v3033 int32
	_ = v3033
	var v3060 int32
	_ = v3060
	var v3061 int32
	_ = v3061
	var v3064 int32
	_ = v3064
	var v3067 int32
	_ = v3067
	var v3078 int32
	_ = v3078
	var v3126 int32
	_ = v3126
	var v3131 int32
	_ = v3131
	var v3139 int32
	_ = v3139
	var v3144 int32
	_ = v3144
	var v3146 int32
	_ = v3146
	var v3150 int32
	_ = v3150
	var v3152 int64
	_ = v3152
	var v3153 int64
	_ = v3153
	var v3156 int32
	_ = v3156
	var v3159 int64
	_ = v3159
	var v3166 int32
	_ = v3166
	var v3169 int64
	_ = v3169
	var v3171 int32
	_ = v3171
	var v3173 int32
	_ = v3173
	var v3176 int32
	_ = v3176
	var v3177 int64
	_ = v3177
	var v3179 int32
	_ = v3179
	var v3180 int32
	_ = v3180
	var v3200 int32
	_ = v3200
	var v3209 int64
	_ = v3209
	var v3225 int32
	_ = v3225
	var v3226 int32
	_ = v3226
	var v3227 int32
	_ = v3227
	var v3229 int32
	_ = v3229
	var v3234 int32
	_ = v3234
	var v3255 int32
	_ = v3255
	var v3280 int32
	_ = v3280
	var v3287 int32
	_ = v3287
	var v3288 int32
	_ = v3288
	var v3289 int32
	_ = v3289
	var v3290 int32
	_ = v3290
	var v3291 int32
	_ = v3291
	var v3295 int64
	_ = v3295
	var v3296 int64
	_ = v3296
	var v3299 int32
	_ = v3299
	var v3303 int32
	_ = v3303
	var v3307 int32
	_ = v3307
	var v3308 int32
	_ = v3308
	var v3311 int64
	_ = v3311
	var v3315 int32
	_ = v3315
	var v3320 int64
	_ = v3320
	var v3323 int32
	_ = v3323
	var v3326 int64
	_ = v3326
	var v3327 int64
	_ = v3327
	var v3328 int64
	_ = v3328
	var v3330 int32
	_ = v3330
	var v3331 int32
	_ = v3331
	var v3333 int32
	_ = v3333
	var v3334 int32
	_ = v3334
	var v3337 int32
	_ = v3337
	var v3340 int32
	_ = v3340
	var v3341 int32
	_ = v3341
	var v3347 int32
	_ = v3347
	var v3349 int32
	_ = v3349
	var v3352 int32
	_ = v3352
	var v3354 int32
	_ = v3354
	var v3355 int32
	_ = v3355
	var v3356 int64
	_ = v3356
	var v3357 int32
	_ = v3357
	var v3359 int32
	_ = v3359
	var v3360 int32
	_ = v3360
	var v3363 int32
	_ = v3363
	var v3366 int32
	_ = v3366
	var v3367 int32
	_ = v3367
	var v3373 int32
	_ = v3373
	var v3374 int32
	_ = v3374
	var v3377 int64
	_ = v3377
	var v3380 int32
	_ = v3380
	var v3382 int32
	_ = v3382
	var v3388 int32
	_ = v3388
	var v3390 int64
	_ = v3390
	var v3394 int32
	_ = v3394
	var v3396 int32
	_ = v3396
	var v3402 int32
	_ = v3402
	var v3403 int32
	_ = v3403
	var v3404 int32
	_ = v3404
	var v3405 int32
	_ = v3405
	var v3407 int32
	_ = v3407
	var v3408 int64
	_ = v3408
	var v3410 int32
	_ = v3410
	var v3411, v3411__h uint64
	_, _ = v3411, v3411__h
	var v3414 int32
	_ = v3414
	var v3415, v3415__h uint64
	_, _ = v3415, v3415__h
	var v3418 int32
	_ = v3418
	var v3419, v3419__h uint64
	_, _ = v3419, v3419__h
	var v3423, v3423__h uint64
	_, _ = v3423, v3423__h
	var v3425, v3425__h uint64
	_, _ = v3425, v3425__h
	var v3427, v3427__h uint64
	_, _ = v3427, v3427__h
	var v3428 int64
	_ = v3428
	var v3481 int32
	_ = v3481
	var v3482 int32
	_ = v3482
	var v3485 int32
	_ = v3485
	var v3486 int32
	_ = v3486
	var v3492 int32
	_ = v3492
	var v3496 int32
	_ = v3496
	var v3501 int32
	_ = v3501
	var v3505 int32
	_ = v3505
	var v3508 int32
	_ = v3508
	var v3525 int32
	_ = v3525
	var v3555 int32
	_ = v3555
	var v3572 int32
	_ = v3572
	var v3599 int32
	_ = v3599
	var v3607 int32
	_ = v3607
	var v3616 int32
	_ = v3616
	var v3617 int64
	_ = v3617
	var v3634 int32
	_ = v3634
	var v3642 int32
	_ = v3642
	var v3643 int32
	_ = v3643
	var v3646 int32
	_ = v3646
	var v3647 int32
	_ = v3647
	var v3648 int32
	_ = v3648
	var v3649 int32
	_ = v3649
	var v3656 int32
	_ = v3656
	var v3657 int32
	_ = v3657
	var v3658 int32
	_ = v3658
	var v3664 int32
	_ = v3664
	var v3667 int32
	_ = v3667
	var v3670 int32
	_ = v3670
	var v3671 int32
	_ = v3671
	var v3677 int32
	_ = v3677
	var v3679 int32
	_ = v3679
	var v3681 int32
	_ = v3681
	var v3682 int32
	_ = v3682
	var v3683 int32
	_ = v3683
	var v3686 int32
	_ = v3686
	var v3687 int32
	_ = v3687
	var v3691 int32
	_ = v3691
	var v3692 int32
	_ = v3692
	var v3695 int32
	_ = v3695
	var v3697 int32
	_ = v3697
	var v3698 int32
	_ = v3698
	var v3702 int32
	_ = v3702
	var v3704 int32
	_ = v3704
	var v3705 int32
	_ = v3705
	var v3706 int32
	_ = v3706
	var v3707 int32
	_ = v3707
	var v3711 int32
	_ = v3711
	var v3714 int32
	_ = v3714
	var v3715 int32
	_ = v3715
	var v3717 int32
	_ = v3717
	var v3723 int64
	_ = v3723
	var v3726 int32
	_ = v3726
	var v3732 int32
	_ = v3732
	var v3733 int32
	_ = v3733
	var v3734 int32
	_ = v3734
	var v3739 int32
	_ = v3739
	var v3740 int32
	_ = v3740
	var v3744 int32
	_ = v3744
	var v3745 int32
	_ = v3745
	var v3746 int32
	_ = v3746
	var v3747 int32
	_ = v3747
	var v3751 int32
	_ = v3751
	var v3755 int32
	_ = v3755
	var v3758 int32
	_ = v3758
	var v3759 int32
	_ = v3759
	var v3760 int32
	_ = v3760
	var v3762 int64
	_ = v3762
	var v3764 int32
	_ = v3764
	var v3770 int32
	_ = v3770
	var v3772 int32
	_ = v3772
	var v3775 int32
	_ = v3775
	var v3778 int32
	_ = v3778
	var v3779 int32
	_ = v3779
	var v3780 int32
	_ = v3780
	var v3781 int32
	_ = v3781
	var v3782 int32
	_ = v3782
	var v3788 int32
	_ = v3788
	var v3789 int32
	_ = v3789
	var v3791 int32
	_ = v3791
	var v3794 int32
	_ = v3794
	var v3796 int32
	_ = v3796
	var v3797 int32
	_ = v3797
	var v3799 int32
	_ = v3799
	var v3804 int32
	_ = v3804
	var v3805 int32
	_ = v3805
	var v3806 int32
	_ = v3806
	var v3813 int32
	_ = v3813
	var v3815 int32
	_ = v3815
	var v3823 int32
	_ = v3823
	var v3825 int32
	_ = v3825
	var v3827 int32
	_ = v3827
	var v3828 int32
	_ = v3828
	var v3830 int32
	_ = v3830
	var v3831 int32
	_ = v3831
	var v3833 int32
	_ = v3833
	var v3834 int32
	_ = v3834
	var v3836 int32
	_ = v3836
	var v3837 int32
	_ = v3837
	var v3839 int32
	_ = v3839
	v5 = int32(0)
	v10 = int64(0)
	v45 = m.G0
	v47 = v45 - int32(6528)
	m.G0 = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1543, 1))))
	if v50 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1529, 1))))
	if v53 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v56 = int32(48)
	goto L3
L3:
	;
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 8)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v58&int32(64) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v54 = int32(48)
	goto L6
L5:
	;
	v54 = int32(32816)
	goto L6
L6:
	;
	v56 = v54
	goto L3
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 208, 4))) = l2
	F_printf(m, int32(8950376), v47+int32(208))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v81 = int32(1)
	v88 = F_initialize_variables_for_repair(m, l0, v47+int32(2376), v47+int32(2592), l1, l3, v47+int32(224))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L10
	} else {
		goto L15
	}
L10:
	;
	return int32(0)
L11:
	;
	v72 = v47 + int32(2560)
	v74 = F_longlong10_to_str(m, v57, v72, int32(-10))
	mBase = m.M
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 192, 4))) = v72
	F_printf(m, int32(8933738), v47+int32(192))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	F__ma_reset_state(m, l1)
	mBase = m.M
	v3642 = m.ExcPending
	if v3642 != 0 {
		goto L10
	} else {
		goto L523
	}
L15:
	;
	if v88 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v3599 = int32(0)
	v3607 = v81
	v3616 = int32(-1)
	v3617 = v10
	v3634 = v5
	goto L14
L17:
	;
	goto L18
L18:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1543, 1))))
	if v92 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	F__ma_tmp_disable_logging_for_table(m, l1, int32(0))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L10
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v96 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1136, 4))))
	v97 = int64(0)
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
	if v98&int64(67108864) == v97 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L21
L23:
	;
	v103 = v96
	goto L25
L24:
	;
	v103 = v97
	goto L25
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3768, 8))) = v103
	if l3 != 0 {
		v153 = int32(-1)
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v3599 = v3555
	v3607 = v81
	v3616 = v3572
	v3617 = v103
	v3634 = v92
	goto L14
L27:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2872, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 920, 4)))
	v161 = F_my_malloc(m, v155*(v156+int32(6448)), int32(65536))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L10
	} else {
		goto L49
	}
L28:
	;
	v106 = int32(0)
	v108 = l0 + int32(100868)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1164, 4)))
	v113 = F_fn_format(m, v108, v109, int32(8951523), int32(8786350), int32(6))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L10
	} else {
		goto L29
	}
L29:
	;
	v115 = int32(0)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100844, 4)))
	v118 = F_my_create(m, v113, v115, v116, v115)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L10
	} else {
		goto L30
	}
L30:
	;
	if v118 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 176, 4))) = v108
	F__ma_check_print_error(m, l0, int32(8908083), v47+int32(176))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L10
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	if v103 != int64(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v3599 = v106
	v3607 = v81
	v3616 = v118
	v3617 = v103
	v3634 = v92
	goto L14
L35:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	v132 = F_maria_filecopy(m, l0, v118, v130, v103, int32(8534742))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L10
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 200, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 932, 4))) = v118
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1480, 4)))
	if v137 != int32(3) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	if v132 != 0 {
		v3555 = v106
		v3572 = v118
		goto L26
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v140&int32(4) == int32(0) {
		v153 = v118
		goto L27
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v147 = F_create_new_data_handle(m, v47+int32(2592), v118)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L10
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	if v147 != 0 {
		v3555 = v106
		v3572 = v118
		goto L26
	} else {
		goto L45
	}
L45:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 932, 4))) = v118
	v153 = v118
	goto L27
L46:
	;
	v3555 = int32(0)
	v3572 = v153
	goto L26
L47:
	;
	v3599 = v3508
	v3607 = int32(1)
	v3616 = v3525
	v3617 = v767
	v3634 = v92
	goto L14
L48:
	;
	v3501 = int32(0)
	F__ma_check_print_error(m, l0, int32(8650431), v3501)
	mBase = m.M
	v3505 = m.ExcPending
	if v3505 != 0 {
		goto L10
	} else {
		goto L522
	}
L49:
	;
	if v161 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if v155 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	F__ma_check_print_error(m, l0, int32(8479140), int32(0))
	mBase = m.M
	v3496 = m.ExcPending
	if v3496 != 0 {
		goto L10
	} else {
		goto L521
	}
L53:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2872, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2472, 4))) = v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2476, 4))) = v161 + v415*int32(2352)
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1480, 4)))
	if v421 != int32(3) {
		goto L65
	} else {
		goto L66
	}
L54:
	;
	v166 = v156 + int32(4096)
	v168 = v155 * int32(2352)
	if base.Ui32(int32(4)) <= base.Ui32(v155) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v171 = v161 + v168
	v175 = v155 & int32(-4)
	v178 = v161
	v187 = v175
	v198, v198__h = 0x100000000, 0x300000002
	goto L58
L56:
	;
	v281 = v5
	goto L57
L57:
	;
	v319 = v161 + v281*int32(2352)
	v324 = v161 + (v166*v281 + v168)
	v328 = v155 - v281
	goto L62
L58:
	;
	v222 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(9404))), 0, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(7052))), 0, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(4700))), 0, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(2348))), 0, 4))) = v222
	v238, v238__h = base.Simd_p_fx91(m, v166, v198, v198__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(7056))), 0, 4))) = v171 + base.Simd_p_i32x4_extract_lane(v238, v238__h, int32(3))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(4704))), 0, 4))) = v171 + base.Simd_p_i32x4_extract_lane(v238, v238__h, int32(2))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(2352))), 0, 4))) = v171 + base.Simd_p_i32x4_extract_lane(v238, v238__h, int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v171 + base.Simd_p_i32x4_extract_lane(v238, v238__h, v222)
	v264 = v187 - int32(4)
	if v264 != 0 {
		v178 = v178 + int32(9408)
		v187 = v264
		v198, v198__h = base.Simd_p_i32x4_add(v198, v198__h, 0x400000004, 0x400000004)
		goto L58
	} else {
		goto L60
	}
L59:
	;
	if v175 == v155 {
		goto L53
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	v281 = v175
	goto L57
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = v324
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319+int32(2348))), 0, 4))) = int32(0)
	v370 = v328 - int32(1)
	if v370 != 0 {
		v319 = v319 + int32(2352)
		v324 = v166 + v324
		v328 = v370
		goto L62
	} else {
		goto L64
	}
L63:
	;
	goto L53
L64:
	;
	goto L63
L65:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2864, 4)))
	v428 = int32(1)
	v431 = F_init_io_cache_ext(m, l0+int32(101384), v426, v427, v428, v96, v428, int32(16))
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L10
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	if l3 != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	if v431 != 0 {
		goto L46
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v454 = int32(0)
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 948, 4)))
	v457 = F_my_malloc(m, v455, int32(65536))
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L10
	} else {
		goto L75
	}
L71:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 1480, 4)))
	if v435 == int32(3) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2868, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100852, 4)))
	v446 = F_init_io_cache_ext(m, v433+int32(808), v153, v440, int32(2), v103, int32(1), v443&int32(48))
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L10
	} else {
		goto L73
	}
L73:
	;
	if v446 != 0 {
		goto L46
	} else {
		goto L74
	}
L74:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 1024, 4))) = v449 | int32(16)
	goto L70
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3200, 4))) = v457
	if v457 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
	if v475&int32(64) != 0 {
		goto L84
	} else {
		goto L85
	}
L77:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 948, 4)))
	v466 = F__ma_alloc_buffer(m, v47+int32(3152), v47+int32(3824), v464, int32(65536))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L10
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	F__ma_check_print_error(m, l0, int32(8661306), int32(0))
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L10
	} else {
		goto L82
	}
L80:
	;
	if v466 == int32(0) {
		goto L76
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	v3599 = v454
	v3607 = v81
	v3616 = v153
	v3617 = v103
	v3634 = v92
	goto L14
L83:
	;
	v741 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 288, 8)))
	v742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2488, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101392, 8))) = v742
	v744 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3156, 4))) = v744
	v746 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
	v749 = v47 + int32(3164)
	v750 = int32(65536)
	F_init_alloc_root(m, v744, v749, v750, v744, v750)
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L10
	} else {
		goto L103
	}
L84:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 892, 4)))
	if v478 == int32(0) {
		goto L83
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v587 = int32(2)
	v590 = F__ma_flush_table_files(m, l1, v587, v587, v587)
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L10
	} else {
		goto L96
	}
L87:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 260, 4)))
	v490 = v482
	v492 = v10
	goto L88
L88:
	;
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 8)))
	if v527 != int64(-1) {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 288, 8))) = int64(0)
	goto L86
L90:
	;
	goto L89
L91:
	;
	v530 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 288, 8)))
	if int64(base.Ui64(v530)>>(uint(v492)%64))&int64(1) == int64(0) {
		goto L90
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v539 = v492 + int64(1)
	if base.I64_extend_i32_u(v478) != v539 {
		v490 = v490 + int32(8)
		v492 = v539
		goto L88
	} else {
		goto L95
	}
L94:
	;
	goto L93
L95:
	;
	goto L83
L96:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 892, 4)))
	if v592 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v593 = int32(0)
	v602 = v593
	v611 = v593
	goto L100
L98:
	;
	goto L99
L99:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 264, 8))) = int64(-1)
	v695 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 56, 8))) = v695
	goto L83
L100:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 260, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639+v602)), 0, 8))) = int64(-1)
	v646 = v611 + int32(1)
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 892, 4)))
	if base.Ui32(v646) < base.Ui32(v647) {
		v602 = v602 + int32(8)
		v611 = v646
		goto L100
	} else {
		goto L102
	}
L101:
	;
	goto L99
L102:
	;
	goto L101
L103:
	;
	v755 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3821, 1))) = uint8(v755)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3840, 4))) = int32(1401)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3828, 4))) = int32(1402)
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3204, 4))) = v761
	v767 = v741 ^ v746<<(uint(int64(57))%64)>>(uint(int64(63))%64)
	v769 = v49 + int32(24)
	v770 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 8)))
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 892, 4)))
	if v771 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v772 = base.I64_extend_i32_u(v771)
	if base.Ui32(v771) < base.Ui32(int32(4)) {
		goto L109
	} else {
		goto L110
	}
L105:
	;
	v1057 = int32(0)
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101556, 4))) = v1057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3792, 4))) = int32(0)
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 892, 4)))
	if v1061 != 0 {
		goto L121
	} else {
		goto L122
	}
L107:
	;
	v1057 = v968 << (uint(int32(1)) % 32)
	goto L106
L108:
	;
	v916 = v872
	v923 = v879
	goto L116
L109:
	;
	v872 = v454
	v879 = int64(0)
	goto L108
L110:
	;
	goto L111
L111:
	;
	v776, v776__h = base.Simd_p_i64x2_splat(v767)
	v781 = v772 & int64(4294967292)
	v799 = v781
	v800, v800__h = 0x2, 0x3
	v804, v804__h = 0x0, 0x1
	v805, v805__h = 0x0, 0x0
	goto L112
L112:
	;
	v826 = int32(0)
	v827 = base.Simd_p_i64x2_extract_lane(v776, v776__h, v826)
	v832 = int32(1)
	v833 = base.Simd_p_i64x2_extract_lane(v776, v776__h, v832)
	__sv2, __sv2__h = base.Simd_p_i64x2_splat(int64(base.Ui64(v827) >> (uint(base.Simd_p_i64x2_extract_lane(v804, v804__h, v826)) % 64)))
	__sv1, __sv1__h = base.Simd_p_i64x2_replace_lane(__sv2, __sv2__h, v832, int64(base.Ui64(v833)>>(uint(base.Simd_p_i64x2_extract_lane(v804, v804__h, v832))%64)))
	__sv4, __sv4__h = base.Simd_p_i64x2_splat(int64(base.Ui64(v827) >> (uint(base.Simd_p_i64x2_extract_lane(v800, v800__h, v826)) % 64)))
	__sv3, __sv3__h = base.Simd_p_i64x2_replace_lane(__sv4, __sv4__h, v832, int64(base.Ui64(v833)>>(uint(base.Simd_p_i64x2_extract_lane(v800, v800__h, v832))%64)))
	v852, v852__h = base.Simd_p_fx103(m, __sv1, __sv1__h, __sv3, __sv3__h, 0x100000001, 0x100000001, v805, v805__h)
	v853, v853__h = 0x4, 0x4
	v856, v856__h = base.Simd_p_i64x2_add(v800, v800__h, v853, v853__h)
	v858 = v799 - int64(4)
	if v858 != int64(0) {
		v799 = v858
		v800, v800__h = v856, v856__h
		v804, v804__h = base.Simd_p_i64x2_add(v804, v804__h, v853, v853__h)
		v805, v805__h = v852, v852__h
		goto L112
	} else {
		goto L114
	}
L113:
	;
	v863, v863__h = base.Simd_p_fx104(m, v852, v852__h, v856, v856__h)
	__sv5, __sv5__h = base.Simd_p_fx97(m, v863, v863__h)
	v868 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
	if v781 == v772 {
		v968 = v868
		goto L107
	} else {
		goto L115
	}
L114:
	;
	goto L113
L115:
	;
	v872 = v868
	v879 = v781
	goto L108
L116:
	;
	v962 = base.I32_wrap_i64(int64(base.Ui64(v767)>>(uint(v923)%64)))&int32(1) + v916
	v964 = v923 + int64(1)
	if base.Ui64(v964) < base.Ui64(v772) {
		v916 = v962
		v923 = v964
		goto L116
	} else {
		goto L118
	}
L117:
	;
	v968 = v962
	goto L107
L118:
	;
	goto L117
L119:
	;
	v3481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2464, 4)))
	v3482 = m.G1
	v3485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3482+int32(368))), 0, 4)))
	goto L519
L120:
	;
	v3508 = int32(0)
	v3525 = v1092
	goto L47
L121:
	;
	v1063 = l0 + int32(101384)
	v1067 = v47 + int32(3216)
	v1071 = l0 + int32(35528)
	v1075 = int32(0)
	v1089 = v1071
	v1092 = v153
	v1101 = v96
	goto L124
L122:
	;
	v3255 = v153
	goto L123
L123:
	;
	v3280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v3280&int32(128) != 0 {
		goto L478
	} else {
		goto L479
	}
L124:
	;
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1120, 4)))
	v1120 = v1117 + v1075*int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3136, 4))) = v1120
	if base.I32_wrap_i64(int64(base.Ui64(v767)>>(uint(base.I64_extend_i32_u(v1075))%64)))&int32(1) == int32(0) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	v3255 = v3200
	goto L123
L126:
	;
	v3225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3136, 4)))
	v3226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3225)), 40, 2))))
	v3227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3792, 4)))
	v3229 = v3227 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3792, 4))) = v3229
	v3234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 892, 4)))
	if base.Ui32(v3229) < base.Ui32(v3234) {
		v1075 = v3229
		v1089 = v1089 + v3226<<(uint(int32(3))%32)
		v1092 = v3200
		v1101 = v3209
		goto L124
	} else {
		goto L477
	}
L127:
	;
	v1129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 40, 2))))
	v1131 = v1129 << (uint(int32(3)) % 32)
	if v1131 == int32(0) {
		v3200 = v1092
		v3209 = v1101
		goto L126
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	v1138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v1138&int32(64) == int32(0) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 248, 4)))
	base.MemoryCopy(m, v1089, v1134+(v1089-v1071), v1131)
	v3200 = v1092
	v3209 = v1101
	goto L126
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 160, 4))) = v1075 + int32(1)
	F_printf(m, int32(8937628), v47+int32(160))
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		goto L10
	} else {
		goto L134
	}
L132:
	;
	v1152 = v1120
	goto L133
L133:
	;
	base.MemoryCopy(m, v47+int32(2600), v1063, int32(160))
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 72, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3760, 8))) = v1101
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3752, 8))) = v1101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3144, 4))) = v1155
	base.MemoryFill(m, v1067, int32(0), int32(264))
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3796, 4))) = v1162
	v1164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 20, 1))))
	if v1164 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3136, 4)))
	v1152 = v1151
	goto L133
L135:
	;
	v1169 = v1162
	v1174 = v1155 + int32(44)
	goto L138
L136:
	;
	v1256 = v1162
	goto L137
L137:
	;
	v1298 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 8))) = v1298
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 192, 8))) = v1298
	v1302, v1302__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v769, int32(8), v1302, v1302__h)
	v1305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 44, 1))))
	if v1305 != int32(4) {
		goto L157
	} else {
		goto L158
	}
L138:
	;
	v1212 = v1174 - int32(28)
	v1213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 0, 2))))
	v1214 = v1169 + v1213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3796, 4))) = v1214
	v1217 = v1174 - int32(30)
	v1218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 0, 2))))
	if v1218&int32(1) != 0 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v1256 = v1250
	goto L137
L140:
	;
	v1223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 0, 2))))
	if base.Ui32(int32(254)) < base.Ui32(v1223) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	v1230 = v1214
	v1231 = v1218
	goto L142
L142:
	;
	if v1231&int32(40) != 0 {
		goto L146
	} else {
		goto L147
	}
L143:
	;
	v1226 = int32(3)
	goto L145
L144:
	;
	v1226 = int32(1)
	goto L145
L145:
	;
	v1227 = v1226 + v1214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3796, 4))) = v1227
	v1229 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 0, 2))))
	v1230 = v1227
	v1231 = v1229
	goto L142
L146:
	;
	v1236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 0, 2))))
	if base.Ui32(int32(126)) < base.Ui32(v1236) {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	v1243 = v1230
	v1244 = v1231
	goto L148
L148:
	;
	if v1244&int32(16) != 0 {
		goto L152
	} else {
		goto L153
	}
L149:
	;
	v1239 = int32(3)
	goto L151
L150:
	;
	v1239 = int32(2)
	goto L151
L151:
	;
	v1240 = v1239 + v1230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3796, 4))) = v1240
	v1242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 0, 2))))
	v1243 = v1240
	v1244 = v1242
	goto L148
L152:
	;
	v1248 = v1243 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3796, 4))) = v1248
	v1250 = v1248
	goto L154
L153:
	;
	v1250 = v1243
	goto L154
L154:
	;
	v1251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 0, 1))))
	if v1251 != 0 {
		v1169 = v1250
		v1174 = v1174 + int32(24)
		goto L138
	} else {
		goto L155
	}
L155:
	;
	goto L139
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3836, 4))) = v1339
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3832, 4))) = v1338
	v1342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	v1343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 0, 4)))
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 1480, 4)))
	v1346 = base.B2i32(v1344 != int32(3))
	if v1346 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L157:
	;
	v1338 = int32(1404)
	v1339 = int32(1403)
	goto L156
L158:
	;
	goto L159
L159:
	;
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 72, 4)))
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1310)), 0, 4)))
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 88, 4)))
	v1317 = v1312*int32(31) + v1256 - int32(254)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3796, 4))) = v1317
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 68, 4)))
	if v1319 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2520, 8))) = v1333
	v1338 = int32(1406)
	v1339 = int32(1405)
	goto L156
L161:
	;
	v1322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2488, 8)))
	v1324 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18539896, 0, 4))))
	v1325 = base.I64_div_u_s(v1322, v1324)
	v1333 = v1325 + int64(1)
	goto L160
L162:
	;
	goto L163
L163:
	;
	v1328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 8)))
	v1332 = base.I64_div_u_s(v1328*int64(10), base.I64_extend_i32_u(v1317))
	v1333 = v1332
	goto L160
L164:
	;
	v2687 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 288, 8)))
	v2689 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3792, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 288, 8))) = v2687 | int64(1)<<(uint(v2689)%64)
	v2694 = int32(1)
	v2696 = F__ma_flush_table_files(m, l1, int32(3), v2694, v2694)
	mBase = m.M
	v2697 = m.ExcPending
	if v2697 != 0 {
		goto L10
	} else {
		goto L387
	}
L165:
	;
	v2570 = base.F64_convert_i64_u(v2432)
	v2575 = v1067
	v2578 = int32(0)
	v2580 = v1089
	v2582 = int64(0)
	goto L378
L166:
	;
	v2567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2456, 4)))
	F_maria_scan_end(m, v2567)
	mBase = m.M
	v2569 = m.ExcPending
	if v2569 != 0 {
		goto L10
	} else {
		goto L377
	}
L167:
	;
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2456, 4)))
	v1350 = F_maria_scan_init(m, v1349)
	mBase = m.M
	v1351 = m.ExcPending
	if v1351 != 0 {
		goto L10
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v1352 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
	v1356 = base.B2i32(v1352&int64(268435456) == int64(0))
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 4)))
	v1358 = m.G0
	v1360 = v1358 - int32(496)
	m.G0 = v1360
	v1363 = v47 + int32(2592)
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 544, 4)))
	v1367 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 42, 2))))
	v1369 = v1367 & int32(8)
	if v1369 != 0 {
		goto L172
	} else {
		goto L173
	}
L170:
	;
	if v1350 != 0 {
		goto L166
	} else {
		goto L171
	}
L171:
	;
	goto L169
L172:
	;
	v1370 = int32(1395)
	goto L174
L173:
	;
	v1370 = int32(1396)
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1260, 4))) = v1370
	if v1369 != 0 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v1374 = int32(1397)
	goto L177
L176:
	;
	v1374 = int32(1398)
	goto L177
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1256, 4))) = v1374
	if v1369 != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v1378 = int32(1399)
	goto L180
L179:
	;
	v1378 = int32(1400)
	goto L180
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1252, 4))) = v1378
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 464, 8))) = int64(0)
	v1382, v1382__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1360, int32(472), v1382, v1382__h)
	v1385 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 488, 4))) = v1385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 328, 4))) = v1385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 168, 4))) = v1385
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v1392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1391)), 144, 8)))
	v1394 = v1392 + int64(1)
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1204, 4)))
	v1397 = v1395 + int32(4)
	v1398 = base.I64_extend_i32_u(v1397)
	v1400 = int32(16352)
	if base.Ui32(v1357) <= base.Ui32(v1400) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v1403 = v1400
	goto L183
L182:
	;
	v1403 = v1357
	goto L183
L183:
	;
	v1411 = int32(1)
	v1417 = v1403
	goto L187
L184:
	;
	F_my_free(m, v2342)
	mBase = m.M
	v2376 = m.ExcPending
	if v2376 != 0 {
		goto L10
	} else {
		goto L347
	}
L185:
	;
	v2342 = int32(0)
	v2343 = int32(-1)
	goto L184
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 492, 4))) = v1553
	v1648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v1649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1648)), 88, 4)))
	v1650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1248, 4)))
	m.T0[v1650].(func(*base.Module, int32))(m, v1649)
	mBase = m.M
	v1652 = m.ExcPending
	if v1652 != 0 {
		goto L10
	} else {
		goto L228
	}
L187:
	;
	if base.Ui64(v1394*v1398) <= base.Ui64(base.I64_extend_i32_u(v1417)) {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	v1629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v1630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1629)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360+int32(16))), 0, 4))) = v1395
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 492, 4))) = v1553
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 8, 8))) = v1392
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 0, 8))) = base.I64_extend_i32_u(v1357)
	F__ma_check_print_error(m, v1630, int32(8431439), v1360)
	mBase = m.M
	v1640 = m.ExcPending
	if v1640 != 0 {
		goto L10
	} else {
		goto L226
	}
L189:
	;
	v1591 = base.I32_wrap_i64(v1560)
	v1596 = F_my_malloc(m, v1397*v1591+int32(254), int32(0))
	mBase = m.M
	v1597 = m.ExcPending
	if v1597 != 0 {
		goto L10
	} else {
		goto L209
	}
L190:
	;
	v1553 = v1411
	v1560 = v1394
	goto L189
L191:
	;
	goto L192
L192:
	;
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v1452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1451)), 88, 4)))
	v1453 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 2808, 8)))
	if v1453&int64(274877907008) == int64(274877906944) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v1458 = int64(1000)
	v1459 = base.I32_div_u_s(v1417, v1397)
	v1460 = base.I64_extend_i32_u(v1459)
	v1461 = base.I64_div_u_s(v1392, v1460)
	v1463 = v1461 + int64(1)
	if base.Ui64(v1458) <= base.Ui64(v1463) {
		goto L196
	} else {
		goto L197
	}
L194:
	;
	goto L195
L195:
	;
	v1479 = v1411
	goto L199
L196:
	;
	v1466 = v1458
	goto L198
L197:
	;
	v1466 = v1463
	goto L198
L198:
	;
	v1553 = base.I32_wrap_i64(v1466)
	v1560 = v1460
	goto L189
L199:
	;
	v1513 = v1479 * int32(40)
	if base.Ui32(v1417) < base.Ui32(v1513) {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	v1553 = v1479
	v1560 = v1519
	goto L189
L201:
	;
	v1542 = base.I64_div_u_s(v1392, v1519-int64(1))
	v1545 = base.I32_wrap_i64(v1542) + int32(1)
	if v1545 != v1479 {
		v1479 = v1545
		goto L199
	} else {
		goto L208
	}
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360+int32(112))), 0, 4))) = v1395
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 492, 4))) = v1479
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 104, 8))) = v1392
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 96, 8))) = base.I64_extend_i32_u(v1357)
	F__ma_check_print_error(m, v1452, int32(8431439), v1360+int32(96))
	mBase = m.M
	v1533 = m.ExcPending
	if v1533 != 0 {
		goto L10
	} else {
		goto L206
	}
L203:
	;
	v1516 = base.I32_div_u_s(v1417-v1513, v1397)
	if base.Ui32(v1516) < base.Ui32(int32(2)) {
		goto L202
	} else {
		goto L204
	}
L204:
	;
	v1519 = base.I64_extend_i32_u(v1516)
	if base.Ui32(v1479) <= base.Ui32(v1516) {
		goto L201
	} else {
		goto L205
	}
L205:
	;
	v1553 = v1516
	v1560 = v1519
	goto L189
L206:
	;
	v1534 = m.G1
	v1537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534+int32(368))), 0, 4)))
	goto L207
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1537)), 0, 4))) = int32(48)
	goto L185
L208:
	;
	goto L200
L209:
	;
	if v1596 != 0 {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v1598 = int32(0)
	v1603 = int32(2000)
	if base.Ui32(v1603) <= base.Ui32(v1553) {
		goto L213
	} else {
		goto L214
	}
L211:
	;
	goto L212
L212:
	;
	v1616 = int32(16352)
	v1620 = int32(base.Ui32(v1417)>>(uint(int32(2))%32)) * int32(3)
	if v1417 != v1616 {
		goto L219
	} else {
		goto L220
	}
L213:
	;
	v1606 = v1603
	goto L215
L214:
	;
	v1606 = v1553
	goto L215
L215:
	;
	v1610 = F_init_dynamic_array2(m, v1598, v1360+int32(464), int32(40), v1598, v1553, int32(base.Ui32(v1606)>>(uint(int32(1))%32)), int32(0))
	mBase = m.M
	v1611 = m.ExcPending
	if v1611 != 0 {
		goto L10
	} else {
		goto L216
	}
L216:
	;
	if v1610 == int32(0) {
		goto L186
	} else {
		goto L217
	}
L217:
	;
	F_my_free(m, v1596)
	mBase = m.M
	v1615 = m.ExcPending
	if v1615 != 0 {
		goto L10
	} else {
		goto L218
	}
L218:
	;
	goto L212
L219:
	;
	v1623 = v1616
	goto L221
L220:
	;
	v1623 = v1620
	goto L221
L221:
	;
	if base.Ui32(v1417) < base.Ui32(int32(21804)) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v1626 = v1623
	goto L224
L223:
	;
	v1626 = v1620
	goto L224
L224:
	;
	if base.Ui32(int32(16351)) < base.Ui32(v1626) {
		v1411 = v1553
		v1417 = v1626
		goto L187
	} else {
		goto L225
	}
L225:
	;
	goto L188
L226:
	;
	v1641 = m.G1
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1641+int32(368))), 0, 4)))
	goto L227
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1644)), 0, 4))) = int32(48)
	goto L185
L228:
	;
	if v1356 == int32(0) {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 80, 8))) = v1560
	v1657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	F_my_fprintf(m, v1657, int32(8931854), v1360+int32(80))
	mBase = m.M
	v1662 = m.ExcPending
	if v1662 != 0 {
		goto L10
	} else {
		goto L232
	}
L230:
	;
	goto L231
L231:
	;
	v1665 = v1596 + v1591<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1596)), 0, 4))) = v1665
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 80, 4)))
	v1669 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1668)), 1115, 1))) = uint8(v1669)
	v1681 = int64(0)
	goto L234
L232:
	;
	goto L231
L233:
	;
	v2280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v2281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2280)), 80, 4)))
	v2282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2281)), 1115, 1))) = uint8(v2282)
	v2342 = v1596
	v2343 = int32(-1)
	goto L184
L234:
	;
	v1716 = base.I32_wrap_i64(v1681)
	v1719 = v1596 + v1716<<(uint(int32(2))%32)
	goto L237
L235:
	;
	v1807 = int32(0)
	if v1807 < v1766 {
		goto L233
	} else {
		goto L255
	}
L236:
	;
	goto L235
L237:
	;
	v1764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1719)), 0, 4)))
	v1765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1240, 4)))
	v1766 = m.T0[v1765].(func(*base.Module, int32, int32) int32)(m, v1363, v1764)
	mBase = m.M
	v1767 = m.ExcPending
	if v1767 != 0 {
		goto L10
	} else {
		goto L239
	}
L238:
	;
	v1779 = v1681 + int64(1)
	if v1560 == v1779 {
		goto L246
	} else {
		goto L247
	}
L239:
	;
	if v1766 != 0 {
		goto L236
	} else {
		goto L240
	}
L240:
	;
	v1768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1204, 4)))
	v1769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1208, 4)))
	if base.Ui32(v1768) < base.Ui32(v1769) {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v1771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1719)), 0, 4)))
	v1774 = F_write_key_2(m, v1363, v1771, v1360+int32(144))
	mBase = m.M
	v1775 = m.ExcPending
	if v1775 != 0 {
		goto L10
	} else {
		goto L244
	}
L242:
	;
	goto L243
L243:
	;
	goto L238
L244:
	;
	if v1774 == int32(0) {
		goto L237
	} else {
		goto L245
	}
L245:
	;
	goto L233
L246:
	;
	v1781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1252, 4)))
	v1784 = F_alloc_dynamic(m, v1360+int32(464))
	mBase = m.M
	v1785 = m.ExcPending
	if v1785 != 0 {
		goto L10
	} else {
		goto L249
	}
L247:
	;
	v1796 = v1768
	v1797 = v1779
	goto L248
L248:
	;
	v1801 = v1596 + base.I32_wrap_i64(v1797)<<(uint(int32(2))%32)
	v1804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1801-int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1801)), 0, 4))) = v1804 + v1796
	v1681 = v1797
	goto L234
L249:
	;
	v1788 = m.T0[v1781].(func(*base.Module, int32, int32, int64, int32, int32) int32)(m, v1363, v1596, v1681, v1784, v1360+int32(304))
	mBase = m.M
	v1789 = m.ExcPending
	if v1789 != 0 {
		goto L10
	} else {
		goto L250
	}
L250:
	;
	if v1788 != 0 {
		goto L233
	} else {
		goto L251
	}
L251:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1596)), 0, 4))) = v1665
	v1791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1204, 4)))
	if v1791 != 0 {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v1792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1719)), 0, 4)))
	base.MemoryCopy(m, v1665, v1792, v1791)
	goto L254
L253:
	;
	goto L254
L254:
	;
	v1795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1204, 4)))
	v1796 = v1795
	v1797 = int64(1)
	goto L248
L255:
	;
	v1810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 468, 4)))
	if v1810 != 0 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v1811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1252, 4)))
	v1814 = F_alloc_dynamic(m, v1360+int32(464))
	mBase = m.M
	v1815 = m.ExcPending
	if v1815 != 0 {
		goto L10
	} else {
		goto L259
	}
L257:
	;
	v1824 = v1807
	goto L258
L258:
	;
	v1825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1825)), 80, 4)))
	v1827 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1826)), 1115, 1))) = uint8(v1827)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 492, 4))) = v1824
	v1830 = int32(-1)
	v1831 = base.I64_extend_i32_u(v1824)
	v1835 = v1831*(v1560-int64(1)) + v1681
	if v1835 == int64(-1) {
		v2342 = v1596
		v2343 = v1830
		goto L184
	} else {
		goto L262
	}
L259:
	;
	v1818 = m.T0[v1811].(func(*base.Module, int32, int32, int64, int32, int32) int32)(m, v1363, v1596, v1681, v1814, v1360+int32(304))
	mBase = m.M
	v1819 = m.ExcPending
	if v1819 != 0 {
		goto L10
	} else {
		goto L260
	}
L260:
	;
	if v1818 != 0 {
		goto L233
	} else {
		goto L261
	}
L261:
	;
	v1820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 468, 4)))
	v1824 = v1820 - int32(1)
	goto L258
L262:
	;
	if base.Ui64(v1560) <= base.Ui64(v1831) {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	v1840 = v1824 + int32(1)
	v1845 = F_my_realloc(m, v1596, v1840*v1397+int32(254), int32(128))
	mBase = m.M
	v1846 = m.ExcPending
	if v1846 != 0 {
		goto L10
	} else {
		goto L266
	}
L264:
	;
	v1852 = v1596
	v1853 = v1560
	goto L265
L265:
	;
	v1854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v1855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1854)), 88, 4)))
	v1856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1855)), 101552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1855)), 101552, 4))) = v1856 + int32(1)
	if v1824 == int32(0) {
		goto L271
	} else {
		goto L272
	}
L266:
	;
	if v1845 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v2342 = int32(0)
	v2343 = v1830
	goto L184
L268:
	;
	goto L269
L269:
	;
	v1852 = v1845
	v1853 = base.I64_extend_i32_u(v1840)
	goto L265
L270:
	;
	v2107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 104, 4)))
	if v2107 != 0 {
		goto L317
	} else {
		goto L318
	}
L271:
	;
	if v1356 == int32(0) {
		goto L274
	} else {
		goto L275
	}
L272:
	;
	goto L273
L273:
	;
	v1988 = base.I64_div_u_s(v1853*v1398, base.I64_extend_i32_u(v1395))
	if base.Ui32(int32(31)) <= base.Ui32(v1824) {
		goto L289
	} else {
		goto L290
	}
L274:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 32, 8))) = v1835
	v1866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	F_my_fprintf(m, v1866, int32(8931959), v1360+int32(32))
	mBase = m.M
	v1871 = m.ExcPending
	if v1871 != 0 {
		goto L10
	} else {
		goto L277
	}
L275:
	;
	goto L276
L276:
	;
	v1873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1236, 4)))
	F_my_qsort2(m, v1852, v1716, int32(4), v1873, v1363)
	mBase = m.M
	v1875 = m.ExcPending
	if v1875 != 0 {
		goto L10
	} else {
		goto L278
	}
L277:
	;
	goto L276
L278:
	;
	if v1835 != int64(0) {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v1884 = v1852
	v1887 = v1835
	goto L282
L280:
	;
	goto L281
L281:
	;
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v1977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 88, 4)))
	v1978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1977)), 101556, 4)))
	if v1978 == int32(1) {
		v2069 = v1976
		goto L270
	} else {
		goto L287
	}
L282:
	;
	v1922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1884)), 0, 4)))
	v1923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1244, 4)))
	v1924 = m.T0[v1923].(func(*base.Module, int32, int32) int32)(m, v1363, v1922)
	mBase = m.M
	v1925 = m.ExcPending
	if v1925 != 0 {
		goto L10
	} else {
		goto L284
	}
L283:
	;
	goto L281
L284:
	;
	if v1924 != 0 {
		v2342 = v1852
		v2343 = v1830
		goto L184
	} else {
		goto L285
	}
L285:
	;
	v1929 = v1887 - int64(1)
	if v1929 != int64(0) {
		v1884 = v1884 + int32(4)
		v1887 = v1929
		goto L282
	} else {
		goto L286
	}
L286:
	;
	goto L283
L287:
	;
	v1981 = int64(1)
	F__ma_report_progress(m, v1977, v1981, v1981)
	mBase = m.M
	v1984 = m.ExcPending
	if v1984 != 0 {
		goto L10
	} else {
		goto L288
	}
L288:
	;
	v1985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v2069 = v1985
	goto L270
L289:
	;
	if v1356 == int32(0) {
		goto L292
	} else {
		goto L293
	}
L290:
	;
	goto L291
L291:
	;
	v2011 = F_my_b_flush_io_cache(m, v1360+int32(304), int32(1))
	mBase = m.M
	v2012 = m.ExcPending
	if v2012 != 0 {
		goto L10
	} else {
		goto L298
	}
L292:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 64, 8))) = v1835
	v1995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	F_my_fprintf(m, v1995, int32(8931988), v1360-int32(-64))
	mBase = m.M
	v2000 = m.ExcPending
	if v2000 != 0 {
		goto L10
	} else {
		goto L295
	}
L293:
	;
	goto L294
L294:
	;
	v2001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 464, 4)))
	v2006 = F_merge_many_buff_2(m, v1363, v1988, v1852, v2001, v1360+int32(492), v1360+int32(304))
	mBase = m.M
	v2007 = m.ExcPending
	if v2007 != 0 {
		goto L10
	} else {
		goto L296
	}
L295:
	;
	goto L294
L296:
	;
	if v2006 != 0 {
		v2342 = v1852
		v2343 = v1830
		goto L184
	} else {
		goto L297
	}
L297:
	;
	goto L291
L298:
	;
	if v2011 != 0 {
		v2342 = v1852
		v2343 = v1830
		goto L184
	} else {
		goto L299
	}
L299:
	;
	v2018 = F_reinit_io_cache(m, v1360+int32(304), int32(1), int64(0), int32(0))
	mBase = m.M
	v2019 = m.ExcPending
	if v2019 != 0 {
		goto L10
	} else {
		goto L300
	}
L300:
	;
	if v2018 != 0 {
		v2342 = v1852
		v2343 = v1830
		goto L184
	} else {
		goto L301
	}
L301:
	;
	if v1356 == int32(0) {
		goto L302
	} else {
		goto L303
	}
L302:
	;
	F_puts(m, int32(8457891))
	mBase = m.M
	v2024 = m.ExcPending
	if v2024 != 0 {
		goto L10
	} else {
		goto L305
	}
L303:
	;
	goto L304
L304:
	;
	v2028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 464, 4)))
	v2029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 492, 4)))
	v2033 = F_merge_buffers_2(m, v1363, v1988, v1360+int32(304), int32(0), v1852, v2028, v2028, v2028+v2029*int32(40))
	mBase = m.M
	v2034 = m.ExcPending
	if v2034 != 0 {
		goto L10
	} else {
		goto L306
	}
L305:
	;
	goto L304
L306:
	;
	if v2033 != 0 {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	v2047 = int32(1)
	goto L309
L308:
	;
	v2036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v2037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2036)), 88, 4)))
	v2038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2037)), 101556, 4)))
	if v2038 != int32(1) {
		goto L310
	} else {
		goto L311
	}
L309:
	;
	v2048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	if v2047 == int32(0) {
		v2069 = v2048
		goto L270
	} else {
		goto L314
	}
L310:
	;
	v2041 = int64(1)
	F__ma_report_progress(m, v2037, v2041, v2041)
	mBase = m.M
	v2044 = m.ExcPending
	if v2044 != 0 {
		goto L10
	} else {
		goto L313
	}
L311:
	;
	goto L312
L312:
	;
	v2047 = int32(0)
	goto L309
L313:
	;
	goto L312
L314:
	;
	v2051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2048)), 88, 4)))
	v2052 = m.G1
	v2055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2052+int32(368))), 0, 4)))
	goto L315
L315:
	;
	v2056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2055)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 48, 4))) = v2056
	F__ma_check_print_error(m, v2051, int32(8420392), v1360+int32(48))
	mBase = m.M
	v2062 = m.ExcPending
	if v2062 != 0 {
		goto L10
	} else {
		goto L316
	}
L316:
	;
	v2342 = v1852
	v2343 = v1830
	goto L184
L317:
	;
	v2108 = F__ma_sort_ft_buf_flush(m, v1363)
	mBase = m.M
	v2109 = m.ExcPending
	if v2109 != 0 {
		goto L10
	} else {
		goto L320
	}
L318:
	;
	goto L319
L319:
	;
	v2118 = F__ma_flush_pending_blocks(m, v1363)
	mBase = m.M
	v2119 = m.ExcPending
	if v2119 != 0 {
		goto L10
	} else {
		goto L323
	}
L320:
	;
	v2110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v2111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2110)), 104, 4)))
	F_my_free(m, v2111)
	mBase = m.M
	v2113 = m.ExcPending
	if v2113 != 0 {
		goto L10
	} else {
		goto L321
	}
L321:
	;
	v2114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 104, 4))) = int32(0)
	if v2108 != 0 {
		v2342 = v1852
		v2343 = v1830
		goto L184
	} else {
		goto L322
	}
L322:
	;
	goto L319
L323:
	;
	if v2118 != 0 {
		v2342 = v1852
		v2343 = v1830
		goto L184
	} else {
		goto L324
	}
L324:
	;
	v2120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 168, 4)))
	if v2120 == int32(0) {
		goto L325
	} else {
		goto L326
	}
L325:
	;
	v2342 = v1852
	v2343 = int32(0)
	goto L184
L326:
	;
	v2123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 548, 4)))
	v2124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2123)), 80, 4)))
	v2125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2124)), 0, 4)))
	v2126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2125)), 1120, 4)))
	v2127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 1200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 124, 4))) = v2126 + v2127*int32(116)
	if v1356 == int32(0) {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	F_puts(m, int32(8470840))
	mBase = m.M
	v2136 = m.ExcPending
	if v2136 != 0 {
		goto L10
	} else {
		goto L330
	}
L328:
	;
	goto L329
L329:
	;
	v2140 = F_my_b_flush_io_cache(m, v1360+int32(144), int32(1))
	mBase = m.M
	v2141 = m.ExcPending
	if v2141 != 0 {
		goto L10
	} else {
		goto L331
	}
L330:
	;
	goto L329
L331:
	;
	if v2140 != 0 {
		v2342 = v1852
		v2343 = v1830
		goto L184
	} else {
		goto L332
	}
L332:
	;
	v2147 = F_reinit_io_cache(m, v1360+int32(144), int32(1), int64(0), int32(0))
	mBase = m.M
	v2148 = m.ExcPending
	if v2148 != 0 {
		goto L10
	} else {
		goto L333
	}
L333:
	;
	if v2147 != 0 {
		v2342 = v1852
		v2343 = v1830
		goto L184
	} else {
		goto L334
	}
L334:
	;
	goto L335
L335:
	;
	v2193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 160, 4)))
	v2195 = v2193 + int32(2)
	v2196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 164, 4)))
	if base.Ui32(v2195) <= base.Ui32(v2196) {
		goto L338
	} else {
		goto L339
	}
L336:
	;
	v2342 = v1852
	v2343 = v1830
	goto L184
L337:
	;
	v2214 = F_my_b_read(m, v1360+int32(144), v1852, v2209&int32(65535))
	mBase = m.M
	v2215 = m.ExcPending
	if v2215 != 0 {
		goto L10
	} else {
		goto L343
	}
L338:
	;
	v2198 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2193)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 160, 4))) = v2195
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 142, 2))) = uint16(v2198)
	v2209 = v2198
	goto L337
L339:
	;
	goto L340
L340:
	;
	v2206 = F__my_b_read(m, v1360+int32(144), v1360+int32(142), int32(2))
	mBase = m.M
	v2207 = m.ExcPending
	if v2207 != 0 {
		goto L10
	} else {
		goto L341
	}
L341:
	;
	if v2206 != 0 {
		goto L325
	} else {
		goto L342
	}
L342:
	;
	v2208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 142, 2))))
	v2209 = v2208
	goto L337
L343:
	;
	if v2214 != 0 {
		goto L325
	} else {
		goto L344
	}
L344:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 120, 4))) = v1852
	v2217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2124)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 136, 4))) = int32(0)
	v2220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2217)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 132, 4))) = v2220
	v2222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 142, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 128, 4))) = v2222 - v2220
	v2227 = F__ma_ck_write(m, v2124, v1360+int32(120))
	mBase = m.M
	v2228 = m.ExcPending
	if v2228 != 0 {
		goto L10
	} else {
		goto L345
	}
L345:
	;
	if v2227 == int32(0) {
		goto L335
	} else {
		goto L346
	}
L346:
	;
	goto L336
L347:
	;
	F_delete_dynamic(m, v1360+int32(464))
	mBase = m.M
	v2380 = m.ExcPending
	if v2380 != 0 {
		goto L10
	} else {
		goto L348
	}
L348:
	;
	F_close_cached_file(m, v1360+int32(304))
	mBase = m.M
	v2384 = m.ExcPending
	if v2384 != 0 {
		goto L10
	} else {
		goto L349
	}
L349:
	;
	F_close_cached_file(m, v1360+int32(144))
	mBase = m.M
	v2388 = m.ExcPending
	if v2388 != 0 {
		goto L10
	} else {
		goto L350
	}
L350:
	;
	m.G0 = v1360 + int32(496)
	if v2343 != 0 {
		goto L353
	} else {
		goto L354
	}
L351:
	;
	v2516 = int32(0)
	F__ma_check_print_error(m, l0, int32(8683460), v2516)
	mBase = m.M
	v2520 = m.ExcPending
	if v2520 != 0 {
		goto L10
	} else {
		goto L375
	}
L352:
	;
	v2514 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100864, 1))) = uint8(v2514)
	goto L351
L353:
	;
	v2392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2812, 1))))
	if v2392&int32(16) == int32(0) {
		goto L352
	} else {
		goto L356
	}
L354:
	;
	goto L355
L355:
	;
	if v1346 == int32(0) {
		goto L358
	} else {
		goto L359
	}
L356:
	;
	v2397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3140, 4)))
	v2398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2397)), 120, 8)))
	if v2398 == int64(0) {
		goto L352
	} else {
		goto L357
	}
L357:
	;
	v2401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3792, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 376, 1))) = uint8(v2401)
	goto L351
L358:
	;
	v2405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2456, 4)))
	F_maria_scan_end(m, v2405)
	mBase = m.M
	v2407 = m.ExcPending
	if v2407 != 0 {
		goto L10
	} else {
		goto L361
	}
L359:
	;
	goto L360
L360:
	;
	v2408 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3822, 1))) = uint8(v2408)
	F_free_root(m, v749, v2408)
	mBase = m.M
	v2412 = m.ExcPending
	if v2412 != 0 {
		goto L10
	} else {
		goto L362
	}
L361:
	;
	goto L360
L362:
	;
	v2413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	v2414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2413)), 0, 4)))
	v2415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2414)), 24, 8)))
	v2416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101552, 4))) = v2416 + int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101568, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2520, 8))) = v2415
	v2423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v2423&int32(2) == int32(0) {
		goto L164
	} else {
		goto L363
	}
L363:
	;
	v2428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3136, 4)))
	v2429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2428)), 40, 2))))
	if v2429 == int32(0) {
		goto L164
	} else {
		goto L364
	}
L364:
	;
	v2432 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 8)))
	v2433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101548, 4)))
	if v2433 != int32(2) {
		goto L165
	} else {
		goto L365
	}
L365:
	;
	v2442 = v47 + int32(3480)
	v2445 = int32(0)
	v2447 = v1089
	v2449 = int64(0)
	goto L366
L366:
	;
	v2484 = float64(1)
	v2486 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2442)), 0, 8)))
	v2489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2442-int32(264))), 0, 8)))
	v2490 = v2489 + v2449
	v2492 = v2486 + (v2490 + (int64(1) - v2432))
	if v2492 == int64(0) {
		v2501 = v2484
		goto L368
	} else {
		goto L369
	}
L367:
	;
	goto L164
L368:
	;
	if base.F64_lt(v2501, float64(1)) != 0 {
		goto L371
	} else {
		goto L372
	}
L369:
	;
	v2495 = base.F64_convert_i64_u(v2486)
	if v2490 == int64(0) {
		v2501 = v2495
		goto L368
	} else {
		goto L370
	}
L370:
	;
	v2501 = base.F64_div(v2495, base.F64_convert_i64_u(v2492))
	goto L368
L371:
	;
	v2504 = v2484
	goto L373
L372:
	;
	v2504 = v2501
	goto L373
L373:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2447)), 0, 8))) = v2504
	v2506 = int32(8)
	v2511 = v2445 + int32(1)
	v2512 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2428)), 40, 2))))
	if base.Ui32(v2511) < base.Ui32(v2512) {
		v2442 = v2442 + v2506
		v2445 = v2511
		v2447 = v2447 + v2506
		v2449 = v2490
		goto L366
	} else {
		goto L374
	}
L374:
	;
	goto L367
L375:
	;
	if v1344 != int32(3) {
		v3508 = v2516
		v3525 = v1092
		goto L47
	} else {
		goto L376
	}
L376:
	;
	goto L166
L377:
	;
	goto L120
L378:
	;
	v2617 = float64(1)
	v2619 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2575)), 0, 8)))
	v2620 = v2619 + v2582
	v2622 = v2620 + int64(1)
	if v2622 == int64(0) {
		v2630 = v2617
		goto L380
	} else {
		goto L381
	}
L379:
	;
	goto L164
L380:
	;
	if base.F64_lt(v2630, float64(1)) != 0 {
		goto L383
	} else {
		goto L384
	}
L381:
	;
	if v2620 == int64(0) {
		v2630 = v2570
		goto L380
	} else {
		goto L382
	}
L382:
	;
	v2630 = base.F64_div(v2570, base.F64_convert_i64_u(v2622))
	goto L380
L383:
	;
	v2633 = v2617
	goto L385
L384:
	;
	v2633 = v2630
	goto L385
L385:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2580)), 0, 8))) = v2633
	v2635 = int32(8)
	v2640 = v2578 + int32(1)
	v2641 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2428)), 40, 2))))
	if base.Ui32(v2640) < base.Ui32(v2641) {
		v2575 = v2575 + v2635
		v2578 = v2640
		v2580 = v2580 + v2635
		v2582 = v2620
		goto L378
	} else {
		goto L386
	}
L386:
	;
	goto L379
L387:
	;
	if v2696 != 0 {
		goto L388
	} else {
		goto L389
	}
L388:
	;
	v2698 = m.G1
	v2701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2698+int32(368))), 0, 4)))
	goto L391
L389:
	;
	goto L390
L390:
	;
	v2709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3820, 1))))
	if v2709 != 0 {
		goto L394
	} else {
		goto L395
	}
L391:
	;
	v2702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2701)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 144, 4))) = v2702
	F__ma_check_print_error(m, l0, int32(8467976), v47+int32(144))
	mBase = m.M
	v2708 = m.ExcPending
	if v2708 != 0 {
		goto L10
	} else {
		goto L392
	}
L392:
	;
	goto L120
L393:
	;
	v3171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101508, 4))) = v3171
	v3173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1480, 4)))
	if v3173 == int32(3) {
		v3200 = v3166
		v3209 = v3169
		goto L126
	} else {
		goto L475
	}
L394:
	;
	v2710 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3768, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101392, 8))) = v2710
	v2712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	v2713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2712)), 0, 4)))
	v2714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2713)), 1480, 4)))
	if v2714 == int32(2) {
		goto L397
	} else {
		goto L398
	}
L395:
	;
	goto L396
L396:
	;
	v3159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3760, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 8))) = v3159
	v3166 = v1092
	v3169 = v1101
	goto L393
L397:
	;
	v2717 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4371, 4))) = v2717
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4368, 4))) = v2717
	v2721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2712)), 852, 4)))
	v2722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2712)), 848, 4)))
	if base.Ui32(v2722+int32(7)) <= base.Ui32(v2721) {
		goto L401
	} else {
		goto L402
	}
L398:
	;
	v2749 = v2712
	goto L399
L399:
	;
	v2752 = F_end_io_cache(m, v2749+int32(808))
	mBase = m.M
	v2753 = m.ExcPending
	if v2753 != 0 {
		goto L10
	} else {
		goto L406
	}
L400:
	;
	v2741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2464, 4)))
	v2742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2741)), 101392, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2741)), 101392, 8))) = v2742 + int64(7)
	v2746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	v2749 = v2746
	goto L399
L401:
	;
	v2726 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2722)), 3, 4))) = v2726
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2722)), 0, 4))) = v2726
	v2730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2712)), 848, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2712)), 848, 4))) = v2730 + int32(7)
	goto L400
L402:
	;
	goto L403
L403:
	;
	v2739 = F__my_b_write(m, v2712+int32(808), v47+int32(4368), int32(7))
	mBase = m.M
	v2740 = m.ExcPending
	if v2740 != 0 {
		goto L10
	} else {
		goto L404
	}
L404:
	;
	if v2739 != 0 {
		goto L119
	} else {
		goto L405
	}
L405:
	;
	goto L400
L406:
	;
	if v2752 != 0 {
		goto L48
	} else {
		goto L407
	}
L407:
	;
	v2754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	v2755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2754)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2754)), 1024, 4))) = v2755 & int32(-17)
	v2759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2754)), 0, 4)))
	v2760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v2760&int32(32) == int32(0) {
		goto L408
	} else {
		goto L409
	}
L408:
	;
	v2778 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3768, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2759)), 64, 8))) = v2778
	v2780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	v2781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2456, 4)))
	if v2780 != v2781 {
		goto L413
	} else {
		goto L414
	}
L409:
	;
	v2765 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2759)), 24, 8)))
	if base.Ui64(v57) <= base.Ui64(v2765+int64(1)) {
		goto L408
	} else {
		goto L410
	}
L410:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 116, 4))) = uint32(v57)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 112, 4))) = uint32(v2765)
	F__ma_check_print_error(m, l0, int32(8670157), v47+int32(112))
	mBase = m.M
	v2775 = m.ExcPending
	if v2775 != 0 {
		goto L10
	} else {
		goto L411
	}
L411:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 8))) = v57
	goto L120
L412:
	;
	v2873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	v2875 = F_my_close(m, v2873, int32(16))
	mBase = m.M
	v2876 = m.ExcPending
	if v2876 != 0 {
		goto L10
	} else {
		goto L432
	}
L413:
	;
	v2783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2780)), 0, 4)))
	v2784 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 208, 8)))
	v2785 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 200, 8)))
	v2786 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 192, 8)))
	v2787 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 64, 8)))
	v2788 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 40, 8)))
	v2789 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 32, 8)))
	v2790 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2783)), 24, 8)))
	v2791 = F_maria_close(m, v2780)
	mBase = m.M
	v2792 = m.ExcPending
	if v2792 != 0 {
		goto L10
	} else {
		goto L416
	}
L414:
	;
	goto L415
L415:
	;
	v2841 = m.G0
	v2843 = v2841 - int32(16)
	m.G0 = v2843
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2843)), 8, 8))) = int64(0)
	v2848 = int64(1000000000)
	v2851 = F___wasi_clock_time_get(m, int32(0), v2848, v2843+int32(8))
	mBase = m.M
	v2852 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2843)), 8, 8)))
	v2854 = base.I64_div_u_s(v2852, v2848)
	goto L428
L416:
	;
	if v2791 == int32(0) {
		goto L417
	} else {
		goto L418
	}
L417:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 208, 8))) = v2784
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 200, 8))) = v2785
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 192, 8))) = v2786
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 8))) = v2787
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 8))) = v2788
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 8))) = v2789
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 8))) = v2790
	v2802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 932, 4))) = v2802
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4))) = l1
	v2808 = m.G0
	v2810 = v2808 - int32(16)
	m.G0 = v2810
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2810)), 8, 8))) = int64(0)
	v2815 = int64(1000000000)
	v2818 = F___wasi_clock_time_get(m, int32(0), v2815, v2810+int32(8))
	mBase = m.M
	v2819 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2810)), 8, 8)))
	v2821 = base.I64_div_u_s(v2819, v2815)
	goto L422
L418:
	;
	goto L419
L419:
	;
	v2827 = m.G1
	v2830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2827+int32(368))), 0, 4)))
	goto L424
L420:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 296, 4))) = uint32(v2821)
	goto L412
L422:
	;
	goto L423
L423:
	;
	m.G0 = v2810 + int32(16)
	goto L420
L424:
	;
	v2831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2830)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 96, 4))) = v2831
	F__ma_check_print_error(m, l0, int32(8625466), v47+int32(96))
	mBase = m.M
	v2837 = m.ExcPending
	if v2837 != 0 {
		goto L10
	} else {
		goto L425
	}
L425:
	;
	goto L120
L426:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 296, 4))) = uint32(v2854)
	if v1092 < int32(0) {
		goto L412
	} else {
		goto L430
	}
L428:
	;
	goto L429
L429:
	;
	m.G0 = v2843 + int32(16)
	goto L426
L430:
	;
	v2863 = F_my_close(m, v1092, int32(16))
	mBase = m.M
	v2864 = m.ExcPending
	if v2864 != 0 {
		goto L10
	} else {
		goto L431
	}
L431:
	;
	goto L412
L432:
	;
	v2877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v2878 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2877)), 1888, 4))) = v2878
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4))) = v2878
	v2882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v2885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 1828, 4)))
	if v2885 != 0 {
		goto L434
	} else {
		goto L435
	}
L433:
	;
	v2903 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2880, 8)))
	v2904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 4)))
	v2907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1164, 4)))
	v2911 = F_fn_format(m, v47+int32(4368), v2907, int32(8951523), int32(8794460), int32(38))
	mBase = m.M
	v2912 = m.ExcPending
	if v2912 != 0 {
		goto L10
	} else {
		goto L440
	}
L434:
	;
	v2886 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 1848, 1))) = uint8(v2886)
	v2888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 2036, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 2032, 4))) = v2888
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 1860, 4))) = v2888
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 1852, 4))) = v2888
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 1856, 4))) = v2888
	v2894 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 2048, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 1832, 8))) = int64(0) - v2894
	v2897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 1464, 4)))
	if v2897 != 0 {
		goto L437
	} else {
		goto L438
	}
L435:
	;
	goto L436
L436:
	;
	goto L433
L437:
	;
	base.MemoryFill(m, v2885, int32(255), v2897)
	goto L439
L438:
	;
	goto L439
L439:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2882)), 208, 8))) = int64(0)
	goto L436
L440:
	;
	v2914 = v47 + int32(4368)
	v2922 = F_fn_format(m, v47+int32(3856), v2914, int32(8951523), int32(8786350), int32(6))
	mBase = m.M
	v2923 = m.ExcPending
	if v2923 != 0 {
		goto L10
	} else {
		goto L442
	}
L441:
	;
	v2943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 932, 4))) = v2943
	v2945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2945)), 776, 4))) = v2943
	v2947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v2947&int32(4) != 0 {
		goto L450
	} else {
		goto L451
	}
L442:
	;
	v2929 = F_my_redel(m, v2914, v2922, v2903, v56|v2904<<(uint(int32(6))%32)&int32(256))
	mBase = m.M
	v2930 = m.ExcPending
	if v2930 != 0 {
		goto L10
	} else {
		goto L443
	}
L443:
	;
	if v2929 == int32(0) {
		goto L444
	} else {
		goto L445
	}
L444:
	;
	v2933 = F__ma_open_datafile(m, l1, v49)
	mBase = m.M
	v2934 = m.ExcPending
	if v2934 != 0 {
		goto L10
	} else {
		goto L447
	}
L445:
	;
	goto L446
L446:
	;
	v2937 = int32(0)
	F__ma_check_print_error(m, l0, int32(8641405), v2937)
	mBase = m.M
	v2941 = m.ExcPending
	if v2941 != 0 {
		goto L10
	} else {
		goto L449
	}
L447:
	;
	if v2933 == int32(0) {
		goto L441
	} else {
		goto L448
	}
L448:
	;
	goto L446
L449:
	;
	v3508 = v2937
	v3525 = int32(-1)
	goto L47
L450:
	;
	v2950 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1136, 4))) = v2950
	v2952 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 23, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1480, 4))) = v2952
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 22, 1))) = uint8(v2952)
	v2955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1356, 4)))
	v2957 = v2955 & int32(-5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 5, 1))) = uint8(v2957)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1356, 4))) = v2957
	v2961 = int32(base.Ui32(v2955) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 1))) = uint8(v2961)
	v2964 = v47 + int32(4368)
	base.MemoryCopy(m, v2964, v49, int32(2152))
	v2971 = int32(1287)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1308, 4))) = v2971
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1304, 4))) = v2971
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1272, 4))) = int32(1288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1264, 4))) = int32(1289)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1260, 4))) = int32(1290)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1256, 4))) = int32(1291)
	v2983 = int32(1292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1252, 4))) = v2983
	v2985 = int32(1293)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1244, 4))) = v2985
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1236, 4))) = v2983
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1232, 4))) = v2985
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1228, 4))) = int32(1294)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1224, 4))) = int32(1295)
	v2995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1480, 4)))
	switch v2995 {
	case 0:
		goto L457
	case 1:
		goto L458
	case 2:
		goto L459
	case 3:
		goto L455
	case 4:
		goto L456
	default:
		goto L460
	}
L451:
	;
	goto L452
L452:
	;
	v3150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1480, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2552, 4))) = v3150
	v3152 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1136, 4))))
	v3153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101576, 8))) = v3153
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2488, 8))) = v3153
	v3156 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3820, 1))) = uint8(v3156)
	v3166 = int32(-1)
	v3169 = v3152
	goto L393
L453:
	;
	v3144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 5672, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1304, 4))) = v3144
	v3146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 5676, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1308, 4))) = v3146
	goto L452
L454:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1320, 4))) = int32(1210)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1316, 4))) = int32(1211)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1296, 4))) = v3131
	if v2995 == int32(2) {
		goto L472
	} else {
		goto L473
	}
L455:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1272, 4))) = int32(1326)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1264, 4))) = int32(1327)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1236, 4))) = int32(1328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1232, 4))) = int32(1329)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1228, 4))) = int32(1330)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1224, 4))) = int32(1331)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1252, 4))) = int32(1332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1244, 4))) = int32(1333)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1260, 4))) = int32(1334)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1256, 4))) = int32(1335)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1248, 4))) = int32(1336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1284, 4))) = int32(1337)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1280, 4))) = int32(1338)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1240, 4))) = int32(1339)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1276, 4))) = int32(1340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1300, 4))) = int32(1341)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1268, 4))) = int32(1342)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1308, 4))) = int32(1343)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1304, 4))) = int32(1344)
	v3126 = int32(1301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1288, 4))) = v3126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1292, 4))) = int32(0)
	v3131 = v3126
	goto L454
L456:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1280, 4))) = int32(1320)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1248, 4))) = int32(1321)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1240, 4))) = int32(1322)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1276, 4))) = int32(1323)
	v3078 = int32(1324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1308, 4))) = v3078
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1268, 4))) = int32(1325)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1304, 4))) = v3078
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1300, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1284, 8))) = int64(0)
	v3131 = v2950
	goto L454
L457:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1284, 4))) = int32(1311)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1280, 4))) = int32(1312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1248, 4))) = int32(1313)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1240, 4))) = int32(1314)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1276, 4))) = int32(1315)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1308, 4))) = int32(1316)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1304, 4))) = int32(1317)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1300, 4))) = int32(1318)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1268, 4))) = int32(1319)
	v3060 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 23, 1))))
	if v3060 != 0 {
		goto L469
	} else {
		goto L470
	}
L458:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1300, 4))) = int32(1302)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1284, 4))) = int32(1303)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1280, 4))) = int32(1304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1248, 4))) = int32(1305)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1240, 4))) = int32(1306)
	v3028 = int32(1301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1292, 4))) = v3028
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1288, 4))) = v3028
	v3033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 900, 4)))
	if v3033 != 0 {
		goto L466
	} else {
		goto L467
	}
L459:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1248, 4))) = int32(1296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1240, 4))) = int32(1297)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1228, 4))) = int32(1298)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1224, 4))) = int32(1299)
	v3005 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 23, 1))))
	if v3005 == int32(0) {
		goto L462
	} else {
		goto L463
	}
L460:
	;
	v2996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1288, 4)))
	v3131 = v2996
	goto L454
L461:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1292, 4))) = v3015
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1288, 4))) = v3015
	v3131 = v3015
	goto L454
L462:
	;
	v3009 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1357, 1))))
	if v3009&int32(4) == int32(0) {
		v3015 = int32(1300)
		goto L461
	} else {
		goto L465
	}
L463:
	;
	goto L464
L464:
	;
	v3015 = int32(1301)
	goto L461
L465:
	;
	goto L464
L466:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1268, 4))) = int32(1307)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1276, 4))) = int32(1308)
	v3131 = v3028
	goto L454
L467:
	;
	goto L468
L468:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1276, 4))) = int32(1309)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1268, 4))) = int32(1310)
	v3131 = v3028
	goto L454
L469:
	;
	v3067 = int32(1301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1288, 4))) = v3067
	v3131 = v3067
	goto L454
L470:
	;
	v3061 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1357, 1))))
	if v3061&int32(4) != 0 {
		goto L469
	} else {
		goto L471
	}
L471:
	;
	v3064 = int32(1300)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1288, 4))) = v3064
	v3131 = v3064
	goto L454
L472:
	;
	goto L453
L473:
	;
	v3139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1356, 4)))
	if v3139&int32(32) != 0 {
		goto L472
	} else {
		goto L474
	}
L474:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2964)), 1288, 8))) = int64(0)
	goto L472
L475:
	;
	v3176 = int32(1)
	v3177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1136, 4))))
	v3179 = F_reinit_io_cache(m, v1063, v3176, v3177, v3176)
	mBase = m.M
	v3180 = m.ExcPending
	if v3180 != 0 {
		goto L10
	} else {
		goto L476
	}
L476:
	;
	v3200 = v3166
	v3209 = v3169
	goto L126
L477:
	;
	goto L125
L478:
	;
	v3287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	v3288 = F_fwrite(m, int32(8929504), int32(11), int32(1), v3287)
	mBase = m.M
	v3289 = m.ExcPending
	if v3289 != 0 {
		goto L10
	} else {
		goto L481
	}
L479:
	;
	goto L480
L480:
	;
	if l3 == int32(0) {
		goto L483
	} else {
		goto L484
	}
L481:
	;
	v3290 = F_fflush(m, v3287)
	mBase = m.M
	v3291 = m.ExcPending
	if v3291 != 0 {
		goto L10
	} else {
		goto L482
	}
L482:
	;
	goto L480
L483:
	;
	v3349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
	if v3349&int32(8) != 0 {
		goto L499
	} else {
		goto L500
	}
L484:
	;
	v3295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 8)))
	v3296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2496, 8)))
	if v3295 != v3296+v770 {
		goto L485
	} else {
		goto L486
	}
L485:
	;
	v3299 = int32(0)
	F__ma_check_print_error(m, l0, int32(8499667), v3299)
	mBase = m.M
	v3303 = m.ExcPending
	if v3303 != 0 {
		goto L10
	} else {
		goto L488
	}
L486:
	;
	goto L487
L487:
	;
	v3315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2809, 1))))
	if v3315&int32(16) == int32(0) {
		goto L483
	} else {
		goto L490
	}
L488:
	;
	F__ma_check_print_error(m, l0, int32(8537675), int32(0))
	mBase = m.M
	v3307 = m.ExcPending
	if v3307 != 0 {
		goto L10
	} else {
		goto L489
	}
L489:
	;
	v3308 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100864, 1))) = uint8(v3308)
	v3311 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8))) = v3311 | int64(1048576)
	v3599 = v3299
	v3607 = v3308
	v3616 = v3255
	v3617 = v767
	v3634 = v92
	goto L14
L490:
	;
	v3320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 8)))
	v3323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2552, 4)))
	if v3323 == int32(2) {
		goto L491
	} else {
		goto L492
	}
L491:
	;
	v3326 = int64(7)
	goto L493
L492:
	;
	v3326 = int64(0)
	goto L493
L493:
	;
	v3327 = v3320 + v3326
	v3328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2488, 8)))
	if v3327 == v3328 {
		goto L483
	} else {
		goto L494
	}
L494:
	;
	v3330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 776, 4)))
	v3331 = int32(0)
	v3333 = F_my_chsize(m, v3330, v3327, v3331, v3331)
	mBase = m.M
	v3334 = m.ExcPending
	if v3334 != 0 {
		goto L10
	} else {
		goto L495
	}
L495:
	;
	if v3333 <= int32(0) {
		goto L483
	} else {
		goto L496
	}
L496:
	;
	v3337 = m.G1
	v3340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3337+int32(368))), 0, 4)))
	goto L497
L497:
	;
	v3341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3340)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 80, 4))) = v3341
	F__ma_check_print_warning(m, l0, int32(8697434), v47+int32(80))
	mBase = m.M
	v3347 = m.ExcPending
	if v3347 != 0 {
		goto L10
	} else {
		goto L498
	}
L498:
	;
	goto L483
L499:
	;
	v3352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 72, 4))) = v3352
	goto L501
L500:
	;
	goto L501
L501:
	;
	v3354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1538, 1))))
	if v3354 != 0 {
		goto L502
	} else {
		goto L503
	}
L502:
	;
	v3374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
	if v3374&int32(64) != 0 {
		goto L508
	} else {
		goto L509
	}
L503:
	;
	v3355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1396, 4)))
	v3356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 56, 8)))
	v3357 = int32(0)
	v3359 = F_my_chsize(m, v3355, v3356, v3357, v3357)
	mBase = m.M
	v3360 = m.ExcPending
	if v3360 != 0 {
		goto L10
	} else {
		goto L504
	}
L504:
	;
	if v3359 <= int32(0) {
		goto L502
	} else {
		goto L505
	}
L505:
	;
	v3363 = m.G1
	v3366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3363+int32(368))), 0, 4)))
	goto L506
L506:
	;
	v3367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3366)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 64, 4))) = v3367
	F__ma_check_print_warning(m, l0, int32(8697342), v47-int32(-64))
	mBase = m.M
	v3373 = m.ExcPending
	if v3373 != 0 {
		goto L10
	} else {
		goto L507
	}
L507:
	;
	goto L502
L508:
	;
	v3390 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2496, 8)))
	if v3390 != int64(0) {
		goto L513
	} else {
		goto L514
	}
L509:
	;
	v3377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 8)))
	if v57 == v3377 {
		goto L508
	} else {
		goto L510
	}
L510:
	;
	v3380 = v47 + int32(2560)
	v3382 = F_longlong10_to_str(m, v3377, v3380, int32(-10))
	mBase = m.M
	goto L511
L511:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 4))) = v3380
	F_printf(m, int32(8933738), v47+int32(48))
	mBase = m.M
	v3388 = m.ExcPending
	if v3388 != 0 {
		goto L10
	} else {
		goto L512
	}
L512:
	;
	goto L508
L513:
	;
	v3394 = v47 + int32(2560)
	v3396 = F_longlong10_to_str(m, v3390, v3394, int32(-10))
	mBase = m.M
	goto L516
L514:
	;
	goto L515
L515:
	;
	v3403 = int32(1)
	v3404 = int32(0)
	v3405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v769 == v3405 {
		v3599 = v3403
		v3607 = v3404
		v3616 = v3255
		v3617 = v767
		v3634 = v92
		goto L14
	} else {
		goto L518
	}
L516:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v3394
	F__ma_check_print_warning(m, l0, int32(8669114), v47+int32(32))
	mBase = m.M
	v3402 = m.ExcPending
	if v3402 != 0 {
		goto L10
	} else {
		goto L517
	}
L517:
	;
	goto L515
L518:
	;
	v3407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v3408 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3407)), 48, 8))) = v3408
	v3410 = int32(32)
	v3414 = int32(16)
	v3418 = int32(0)
	v3423, v3423__h, v3425, v3425__h, v3427, v3427__h = base.Simd_p_fx105(m, v769, v3407)
	v3428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3405)), 48, 8))) = v3428
	base.Simd_p_v128_store(m, v3405, v3410, v3427, v3427__h)
	base.Simd_p_v128_store(m, v3405, v3414, v3425, v3425__h)
	base.Simd_p_v128_store(m, v3405, v3418, v3423, v3423__h)
	v3599 = v3403
	v3607 = v3404
	v3616 = v3255
	v3617 = v767
	v3634 = v92
	goto L14
L519:
	;
	v3486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3485)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 128, 4))) = v3486
	F__ma_check_print_error(m, v3481, int32(8638779), v47+int32(128))
	mBase = m.M
	v3492 = m.ExcPending
	if v3492 != 0 {
		goto L10
	} else {
		goto L520
	}
L520:
	;
	goto L48
L521:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2472, 4))) = int32(0)
	v3599 = int32(0)
	v3607 = v81
	v3616 = v153
	v3617 = v103
	v3634 = v92
	goto L14
L522:
	;
	v3508 = v3501
	v3525 = v1092
	goto L47
L523:
	;
	v3643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	if v3643 != 0 {
		goto L524
	} else {
		goto L525
	}
L524:
	;
	v3646 = F_end_io_cache(m, v3643+int32(808))
	mBase = m.M
	v3647 = m.ExcPending
	if v3647 != 0 {
		goto L10
	} else {
		goto L527
	}
L525:
	;
	goto L526
L526:
	;
	v3656 = F_end_io_cache(m, l0+int32(101384))
	mBase = m.M
	v3657 = m.ExcPending
	if v3657 != 0 {
		goto L10
	} else {
		goto L528
	}
L527:
	;
	v3648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	v3649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3648)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3648)), 1024, 4))) = v3649 & int32(-19)
	goto L526
L528:
	;
	v3658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1024, 4))) = v3658 & int32(-19)
	if v3599 == int32(0) {
		goto L530
	} else {
		goto L531
	}
L529:
	;
	v3770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 336, 4)))
	v3772 = v3770 | int32(32)
	if l3 != 0 {
		goto L563
	} else {
		goto L564
	}
L530:
	;
	v3664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100812, 4)))
	if v3664 == int32(0) {
		goto L533
	} else {
		goto L534
	}
L531:
	;
	goto L532
L532:
	;
	v3762 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 288, 8)))
	if v3617 != v3762 {
		goto L529
	} else {
		goto L562
	}
L533:
	;
	v3667 = m.G1
	v3670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3667+int32(368))), 0, 4)))
	goto L536
L534:
	;
	goto L535
L535:
	;
	v3679 = int32(1)
	v3681 = F__ma_flush_table_files(m, l1, int32(3), v3679, v3679)
	mBase = m.M
	v3682 = m.ExcPending
	if v3682 != 0 {
		goto L10
	} else {
		goto L538
	}
L536:
	;
	v3671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3670)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = v3671
	F__ma_check_print_error(m, l0, int32(8643918), v47+int32(16))
	mBase = m.M
	v3677 = m.ExcPending
	if v3677 != 0 {
		goto L10
	} else {
		goto L537
	}
L537:
	;
	goto L535
L538:
	;
	if v3681 != 0 {
		goto L539
	} else {
		goto L540
	}
L539:
	;
	v3683 = m.G1
	v3686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3683+int32(368))), 0, 4)))
	goto L542
L540:
	;
	goto L541
L541:
	;
	v3692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	if v3692 == int32(0) {
		goto L544
	} else {
		goto L545
	}
L542:
	;
	v3687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3686)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v3687
	F__ma_check_print_error(m, l0, int32(8467976), v47)
	mBase = m.M
	v3691 = m.ExcPending
	if v3691 != 0 {
		goto L10
	} else {
		goto L543
	}
L543:
	;
	goto L541
L544:
	;
	if int32(0) <= v3616 {
		goto L556
	} else {
		goto L557
	}
L545:
	;
	v3695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2456, 4)))
	if v3692 == v3695 {
		goto L544
	} else {
		goto L546
	}
L546:
	;
	v3697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3692)), 0, 4)))
	v3698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3697)), 1196, 4)))
	v3702 = int32(0)
	v3704 = F_flush_pagecache_blocks_with_filter(m, v3698, v3697+int32(1880), int32(2), v3702, v3702)
	mBase = m.M
	v3705 = m.ExcPending
	if v3705 != 0 {
		goto L10
	} else {
		goto L547
	}
L547:
	;
	v3706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3692)), 0, 4)))
	v3707 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3706)), 1888, 4))) = v3707
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3692)), 776, 4))) = v3707
	v3711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3692)), 0, 4)))
	v3714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 1828, 4)))
	if v3714 != 0 {
		goto L549
	} else {
		goto L550
	}
L548:
	;
	v3732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2460, 4)))
	v3733 = F_maria_close(m, v3732)
	mBase = m.M
	v3734 = m.ExcPending
	if v3734 != 0 {
		goto L10
	} else {
		goto L555
	}
L549:
	;
	v3715 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 1848, 1))) = uint8(v3715)
	v3717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 2036, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 2032, 4))) = v3717
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 1860, 4))) = v3717
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 1852, 4))) = v3717
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 1856, 4))) = v3717
	v3723 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 2048, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 1832, 8))) = int64(0) - v3723
	v3726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 1464, 4)))
	if v3726 != 0 {
		goto L552
	} else {
		goto L553
	}
L550:
	;
	goto L551
L551:
	;
	goto L548
L552:
	;
	base.MemoryFill(m, v3714, int32(255), v3726)
	goto L554
L553:
	;
	goto L554
L554:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3711)), 208, 8))) = int64(0)
	goto L551
L555:
	;
	goto L544
L556:
	;
	v3739 = F_my_close(m, v3616, int32(0))
	mBase = m.M
	v3740 = m.ExcPending
	if v3740 != 0 {
		goto L10
	} else {
		goto L559
	}
L557:
	;
	goto L558
L558:
	;
	v3746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v3747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3746)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3746)), 336, 4))) = v3747 | int32(6)
	v3751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1032, 4))) = v3751 | int32(1)
	v3755 = m.G1
	v3758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3755+int32(368))), 0, 4)))
	goto L561
L559:
	;
	v3744 = F_my_delete(m, l0+int32(100868), int32(16))
	mBase = m.M
	v3745 = m.ExcPending
	if v3745 != 0 {
		goto L10
	} else {
		goto L560
	}
L560:
	;
	goto L558
L561:
	;
	v3759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v3760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3758)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3759)), 1204, 4))) = v3760
	goto L529
L562:
	;
	v3764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 336, 4))) = v3764 & int32(-17)
	goto L529
L563:
	;
	v3775 = v3772
	goto L565
L564:
	;
	v3775 = v3772 & int32(-449)
	goto L565
L565:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 336, 4))) = v3775
	if v3634 != 0 {
		goto L566
	} else {
		goto L567
	}
L566:
	;
	v3778 = F__ma_reenable_logging_for_table(m, l1, int32(0))
	mBase = m.M
	v3779 = m.ExcPending
	if v3779 != 0 {
		goto L10
	} else {
		goto L569
	}
L567:
	;
	goto L568
L568:
	;
	v3780 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1763, 1))))
	v3781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v3782 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3781)), 1544, 1))))
	v3788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v3789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3788)), 1544, 1))))
	if v3789 != 0 {
		goto L571
	} else {
		goto L572
	}
L569:
	;
	goto L568
L570:
	;
	v3823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3823)), 1539, 1))) = uint8(v3780)
	v3825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3152, 4)))
	F_my_free(m, v3825)
	mBase = m.M
	v3827 = m.ExcPending
	if v3827 != 0 {
		goto L10
	} else {
		goto L582
	}
L571:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3788)), 1539, 1))) = uint8(v3782)
	v3791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1156, 4)))
	if v3782 != 0 {
		goto L574
	} else {
		goto L575
	}
L572:
	;
	goto L573
L573:
	;
	goto L570
L574:
	;
	v3794 = int32(8)
	goto L576
L575:
	;
	v3794 = int32(13)
	goto L576
L576:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1156, 4))) = v3794
	v3796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v3797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3796)), 1472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1016, 4))) = v3797
	v3799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3796)), 940, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1020, 4))) = v3799
	if v3782 == int32(0) {
		goto L578
	} else {
		goto L579
	}
L577:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1156, 4))) = v3791
	v3815 = v3813 + v3788
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v3815
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v3815
	goto L573
L578:
	;
	v3804 = int32(24)
	v3805 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1120, 1))))
	if v3805 != 0 {
		v3813 = v3804
		goto L577
	} else {
		goto L581
	}
L579:
	;
	v3806 = int32(80)
	goto L580
L580:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1016, 4))) = v3797 + int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1020, 4))) = v3799 | int32(1)
	v3813 = v3806
	goto L577
L581:
	;
	v3806 = v3804
	goto L580
L582:
	;
	v3828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3200, 4)))
	F_my_free(m, v3828)
	mBase = m.M
	v3830 = m.ExcPending
	if v3830 != 0 {
		goto L10
	} else {
		goto L583
	}
L583:
	;
	v3831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2472, 4)))
	F_my_free(m, v3831)
	mBase = m.M
	v3833 = m.ExcPending
	if v3833 != 0 {
		goto L10
	} else {
		goto L584
	}
L584:
	;
	v3834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2480, 4)))
	F_my_free(m, v3834)
	mBase = m.M
	v3836 = m.ExcPending
	if v3836 != 0 {
		goto L10
	} else {
		goto L585
	}
L585:
	;
	v3837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2468, 4)))
	F_my_free(m, v3837)
	mBase = m.M
	v3839 = m.ExcPending
	if v3839 != 0 {
		goto L10
	} else {
		goto L586
	}
L586:
	;
	m.G0 = v47 + int32(6528)
	return v3607
}
func F_maria_versioning(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v2 = l1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1544, 1))))
	if v9 != 0 {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1539, 1))) = uint8(v2)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1156, 4)))
		if v2 != 0 {
			v14 = int32(8)
		} else {
			v14 = int32(13)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1156, 4))) = v14
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1472, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = v17
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 940, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4))) = v19
		if v2 == int32(0) {
			v24 = int32(24)
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 1))))
			if v25 != 0 {
				v33 = v24
			} else {
				v26 = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = v17 + int32(6)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4))) = v19 | int32(1)
				v33 = v26
			}
		} else {
			v26 = int32(80)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = v17 + int32(6)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4))) = v19 | int32(1)
			v33 = v26
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1156, 4))) = v11
		v35 = v33 + v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v35
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v35
	} else {
	}
	return
}
