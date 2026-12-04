package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z15add_status_varsP17st_mysql_show_var(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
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
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int64
	_ = v131
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27479560, 0, 1))))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = int32(27406924)
	v9 = F___pthread_rwlock_trywrlock(m, v6)
	mBase = m.M
	if v9 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479520, 0, 4)))
	if v76 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L4:
	;
	goto L3
L5:
	;
	goto L4
L6:
	;
	v14 = int32(-100)
	goto L7
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406924, 0, 4)))
	if v16 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v29 = F___pthread_rwlock_trywrlock(m, v6)
	mBase = m.M
	if v29 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406924, 4, 4)))
	if v19 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v20 = base.AtomicFence(m)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406924, 0, 4)))
	if v21 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406924, 4, 4)))
	if v24 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v25 = base.AtomicFence(m)
	v27 = v14 + int32(2)
	if v27 != 0 {
		v14 = v27
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406924, 0, 4)))
	if v35 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v69 = F___pthread_rwlock_trywrlock(m, v6)
	mBase = m.M
	if v69 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406924, 4, 4)))
	v45 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v41, v41+int32(1))
	if v41 != v45 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v48 = v35 | int32(-2147483648)
	v50 = base.AtomicRmwCmpxchg32(m, v6, int32(0), v35, v48)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406924, 8, 4)))
	v52 = F___timedwait(m, v6, v48)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406924, 4, 4)))
	v60 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v56, v56-int32(1))
	if v56 != v60 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v52 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v52 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27479560, 0, 1))))
	if v139 != 0 {
		goto L49
	} else {
		goto L50
	}
L30:
	;
	v80 = int32(0)
	v87 = F_init_dynamic_array2(m, v80, int32(27479520), int32(12), v80, int32(250), int32(50), v80)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v92 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	return int32(0)
L34:
	;
	if v87 != 0 {
		v136 = int32(1)
		goto L29
	} else {
		goto L35
	}
L35:
	;
	goto L32
L36:
	;
	v111 = F_insert_dynamic(m, int32(27479520), v107)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L33
	} else {
		goto L44
	}
L37:
	;
	v107 = l0
	v108 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v97 = l0
	v98 = int32(0)
	goto L40
L40:
	;
	v101 = F_insert_dynamic(m, int32(27479520), v97)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L33
	} else {
		goto L42
	}
L41:
	;
	v107 = v105
	v108 = v103
	goto L36
L42:
	;
	v103 = v101 | v98
	v105 = v97 + int32(12)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v106 != 0 {
		v97 = v105
		v98 = v103
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v113 = int32(27479524)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479524, 0, 4)))
	v117 = v115 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479524, 0, 4))) = v117
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27479560, 0, 1))))
	if v120 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479520, 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479536, 0, 4)))
	F_my_qsort(m, v122, v117, v124, int32(11498))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L33
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v129 = int32(27479552)
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27479552, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27479552, 0, 8))) = v131 + int64(1)
	v136 = v111 | v108
	goto L29
L48:
	;
	goto L47
L49:
	;
	v140 = int32(27406924)
	goto L53
L50:
	;
	goto L51
L51:
	;
	return v136
L52:
	;
	goto L51
L53:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406924, 4, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406924, 0, 4)))
	v152 = int32(1)
	v156 = v151 & int32(2147483647)
	if v156 != v152 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v163 != 0 {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	v159 = v151 - v152
	goto L57
L56:
	;
	v159 = int32(0)
	goto L57
L57:
	;
	if v156 != int32(2147483647) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v163 = v159
	goto L60
L59:
	;
	v163 = int32(0)
	goto L60
L60:
	;
	v165 = base.AtomicRmwCmpxchg32(m, v140, int32(0), v151, v163)
	if v165 != v151 {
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
	v167 = int32(0)
	if base.B2i32(v150 == v167)&base.B2i32(v167 <= v151) != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	F___wasilibc_futex_wake_wasix(m, v140, v156)
	mBase = m.M
	goto L62
}
func F__Z15binlog_rollbackP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v262 int64
	_ = v262
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int64
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(528)
	m.G0 = v12
	if l1 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	v22 = base.B2i32(v17&int32(24) == int32(0))
	goto L3
L2:
	;
	v22 = int32(1)
	goto L3
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v24<<(uint(int32(5))%32))), 7552, 4)))
	goto L5
L4:
	;
	m.G0 = v12 + int32(528)
	return v366
L5:
	;
	if v28 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v366 = v3
	goto L4
L7:
	;
	goto L8
L8:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 245, 1))))
	if v31 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 509, 1))))
	if v73 != 0 {
		goto L28
	} else {
		goto L29
	}
L10:
	;
	v35 = v28 + int32(8)
	v36 = F__ZN13MYSQL_BIN_LOG14write_incidentEP3THD(m, l0)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 232, 4)))
	if v53 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L13:
	;
	return int32(0)
L14:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v41 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v49 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1225, 2))) = uint16(v49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1212, 1))) = uint8(v49)
	v71 = v36
	goto L9
L16:
	;
	F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v35)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L13
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	F__ZN17binlog_cache_data5resetEv(m, v35)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L13
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 108, 4))) = int32(9368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 44, 4))) = v28
	goto L15
L20:
	;
	goto L15
L21:
	;
	v56 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 264, 4))))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 8)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 4)))
	if v56 == v57+base.I64_extend_i32_s(v58-v59) {
		v71 = v3
		goto L9
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v69 = F__ZL30binlog_commit_flush_stmt_cacheP3THDbP17binlog_cache_mngr(m, l0, l1, v28)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L13
	} else {
		goto L26
	}
L24:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 236, 1))))
	if v64&int32(10) == int32(0) {
		v71 = v3
		goto L9
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v71 = v69
	goto L9
L27:
	;
	v363 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9624, 1))) = uint8(v363)
	v366 = v358
	goto L4
L28:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 556, 4)))
	if v159 != int32(5) {
		goto L58
	} else {
		goto L59
	}
L29:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 496, 4)))
	if v74 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v75 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 528, 4))))
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 272, 8)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 312, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 304, 4)))
	if v75 != v76+base.I64_extend_i32_s(v77-v78) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 500, 1))))
	if v83&int32(10) != 0 {
		goto L28
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(40))), 0, 4)))
	if v89 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L33
L35:
	;
	v110 = v28 + int32(272)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(40))), 0, 4)))
	if v114 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L36:
	;
	if v94 != int32(2) {
		goto L35
	} else {
		goto L40
	}
L37:
	;
	v94 = int32(4)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
	v94 = v93
	goto L36
L40:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 0, 4)))
	v101 = l0 + v98<<(uint(int32(5))%32)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 7572, 4)))
	if v102 == int32(0) {
		goto L35
	} else {
		goto L41
	}
L41:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 7576, 1))))
	if v105&int32(1) != 0 {
		goto L28
	} else {
		goto L42
	}
L42:
	;
	goto L35
L43:
	;
	v151 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1225, 2))) = uint16(v151)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1213, 2))) = uint16(v151)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1192, 8))) = int64(0)
	v358 = v150
	goto L27
L44:
	;
	F__ZN17binlog_cache_data5resetEv(m, v110)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L13
	} else {
		goto L56
	}
L45:
	;
	if v119 == int32(2) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	v119 = int32(4)
	goto L45
L47:
	;
	goto L48
L48:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
	v119 = v118
	goto L45
L49:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v123 == int32(0) {
		v145 = v71
		goto L44
	} else {
		goto L52
	}
L50:
	;
	v128 = v71
	goto L51
L51:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v130 == int32(0) {
		v145 = v128
		goto L44
	} else {
		goto L54
	}
L52:
	;
	v126 = F__ZL25binlog_engine_xa_rollbackP3THDP17binlog_cache_mngr(m, l0, v28)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L13
	} else {
		goto L53
	}
L53:
	;
	v128 = v126
	goto L51
L54:
	;
	F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v110)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L13
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1208, 4))) = v28 + int32(1204)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1200, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 680, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 372, 4))) = int32(9368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 308, 4))) = v28
	v150 = v128
	goto L43
L56:
	;
	v148 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 680, 1))) = uint8(v148)
	v150 = v145
	goto L43
L57:
	;
	if l1 != 0 {
		v358 = v350
		goto L27
	} else {
		goto L147
	}
L58:
	;
	if v71 != 0 {
		goto L70
	} else {
		goto L71
	}
L59:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4)))
	if v162 <= int32(1196) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v177 = F__ZL25binlog_truncate_trx_cacheP3THDP17binlog_cache_mngrb(m, l0, v28, l1)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L13
	} else {
		goto L69
	}
L61:
	;
	if base.Ui32(v162-int32(41)) < base.Ui32(int32(2)) {
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	if v162 == int32(1197) {
		goto L60
	} else {
		goto L66
	}
L64:
	;
	if v162 == int32(1026) {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L58
L66:
	;
	if v162 == int32(1705) {
		goto L60
	} else {
		goto L67
	}
L67:
	;
	if v162 != int32(1598) {
		goto L58
	} else {
		goto L68
	}
L68:
	;
	goto L60
L69:
	;
	v350 = v177 | v71
	goto L57
L70:
	;
	v350 = int32(1)
	goto L57
L71:
	;
	goto L72
L72:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	if v22 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = int32(16754308)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 72, 4)))
	if v323 != 0 {
		goto L132
	} else {
		goto L133
	}
L74:
	;
	v319 = F__ZL25binlog_truncate_trx_cacheP3THDP17binlog_cache_mngrb(m, l0, v28, l1)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L13
	} else {
		goto L131
	}
L75:
	;
	v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	if v183&int64(8388608) != int64(0) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 32, 4)))
	if v298&int32(6) == int32(0) {
		goto L126
	} else {
		goto L127
	}
L78:
	;
	base.MemoryCopy(m, v12+int32(224), int32(16752192), int32(293))
	v233 = int32(8)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 40, 4)))
	if v235 == int32(0) {
		v273 = v233
		goto L104
	} else {
		goto L105
	}
L79:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 12, 1))))
	if v190 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v192 = int32(1)
	goto L82
L81:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 28, 1))))
	v192 = v191
	goto L82
L82:
	;
	v193 = int32(1)
	if v192&v193&base.B2i32(v182 == v193) != 0 {
		goto L78
	} else {
		goto L83
	}
L83:
	;
	if v182 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 16, 4)))
	if v200&int32(1) != 0 {
		goto L78
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	if v190 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	goto L86
L88:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 40, 4)))
	if v212 == int32(0) {
		goto L74
	} else {
		goto L98
	}
L89:
	;
	if v182 != 0 {
		goto L88
	} else {
		goto L96
	}
L90:
	;
	if l1 != 0 {
		goto L88
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	if l1 != 0 {
		goto L88
	} else {
		goto L95
	}
L93:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 28, 1))))
	if v205&int32(1) != 0 {
		goto L89
	} else {
		goto L94
	}
L94:
	;
	goto L88
L95:
	;
	goto L89
L96:
	;
	if v183&int64(1572864) == int64(0) {
		goto L78
	} else {
		goto L97
	}
L97:
	;
	goto L88
L98:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(40))), 0, 4)))
	if v217 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	if v222 != int32(2) {
		goto L74
	} else {
		goto L103
	}
L100:
	;
	v222 = int32(4)
	goto L99
L101:
	;
	goto L102
L102:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
	v222 = v221
	goto L99
L103:
	;
	goto L78
L104:
	;
	goto L117
L105:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(40))), 0, 4)))
	if v240 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if v245 != int32(2) {
		v273 = v233
		goto L104
	} else {
		goto L110
	}
L107:
	;
	v245 = int32(4)
	goto L106
L108:
	;
	goto L109
L109:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 8, 4)))
	v245 = v244
	goto L106
L110:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v249 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v250 = F__ZL25binlog_engine_xa_rollbackP3THDP17binlog_cache_mngr(m, l0, v28)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L13
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+int32(40))), 0, 4)))
	goto L115
L114:
	;
	v350 = v250
	goto L57
L115:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8927592, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 232, 4))) = v259
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8927584, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 8))) = v262
	v268 = F__ZN11event_xid_t9serializeEPcm(m, v255+int32(12), v12+int32(224)|int32(12))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L13
	} else {
		goto L116
	}
L116:
	;
	v270 = F_strlen(m, v268)
	mBase = m.M
	v273 = v270 + int32(12)
	goto L104
L117:
	;
	goto L120
L119:
	;
	v290 = int32(m.ExcTag)
	v291 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v294 = F__ZN15Query_log_eventD2Ev(m, v289)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L13
	} else {
		goto L125
	}
L120:
	;
	v278 = int32(1)
	v282 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v12+int32(8), l0, v12+int32(224), v273, v278, v278, v278, int32(0))
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	v284 = int32(0)
	v287 = F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m, l0, v28, v282, l1, v284, int32(1), v284)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		v289 = v282
		goto L119
	} else {
		goto L124
	}
L122:
	;
	v289 = v234
	goto L119
L123:
	;
	goto L121
L124:
	;
	goto L73
L125:
	;
	{
		m.ExcTag = uint32(v290)
		m.ExcVals[0] = uint64(v291)
		m.ExcPending = 1
	}
	goto L13
L126:
	;
	v307 = int32(0)
	if base.B2i32(v182 == v307)&v298 != 0 {
		v350 = v307
		goto L57
	} else {
		goto L129
	}
L127:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4)))
	if v303 == int32(2) {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v350 = int32(0)
	goto L57
L129:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 28, 1))))
	if v311&base.B2i32(v182 == int32(1)) != 0 {
		v350 = v307
		goto L57
	} else {
		goto L130
	}
L130:
	;
	goto L74
L131:
	;
	v350 = v319
	goto L57
L132:
	;
	goto L135
L133:
	;
	goto L134
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = int32(16752116)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 16, 4)))
	if v334 == int32(0) {
		v350 = v287
		goto L57
	} else {
		goto L140
	}
L135:
	;
	F_my_free(m, v323)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	goto L134
L137:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L13
	} else {
		goto L139
	}
L138:
	;
	goto L136
L139:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L140:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 42, 1))))
	if v337&int32(1) == int32(0) {
		v350 = v287
		goto L57
	} else {
		goto L141
	}
L141:
	;
	goto L142
L142:
	;
	F_my_free(m, v334)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	v350 = v287
	goto L57
L144:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L13
	} else {
		goto L146
	}
L145:
	;
	goto L143
L146:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L147:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 488, 8))) = int64(-1)
	v358 = v350
	goto L27
}
func F__Z15btr_page_createP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v124 int32
	_ = v124
	var v128 int64
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v156 int32
	_ = v156
	var v159 int64
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int64
	_ = v181
	var v190 int64
	_ = v190
	var v193 int64
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v232 int32
	_ = v232
	var v236 int64
	_ = v236
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v264 int32
	_ = v264
	var v267 int64
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int64
	_ = v289
	var v291 int32
	_ = v291
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v12 = v10 + int32(66)
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v14 = int64(56)
	v16 = int64(65280)
	v18 = int64(40)
	v21 = int64(16711680)
	v23 = int64(24)
	v25 = int64(4278190080)
	v27 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v13<<(uint(v14)%64) | v13&v16<<(uint(v18)%64) | (v13&v21<<(uint(v23)%64) | v13&v25<<(uint(v27)%64)) | (int64(base.Ui64(v13)>>(uint(v27)%64))&v25 | int64(base.Ui64(v13)>>(uint(v23)%64))&v21 | (int64(base.Ui64(v13)>>(uint(v18)%64))&v16 | int64(base.Ui64(v13)>>(uint(v14)%64))))
	F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t(m, l0, l2, l3, int64(0), l4)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 36, 4)))
	F__Z11page_createP11buf_block_tP5mtr_tb(m, l0, l4, v54&int32(1))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L4
	} else {
		goto L6
	}
L4:
	;
	return
L5:
	;
	return
L6:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v59&int32(16) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v287 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l4, l0, v284-int32(-64), l3)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L4
	} else {
		goto L55
	}
L8:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v66 = v64 + int32(25)
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v67&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 26, 8)))
	if v181 == int64(0) {
		goto L7
	} else {
		goto L34
	}
L10:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v72 == int32(190) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v75 = int32(190)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v75)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v82) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L12
L14:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v156&int32(1) != 0 {
		goto L9
	} else {
		goto L32
	}
L15:
	;
	v85 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v85))
	goto L14
L16:
	;
	goto L17
L17:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v90 = v88 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v90)
	if v88&int32(3) == int32(1) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	goto L14
L19:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v96 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v104 = v101
	v105 = v96 << (uint(int32(3)) % 32)
	goto L21
L21:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	if v108 != l0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L18
L23:
	;
	v140 = int32(8)
	v143 = v105 - v140
	if v143 != 0 {
		v104 = v104 + v140
		v105 = v143
		goto L21
	} else {
		goto L31
	}
L24:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(4))), 0, 4)))
	if v112&int32(6) == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	if v112&int32(16) != 0 {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(4))), 0, 4))) = v112 | int32(16)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v124&int32(8) != 0 {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	v128 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if base.Ui64(v128) < base.Ui64(int64(2)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v136 = int32(8)
	goto L30
L29:
	;
	v136 = int32(0)
	goto L30
L30:
	;
	v137 = v129&int32(247) | v136
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v137)
	goto L14
L31:
	;
	goto L22
L32:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v160 = int32(1)
	v162 = v66 - v77
	v165 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l4, v159, l0, v160, v160, v162&int32(65535))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L4
	} else {
		goto L33
	}
L33:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))) = uint8(v167)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 516, 4))) = v165 - v169 - int32(7)
	v175 = v162 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))) = uint16(v175)
	goto L9
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 26, 8))) = int64(0)
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v190) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v264&int32(1) != 0 {
		goto L7
	} else {
		goto L53
	}
L36:
	;
	v193 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v193))
	goto L35
L37:
	;
	goto L38
L38:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v198 = v196 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v198)
	if v196&int32(3) == int32(1) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	goto L35
L40:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v204 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v212 = v209
	v213 = v204 << (uint(int32(3)) % 32)
	goto L42
L42:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	if v216 != l0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L39
L44:
	;
	v248 = int32(8)
	v251 = v213 - v248
	if v251 != 0 {
		v212 = v212 + v248
		v213 = v251
		goto L42
	} else {
		goto L52
	}
L45:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+int32(4))), 0, 4)))
	if v220&int32(6) == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	if v220&int32(16) != 0 {
		goto L39
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+int32(4))), 0, 4))) = v220 | int32(16)
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v232&int32(8) != 0 {
		goto L39
	} else {
		goto L48
	}
L48:
	;
	v236 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if base.Ui64(v236) < base.Ui64(int64(2)) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v244 = int32(8)
	goto L51
L50:
	;
	v244 = int32(0)
	goto L51
L51:
	;
	v245 = v237&int32(247) | v244
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v245)
	goto L35
L52:
	;
	goto L43
L53:
	;
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v270 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l4, v267, l0, int32(2), int32(26))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	v272 = int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 2))) = uint16(v272)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 516, 4))) = v270 - v274 - int32(6)
	v279 = int32(34)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))) = uint16(v279)
	goto L7
L55:
	;
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, l4, l0, v12, v289)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L4
	} else {
		goto L56
	}
L56:
	;
	return
}
func F__Z15fil_encrypt_bufP17fil_space_crypt_tmmPKhmPhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v122 int64
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int64
	_ = v139
	var v140 int32
	_ = v140
	var v142 int64
	_ = v142
	var v149 int64
	_ = v149
	var v152 int64
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int64
	_ = v160
	var v166 int32
	_ = v166
	var v169 int64
	_ = v169
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v177 int32
	_ = v177
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v182 int64
	_ = v182
	var v187 int64
	_ = v187
	var v194 int64
	_ = v194
	var v195 int64
	_ = v195
	var v200 int64
	_ = v200
	var v207 int64
	_ = v207
	var v208 int64
	_ = v208
	var v213 int64
	_ = v213
	var v220 int64
	_ = v220
	var v221 int64
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int64
	_ = v228
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358 int64
	_ = v358
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v433 int64
	_ = v433
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v445 int64
	_ = v445
	var v446 int32
	_ = v446
	var v448 int64
	_ = v448
	var v455 int64
	_ = v455
	var v458 int64
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int64
	_ = v466
	var v472 int32
	_ = v472
	var v475 int64
	_ = v475
	var v478 int64
	_ = v478
	var v479 int64
	_ = v479
	var v483 int32
	_ = v483
	var v485 int64
	_ = v485
	var v486 int64
	_ = v486
	var v488 int64
	_ = v488
	var v493 int64
	_ = v493
	var v500 int64
	_ = v500
	var v501 int64
	_ = v501
	var v506 int64
	_ = v506
	var v513 int64
	_ = v513
	var v514 int64
	_ = v514
	var v519 int64
	_ = v519
	var v526 int64
	_ = v526
	var v527 int64
	_ = v527
	var v529 int32
	_ = v529
	var v534 int64
	_ = v534
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v616 int32
	_ = v616
	var v621 int64
	_ = v621
	var v625 int32
	_ = v625
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v674 int32
	_ = v674
	var v683 int32
	_ = v683
	var v701 int32
	_ = v701
	var v706 int32
	_ = v706
	var v711 int32
	_ = v711
	var v716 int32
	_ = v716
	var v721 int32
	_ = v721
	var v726 int32
	_ = v726
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v21 = int64(56)
	v23 = int64(65280)
	v25 = int64(40)
	v28 = int64(16711680)
	v30 = int64(24)
	v32 = int64(4278190080)
	v34 = int64(8)
	v55 = v20<<(uint(v21)%64) | v20&v23<<(uint(v25)%64) | (v20&v28<<(uint(v30)%64) | v20&v32<<(uint(v34)%64)) | (int64(base.Ui64(v20)>>(uint(v34)%64))&v32 | int64(base.Ui64(v20)>>(uint(v30)%64))&v28 | (int64(base.Ui64(v20)>>(uint(v25)%64))&v23 | int64(base.Ui64(v20)>>(uint(v21)%64))))
	if l6 != 0 {
		v56 = F__ZL32fil_crypt_get_latest_key_versionP17fil_space_crypt_t(m, l0)
		mBase = m.M
		v59 = m.ExcPending
		if v59 != 0 {
			return int32(0)
		} else {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))))
			v63 = int32(8)
			v68 = base.I32_extend16_s(v62<<(uint(v63)%32) | int32(base.Ui32(v62)>>(uint(v63)%32)))
			if v68 < int32(0) {
				v74 = v68 & int32(32767) << (uint(int32(8)) % 32)
				if base.Ui32(v74) < base.Ui32(v61) {
					v76 = v74
				} else {
					v76 = v61
				}
				v77 = v76
			} else {
				v77 = v61
			}
			v80 = v77 - int32(30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v80
			if v56 == int32(-1) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8788562), int32(8702263), int32(541))
				mBase = m.M
				v701 = m.ExcPending
				if v701 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v84 = int32(0)
				base.Simd_p_fx0(m, l3, l5)
				v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 2))) = uint16(v88)
				v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 8))) = v90
				v97 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(base.Ui32((v56^base.I32_rotr(v56, int32(16)))&int32(-16711936))>>(uint(v97)%32)) ^ base.I32_rotr(v56, v97)
				v103 = int32(26)
				v109 = F_encryption_scheme_encrypt(m, l3+v103, v80, l5+v103, v18+v97, l0, v56, l1, l2, v55)
				mBase = m.M
				v110 = m.ExcPending
				if v110 != 0 {
					return int32(0)
				} else {
					if v109 != 0 {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8763592), int32(8702263), int32(552))
						mBase = m.M
						v706 = m.ExcPending
						if v706 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
						if v111 != v80 {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8568217), int32(8702263), int32(553))
							mBase = m.M
							v711 = m.ExcPending
							if v711 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v115 = l5 + (v77 - int32(4))
							v122 = base.I64_extend_i32_u(int32(-1))
							v127 = (l5 + int32(15)) & int32(-16)
							if base.Ui32(v115) < base.Ui32(v127) {
								v227 = l5
								v228 = v122
							} else {
								if l5 == v127 {
									v227 = l5
									v228 = v122
								} else {
									v130 = int32(0)
									v133 = (v130 - l5) & int32(3)
									if v133 == v130 {
										v157 = l5
										v160 = v122
									} else {
										v136 = l5
										v139 = v122
										v140 = v133
										for {
											v142 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
											v149 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v142^v139&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
											v152 = v149 ^ int64(base.Ui64(v139)>>(uint(int64(8))%64))
											v153 = int32(1)
											v154 = v136 + v153
											v156 = v140 - v153
											if v156 != 0 {
												v136 = v154
												v139 = v152
												v140 = v156
												continue
											} else {
												break
											}
											break
										}
										v157 = v154
										v160 = v152
									}
									if base.Ui32(int32(-4)) < base.Ui32(l5-v127) {
										v227 = v127
										v228 = v160
									} else {
										v166 = v157
										v169 = v160
										for {
											v172 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
											v173 = int64(255)
											v177 = int32(2)
											v179 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v172^v169&v173)<<(uint(v177)%32))), 16323072, 4))))
											v180 = int64(8)
											v182 = v179 ^ int64(base.Ui64(v169)>>(uint(v180)%64))
											v187 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(1))), 0, 1))))
											v194 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v187^v182&v173)<<(uint(v177)%32))), 16323072, 4))))
											v195 = int64(base.Ui64(v182)>>(uint(v180)%64)) ^ v194
											v200 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v177)), 0, 1))))
											v207 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v200^v195&v173)<<(uint(v177)%32))), 16323072, 4))))
											v208 = int64(base.Ui64(v195)>>(uint(v180)%64)) ^ v207
											v213 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(3))), 0, 1))))
											v220 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v213^v208&v173)<<(uint(v177)%32))), 16323072, 4))))
											v221 = int64(base.Ui64(v208)>>(uint(v180)%64)) ^ v220
											v223 = v166 + int32(4)
											if v223 != v127 {
												v166 = v223
												v169 = v221
												continue
											} else {
												break
											}
											break
										}
										v227 = v127
										v228 = v221
									}
								}
							}
							v231 = v115 - v227
							if int32(16) <= v231 {
								v236 = base.I32_wrap_i64(v228)
								v238 = v227
								v240 = v115 - v227
								for {
									v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+int32(12))), 0, 4)))
									v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+int32(8))), 0, 4)))
									v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+int32(4))), 0, 4)))
									v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
									v252 = v251 ^ v236
									v253 = int32(6)
									v255 = int32(1020)
									v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v252)>>(uint(v253)%32))&v255)), 16325120, 4)))
									v258 = int32(255)
									v260 = int32(2)
									v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252&v258<<(uint(v260)%32))), 16324096, 4)))
									v264 = int32(14)
									v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v252)>>(uint(v264)%32))&v255)), 16326144, 4)))
									v270 = int32(22)
									v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v252)>>(uint(v270)%32))&v255)), 16323072, 4)))
									v276 = v250 ^ (v257 ^ v262 ^ v268 ^ v274)
									v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v276)>>(uint(v253)%32))&v255)), 16325120, 4)))
									v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276&v258<<(uint(v260)%32))), 16324096, 4)))
									v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v276)>>(uint(v264)%32))&v255)), 16326144, 4)))
									v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v276)>>(uint(v270)%32))&v255)), 16323072, 4)))
									v300 = v247 ^ (v281 ^ v286 ^ v292 ^ v298)
									v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v300)>>(uint(v253)%32))&v255)), 16325120, 4)))
									v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300&v258<<(uint(v260)%32))), 16324096, 4)))
									v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v300)>>(uint(v264)%32))&v255)), 16326144, 4)))
									v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v300)>>(uint(v270)%32))&v255)), 16323072, 4)))
									v324 = v244 ^ (v305 ^ v310 ^ v316 ^ v322)
									v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v324)>>(uint(v253)%32))&v255)), 16325120, 4)))
									v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324&v258<<(uint(v260)%32))), 16324096, 4)))
									v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v324)>>(uint(v264)%32))&v255)), 16326144, 4)))
									v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v324)>>(uint(v270)%32))&v255)), 16323072, 4)))
									v347 = v329 ^ v334 ^ v340 ^ v346
									v348 = int32(16)
									v349 = v238 + v348
									v351 = v240 - v348
									if int32(15) < v351 {
										v236 = v347
										v238 = v349
										v240 = v351
										continue
									} else {
										break
									}
									break
								}
								v357 = v349
								v358 = base.I64_extend_i32_u(v347)
								v359 = v351
							} else {
								v357 = v227
								v358 = v228
								v359 = v231
							}
							if int32(8) <= v359 {
								v365 = base.I32_wrap_i64(v358)
								v367 = v357
								v369 = v115 - v357
								for {
									v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+int32(4))), 0, 4)))
									v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
									v375 = v374 ^ v365
									v376 = int32(6)
									v378 = int32(1020)
									v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v375)>>(uint(v376)%32))&v378)), 16325120, 4)))
									v381 = int32(255)
									v383 = int32(2)
									v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375&v381<<(uint(v383)%32))), 16324096, 4)))
									v387 = int32(14)
									v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v375)>>(uint(v387)%32))&v378)), 16326144, 4)))
									v393 = int32(22)
									v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v375)>>(uint(v393)%32))&v378)), 16323072, 4)))
									v399 = v373 ^ (v380 ^ v385 ^ v391 ^ v397)
									v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v399)>>(uint(v376)%32))&v378)), 16325120, 4)))
									v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399&v381<<(uint(v383)%32))), 16324096, 4)))
									v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v399)>>(uint(v387)%32))&v378)), 16326144, 4)))
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v399)>>(uint(v393)%32))&v378)), 16323072, 4)))
									v422 = v404 ^ v409 ^ v415 ^ v421
									v423 = int32(8)
									v424 = v367 + v423
									v426 = v369 - v423
									if int32(7) < v426 {
										v365 = v422
										v367 = v424
										v369 = v426
										continue
									} else {
										break
									}
									break
								}
								v432 = v424
								v433 = base.I64_extend_i32_u(v422)
							} else {
								v432 = v357
								v433 = v358
							}
							if v432 == v115 {
								v534 = v433
							} else {
								v439 = (v115 - v432) & int32(3)
								if v439 == int32(0) {
									v463 = v432
									v466 = v433
								} else {
									v442 = v432
									v445 = v433
									v446 = v439
									for {
										v448 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 1))))
										v455 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v448^v445&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
										v458 = v455 ^ int64(base.Ui64(v445)>>(uint(int64(8))%64))
										v459 = int32(1)
										v460 = v442 + v459
										v462 = v446 - v459
										if v462 != 0 {
											v442 = v460
											v445 = v458
											v446 = v462
											continue
										} else {
											break
										}
										break
									}
									v463 = v460
									v466 = v458
								}
								if base.Ui32(int32(-4)) < base.Ui32(v432-v115) {
									v534 = v466
								} else {
									v472 = v463
									v475 = v466
									for {
										v478 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))))
										v479 = int64(255)
										v483 = int32(2)
										v485 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v478^v475&v479)<<(uint(v483)%32))), 16323072, 4))))
										v486 = int64(8)
										v488 = v485 ^ int64(base.Ui64(v475)>>(uint(v486)%64))
										v493 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+int32(1))), 0, 1))))
										v500 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v493^v488&v479)<<(uint(v483)%32))), 16323072, 4))))
										v501 = int64(base.Ui64(v488)>>(uint(v486)%64)) ^ v500
										v506 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v483)), 0, 1))))
										v513 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v506^v501&v479)<<(uint(v483)%32))), 16323072, 4))))
										v514 = int64(base.Ui64(v501)>>(uint(v486)%64)) ^ v513
										v519 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+int32(3))), 0, 1))))
										v526 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v519^v514&v479)<<(uint(v483)%32))), 16323072, 4))))
										v527 = int64(base.Ui64(v514)>>(uint(v486)%64)) ^ v526
										v529 = v472 + int32(4)
										if v529 != v115 {
											v472 = v529
											v475 = v527
											continue
										} else {
											break
										}
										break
									}
									v534 = v527
								}
							}
							v539 = base.I32_wrap_i64(v534) ^ int32(-1)
							v545 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = int32(base.Ui32((v539^base.I32_rotr(v539, int32(16)))&int32(-16711936))>>(uint(v545)%32)) ^ base.I32_rotr(v539, v545)
							v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
							v553 = v552 - v77
							if v553 != 0 {
								base.MemoryFill(m, l5+v77, int32(0), v553)
							} else {
							}
							v560 = base.AtomicRmwAdd32(m, int32(27662400), int32(0), int32(1))
							m.G0 = v18 + int32(16)
							return l5
						}
					}
				}
			}
		}
	} else {
		v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
		v563 = F__ZL32fil_crypt_get_latest_key_versionP17fil_space_crypt_t(m, l0)
		mBase = m.M
		v564 = m.ExcPending
		if v564 != 0 {
			return int32(0)
		} else {
			if v563 == int32(-1) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8788562), int32(8702263), int32(446))
				mBase = m.M
				v716 = m.ExcPending
				if v716 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v569 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))))
				v571 = base.B2i32(v569 == int32(6546))
				if v569 == int32(6546) {
					v572 = int32(42)
				} else {
					v572 = int32(38)
				}
				if v572 != 0 {
					base.MemoryCopy(m, l5, l3, v572)
				} else {
				}
				if l4 != 0 {
					v574 = l4
				} else {
					v574 = v562
				}
				v580 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 26, 4))) = int32(base.Ui32((v563^base.I32_rotr(v563, int32(16)))&int32(-16711936))>>(uint(v580)%32)) ^ base.I32_rotr(v563, v580)
				v586 = l5 + v572
				if v569 != int32(6546) {
					if v569 == int32(6546) {
						v592 = int32(-42)
					} else {
						v592 = int32(-38)
					}
					v605 = v574 + v592 - int32(8)
				} else {
					v596 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 38, 2))))
					v597 = int32(8)
					v605 = (v596<<(uint(v597)%32) | int32(base.Ui32(v596)>>(uint(v597)%32))) & int32(65535)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v605
				v609 = F_encryption_scheme_encrypt(m, l3+v572, v605, v586, v18+int32(12), l0, v563, l1, l2, v55)
				mBase = m.M
				v610 = m.ExcPending
				if v610 != 0 {
					return int32(0)
				} else {
					if v609 != 0 {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8763592), int32(8702263), int32(477))
						mBase = m.M
						v721 = m.ExcPending
						if v721 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
						if v611 != v605 {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8568217), int32(8702263), int32(478))
							mBase = m.M
							v726 = m.ExcPending
							if v726 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v569 != int32(6546) {
								v616 = int32(8)
								v621 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v574-v616)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v574-v616)), 0, 8))) = v621
							} else {
								v625 = v574 - v605 - int32(42)
								if v625 == int32(0) {
								} else {
									base.MemoryFill(m, v605+v586, int32(0), v625)
								}
							}
							if l4 != 0 {
								v641 = int32(0)
								v643 = F_my_crc32c(m, v641, l5+int32(4), int32(12))
								mBase = m.M
								v646 = F_my_crc32c(m, v641, l5+int32(24), int32(2))
								mBase = m.M
								v649 = int32(34)
								v653 = F_my_crc32c(m, v641, l5+v649, l4-v649)
								mBase = m.M
								v668 = v643 ^ v646 ^ v653
								v674 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 30, 4))) = int32(base.Ui32((base.I32_rotr(v668, int32(16))^v668)&int32(-16711936))>>(uint(v674)%32)) ^ base.I32_rotr(v668, v674)
								v683 = base.AtomicRmwAdd32(m, int32(27662400), int32(0), int32(1))
								m.G0 = v18 + int32(16)
								return l5
							} else {
								v666 = F__Z19buf_calc_page_crc32PKh(m, l5)
								mBase = m.M
								v667 = m.ExcPending
								if v667 != 0 {
									return int32(0)
								} else {
									v668 = v666
									v674 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 30, 4))) = int32(base.Ui32((base.I32_rotr(v668, int32(16))^v668)&int32(-16711936))>>(uint(v674)%32)) ^ base.I32_rotr(v668, v674)
									v683 = base.AtomicRmwAdd32(m, int32(27662400), int32(0), int32(1))
									m.G0 = v18 + int32(16)
									return l5
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z15fsp_binlog_initv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v73 int64
	_ = v73
	var v77 int64
	_ = v77
	var v81 int64
	_ = v81
	var v85 int64
	_ = v85
	var v89 int64
	_ = v89
	var v93 int64
	_ = v93
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v112 int32
	_ = v112
	var v117 int64
	_ = v117
	var v121 int64
	_ = v121
	var v125 int64
	_ = v125
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v165 int64
	_ = v165
	var v169 int64
	_ = v169
	var v173 int64
	_ = v173
	var v177 int64
	_ = v177
	var v181 int64
	_ = v181
	var v185 int64
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v219 int32
	_ = v219
	var v250 int64
	_ = v250
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int64
	_ = v261
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v279, v279__h uint64
	_, _ = v279, v279__h
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v292, v292__h uint64
	_, _ = v292, v292__h
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int64
	_ = v308
	var v311 int32
	_ = v311
	var v316 int64
	_ = v316
	var v320 int64
	_ = v320
	var v324 int64
	_ = v324
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int64
	_ = v342
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v362 int64
	_ = v362
	var v366 int64
	_ = v366
	var v370 int64
	_ = v370
	var v374 int64
	_ = v374
	var v378 int64
	_ = v378
	var v382 int64
	_ = v382
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int64
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v404 int64
	_ = v404
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v417 int64
	_ = v417
	var v425 int32
	_ = v425
	v1 = int32(0)
	v6 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589376, 0, 4))) = v1
	v15 = m.G0
	v17 = v15 - int32(32)
	v19 = v17 + int32(16)
	v20 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v20
	v23 = v17 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v20
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589352, 0, 8))) = v28
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589360, 0, 8))) = v32
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589368, 0, 8))) = v36
	v48 = m.G0
	v50 = v48 - int32(48)
	v52 = v50 + int32(8)
	v53 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8))) = v53
	v56 = v50 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v53
	v60 = v50 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v53
	v64 = v50 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8))) = v53
	v68 = v50 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8))) = v53
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8))) = v53
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589380, 0, 8))) = v73
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589388, 0, 8))) = v77
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589396, 0, 8))) = v81
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589404, 0, 8))) = v85
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589412, 0, 8))) = v89
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589420, 0, 8))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589452, 0, 4))) = int32(0)
	v104 = m.G0
	v106 = v104 - int32(32)
	v108 = v106 + int32(16)
	v109 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = v109
	v112 = v106 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 8))) = v109
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 8))) = v109
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589428, 0, 8))) = v117
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589436, 0, 8))) = v121
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589444, 0, 8))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589504, 0, 4))) = int32(0)
	v140 = m.G0
	v142 = v140 - int32(48)
	v144 = v142 + int32(8)
	v145 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8))) = v145
	v148 = v142 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 8))) = v145
	v152 = v142 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 8))) = v145
	v156 = v142 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = v145
	v160 = v142 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8))) = v145
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = v145
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589456, 0, 8))) = v165
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589464, 0, 8))) = v169
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589472, 0, 8))) = v173
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589480, 0, 8))) = v177
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589488, 0, 8))) = v181
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589496, 0, 8))) = v185
	v188 = int32(27589608)
	v191 = int32(0)
	v198 = int32(27589628)
	F_lf_dynarray_init(m, v198, int32(96))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589628, 32, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589628, 36, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589628, 40, 4))) = v191
	v207 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589628, 28, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589628, 20, 4))) = int32(1175)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589628, 52, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589628, 44, 4))) = int32(56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589628, 48, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589628, 24, 4))) = v198
	F_lf_dynarray_init(m, v188, v207)
	mBase = m.M
	v219 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589608, 112, 4))) = v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589608, 108, 4))) = v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589608, 104, 4))) = int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589608, 100, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589608, 96, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589608, 92, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589608, 88, 4))) = int32(1176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589608, 84, 4))) = int32(1177)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589608, 80, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589608, 116, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589692, 0, 4))) = int32(12469)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589684, 0, 4))) = int32(12470)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589680, 0, 4))) = int32(12471)
	v250 = int64(-1)
	v251 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589728), int32(0), 8))), uint64(v250))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589736), int32(0), 8))), uint64(v250))
	v258 = F__Znwm(m, int32(160))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		v399 = v1
		v403 = int32(m.ExcTag)
		v404 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		if v399 == int32(0) {
		} else {
			v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v410 == int32(0) {
			} else {
				v414 = F_malloc_usable_size(m, v399)
				mBase = m.M
				v417 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v414))
			}
		}
		F_dlfree(m, v399)
		mBase = m.M
		{
			m.ExcTag = uint32(v403)
			m.ExcVals[0] = uint64(v404)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v260 = m.G0
		v261 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 144, 8))) = v261
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 80, 8))) = int64(-1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 76, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 151, 8))) = v261
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 92, 4))) = int32(64)
		v272 = F___wrap_malloc(m, int32(256))
		mBase = m.M
		v273 = m.ExcPending
		if v273 != 0 {
			v399 = v258
			v403 = int32(m.ExcTag)
			v404 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			if v399 == int32(0) {
			} else {
				v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v410 == int32(0) {
				} else {
					v414 = F_malloc_usable_size(m, v399)
					mBase = m.M
					v417 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v414))
				}
			}
			F_dlfree(m, v399)
			mBase = m.M
			{
				m.ExcTag = uint32(v403)
				m.ExcVals[0] = uint64(v404)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 88, 4))) = v272
			if v272 == int32(0) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8493894), int32(8704502), int32(667))
				mBase = m.M
				v390 = m.ExcPending
				if v390 != 0 {
					v392 = int32(m.ExcTag)
					v393 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v260
					v396 = F__ZNSt3__26threadD2Ev(m, v258+int32(76))
					mBase = m.M
					v397 = m.ExcPending
					if v397 != 0 {
						v399 = v258
					} else {
						{
							m.ExcTag = uint32(v392)
							m.ExcVals[0] = uint64(v393)
							m.ExcPending = 1
						}
						v399 = v258
					}
					v403 = int32(m.ExcTag)
					v404 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					if v399 == int32(0) {
					} else {
						v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v410 == int32(0) {
						} else {
							v414 = F_malloc_usable_size(m, v399)
							mBase = m.M
							v417 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v414))
						}
					}
					F_dlfree(m, v399)
					mBase = m.M
					{
						m.ExcTag = uint32(v403)
						m.ExcVals[0] = uint64(v404)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v279, v279__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v258, int32(96), v279, v279__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 120, 4))) = int32(64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 112, 4))) = int32(-1)
				v287 = F___wrap_malloc(m, int32(256))
				mBase = m.M
				v288 = m.ExcPending
				if v288 != 0 {
					v392 = int32(m.ExcTag)
					v393 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v260
					v396 = F__ZNSt3__26threadD2Ev(m, v258+int32(76))
					mBase = m.M
					v397 = m.ExcPending
					if v397 != 0 {
						v399 = v258
					} else {
						{
							m.ExcTag = uint32(v392)
							m.ExcVals[0] = uint64(v393)
							m.ExcPending = 1
						}
						v399 = v258
					}
					v403 = int32(m.ExcTag)
					v404 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					if v399 == int32(0) {
					} else {
						v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v410 == int32(0) {
						} else {
							v414 = F_malloc_usable_size(m, v399)
							mBase = m.M
							v417 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v414))
						}
					}
					F_dlfree(m, v399)
					mBase = m.M
					{
						m.ExcTag = uint32(v403)
						m.ExcVals[0] = uint64(v404)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 116, 4))) = v287
					if v287 == int32(0) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8493894), int32(8704502), int32(667))
						mBase = m.M
						v390 = m.ExcPending
						if v390 != 0 {
							v392 = int32(m.ExcTag)
							v393 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v260
							v396 = F__ZNSt3__26threadD2Ev(m, v258+int32(76))
							mBase = m.M
							v397 = m.ExcPending
							if v397 != 0 {
								v399 = v258
							} else {
								{
									m.ExcTag = uint32(v392)
									m.ExcVals[0] = uint64(v393)
									m.ExcPending = 1
								}
								v399 = v258
							}
							v403 = int32(m.ExcTag)
							v404 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v6
							if v399 == int32(0) {
							} else {
								v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v410 == int32(0) {
								} else {
									v414 = F_malloc_usable_size(m, v399)
									mBase = m.M
									v417 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v414))
								}
							}
							F_dlfree(m, v399)
							mBase = m.M
							{
								m.ExcTag = uint32(v403)
								m.ExcVals[0] = uint64(v404)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v292, v292__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v258, int32(124), v292, v292__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 140, 4))) = int32(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 24, 4))) = int32(0)
						v303 = m.G0
						v305 = v303 - int32(32)
						v306 = int32(16)
						v307 = v305 + v306
						v308 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 8))) = v308
						v311 = v305 + int32(24)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8))) = v308
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 8, 8))) = v308
						v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 8))) = v316
						v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(8))), 0, 8))) = v320
						v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v306)), 0, 8))) = v324
						v337 = m.G0
						v339 = v337 - int32(48)
						v341 = v339 + int32(8)
						v342 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 8))) = v342
						v345 = v339 + int32(16)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8))) = v342
						v349 = v339 + int32(24)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 8))) = v342
						v353 = v339 + int32(32)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 8))) = v342
						v357 = v339 + int32(40)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 8))) = v342
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 8))) = v342
						v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(28))), 0, 8))) = v362
						v366 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(36))), 0, 8))) = v366
						v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(44))), 0, 8))) = v370
						v374 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(52))), 0, 8))) = v374
						v378 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(60))), 0, 8))) = v378
						v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(68))), 0, 8))) = v382
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4))) = v258
						F__ZN20fsp_binlog_page_fifo18start_flush_threadEv(m, v258)
						mBase = m.M
						v425 = m.ExcPending
						if v425 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					}
				}
			}
		}
	}
}
func F__Z15fts_cache_clearP11fts_cache_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v243 int32
	_ = v243
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = v8
	v17 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	v211 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v211
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570316, 0, 1))) = uint8(v211)
	v217 = l0 + int32(56)
	v218 = F___pthread_mutex_lock(m, v217)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v211
	v221 = F___pthread_mutex_unlock(m, v217)
	mBase = m.M
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 12, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 4)))
	if v224 != 0 {
		goto L81
	} else {
		goto L82
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v22 = v19 + v20*v17
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	goto L6
L5:
	;
	goto L3
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v37 = int32(0)
	v38 = v35
	goto L9
L7:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v103, v104)
	mBase = m.M
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	F___wrap_free(m, v106)
	mBase = m.M
	F___wrap_free(m, v102)
	mBase = m.M
	goto L31
L8:
	;
	if v37 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if v41 != v34 {
		v37 = v41
		v38 = v41
		goto L9
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	goto L10
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(8))), 0, 4)))
	if v46 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	goto L7
L15:
	;
	v49 = v43
	v51 = int32(0)
	goto L18
L16:
	;
	goto L17
L17:
	;
	v88 = F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m, v23, v37)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L25
	} else {
		goto L26
	}
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	v58 = v55 + v56*v51
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	if v59 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L17
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4))) = int32(0)
	v75 = v51 + int32(1)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(8))), 0, 4)))
	if base.Ui32(v75) < base.Ui32(v79) {
		v49 = v76
		v51 = v75
		goto L18
	} else {
		goto L24
	}
L21:
	;
	F_dlfree(m, v59)
	mBase = m.M
	goto L20
L22:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v63 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v67 = F_malloc_usable_size(m, v59)
	mBase = m.M
	v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
	goto L21
L24:
	;
	goto L19
L25:
	;
	return
L26:
	;
	if v88 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L6
L28:
	;
	F_dlfree(m, v88)
	mBase = m.M
	goto L27
L29:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v93 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v97 = F_malloc_usable_size(m, v88)
	mBase = m.M
	v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
	goto L28
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = int32(0)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	if v112 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v112)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L25
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v119 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = int32(0)
	goto L34
L36:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v119)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L25
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	if v126 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(0)
	goto L38
L40:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v126)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L25
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	if v133 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = int32(0)
	goto L42
L44:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v133)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L25
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4)))
	if v140 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4))) = int32(0)
	goto L46
L48:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v140)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L25
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4)))
	if v147 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4))) = int32(0)
	goto L50
L52:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v147)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L25
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 12, 4)))
	if v154 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 4))) = int32(0)
	goto L54
L56:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v154)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L25
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 12, 4)))
	if v161 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 12, 4))) = int32(0)
	goto L58
L60:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v161)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L25
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 4)))
	if v168 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4))) = int32(0)
	goto L62
L64:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v168)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L25
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 16, 4)))
	if v175 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4))) = int32(0)
	goto L66
L68:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v175)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L25
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 20, 4)))
	if v182 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 16, 4))) = int32(0)
	goto L70
L72:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v182)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L25
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 20, 4)))
	if v189 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 20, 4))) = int32(0)
	goto L74
L76:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v189)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L25
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(0)
	v198 = v17 + int32(1)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(8))), 0, 4)))
	if base.Ui32(v198) < base.Ui32(v202) {
		v13 = v199
		v17 = v198
		goto L4
	} else {
		goto L80
	}
L79:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 20, 4))) = int32(0)
	goto L78
L80:
	;
	goto L5
L81:
	;
	v226 = v224
	goto L84
L82:
	;
	v243 = v222
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4))) = int32(0)
	return
L84:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v223, v226)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L25
	} else {
		goto L86
	}
L85:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v243 = v235
	goto L83
L86:
	;
	if v232 != 0 {
		v226 = v232
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
}
func F__Z15get_table_hintsP13Parse_contextRK13Lex_ident_sysP12Opt_hints_qb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v90 int64
	_ = v90
	var v95 int32
	_ = v95
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	v4 = int32(0)
	v9, v9__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	if v16 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v142
L2:
	;
	goto L16
L3:
	;
	v23 = v4
	v25 = v4
	goto L4
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v23)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v32)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v23)), 0, 4)))
	if v57 != 0 {
		v142 = v57
		goto L1
	} else {
		goto L15
	}
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	if v34 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 108, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v37, v34, v33, v41, v42)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v52 = v25 + int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	if base.Ui32(v52) < base.Ui32(v53) {
		v23 = v23 + int32(4)
		v25 = v52
		goto L4
	} else {
		goto L14
	}
L12:
	;
	if v45 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	goto L2
L15:
	;
	goto L2
L16:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4)))
	v72 = F_alloc_root(m, v70, int32(160))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v72 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L7
	} else {
		goto L20
	}
L19:
	;
	goto L17
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(17040716)
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 8))) = v84
	v87, v87__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v72, int32(16), v87, v87__h)
	v90 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 36, 8))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 4))) = v81
	base.Simd_p_v128_store(m, v72, int32(44), v9, v9__h)
	v95 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 60, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 108, 4))) = v95
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 104, 1))) = uint8(v95)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 92, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(17040784)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 124, 4))) = v95
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 120, 1))) = uint8(v95)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 96, 8))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 140, 4))) = v95
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 136, 1))) = uint8(v95)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 112, 8))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 156, 4))) = v95
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 152, 1))) = uint8(v95)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 128, 8))) = v90
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 144, 8))) = v90
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 81, 8))) = v90
	base.Simd_p_v128_store(m, v72, int32(68), v9, v9__h)
	goto L23
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v72
	v137 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, l2+int32(32), v14+int32(12))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v142 = v72
	goto L1
}
func F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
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
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int64
	_ = v241
	var v243, v243__h uint64
	_, _ = v243, v243__h
	var v246 int32
	_ = v246
	var v259 int32
	_ = v259
	var v263 int64
	_ = v263
	var v292 int32
	_ = v292
	var v300 int32
	_ = v300
	var v302 int64
	_ = v302
	var v304 int64
	_ = v304
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	v15 = m.G0
	v17 = v15 - int32(1872)
	m.G0 = v17
	if l4 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l5 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	v28 = l4
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = int32(0)
	v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27461084), int32(0), 4)))))
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v27 = v17 + int32(1868)
	goto L7
L6:
	;
	v27 = v23
	goto L7
L7:
	;
	v28 = v27
	goto L1
L8:
	;
	v29 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v29)
	goto L10
L9:
	;
	goto L10
L10:
	;
	if l3 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(0)
	goto L13
L12:
	;
	goto L13
L13:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v35 = F__Z14tdc_lock_shareP3THDPKcS2_(m, l0, v33, v34)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	m.G0 = v17 + int32(1872)
	return v376
L15:
	;
	return int32(0)
L16:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v35) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v28 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v94 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v17+int32(1344), int32(512), v90, v91, int32(8953159), int32(0))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L15
	} else {
		goto L35
	}
L20:
	;
	v43 = v28
	goto L22
L21:
	;
	v43 = v17 + int32(1868)
	goto L22
L22:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 396, 4)))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 727, 1))))
	if v46 != 0 {
		v55 = int32(1)
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v55
	if l5 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v47 = int32(0)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 432, 4)))
	if v48 == v47 {
		v55 = v47
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(36))), 0, 4)))
	v55 = v53
	goto L23
L26:
	;
	v86 = F___pthread_mutex_unlock(m, v35+int32(400))
	mBase = m.M
	v376 = int32(1)
	goto L14
L27:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 396, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 548, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v59 == int32(2)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v64 = v63
	goto L29
L28:
	;
	v64 = v55
	goto L29
L29:
	;
	if v64 == int32(1) {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	if l3 == int32(0) {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 396, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 240, 4)))
	if v70 == int32(0) {
		goto L26
	} else {
		goto L32
	}
L32:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 236, 4)))
	v76 = F_memdup_root(m, v73, v74, int32(16))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L15
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v76
	if v76 == int32(0) {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(16)
	goto L26
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1324, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1336, 4))) = int32(0)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1328, 4))) = v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1332, 4))) = v101
	v104 = v17 + int32(1344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1320, 4))) = v104
	v108 = v94 + v104
	v111 = int32(512) - v94
	if v111 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v140 = F_access(m, v17+int32(1344), int32(0))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L15
	} else {
		goto L45
	}
L37:
	;
	goto L36
L38:
	;
	v113 = v108
	v114 = int32(27401568)
	v115 = v111
	goto L41
L39:
	;
	v127 = v108
	goto L40
L40:
	;
	v131 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v131)
	goto L37
L41:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v117)
	if v117 == int32(0) {
		goto L37
	} else {
		goto L43
	}
L42:
	;
	v127 = v122
	goto L40
L43:
	;
	v121 = int32(1)
	v122 = v113 + v121
	v126 = v115 - v121
	if v126 != 0 {
		v113 = v122
		v114 = v114 + v121
		v115 = v126
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	if v140 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if v28 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	v221 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1340, 1))) = uint8(v221)
	v223 = int32(1)
	v229 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(3304), v223, int32(8), v17+int32(1320))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L15
	} else {
		goto L78
	}
L49:
	;
	v376 = int32(1)
	goto L14
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v17 + int32(16)
	v152 = int32(1)
	v155 = F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string(m, l0, v17+int32(1344), v17, l3)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L15
	} else {
		goto L56
	}
L52:
	;
	v376 = v152
	goto L14
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(1)
	goto L52
L54:
	;
	v162 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l0, v17, int32(1))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L15
	} else {
		goto L58
	}
L55:
	;
	if l5 == int32(0) {
		goto L54
	} else {
		goto L57
	}
L56:
	;
	switch v155 {
	case 0:
		goto L52
	case 1:
		goto L54
	case 2:
		goto L55
	case 3:
		goto L53
	default:
		v376 = v152
		goto L14
	}
L57:
	;
	v159 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v159)
	goto L54
L58:
	;
	if v162 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(0)
	v376 = v152
	goto L14
L60:
	;
	goto L61
L61:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(36))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v170
	if v170 == int32(0) {
		v376 = v152
		goto L14
	} else {
		goto L62
	}
L62:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 284, 4)))
	if v174 == int32(0) {
		v376 = v152
		goto L14
	} else {
		goto L63
	}
L63:
	;
	if v174 == int32(3289) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 100, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	if v111 != 0 {
		goto L69
	} else {
		goto L70
	}
L65:
	;
	goto L66
L66:
	;
	v213 = m.T0[v174].(func(*base.Module, int32, int32, int32) int32)(m, v170, v99, v101)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L15
	} else {
		goto L77
	}
L67:
	;
	v209 = F_access(m, v17+int32(1344), int32(0))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L15
	} else {
		goto L76
	}
L68:
	;
	goto L67
L69:
	;
	v182 = v108
	v183 = v180
	v184 = v111
	goto L72
L70:
	;
	v196 = v108
	goto L71
L71:
	;
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))) = uint8(v200)
	goto L68
L72:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))) = uint8(v186)
	if v186 == int32(0) {
		goto L68
	} else {
		goto L74
	}
L73:
	;
	v196 = v191
	goto L71
L74:
	;
	v190 = int32(1)
	v191 = v182 + v190
	v195 = v184 - v190
	if v195 != 0 {
		v182 = v191
		v183 = v183 + v190
		v184 = v195
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L73
L76:
	;
	v376 = base.B2i32(v209 == int32(0))
	goto L14
L77:
	;
	v376 = base.B2i32(v213&int32(255) != int32(0))
	goto L14
L78:
	;
	if v229 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	if v28 == int32(0) {
		v376 = v223
		goto L14
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v235 = int32(0)
	v238 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27461076), int32(0), 4)))))
	if v238 == v235 {
		v376 = v235
		goto L14
	} else {
		goto L83
	}
L82:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v233
	v376 = v223
	goto L14
L83:
	;
	v241 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 536, 8))) = v241
	v243, v243__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(520), v243, v243__h)
	v246 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 704, 4))) = v246
	base.Simd_p_v128_store(m, v17, int32(36), v243, v243__h)
	base.Simd_p_v128_store(m, v17, int32(52), v243, v243__h)
	base.Simd_p_v128_store(m, v17, int32(396), v243, v243__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 716, 4))) = v246
	v259 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 696, 4))) = v259
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1284, 8))) = v241
	v263 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1276, 8))) = v263
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1268, 8))) = v263
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1236, 8))) = v241
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1228, 8))) = v263
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1220, 8))) = v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 788, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 772, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 708, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 700, 4))) = v17 + int32(696)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 712, 4))) = v17 + int32(708)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16073648)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 8))) = v241
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v292 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	base.MemoryFill(m, v17+int32(16), int32(0), int32(1304))
	v300 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 572, 4))) = v300
	v302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 8))) = v302
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 8))) = v304
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 8))) = v304
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v17+int32(772), int32(2), base.I32_wrap_i64(v302), base.I32_wrap_i64(v304), v300, int32(1), int32(8595252), int32(2687))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L15
	} else {
		goto L88
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v292
	goto L87
L86:
	;
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v17
	goto L84
L88:
	;
	if v28 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v322 = int32(3)
	goto L91
L90:
	;
	v322 = int32(7)
	goto L91
L91:
	;
	v324 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, l0, v17+int32(16), v322, int32(0))
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L15
	} else {
		goto L92
	}
L92:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v327
	goto L93
L93:
	;
	if v28 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v366 = int32(0)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v376 = base.B2i32(v365 != v366) | base.B2i32(v368 <= v366)
	goto L14
L95:
	;
	if v324 == int32(0) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 727, 1))))
	if v334 != 0 {
		v343 = int32(1)
		goto L97
	} else {
		goto L98
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v343
	if l3 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v335 = int32(0)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 432, 4)))
	if v336 == v335 {
		v343 = v335
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336+int32(36))), 0, 4)))
	v343 = v341
	goto L97
L100:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v324)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L15
	} else {
		goto L105
	}
L101:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 240, 4)))
	if v347 == int32(0) {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 236, 4)))
	v353 = F_memdup_root(m, v350, v351, int32(16))
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L15
	} else {
		goto L103
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v353
	if v353 == int32(0) {
		goto L100
	} else {
		goto L104
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(16)
	goto L100
L105:
	;
	goto L94
}
func F__Z15inc_host_errorsPKcP11Host_errors(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int64
	_ = v168
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	if l0 != 0 {
		v14 = m.G0
		v15 = int32(16)
		v16 = v14 - v15
		m.G0 = v16
		v19 = F___clock_gettime(m, int32(0), v16)
		mBase = m.M
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
		v21 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))))
		m.G0 = v16 + v15
		v28 = base.I64_div_u_s(v21, int64(1000))
		v29 = v20*int64(1000000) + v28
		v30 = F_strlen(m, l0)
		mBase = m.M
		v31 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 38, 8))) = v31
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = v31
		v35, v35__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v9, int32(16), v35, v35__h)
		base.Simd_p_v128_store(m, v9, int32(0), v35, v35__h)
		if v30 != 0 {
			base.MemoryCopy(m, v9, l0, v30)
		} else {
		}
		v42 = int32(27461100)
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461100, 0, 4)))
		v46 = F___pthread_mutex_lock(m, v43+int32(36))
		mBase = m.M
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461100, 0, 4)))
		v52 = F_my_hash_search(m, v48-int32(-64), v9, int32(46))
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return
		} else {
			if v52 != 0 {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4)))
				if v54 != v52 {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 4)))
					if v56 == v52 {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 4))) = v58
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = int32(0)
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v63
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v65
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = int32(0)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v70
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4))) = v52
				} else {
				}
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 316, 1))))
				if v75 == int32(1) {
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
					v80 = v78
				} else {
					v80 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v80
				v83 = v52 + int32(352)
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v84 + v85
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4))) = v88 + v89
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4)))
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4))) = v92 + v93
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = v96 + v97
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 4)))
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 4))) = v100 + v101
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 20, 4)))
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 20, 4))) = v104 + v105
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 24, 4)))
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 24, 4))) = v108 + v109
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 28, 4)))
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 28, 4))) = v112 + v113
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 32, 4)))
				v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 32, 4))) = v116 + v117
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 36, 4)))
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 36, 4))) = v120 + v121
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 40, 4)))
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 40, 4))) = v124 + v125
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 44, 4)))
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 44, 4))) = v128 + v129
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 48, 4)))
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 48, 4))) = v132 + v133
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 52, 4)))
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 52, 4))) = v136 + v137
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 56, 4)))
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 56, 4))) = v140 + v141
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 60, 4)))
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 60, 4))) = v144 + v145
				v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 64, 4)))
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 64, 4))) = v148 + v149
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 68, 4)))
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 68, 4))) = v152 + v153
				v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 72, 4)))
				v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 72, 4))) = v156 + v157
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 76, 4)))
				v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 76, 4))) = v160 + v161
				v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 80, 4)))
				v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 80, 4))) = v164 + v165
				v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 336, 8)))
				if v168 == int64(0) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 336, 8))) = v29
				} else {
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 344, 8))) = v29
			} else {
			}
			v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461100, 0, 4)))
			v179 = F___pthread_mutex_unlock(m, v176+int32(36))
			mBase = m.M
			m.G0 = v9 + int32(48)
			return
		}
	} else {
		m.G0 = v9 + int32(48)
		return
	}
}
func F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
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
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v359 int32
	_ = v359
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v443 int64
	_ = v443
	var v445 int64
	_ = v445
	var v448 int64
	_ = v448
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v463 int64
	_ = v463
	var v465 int64
	_ = v465
	var v468 int64
	_ = v468
	if l4 == int32(1) {
		v22 = l1 & int32(-1537)
	} else {
		v22 = l1
	}
	v24 = v22 & int32(24576)
	if v24 == int32(0) {
		v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(42))), 0, 2))))
		v32 = int32(8)
		v47 = int32(base.Ui32(v29&int32(127)<<(uint(v32)%32)|int32(base.Ui32(v29)>>(uint(v32)%32))+int32(7)) >> (uint(int32(3)) % 32))
	} else {
		if v22&int32(8192) != 0 {
			v45 = int32(12)
		} else {
			v45 = int32(1)
		}
		v47 = v45
	}
	if l7 != 0 {
		v209 = int32(0)
		v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 193, 1))))
		if base.B2i32(v47 == v209)&base.B2i32(base.Ui32(v211) <= base.Ui32(int32(7))) == v209 {
			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1280, 4)))
			v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
			v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(24))), 0, 4)))
			v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(36))), 0, 4)))
			v228 = (v47 + int32(79)) & int32(16376)
			v229 = v224 + v228
			if base.Ui32(v221) < base.Ui32(v229) {
				v234 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v217, v47+int32(72))
				mBase = m.M
				v235 = m.ExcPending
				if v235 != 0 {
					return int32(0)
				} else {
					if v234 == int32(0) {
						v252 = int32(0)
					} else {
						v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(36))), 0, 4)))
						v242 = v234
						v243 = v240
						v244 = v240 + v228
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4))) = v244
						v252 = v242 + v243
					}
					v266 = v252
					v271 = v47<<(uint(int32(3))%32) - int32(-64)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 56, 4))) = v22
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = l6
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4))) = l5
					if v24 != 0 {
						v279 = int32(8)
					} else {
						v279 = v271
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(48))), 0, 4))) = v279
					v282 = v266 - int32(-64)
					v284 = int32(base.Ui32(v279) >> (uint(int32(3)) % 32))
					if v284 != 0 {
						base.MemoryFill(m, v282, int32(0), v284)
					} else {
					}
					v289 = v282 + int32(base.Ui32(l4)>>(uint(int32(3))%32))
					v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
					v291 = int32(1)
					v295 = v290 | v291<<(uint(l4&int32(7))%32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v295)
					v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4))) = v297 + v291
					v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
					v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4))) = v302 + v291
					v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
					v309 = base.AtomicRmwAdd32(m, v306, int32(348), v291)
					if v24 != 0 {
						if v22&int32(8192) != 0 {
							v315 = int32(176)
						} else {
							v315 = int32(184)
						}
						v316 = v315
					} else {
						v316 = int32(168)
					}
					v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v317 == int32(0) {
						v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587524, 4)))
						v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587520, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(0)
						v331 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v321)
						v332 = int32(2)
						v336 = base.I32_div_u_s(v331, int32(15))
						v341 = v320 + v331<<(uint(v332)%32) + v336<<(uint(v332)%32) + int32(4)
						v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
						if v342 != 0 {
							v347 = v342
							for {
								v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 4)))
								if v359 != 0 {
									v347 = v359
									continue
								} else {
									break
								}
								break
							}
							v378 = v347 + int32(16)
						} else {
							v378 = v341
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v266
					} else {
						v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = v380
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4))) = v266
					}
					if v22&int32(256) != 0 {
						v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4)))
						if v401 == int32(0) {
							v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4))) = v405
						} else {
						}
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(128), 4))), uint32(v266))
					} else {
					}
					v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1296, 4)))
					v410 = v266 + v409
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = int32(0)
					v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v413
					if v413 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v413)), 4, 4))) = v266
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4))) = v266
					v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4)))
					if v418 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4))) = v266
					} else {
					}
					v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4))) = v422 + int32(1)
					if l7 == int32(0) {
						v430 = F___pthread_mutex_unlock(m, l6+int32(88))
						mBase = m.M
					} else {
					}
					v435 = int32(0)
					v436 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v436&int32(512) == v435 {
					} else {
						v441 = int32(27551528)
						v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8)))
						v445 = v443 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8))) = v445
						v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8)))
						if v443 < v448 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8))) = v445
						}
					}
					v455 = int32(0)
					v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v456&int32(2048) == v455 {
					} else {
						v461 = int32(27551720)
						v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8)))
						v465 = v463 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8))) = v465
						v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8)))
						if v463 < v468 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8))) = v465
						}
					}
					return v266
				}
			} else {
				v242 = v218
				v243 = v224
				v244 = v229
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4))) = v244
				v252 = v242 + v243
				v266 = v252
				v271 = v47<<(uint(int32(3))%32) - int32(-64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 56, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = l6
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4))) = l5
				if v24 != 0 {
					v279 = int32(8)
				} else {
					v279 = v271
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(48))), 0, 4))) = v279
				v282 = v266 - int32(-64)
				v284 = int32(base.Ui32(v279) >> (uint(int32(3)) % 32))
				if v284 != 0 {
					base.MemoryFill(m, v282, int32(0), v284)
				} else {
				}
				v289 = v282 + int32(base.Ui32(l4)>>(uint(int32(3))%32))
				v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
				v291 = int32(1)
				v295 = v290 | v291<<(uint(l4&int32(7))%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v295)
				v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4))) = v297 + v291
				v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
				v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4))) = v302 + v291
				v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
				v309 = base.AtomicRmwAdd32(m, v306, int32(348), v291)
				if v24 != 0 {
					if v22&int32(8192) != 0 {
						v315 = int32(176)
					} else {
						v315 = int32(184)
					}
					v316 = v315
				} else {
					v316 = int32(168)
				}
				v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v317 == int32(0) {
					v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587524, 4)))
					v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587520, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(0)
					v331 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v321)
					v332 = int32(2)
					v336 = base.I32_div_u_s(v331, int32(15))
					v341 = v320 + v331<<(uint(v332)%32) + v336<<(uint(v332)%32) + int32(4)
					v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
					if v342 != 0 {
						v347 = v342
						for {
							v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 4)))
							if v359 != 0 {
								v347 = v359
								continue
							} else {
								break
							}
							break
						}
						v378 = v347 + int32(16)
					} else {
						v378 = v341
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v266
				} else {
					v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = v380
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4))) = v266
				}
				if v22&int32(256) != 0 {
					v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4)))
					if v401 == int32(0) {
						v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4))) = v405
					} else {
					}
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(128), 4))), uint32(v266))
				} else {
				}
				v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1296, 4)))
				v410 = v266 + v409
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = int32(0)
				v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v413
				if v413 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v413)), 4, 4))) = v266
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4))) = v266
				v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4)))
				if v418 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4))) = v266
				} else {
				}
				v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4))) = v422 + int32(1)
				if l7 == int32(0) {
					v430 = F___pthread_mutex_unlock(m, l6+int32(88))
					mBase = m.M
				} else {
				}
				v435 = int32(0)
				v436 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
				if v436&int32(512) == v435 {
				} else {
					v441 = int32(27551528)
					v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8)))
					v445 = v443 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8))) = v445
					v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8)))
					if v443 < v448 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8))) = v445
					}
				}
				v455 = int32(0)
				v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
				if v456&int32(2048) == v455 {
				} else {
					v461 = int32(27551720)
					v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8)))
					v465 = v463 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8))) = v465
					v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8)))
					if v463 < v468 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8))) = v465
					}
				}
				return v266
			}
		} else {
			v258 = v211 + int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 193, 1))) = uint8(v258)
			v266 = l6 + v211<<(uint(int32(6))%32) + int32(256)
			v271 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 56, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = l6
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4))) = l5
			if v24 != 0 {
				v279 = int32(8)
			} else {
				v279 = v271
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(48))), 0, 4))) = v279
			v282 = v266 - int32(-64)
			v284 = int32(base.Ui32(v279) >> (uint(int32(3)) % 32))
			if v284 != 0 {
				base.MemoryFill(m, v282, int32(0), v284)
			} else {
			}
			v289 = v282 + int32(base.Ui32(l4)>>(uint(int32(3))%32))
			v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
			v291 = int32(1)
			v295 = v290 | v291<<(uint(l4&int32(7))%32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v295)
			v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4))) = v297 + v291
			v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
			v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4))) = v302 + v291
			v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
			v309 = base.AtomicRmwAdd32(m, v306, int32(348), v291)
			if v24 != 0 {
				if v22&int32(8192) != 0 {
					v315 = int32(176)
				} else {
					v315 = int32(184)
				}
				v316 = v315
			} else {
				v316 = int32(168)
			}
			v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v317 == int32(0) {
				v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587524, 4)))
				v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587520, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(0)
				v331 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v321)
				v332 = int32(2)
				v336 = base.I32_div_u_s(v331, int32(15))
				v341 = v320 + v331<<(uint(v332)%32) + v336<<(uint(v332)%32) + int32(4)
				v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
				if v342 != 0 {
					v347 = v342
					for {
						v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 4)))
						if v359 != 0 {
							v347 = v359
							continue
						} else {
							break
						}
						break
					}
					v378 = v347 + int32(16)
				} else {
					v378 = v341
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v266
			} else {
				v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = v380
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4))) = v266
			}
			if v22&int32(256) != 0 {
				v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4)))
				if v401 == int32(0) {
					v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4))) = v405
				} else {
				}
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(128), 4))), uint32(v266))
			} else {
			}
			v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1296, 4)))
			v410 = v266 + v409
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = int32(0)
			v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v413
			if v413 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v413)), 4, 4))) = v266
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4))) = v266
			v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4)))
			if v418 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4))) = v266
			} else {
			}
			v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4))) = v422 + int32(1)
			if l7 == int32(0) {
				v430 = F___pthread_mutex_unlock(m, l6+int32(88))
				mBase = m.M
			} else {
			}
			v435 = int32(0)
			v436 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
			if v436&int32(512) == v435 {
			} else {
				v441 = int32(27551528)
				v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8)))
				v445 = v443 + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8))) = v445
				v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8)))
				if v443 < v448 {
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8))) = v445
				}
			}
			v455 = int32(0)
			v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
			if v456&int32(2048) == v455 {
			} else {
				v461 = int32(27551720)
				v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8)))
				v465 = v463 + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8))) = v465
				v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8)))
				if v463 < v468 {
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8))) = v465
				}
			}
			return v266
		}
	} else {
		v49 = l6 + int32(88)
		v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
		if v56&int32(15) == int32(0) {
			v62 = int32(10)
			v64 = base.AtomicRmwCmpxchg32(m, v49, int32(4), int32(0), v62)
			v197 = v64 & v62
		} else {
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
			v70 = v68 & int32(1073741823)
			v71 = m.G1
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(4))), 0, 4)))
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4)))
			if v70 != v75 {
				v100 = int32(56)
				if v70 == int32(1073741822) {
					v184 = v100
					v190 = v184
				} else {
					if v70 == int32(0) {
						if v68 == int32(0) {
							if v67&int32(128) != 0 {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4)))
								if v112 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4))) = int32(-12)
								} else {
								}
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = l6 + int32(104)
								if v117 != 0 {
									v123 = v75 | int32(-2147483648)
								} else {
									v123 = v75
								}
								v125 = v123
							} else {
								v125 = v75
							}
							v130 = base.AtomicRmwCmpxchg32(m, v49, int32(4), v68, v125|v68&int32(1073741824))
							if v68 != v130 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
								v134 = int32(12)
								if v67&v134 == v134 {
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
									if v138 != 0 {
										v184 = v100
										v190 = v184
									} else {
										v190 = int32(10)
									}
								} else {
									v190 = int32(10)
								}
							} else {
								if v67&int32(8) == int32(0) {
									v157 = v68
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
									v163 = v74 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
									v166 = l6 + int32(104)
									if v160 != v163 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
									v172 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
									if v157 == v172 {
										v184 = v172
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
										v184 = int32(62)
									}
									v190 = v184
								} else {
									v144 = v68
									v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
									if v147 == int32(0) {
										v157 = v144
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
										v163 = v74 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
										v166 = l6 + int32(104)
										if v160 != v163 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
										v172 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
										if v157 == v172 {
											v184 = v172
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
											v184 = int32(62)
										}
										v190 = v184
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
										if v67&int32(4) != 0 {
											v156 = int32(56)
										} else {
											v156 = int32(10)
										}
										v190 = v156
									}
								}
							}
						} else {
							if v67&int32(4) != 0 {
								if v67&int32(128) != 0 {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4)))
									if v112 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4))) = int32(-12)
									} else {
									}
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = l6 + int32(104)
									if v117 != 0 {
										v123 = v75 | int32(-2147483648)
									} else {
										v123 = v75
									}
									v125 = v123
								} else {
									v125 = v75
								}
								v130 = base.AtomicRmwCmpxchg32(m, v49, int32(4), v68, v125|v68&int32(1073741824))
								if v68 != v130 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
									v134 = int32(12)
									if v67&v134 == v134 {
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
										if v138 != 0 {
											v184 = v100
											v190 = v184
										} else {
											v190 = int32(10)
										}
									} else {
										v190 = int32(10)
									}
								} else {
									if v67&int32(8) == int32(0) {
										v157 = v68
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
										v163 = v74 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
										v166 = l6 + int32(104)
										if v160 != v163 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
										v172 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
										if v157 == v172 {
											v184 = v172
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
											v184 = int32(62)
										}
										v190 = v184
									} else {
										v144 = v68
										v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
										if v147 == int32(0) {
											v157 = v144
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
											v163 = v74 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
											v166 = l6 + int32(104)
											if v160 != v163 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
											v172 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
											if v157 == v172 {
												v184 = v172
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
												v184 = int32(62)
											}
											v190 = v184
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
											if v67&int32(4) != 0 {
												v156 = int32(56)
											} else {
												v156 = int32(10)
											}
											v190 = v156
										}
									}
								}
							} else {
								v190 = int32(10)
							}
						}
					} else {
						v190 = int32(10)
					}
				}
			} else {
				if v67&int32(8) == int32(0) {
					if v67&int32(3) != int32(1) {
						v100 = int32(56)
						if v70 == int32(1073741822) {
							v184 = v100
							v190 = v184
						} else {
							if v70 == int32(0) {
								if v68 == int32(0) {
									if v67&int32(128) != 0 {
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4)))
										if v112 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4))) = int32(-12)
										} else {
										}
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = l6 + int32(104)
										if v117 != 0 {
											v123 = v75 | int32(-2147483648)
										} else {
											v123 = v75
										}
										v125 = v123
									} else {
										v125 = v75
									}
									v130 = base.AtomicRmwCmpxchg32(m, v49, int32(4), v68, v125|v68&int32(1073741824))
									if v68 != v130 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
										v134 = int32(12)
										if v67&v134 == v134 {
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
											if v138 != 0 {
												v184 = v100
												v190 = v184
											} else {
												v190 = int32(10)
											}
										} else {
											v190 = int32(10)
										}
									} else {
										if v67&int32(8) == int32(0) {
											v157 = v68
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
											v163 = v74 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
											v166 = l6 + int32(104)
											if v160 != v163 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
											v172 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
											if v157 == v172 {
												v184 = v172
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
												v184 = int32(62)
											}
											v190 = v184
										} else {
											v144 = v68
											v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
											if v147 == int32(0) {
												v157 = v144
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
												v163 = v74 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
												v166 = l6 + int32(104)
												if v160 != v163 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
												v172 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
												if v157 == v172 {
													v184 = v172
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
													v184 = int32(62)
												}
												v190 = v184
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
												if v67&int32(4) != 0 {
													v156 = int32(56)
												} else {
													v156 = int32(10)
												}
												v190 = v156
											}
										}
									}
								} else {
									if v67&int32(4) != 0 {
										if v67&int32(128) != 0 {
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4)))
											if v112 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4))) = int32(-12)
											} else {
											}
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = l6 + int32(104)
											if v117 != 0 {
												v123 = v75 | int32(-2147483648)
											} else {
												v123 = v75
											}
											v125 = v123
										} else {
											v125 = v75
										}
										v130 = base.AtomicRmwCmpxchg32(m, v49, int32(4), v68, v125|v68&int32(1073741824))
										if v68 != v130 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
											v134 = int32(12)
											if v67&v134 == v134 {
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
												if v138 != 0 {
													v184 = v100
													v190 = v184
												} else {
													v190 = int32(10)
												}
											} else {
												v190 = int32(10)
											}
										} else {
											if v67&int32(8) == int32(0) {
												v157 = v68
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
												v163 = v74 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
												v166 = l6 + int32(104)
												if v160 != v163 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
												v172 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
												if v157 == v172 {
													v184 = v172
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
													v184 = int32(62)
												}
												v190 = v184
											} else {
												v144 = v68
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
												if v147 == int32(0) {
													v157 = v144
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
													v163 = v74 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
													v166 = l6 + int32(104)
													if v160 != v163 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
													v172 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
													if v157 == v172 {
														v184 = v172
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
														v184 = int32(62)
													}
													v190 = v184
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
													if v67&int32(4) != 0 {
														v156 = int32(56)
													} else {
														v156 = int32(10)
													}
													v190 = v156
												}
											}
										}
									} else {
										v190 = int32(10)
									}
								}
							} else {
								v190 = int32(10)
							}
						}
					} else {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4)))
						if base.Ui32(int32(2147483646)) < base.Ui32(v93) {
							v184 = int32(6)
							v190 = v184
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = v93 + int32(1)
							v190 = int32(0)
						}
					}
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4)))
					if int32(0) <= v81 {
						if v67&int32(3) != int32(1) {
							v100 = int32(56)
							if v70 == int32(1073741822) {
								v184 = v100
								v190 = v184
							} else {
								if v70 == int32(0) {
									if v68 == int32(0) {
										if v67&int32(128) != 0 {
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4)))
											if v112 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4))) = int32(-12)
											} else {
											}
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = l6 + int32(104)
											if v117 != 0 {
												v123 = v75 | int32(-2147483648)
											} else {
												v123 = v75
											}
											v125 = v123
										} else {
											v125 = v75
										}
										v130 = base.AtomicRmwCmpxchg32(m, v49, int32(4), v68, v125|v68&int32(1073741824))
										if v68 != v130 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
											v134 = int32(12)
											if v67&v134 == v134 {
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
												if v138 != 0 {
													v184 = v100
													v190 = v184
												} else {
													v190 = int32(10)
												}
											} else {
												v190 = int32(10)
											}
										} else {
											if v67&int32(8) == int32(0) {
												v157 = v68
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
												v163 = v74 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
												v166 = l6 + int32(104)
												if v160 != v163 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
												v172 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
												if v157 == v172 {
													v184 = v172
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
													v184 = int32(62)
												}
												v190 = v184
											} else {
												v144 = v68
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
												if v147 == int32(0) {
													v157 = v144
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
													v163 = v74 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
													v166 = l6 + int32(104)
													if v160 != v163 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
													v172 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
													if v157 == v172 {
														v184 = v172
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
														v184 = int32(62)
													}
													v190 = v184
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
													if v67&int32(4) != 0 {
														v156 = int32(56)
													} else {
														v156 = int32(10)
													}
													v190 = v156
												}
											}
										}
									} else {
										if v67&int32(4) != 0 {
											if v67&int32(128) != 0 {
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4)))
												if v112 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4))) = int32(-12)
												} else {
												}
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = l6 + int32(104)
												if v117 != 0 {
													v123 = v75 | int32(-2147483648)
												} else {
													v123 = v75
												}
												v125 = v123
											} else {
												v125 = v75
											}
											v130 = base.AtomicRmwCmpxchg32(m, v49, int32(4), v68, v125|v68&int32(1073741824))
											if v68 != v130 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
												v134 = int32(12)
												if v67&v134 == v134 {
													v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
													if v138 != 0 {
														v184 = v100
														v190 = v184
													} else {
														v190 = int32(10)
													}
												} else {
													v190 = int32(10)
												}
											} else {
												if v67&int32(8) == int32(0) {
													v157 = v68
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
													v163 = v74 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
													v166 = l6 + int32(104)
													if v160 != v163 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
													v172 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
													if v157 == v172 {
														v184 = v172
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
														v184 = int32(62)
													}
													v190 = v184
												} else {
													v144 = v68
													v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
													if v147 == int32(0) {
														v157 = v144
														v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
														v163 = v74 + int32(72)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
														v166 = l6 + int32(104)
														if v160 != v163 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
														v172 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
														if v157 == v172 {
															v184 = v172
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
															v184 = int32(62)
														}
														v190 = v184
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
														if v67&int32(4) != 0 {
															v156 = int32(56)
														} else {
															v156 = int32(10)
														}
														v190 = v156
													}
												}
											}
										} else {
											v190 = int32(10)
										}
									}
								} else {
									v190 = int32(10)
								}
							}
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4)))
							if base.Ui32(int32(2147483646)) < base.Ui32(v93) {
								v184 = int32(6)
								v190 = v184
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = v93 + int32(1)
								v190 = int32(0)
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
						v144 = v68 & int32(1073741824)
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
						if v147 == int32(0) {
							v157 = v144
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))) = v160
							v163 = v74 + int32(72)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v163
							v166 = l6 + int32(104)
							if v160 != v163 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160-int32(4))), 0, 4))) = v166
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4))) = v166
							v172 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v172
							if v157 == v172 {
								v184 = v172
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
								v184 = int32(62)
							}
							v190 = v184
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = int32(0)
							if v67&int32(4) != 0 {
								v156 = int32(56)
							} else {
								v156 = int32(10)
							}
							v190 = v156
						}
					}
				}
			}
			v197 = v190
		}
		if v197 == int32(0) {
			v209 = int32(0)
			v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 193, 1))))
			if base.B2i32(v47 == v209)&base.B2i32(base.Ui32(v211) <= base.Ui32(int32(7))) == v209 {
				v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1280, 4)))
				v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
				v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(24))), 0, 4)))
				v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(36))), 0, 4)))
				v228 = (v47 + int32(79)) & int32(16376)
				v229 = v224 + v228
				if base.Ui32(v221) < base.Ui32(v229) {
					v234 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v217, v47+int32(72))
					mBase = m.M
					v235 = m.ExcPending
					if v235 != 0 {
						return int32(0)
					} else {
						if v234 == int32(0) {
							v252 = int32(0)
						} else {
							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(36))), 0, 4)))
							v242 = v234
							v243 = v240
							v244 = v240 + v228
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4))) = v244
							v252 = v242 + v243
						}
						v266 = v252
						v271 = v47<<(uint(int32(3))%32) - int32(-64)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 56, 4))) = v22
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = l6
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4))) = l5
						if v24 != 0 {
							v279 = int32(8)
						} else {
							v279 = v271
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(48))), 0, 4))) = v279
						v282 = v266 - int32(-64)
						v284 = int32(base.Ui32(v279) >> (uint(int32(3)) % 32))
						if v284 != 0 {
							base.MemoryFill(m, v282, int32(0), v284)
						} else {
						}
						v289 = v282 + int32(base.Ui32(l4)>>(uint(int32(3))%32))
						v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
						v291 = int32(1)
						v295 = v290 | v291<<(uint(l4&int32(7))%32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v295)
						v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4))) = v297 + v291
						v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
						v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4))) = v302 + v291
						v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
						v309 = base.AtomicRmwAdd32(m, v306, int32(348), v291)
						if v24 != 0 {
							if v22&int32(8192) != 0 {
								v315 = int32(176)
							} else {
								v315 = int32(184)
							}
							v316 = v315
						} else {
							v316 = int32(168)
						}
						v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v317 == int32(0) {
							v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587524, 4)))
							v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587520, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(0)
							v331 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v321)
							v332 = int32(2)
							v336 = base.I32_div_u_s(v331, int32(15))
							v341 = v320 + v331<<(uint(v332)%32) + v336<<(uint(v332)%32) + int32(4)
							v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
							if v342 != 0 {
								v347 = v342
								for {
									v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 4)))
									if v359 != 0 {
										v347 = v359
										continue
									} else {
										break
									}
									break
								}
								v378 = v347 + int32(16)
							} else {
								v378 = v341
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v266
						} else {
							v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = v380
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4))) = v266
						}
						if v22&int32(256) != 0 {
							v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4)))
							if v401 == int32(0) {
								v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4))) = v405
							} else {
							}
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(128), 4))), uint32(v266))
						} else {
						}
						v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1296, 4)))
						v410 = v266 + v409
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = int32(0)
						v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v413
						if v413 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v413)), 4, 4))) = v266
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4))) = v266
						v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4)))
						if v418 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4))) = v266
						} else {
						}
						v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4))) = v422 + int32(1)
						if l7 == int32(0) {
							v430 = F___pthread_mutex_unlock(m, l6+int32(88))
							mBase = m.M
						} else {
						}
						v435 = int32(0)
						v436 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v436&int32(512) == v435 {
						} else {
							v441 = int32(27551528)
							v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8)))
							v445 = v443 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8))) = v445
							v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8)))
							if v443 < v448 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8))) = v445
							}
						}
						v455 = int32(0)
						v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v456&int32(2048) == v455 {
						} else {
							v461 = int32(27551720)
							v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8)))
							v465 = v463 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8))) = v465
							v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8)))
							if v463 < v468 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8))) = v465
							}
						}
						return v266
					}
				} else {
					v242 = v218
					v243 = v224
					v244 = v229
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4))) = v244
					v252 = v242 + v243
					v266 = v252
					v271 = v47<<(uint(int32(3))%32) - int32(-64)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 56, 4))) = v22
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = l6
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4))) = l5
					if v24 != 0 {
						v279 = int32(8)
					} else {
						v279 = v271
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(48))), 0, 4))) = v279
					v282 = v266 - int32(-64)
					v284 = int32(base.Ui32(v279) >> (uint(int32(3)) % 32))
					if v284 != 0 {
						base.MemoryFill(m, v282, int32(0), v284)
					} else {
					}
					v289 = v282 + int32(base.Ui32(l4)>>(uint(int32(3))%32))
					v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
					v291 = int32(1)
					v295 = v290 | v291<<(uint(l4&int32(7))%32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v295)
					v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4))) = v297 + v291
					v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
					v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4))) = v302 + v291
					v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
					v309 = base.AtomicRmwAdd32(m, v306, int32(348), v291)
					if v24 != 0 {
						if v22&int32(8192) != 0 {
							v315 = int32(176)
						} else {
							v315 = int32(184)
						}
						v316 = v315
					} else {
						v316 = int32(168)
					}
					v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v317 == int32(0) {
						v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587524, 4)))
						v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587520, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(0)
						v331 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v321)
						v332 = int32(2)
						v336 = base.I32_div_u_s(v331, int32(15))
						v341 = v320 + v331<<(uint(v332)%32) + v336<<(uint(v332)%32) + int32(4)
						v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
						if v342 != 0 {
							v347 = v342
							for {
								v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 4)))
								if v359 != 0 {
									v347 = v359
									continue
								} else {
									break
								}
								break
							}
							v378 = v347 + int32(16)
						} else {
							v378 = v341
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v266
					} else {
						v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = v380
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4))) = v266
					}
					if v22&int32(256) != 0 {
						v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4)))
						if v401 == int32(0) {
							v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4))) = v405
						} else {
						}
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(128), 4))), uint32(v266))
					} else {
					}
					v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1296, 4)))
					v410 = v266 + v409
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = int32(0)
					v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v413
					if v413 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v413)), 4, 4))) = v266
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4))) = v266
					v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4)))
					if v418 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4))) = v266
					} else {
					}
					v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4))) = v422 + int32(1)
					if l7 == int32(0) {
						v430 = F___pthread_mutex_unlock(m, l6+int32(88))
						mBase = m.M
					} else {
					}
					v435 = int32(0)
					v436 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v436&int32(512) == v435 {
					} else {
						v441 = int32(27551528)
						v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8)))
						v445 = v443 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8))) = v445
						v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8)))
						if v443 < v448 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8))) = v445
						}
					}
					v455 = int32(0)
					v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v456&int32(2048) == v455 {
					} else {
						v461 = int32(27551720)
						v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8)))
						v465 = v463 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8))) = v465
						v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8)))
						if v463 < v468 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8))) = v465
						}
					}
					return v266
				}
			} else {
				v258 = v211 + int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 193, 1))) = uint8(v258)
				v266 = l6 + v211<<(uint(int32(6))%32) + int32(256)
				v271 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 56, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = l6
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4))) = l5
				if v24 != 0 {
					v279 = int32(8)
				} else {
					v279 = v271
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(48))), 0, 4))) = v279
				v282 = v266 - int32(-64)
				v284 = int32(base.Ui32(v279) >> (uint(int32(3)) % 32))
				if v284 != 0 {
					base.MemoryFill(m, v282, int32(0), v284)
				} else {
				}
				v289 = v282 + int32(base.Ui32(l4)>>(uint(int32(3))%32))
				v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
				v291 = int32(1)
				v295 = v290 | v291<<(uint(l4&int32(7))%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v295)
				v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4))) = v297 + v291
				v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
				v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4))) = v302 + v291
				v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
				v309 = base.AtomicRmwAdd32(m, v306, int32(348), v291)
				if v24 != 0 {
					if v22&int32(8192) != 0 {
						v315 = int32(176)
					} else {
						v315 = int32(184)
					}
					v316 = v315
				} else {
					v316 = int32(168)
				}
				v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v317 == int32(0) {
					v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587524, 4)))
					v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587520, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(0)
					v331 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v321)
					v332 = int32(2)
					v336 = base.I32_div_u_s(v331, int32(15))
					v341 = v320 + v331<<(uint(v332)%32) + v336<<(uint(v332)%32) + int32(4)
					v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
					if v342 != 0 {
						v347 = v342
						for {
							v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 4)))
							if v359 != 0 {
								v347 = v359
								continue
							} else {
								break
							}
							break
						}
						v378 = v347 + int32(16)
					} else {
						v378 = v341
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v266
				} else {
					v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = v380
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4))) = v266
				}
				if v22&int32(256) != 0 {
					v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4)))
					if v401 == int32(0) {
						v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4))) = v405
					} else {
					}
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(128), 4))), uint32(v266))
				} else {
				}
				v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1296, 4)))
				v410 = v266 + v409
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = int32(0)
				v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v413
				if v413 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v413)), 4, 4))) = v266
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4))) = v266
				v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4)))
				if v418 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4))) = v266
				} else {
				}
				v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4))) = v422 + int32(1)
				if l7 == int32(0) {
					v430 = F___pthread_mutex_unlock(m, l6+int32(88))
					mBase = m.M
				} else {
				}
				v435 = int32(0)
				v436 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
				if v436&int32(512) == v435 {
				} else {
					v441 = int32(27551528)
					v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8)))
					v445 = v443 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8))) = v445
					v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8)))
					if v443 < v448 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8))) = v445
					}
				}
				v455 = int32(0)
				v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
				if v456&int32(2048) == v455 {
				} else {
					v461 = int32(27551720)
					v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8)))
					v465 = v463 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8))) = v465
					v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8)))
					if v463 < v468 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8))) = v465
					}
				}
				return v266
			}
		} else {
			F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v49)
			mBase = m.M
			v206 = m.ExcPending
			if v206 != 0 {
				return int32(0)
			} else {
				v209 = int32(0)
				v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 193, 1))))
				if base.B2i32(v47 == v209)&base.B2i32(base.Ui32(v211) <= base.Ui32(int32(7))) == v209 {
					v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1280, 4)))
					v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
					v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(24))), 0, 4)))
					v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(36))), 0, 4)))
					v228 = (v47 + int32(79)) & int32(16376)
					v229 = v224 + v228
					if base.Ui32(v221) < base.Ui32(v229) {
						v234 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v217, v47+int32(72))
						mBase = m.M
						v235 = m.ExcPending
						if v235 != 0 {
							return int32(0)
						} else {
							if v234 == int32(0) {
								v252 = int32(0)
							} else {
								v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(36))), 0, 4)))
								v242 = v234
								v243 = v240
								v244 = v240 + v228
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4))) = v244
								v252 = v242 + v243
							}
							v266 = v252
							v271 = v47<<(uint(int32(3))%32) - int32(-64)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 56, 4))) = v22
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = l6
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4))) = l5
							if v24 != 0 {
								v279 = int32(8)
							} else {
								v279 = v271
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(48))), 0, 4))) = v279
							v282 = v266 - int32(-64)
							v284 = int32(base.Ui32(v279) >> (uint(int32(3)) % 32))
							if v284 != 0 {
								base.MemoryFill(m, v282, int32(0), v284)
							} else {
							}
							v289 = v282 + int32(base.Ui32(l4)>>(uint(int32(3))%32))
							v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
							v291 = int32(1)
							v295 = v290 | v291<<(uint(l4&int32(7))%32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v295)
							v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4))) = v297 + v291
							v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
							v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4))) = v302 + v291
							v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
							v309 = base.AtomicRmwAdd32(m, v306, int32(348), v291)
							if v24 != 0 {
								if v22&int32(8192) != 0 {
									v315 = int32(176)
								} else {
									v315 = int32(184)
								}
								v316 = v315
							} else {
								v316 = int32(168)
							}
							v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v317 == int32(0) {
								v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587524, 4)))
								v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587520, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(0)
								v331 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v321)
								v332 = int32(2)
								v336 = base.I32_div_u_s(v331, int32(15))
								v341 = v320 + v331<<(uint(v332)%32) + v336<<(uint(v332)%32) + int32(4)
								v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
								if v342 != 0 {
									v347 = v342
									for {
										v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 4)))
										if v359 != 0 {
											v347 = v359
											continue
										} else {
											break
										}
										break
									}
									v378 = v347 + int32(16)
								} else {
									v378 = v341
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v266
							} else {
								v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = v380
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4))) = v266
							}
							if v22&int32(256) != 0 {
								v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4)))
								if v401 == int32(0) {
									v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4))) = v405
								} else {
								}
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(128), 4))), uint32(v266))
							} else {
							}
							v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1296, 4)))
							v410 = v266 + v409
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = int32(0)
							v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v413
							if v413 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v413)), 4, 4))) = v266
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4))) = v266
							v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4)))
							if v418 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4))) = v266
							} else {
							}
							v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4))) = v422 + int32(1)
							if l7 == int32(0) {
								v430 = F___pthread_mutex_unlock(m, l6+int32(88))
								mBase = m.M
							} else {
							}
							v435 = int32(0)
							v436 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
							if v436&int32(512) == v435 {
							} else {
								v441 = int32(27551528)
								v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8)))
								v445 = v443 + int64(1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8))) = v445
								v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8)))
								if v443 < v448 {
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8))) = v445
								}
							}
							v455 = int32(0)
							v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
							if v456&int32(2048) == v455 {
							} else {
								v461 = int32(27551720)
								v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8)))
								v465 = v463 + int64(1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8))) = v465
								v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8)))
								if v463 < v468 {
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8))) = v465
								}
							}
							return v266
						}
					} else {
						v242 = v218
						v243 = v224
						v244 = v229
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+int32(36))), 0, 4))) = v244
						v252 = v242 + v243
						v266 = v252
						v271 = v47<<(uint(int32(3))%32) - int32(-64)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 56, 4))) = v22
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = l6
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4))) = l5
						if v24 != 0 {
							v279 = int32(8)
						} else {
							v279 = v271
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(48))), 0, 4))) = v279
						v282 = v266 - int32(-64)
						v284 = int32(base.Ui32(v279) >> (uint(int32(3)) % 32))
						if v284 != 0 {
							base.MemoryFill(m, v282, int32(0), v284)
						} else {
						}
						v289 = v282 + int32(base.Ui32(l4)>>(uint(int32(3))%32))
						v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
						v291 = int32(1)
						v295 = v290 | v291<<(uint(l4&int32(7))%32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v295)
						v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4))) = v297 + v291
						v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
						v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4))) = v302 + v291
						v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
						v309 = base.AtomicRmwAdd32(m, v306, int32(348), v291)
						if v24 != 0 {
							if v22&int32(8192) != 0 {
								v315 = int32(176)
							} else {
								v315 = int32(184)
							}
							v316 = v315
						} else {
							v316 = int32(168)
						}
						v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v317 == int32(0) {
							v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587524, 4)))
							v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587520, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(0)
							v331 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v321)
							v332 = int32(2)
							v336 = base.I32_div_u_s(v331, int32(15))
							v341 = v320 + v331<<(uint(v332)%32) + v336<<(uint(v332)%32) + int32(4)
							v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
							if v342 != 0 {
								v347 = v342
								for {
									v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 4)))
									if v359 != 0 {
										v347 = v359
										continue
									} else {
										break
									}
									break
								}
								v378 = v347 + int32(16)
							} else {
								v378 = v341
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v266
						} else {
							v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = v380
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4))) = v266
						}
						if v22&int32(256) != 0 {
							v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4)))
							if v401 == int32(0) {
								v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4))) = v405
							} else {
							}
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(128), 4))), uint32(v266))
						} else {
						}
						v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1296, 4)))
						v410 = v266 + v409
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = int32(0)
						v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v413
						if v413 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v413)), 4, 4))) = v266
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4))) = v266
						v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4)))
						if v418 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4))) = v266
						} else {
						}
						v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4))) = v422 + int32(1)
						if l7 == int32(0) {
							v430 = F___pthread_mutex_unlock(m, l6+int32(88))
							mBase = m.M
						} else {
						}
						v435 = int32(0)
						v436 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v436&int32(512) == v435 {
						} else {
							v441 = int32(27551528)
							v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8)))
							v445 = v443 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8))) = v445
							v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8)))
							if v443 < v448 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8))) = v445
							}
						}
						v455 = int32(0)
						v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v456&int32(2048) == v455 {
						} else {
							v461 = int32(27551720)
							v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8)))
							v465 = v463 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8))) = v465
							v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8)))
							if v463 < v468 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8))) = v465
							}
						}
						return v266
					}
				} else {
					v258 = v211 + int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 193, 1))) = uint8(v258)
					v266 = l6 + v211<<(uint(int32(6))%32) + int32(256)
					v271 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 56, 4))) = v22
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = l6
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 40, 8))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4))) = l5
					if v24 != 0 {
						v279 = int32(8)
					} else {
						v279 = v271
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(48))), 0, 4))) = v279
					v282 = v266 - int32(-64)
					v284 = int32(base.Ui32(v279) >> (uint(int32(3)) % 32))
					if v284 != 0 {
						base.MemoryFill(m, v282, int32(0), v284)
					} else {
					}
					v289 = v282 + int32(base.Ui32(l4)>>(uint(int32(3))%32))
					v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
					v291 = int32(1)
					v295 = v290 | v291<<(uint(l4&int32(7))%32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v295)
					v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1328, 4))) = v297 + v291
					v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
					v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1332, 4))) = v302 + v291
					v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
					v309 = base.AtomicRmwAdd32(m, v306, int32(348), v291)
					if v24 != 0 {
						if v22&int32(8192) != 0 {
							v315 = int32(176)
						} else {
							v315 = int32(184)
						}
						v316 = v315
					} else {
						v316 = int32(168)
					}
					v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v317 == int32(0) {
						v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587524, 4)))
						v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 27587520, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(0)
						v331 = base.I32_rem_u_s(base.I32_wrap_i64(l2)+base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(32))%64)))*int32(1048577), v321)
						v332 = int32(2)
						v336 = base.I32_div_u_s(v331, int32(15))
						v341 = v320 + v331<<(uint(v332)%32) + v336<<(uint(v332)%32) + int32(4)
						v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
						if v342 != 0 {
							v347 = v342
							for {
								v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16, 4)))
								if v359 != 0 {
									v347 = v359
									continue
								} else {
									break
								}
								break
							}
							v378 = v347 + int32(16)
						} else {
							v378 = v341
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v266
					} else {
						v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = v380
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4))) = v266
					}
					if v22&int32(256) != 0 {
						v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4)))
						if v401 == int32(0) {
							v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 132, 4))) = v405
						} else {
						}
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(128), 4))), uint32(v266))
					} else {
					}
					v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1296, 4)))
					v410 = v266 + v409
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = int32(0)
					v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v413
					if v413 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v413)), 4, 4))) = v266
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1292, 4))) = v266
					v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4)))
					if v418 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1288, 4))) = v266
					} else {
					}
					v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1284, 4))) = v422 + int32(1)
					if l7 == int32(0) {
						v430 = F___pthread_mutex_unlock(m, l6+int32(88))
						mBase = m.M
					} else {
					}
					v435 = int32(0)
					v436 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v436&int32(512) == v435 {
					} else {
						v441 = int32(27551528)
						v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8)))
						v445 = v443 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551528, 0, 8))) = v445
						v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8)))
						if v443 < v448 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551536, 0, 8))) = v445
						}
					}
					v455 = int32(0)
					v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v456&int32(2048) == v455 {
					} else {
						v461 = int32(27551720)
						v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8)))
						v465 = v463 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8))) = v465
						v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8)))
						if v463 < v468 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551728, 0, 8))) = v465
						}
					}
					return v266
				}
			}
		}
	}
}
func F__Z15mem_heap_printfP16mem_block_info_tPKcz(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l2
	v17 = F__ZL19mem_heap_printf_lowPcPKcPv(m, int32(0), l1, l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(24))), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(36))), 0, 4)))
		v31 = (v17 + int32(7)) & int32(-8)
		v32 = v27 + v31
		if base.Ui32(v32) <= base.Ui32(v24) {
			v81 = v27
			v82 = v21
			v83 = v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(36))), 0, 4))) = v83
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l2
			v89 = v81 + v82
			v90 = F__ZL19mem_heap_printf_lowPcPKcPv(m, v89, l1, l2)
			mBase = m.M
			v91 = m.ExcPending
			if v91 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v89
			}
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v36 != 0 {
				v38 = v35 - int32(200)
				if base.Ui32(v17) <= base.Ui32(v38) {
					v51 = v38
					v53 = v24 << (uint(int32(1)) % 32)
					if base.Ui32(v53) < base.Ui32(v51) {
						v55 = v53
					} else {
						v55 = v51
					}
					if base.Ui32(v17) < base.Ui32(v55) {
						v57 = v55
					} else {
						v57 = v17
					}
					v58 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, l0, v57, v36)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v61 = v58 + v60
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v21
						v63 = v60 + v21
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v64
						if v64 != 0 {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v66)), 0, 4))) = v58
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v58
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v21 == v70 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v58
						} else {
						}
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v73 + int32(1)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(36))), 0, 4)))
						v81 = v79
						v82 = v58
						v83 = v79 + v31
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(36))), 0, 4))) = v83
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l2
						v89 = v81 + v82
						v90 = F__ZL19mem_heap_printf_lowPcPKcPv(m, v89, l1, l2)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return int32(0)
						} else {
							m.G0 = v13 + int32(16)
							return v89
						}
					}
				} else {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8768781), int32(8703997), int32(348))
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				if base.Ui32(int32(16383)) < base.Ui32(v35) {
					v50 = int32(8000)
				} else {
					v50 = v35 - int32(200)
				}
				v51 = v50
				v53 = v24 << (uint(int32(1)) % 32)
				if base.Ui32(v53) < base.Ui32(v51) {
					v55 = v53
				} else {
					v55 = v51
				}
				if base.Ui32(v17) < base.Ui32(v55) {
					v57 = v55
				} else {
					v57 = v17
				}
				v58 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, l0, v57, v36)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					return int32(0)
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v61 = v58 + v60
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v21
					v63 = v60 + v21
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v64
					if v64 != 0 {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v66)), 0, 4))) = v58
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v58
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v21 == v70 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v58
					} else {
					}
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v73 + int32(1)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(36))), 0, 4)))
					v81 = v79
					v82 = v58
					v83 = v79 + v31
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(36))), 0, 4))) = v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l2
					v89 = v81 + v82
					v90 = F__ZL19mem_heap_printf_lowPcPKcPv(m, v89, l1, l2)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v89
					}
				}
			}
		}
	}
}
func F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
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
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int64
	_ = v227
	var v229 int32
	_ = v229
	var v240 int32
	_ = v240
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(784)
	m.G0 = v11
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 244, 4))) = v4
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v17 == v4 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v11 + int32(784)
	return v240
L2:
	;
	v240 = int32(0)
	goto L1
L3:
	;
	if l2 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 8)))
	v40 = int64(32)
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v38), base.I32_wrap_i64(int64(base.Ui64(v38)>>(uint(v40)%64))), base.I32_wrap_i64(v43), base.I32_wrap_i64(int64(base.Ui64(v43)>>(uint(v40)%64))), int32(0))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L9
	} else {
		goto L12
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2492, 4)))
	F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m, l0, int32(16786520))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v28 = int32(1046)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 184, 4)))
	F_my_message(m, v28, v32, int32(0))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L9
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10124, 4))) = v20
	goto L2
L11:
	;
	v240 = v28
	goto L1
L12:
	;
	if v52 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m, l0, int32(18632616))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v65 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10124, 4))) = v58
	v240 = int32(0)
	goto L1
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v92
	v97 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, v11+int32(28))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L9
	} else {
		goto L22
	}
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 36, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), v69, v70, v11+int32(36), int32(207))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L9
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v91 = v88
	v92 = v89
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 244, 4))) = v77
	v81 = v11 + int32(36)
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v81)), 0, 1))) = uint8(v83)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 244, 4)))
	v91 = v85
	v92 = v81
	goto L17
L22:
	;
	if v97 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v99 = int32(1102)
	if l2 == int32(0) {
		v240 = v99
		goto L1
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v109 = F__Z22check_db_dir_existencePKc(m, v108)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L9
	} else {
		goto L28
	}
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2492, 4)))
	F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m, l0, int32(16786520))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L9
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10124, 4))) = v102
	v240 = v99
	goto L1
L28:
	;
	if v109 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if l2 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v137 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 196, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v114
	v116 = int32(0)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v116, int32(1049), v113, v11)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L9
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v127
	v129 = int32(1049)
	F_my_error(m, v129, int32(0), v11+int32(16))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L9
	} else {
		goto L37
	}
L35:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2492, 4)))
	F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m, l0, int32(16786520))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L9
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10124, 4))) = v121
	v240 = v116
	goto L1
L37:
	;
	v240 = v129
	goto L1
L38:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414748, 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	v198 = F_my_strndup(m, v191, v196, int32(16))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L9
	} else {
		goto L56
	}
L39:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	if v171 != 0 {
		goto L51
	} else {
		goto L52
	}
L40:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	if v143 == int32(0) {
		v166 = v142
		v167 = v143
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v167-v166 != 0 {
		goto L39
	} else {
		goto L49
	}
L42:
	;
	goto L41
L43:
	;
	if v142 != v143 {
		v166 = v142
		v167 = v143
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v147 = int32(1)
	v151 = v136 + v147
	v152 = v137 + v147
	goto L45
L45:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v156 == int32(0) {
		v166 = v155
		v167 = v156
		goto L42
	} else {
		goto L47
	}
L46:
	;
	v166 = v155
	v167 = v156
	goto L42
L47:
	;
	v159 = int32(1)
	if v155 == v156 {
		v151 = v151 + v159
		v152 = v152 + v159
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	v191 = v136
	v192 = l0 + int32(10124)
	goto L38
L50:
	;
	v186 = F__Z11load_db_optP3THDPKcP23Schema_specification_st(m, l0, v11+int32(256), v11+int32(248))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L9
	} else {
		goto L55
	}
L51:
	;
	v178 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v11+int32(256), int32(512), v136, int32(8953159), int32(8443746), int32(0))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L9
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v180 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 256, 1))) = uint8(v180)
	goto L50
L54:
	;
	goto L50
L55:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v191 = v188
	v192 = v11 + int32(248)
	goto L38
L56:
	;
	if v198 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v240 = int32(1041)
	goto L1
L58:
	;
	goto L59
L59:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 260, 4))) = v203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 256, 4))) = v198
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 4)))
	if v207 == v198 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v193
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10124, 4))) = v193
	goto L2
L61:
	;
	F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m, l0, int32(18632616))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L9
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m, l0, int32(16786520))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L9
	} else {
		goto L65
	}
L64:
	;
	goto L60
L65:
	;
	v216 = v11 + int32(256)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v218 == v219 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L60
L67:
	;
	goto L66
L68:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v221 == v222 {
		goto L67
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v225 = l0 + int32(5216)
	v226 = F___pthread_mutex_lock(m, v225)
	mBase = m.M
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v227
	v229 = F___pthread_mutex_unlock(m, v225)
	mBase = m.M
	goto L67
L71:
	;
	goto L70
}
func F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v114 int64
	_ = v114
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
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
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v212, v212__h uint64
	_, _ = v212, v212__h
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int64
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int64
	_ = v274
	var v278 int64
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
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
	var v368 int32
	_ = v368
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v399, v399__h uint64
	_, _ = v399, v399__h
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v438 int32
	_ = v438
	var v439 int64
	_ = v439
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v451, v451__h uint64
	_, _ = v451, v451__h
	var v452 int32
	_ = v452
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v487 int64
	_ = v487
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int64
	_ = v518
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v529 int64
	_ = v529
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v540 int64
	_ = v540
	var v543 int64
	_ = v543
	var v559 int32
	_ = v559
	var v560 int64
	_ = v560
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 int64
	_ = v572
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int64
	_ = v604
	var v605 int32
	_ = v605
	var v606, v606__h uint64
	_, _ = v606, v606__h
	var v607 int32
	_ = v607
	var v608, v608__h uint64
	_, _ = v608, v608__h
	var v609 int32
	_ = v609
	var v610, v610__h uint64
	_, _ = v610, v610__h
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v651 int32
	_ = v651
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v790 int32
	_ = v790
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v884 int64
	_ = v884
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v917 int32
	_ = v917
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v935 int32
	_ = v935
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v980 int32
	_ = v980
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1053 int32
	_ = v1053
	var v1056 int32
	_ = v1056
	var v1066 int32
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1105 int32
	_ = v1105
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1123 int32
	_ = v1123
	var v1126 int32
	_ = v1126
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1132 int32
	_ = v1132
	var v1133 int64
	_ = v1133
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1147 int32
	_ = v1147
	var v1157 int32
	_ = v1157
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1194 int32
	_ = v1194
	var v1201 int32
	_ = v1201
	var v1219 int32
	_ = v1219
	var v1220 int32
	_ = v1220
	var v1227 int32
	_ = v1227
	var v1246 int32
	_ = v1246
	var v1267 int32
	_ = v1267
	var v1268 int32
	_ = v1268
	var v1270 int32
	_ = v1270
	var v1274 int32
	_ = v1274
	var v1275 int32
	_ = v1275
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1287 int32
	_ = v1287
	var v1288 int32
	_ = v1288
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1297 int64
	_ = v1297
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1309 int32
	_ = v1309
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1320 int64
	_ = v1320
	var v1325 int32
	_ = v1325
	var v1342 int32
	_ = v1342
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1368 int32
	_ = v1368
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1377 int32
	_ = v1377
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1383 int32
	_ = v1383
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1400 int32
	_ = v1400
	var v1401 int32
	_ = v1401
	var v1412 int32
	_ = v1412
	var v1414 int32
	_ = v1414
	var v1416 int32
	_ = v1416
	var v1426 int32
	_ = v1426
	var v1430 int32
	_ = v1430
	var v1434 int32
	_ = v1434
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1448 int32
	_ = v1448
	var v1457 int32
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1465 int32
	_ = v1465
	var v1467 int32
	_ = v1467
	var v1468 int32
	_ = v1468
	var v1470 int32
	_ = v1470
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1478 int32
	_ = v1478
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1483 int32
	_ = v1483
	var v1487 int32
	_ = v1487
	var v1489 int32
	_ = v1489
	var v1492 int32
	_ = v1492
	var v1506 int32
	_ = v1506
	var v1524 int32
	_ = v1524
	var v1528 int32
	_ = v1528
	var v1557 int32
	_ = v1557
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1562 int32
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1567 int32
	_ = v1567
	var v1568 int32
	_ = v1568
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1586 int32
	_ = v1586
	var v1587 int32
	_ = v1587
	var v1595 int32
	_ = v1595
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1620 int32
	_ = v1620
	var v1642 int32
	_ = v1642
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1657 int32
	_ = v1657
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1688 int32
	_ = v1688
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1692 int32
	_ = v1692
	var v1695 int32
	_ = v1695
	var v1696 int32
	_ = v1696
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1707 int32
	_ = v1707
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1727 int32
	_ = v1727
	var v1729 int32
	_ = v1729
	var v1731 int32
	_ = v1731
	var v1733 int32
	_ = v1733
	var v1735 int32
	_ = v1735
	var v1738 int32
	_ = v1738
	var v1746 int32
	_ = v1746
	v21 = m.G0
	v23 = v21 - int32(656)
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 636, 4))) = int32(16782440)
	v27 = int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 624, 4)))
	if v28 == v27 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v23 + int32(656)
	return v1746
L2:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = int32(8782262)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v31
	F_my_error(m, int32(1347), int32(0), v23)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4)))
	if v43 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v1746 = v27
	goto L1
L7:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 652, 4)))
	if v44 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4)))
	if v66 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 264, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v50 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	goto L12
L12:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v62 = F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj(m, v60, l2, int32(128))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L5
	} else {
		goto L21
	}
L13:
	;
	goto L20
L14:
	;
	v51 = v49
	v52 = v50
	goto L17
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 504, 8))) = int64(1099511627775)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v56 != 0 {
		v51 = v55
		v52 = v56
		goto L17
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	goto L18
L20:
	;
	goto L12
L21:
	;
	v1746 = int32(0)
	goto L1
L22:
	;
	if v65 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
	if v69 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 4))) = v74
	F_my_error(m, int32(1176), int32(0), v23-int32(-64))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v1746 = int32(1)
	goto L1
L26:
	;
	v85 = v65
	goto L28
L27:
	;
	v85 = l2
	goto L28
L28:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 276, 4)))
	if v86 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v91 = v86
	goto L32
L30:
	;
	goto L31
L31:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v176 = int32(0)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v177 == int32(5) {
		v203 = v176
		goto L41
	} else {
		goto L42
	}
L32:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 388, 8)))
	v111 = int64(32)
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 8)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 108, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v108, base.I32_wrap_i64(v109), base.I32_wrap_i64(int64(base.Ui64(v109)>>(uint(v111)%64))), base.I32_wrap_i64(v114), base.I32_wrap_i64(int64(base.Ui64(v114)>>(uint(v111)%64))), int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L5
	} else {
		goto L35
	}
L33:
	;
	goto L31
L34:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 276, 4)))
	if v154 != 0 {
		v91 = v154
		goto L32
	} else {
		goto L40
	}
L35:
	;
	if v122 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 380, 8)))
	v128 = int64(32)
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 8)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 108, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	v139 = m.T0[v138].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v125, base.I32_wrap_i64(v126), base.I32_wrap_i64(int64(base.Ui64(v126)>>(uint(v128)%64))), base.I32_wrap_i64(v131), base.I32_wrap_i64(int64(base.Ui64(v131)>>(uint(v128)%64))), int32(0))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L5
	} else {
		goto L37
	}
L37:
	;
	if v139 != 0 {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 380, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = v141
	F_my_error(m, int32(1462), int32(0), v23+int32(48))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L5
	} else {
		goto L39
	}
L39:
	;
	v1746 = int32(1)
	goto L1
L40:
	;
	goto L33
L41:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 396, 4)))
	if v204 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 12, 4)))
	if v181 == int32(3) {
		v203 = v176
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4)))
	if v184 == v185 {
		v203 = v176
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v188 = v23 + int32(636)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4))) = v189
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4))) = v191
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 12, 4))) = v193
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v195
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v197
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v199
	goto L45
L45:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v203 = v201
	goto L41
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 396, 4))) = l2 + int32(632)
	goto L48
L47:
	;
	goto L48
L48:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 464, 8))) = int64(1)
	v212, v212__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l2, int32(404), v212, v212__h)
	v215 = int32(1)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 748, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v221 = F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook(m, v216, l2, v217, int32(18631552), int32(16), int32(18547160))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L5
	} else {
		goto L50
	}
L49:
	;
	if v203 != 0 {
		goto L401
	} else {
		goto L402
	}
L50:
	;
	if v221 != 0 {
		v1707 = v215
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v224 = l2 + int32(404)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 336, 4)))
	if v225 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1292, 4))) = int32(1)
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 396, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 332, 8))) = v230
	goto L54
L53:
	;
	goto L54
L54:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	if v232 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 1788, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v238
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1447), v237, v23+int32(32))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L5
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 412, 4)))
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))))
	if v273 != 0 {
		goto L64
	} else {
		goto L65
	}
L58:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	goto L62
L59:
	;
	goto L57
L60:
	;
	v266 = F_strlen(m, v260)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4))) = v266
	goto L59
L62:
	;
	goto L63
L63:
	;
	v257 = v249 + int32(1041)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 8, 4))) = v257
	v260 = v249 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))) = v260
	v262 = F_strlen(m, v257)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 12, 4))) = v262
	goto L60
L64:
	;
	v280 = m.G0
	v282 = v280 - int32(48)
	m.G0 = v282
	goto L67
L65:
	;
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 424, 8)))
	if base.Ui64(int64(1)) < base.Ui64(v274) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18561520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 412, 8))) = v278
	goto L64
L67:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v286 = F_alloc_root(m, v284, int32(12))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v286 != 0 {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	m.ExcPending = 0
	m.G0 = v282
	F__ZSt9terminatev(m)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L5
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = int32(16844116)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4))) = v296
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = int32(16844736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 8, 4))) = v298
	goto L74
L73:
	;
	goto L74
L74:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 708, 4)))
	if v303 != 0 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	m.G0 = v282 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 704, 4))) = v286
	if l3 != 0 {
		goto L87
	} else {
		goto L88
	}
L76:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
	v328 = v324 << (uint(int32(7)) % 32) & int32(1024)
	v329 = F_resolve_charset(m, v303, v321, v286+int32(4), v328)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L5
	} else {
		goto L82
	}
L77:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 716, 4)))
	if v304 != 0 {
		goto L76
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 2396, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4))) = v309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v308
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(1599), v307, v282)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L5
	} else {
		goto L81
	}
L80:
	;
	goto L79
L81:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 8, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4))) = v317
	goto L75
L82:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 716, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v336 = F_resolve_collation(m, v331, v333, v286+int32(8), v328)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L5
	} else {
		goto L83
	}
L83:
	;
	if (v329|v336)&int32(255) == int32(0) {
		goto L75
	} else {
		goto L84
	}
L84:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 708, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 716, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 44, 4))) = v346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 40, 4))) = v345
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 36, 4))) = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 32, 4))) = v343
	F__Z17sql_print_warningPKcz(m, int32(8862267), v282+int32(32))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L5
	} else {
		goto L85
	}
L85:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 2400, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 20, 4))) = v360
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 16, 4))) = v359
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(1600), v358, v282+int32(16))
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L5
	} else {
		goto L86
	}
L86:
	;
	goto L75
L87:
	;
	v377 = int32(0)
	if v203 == v377 {
		v1746 = v377
		goto L1
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v394 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 1))) = uint8(v394)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 616, 4))) = int32(2)
	base.Simd_p_fx320(m, l2)
	goto L92
L90:
	;
	v381 = v23 + int32(636)
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = v382
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v384
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4))) = v386
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v388
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v390
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v392
	goto L91
L91:
	;
	v1746 = v377
	goto L1
L92:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v404 = F_alloc_root(m, v402, int32(4808))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v404 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L5
	} else {
		goto L96
	}
L95:
	;
	goto L93
L96:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L97:
	;
	v414 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v414
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4))) = v414
	v1707 = v215
	goto L49
L98:
	;
	goto L99
L99:
	;
	v418 = F__ZN3LEXC2Ev(m, v404)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L5
	} else {
		goto L100
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4800, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(16829072)
	v424 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4804, 4))) = v424
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4792, 4))) = v424
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4796, 4))) = v418 + int32(4792)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v418
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4))) = v418
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 428, 4))) = int32(202)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 424, 4))) = v23 + int32(432)
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 448, 4)))
	if v438 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 340, 8))) = int64(0)
	v450 = v23 + int32(348)
	v451, v451__h = 0x0, 0x0
	v452 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 48, 4))) = v452
	base.Simd_p_v128_store(m, v450, int32(32), v451, v451__h)
	base.Simd_p_v128_store(m, v450, int32(16), v451, v451__h)
	base.Simd_p_v128_store(m, v450, v452, v451, v451__h)
	goto L106
L102:
	;
	v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 448, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 416, 8))) = v439
	goto L101
L103:
	;
	goto L104
L104:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZNK8Sql_path11lex_cstringEP11st_mem_root(m, v23+int32(416), int32(27403704), v444)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L5
	} else {
		goto L105
	}
L105:
	;
	goto L101
L106:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 400, 8))) = int64(12884901889)
	v464 = v23 + int32(340)
	goto L113
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v175
	v1683 = int32(0)
	v1684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 652, 4)))
	if v1684 == v1683 {
		goto L390
	} else {
		goto L391
	}
L108:
	;
	v1617 = v418 + int32(120)
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1618)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 0, 4))) = v1620
	if v1620 != 0 {
		goto L384
	} else {
		goto L385
	}
L109:
	;
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	if v1567 != 0 {
		goto L108
	} else {
		goto L373
	}
L110:
	;
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	F__Z7lex_endP3LEX(m, v1557)
	mBase = m.M
	v1559 = m.ExcPending
	if v1559 != 0 {
		goto L5
	} else {
		goto L368
	}
L111:
	;
	F__ZN20Sql_path_instant_setD2Ev(m, v500)
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L5
	} else {
		goto L146
	}
L112:
	;
	v569 = v505
	goto L111
L113:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 356, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 360, 4)))
	v469 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v23+int32(224), l0, v467, v468)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if v523 != 0 {
		v569 = int32(1)
		goto L111
	} else {
		goto L145
	}
L115:
	;
	v559 = int32(m.ExcTag)
	v560 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	F__ZN10Yacc_stateD2Ev(m, v464)
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L5
	} else {
		goto L144
	}
L116:
	;
	if v469 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	F__ZN10Yacc_stateD2Ev(m, v464)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L115
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v480 = F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb(m, l0, l2+int32(380), v23+int32(424), int32(1), v23+int32(415))
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L115
	} else {
		goto L121
	}
L120:
	;
	goto L110
L121:
	;
	if v480 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	F__ZN10Yacc_stateD2Ev(m, v464)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L115
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	F__Z9lex_startP3THD(m, l0)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L115
	} else {
		goto L126
	}
L125:
	;
	v1707 = v215
	goto L49
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 2360, 4))) = v175
	v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v487<<(uint(int64(26))%64)&int64(34359738368) | v487&int64(-4296016399)
	goto L127
L127:
	;
	v500 = F__ZN20Sql_path_instant_setC2EP3THDRK25st_mysql_const_lex_string(m, v23+int32(88), l0, v23+int32(416))
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L114
L129:
	;
	v539 = int32(m.ExcTag)
	v540 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v543 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	if v543&int64(34359738880) != int64(0) {
		goto L141
	} else {
		goto L142
	}
L130:
	;
	goto L131
L131:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 704, 4)))
	v505 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, l0, v23+int32(224), v504)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	goto L128
L133:
	;
	v528 = int32(m.ExcTag)
	v529 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	F__ZN20Sql_path_instant_setD2Ev(m, v500)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L129
	} else {
		goto L140
	}
L134:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	F__ZN3LEX23resolve_optimizer_hintsEv(m, v507)
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	switch v510 - int32(13) {
	case 0, 11:
		goto L137
	default:
		goto L136
	}
L136:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 415, 1))))
	if v515 != int32(1) {
		goto L112
	} else {
		goto L138
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4, 4))) = v510
	goto L136
L138:
	;
	v518 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 424, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 8))) = v518
	v523 = F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m, l0, v23+int32(80), int32(1))
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L133
	} else {
		goto L139
	}
L139:
	;
	goto L132
L140:
	;
	{
		m.ExcTag = uint32(v528)
		m.ExcVals[0] = uint64(v529)
		m.ExcPending = 1
	}
	goto L129
L141:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v543 & int64(-34359738881)
	goto L143
L142:
	;
	goto L143
L143:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v487
	{
		m.ExcTag = uint32(v539)
		m.ExcVals[0] = uint64(v540)
		m.ExcPending = 1
	}
	goto L115
L144:
	;
	{
		m.ExcTag = uint32(v559)
		m.ExcVals[0] = uint64(v560)
		m.ExcPending = 1
	}
	goto L5
L145:
	;
	goto L112
L146:
	;
	v572 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	if v572&int64(34359738880) != int64(0) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v572 & int64(-34359738881)
	goto L149
L148:
	;
	goto L149
L149:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v487
	F__ZN10Yacc_stateD2Ev(m, v464)
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L5
	} else {
		goto L150
	}
L150:
	;
	if v569 != 0 {
		goto L110
	} else {
		goto L151
	}
L151:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 8, 4)))
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 652, 4)))
	if v584 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v587 = m.G0
	v589 = v587 + int32(-64)
	m.G0 = v589
	v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1872, 1))))
	if v591&int32(1) == int32(0) {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	goto L154
L154:
	;
	goto L183
L155:
	;
	m.G0 = v589 - int32(-64)
	goto L154
L156:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10348, 4)))
	if v596 != 0 {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v597 == int32(0) {
		goto L155
	} else {
		goto L158
	}
L158:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 36, 4)))
	if v600 != 0 {
		goto L155
	} else {
		goto L159
	}
L159:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 308, 4))) = v602
	v604 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 536, 8)))
	v605 = int32(488)
	v606, v606__h = base.Simd_p_v128_load_rng(m, l2, v605, int32(488), int32(48))
	v607 = int32(504)
	v608, v608__h = base.Simd_p_v128_load_nc(m, l2, v607)
	v609 = int32(520)
	v610, v610__h = base.Simd_p_v128_load_nc(m, l2, v609)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4))) = v601
	base.Simd_p_v128_store(m, l2, v609, v610, v610__h)
	base.Simd_p_v128_store(m, l2, v607, v608, v608__h)
	base.Simd_p_v128_store(m, l2, v605, v606, v606__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 536, 8))) = v604
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 56, 8))) = v604
	base.Simd_p_v128_store(m, v589, int32(40), v610, v610__h)
	base.Simd_p_v128_store(m, v589, int32(24), v608, v608__h)
	base.Simd_p_v128_store(m, v589, int32(8), v606, v606__h)
	v626 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1872, 1))))
	if v626&int32(1) == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	goto L155
L161:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10348, 4)))
	if v631 != 0 {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v632 == int32(0) {
		goto L160
	} else {
		goto L163
	}
L163:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 36, 4)))
	if v635 != 0 {
		goto L160
	} else {
		goto L164
	}
L164:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4))) = l0 + int32(5440)
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 16, 4)))
	if v641 != 0 {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 4)))
	v644 = v642
	goto L167
L166:
	;
	v644 = int32(0)
	goto L167
L167:
	;
	if v583 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4))) = v636
	goto L160
L169:
	;
	if v583 == v644 {
		goto L168
	} else {
		goto L170
	}
L170:
	;
	v651 = v583
	goto L171
L171:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 180, 4)))
	if v668 != 0 {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	goto L168
L173:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 4, 4)))
	if v681 == int32(0) {
		goto L168
	} else {
		goto L181
	}
L174:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 244, 4)))
	if v669 == int32(0) {
		goto L173
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 64, 4)))
	if v672 != 0 {
		goto L173
	} else {
		goto L178
	}
L177:
	;
	goto L176
L178:
	;
	v673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 504, 1))))
	if v673&int32(1) != 0 {
		goto L173
	} else {
		goto L179
	}
L179:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v676 == int32(0) {
		goto L168
	} else {
		goto L180
	}
L180:
	;
	v679 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 32, 1))) = uint8(v679)
	goto L168
L181:
	;
	if v681 != v644 {
		v651 = v681
		goto L171
	} else {
		goto L182
	}
L182:
	;
	goto L172
L183:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v771 = F_alloc_root(m, v769, int32(12))
	mBase = m.M
	v772 = m.ExcPending
	if v772 != 0 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	if v771 != 0 {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v778 = m.ExcPending
	if v778 != 0 {
		goto L5
	} else {
		goto L187
	}
L186:
	;
	goto L184
L187:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 4))) = int32(18586424)
	v781 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 8, 4))) = v781
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 4, 4))) = v771
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 264, 4))) = v771
	if v583 != 0 {
		goto L191
	} else {
		goto L192
	}
L189:
	;
	goto L190
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 264, 4))) = int32(0)
	goto L110
L191:
	;
	v790 = v583
	goto L194
L192:
	;
	v862 = v781
	v865 = v569
	goto L193
L193:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 108, 4)))
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 108, 4))) = v878 | v879&int32(4194303)
	v884 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 456, 8)))
	if v884 == int64(9) {
		v1053 = v865
		v1056 = v781
		goto L211
	} else {
		goto L212
	}
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 276, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 268, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 616, 4))) = int32(2)
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 652, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 512, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 652, 4))) = v811
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 264, 4)))
	goto L196
L195:
	;
	v847 = int32(4)
	v848 = v790 + v847
	v850 = l2 + v847
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v851 != 0 {
		goto L208
	} else {
		goto L209
	}
L196:
	;
	v816 = m.G1
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(372))), 0, 4)))
	goto L199
L197:
	;
	if v821 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L198:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L5
	} else {
		goto L201
	}
L199:
	;
	v821 = F_thd_alloc(m, v819, int32(8))
	mBase = m.M
	v822 = m.ExcPending
	if v822 != 0 {
		goto L198
	} else {
		goto L200
	}
L200:
	;
	goto L197
L201:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L202:
	;
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 4, 4)))
	if v846 != 0 {
		v790 = v846
		goto L194
	} else {
		goto L206
	}
L203:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 4))) = int32(0)
	goto L202
L204:
	;
	goto L205
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 4, 4))) = v790
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 0, 4))) = int32(18586424)
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 4))) = v821
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 4, 4)))
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 4, 4))) = v840
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 8, 4))) = v842 + int32(1)
	goto L202
L206:
	;
	goto L195
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 8, 4))) = v850
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 0, 4))) = v583
	v862 = v790
	v865 = v848
	goto L193
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 4))) = v851
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 8, 4))) = v848
	goto L207
L209:
	;
	goto L210
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 12, 4))) = v848
	goto L207
L211:
	;
	v1066 = int32(0)
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4, 4)))
	switch v1068 - int32(1) {
	case 0, 4, 5, 29, 39, 40:
		goto L259
	case 1, 2, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 33, 34, 35, 36, 37, 38, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69:
		v1077 = v1066
		goto L256
	case 3, 71:
		goto L258
	case 6, 70:
		goto L257
	case 31:
		goto L261
	default:
		goto L260
	}
L212:
	;
	v887 = int32(0)
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 0, 4)))
	if v890 != 0 {
		v923 = v887
		goto L214
	} else {
		goto L215
	}
L213:
	;
	if v923 == int32(0) {
		v1053 = v865
		v1056 = v781
		goto L211
	} else {
		goto L234
	}
L214:
	;
	goto L213
L215:
	;
	v891 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 40, 1))))
	if v891&int32(2) != 0 {
		v923 = v887
		goto L214
	} else {
		goto L216
	}
L216:
	;
	v894 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 32, 1))))
	if v894&int32(1) != 0 {
		v923 = v887
		goto L214
	} else {
		goto L217
	}
L217:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 332, 4)))
	if v897 != 0 {
		v923 = v887
		goto L214
	} else {
		goto L218
	}
L218:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 108, 4)))
	if v898 != 0 {
		v923 = v887
		goto L214
	} else {
		goto L219
	}
L219:
	;
	v899 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 496, 1))))
	if v899&int32(8) != 0 {
		v923 = v887
		goto L214
	} else {
		goto L220
	}
L220:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 320, 4)))
	if v902 == int32(0) {
		v923 = v887
		goto L214
	} else {
		goto L221
	}
L221:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 436, 4)))
	if v905 != 0 {
		v923 = v887
		goto L214
	} else {
		goto L222
	}
L222:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 440, 4)))
	if v906 != 0 {
		v923 = v887
		goto L214
	} else {
		goto L223
	}
L223:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 12, 4)))
	if v907 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v908 = v907
	goto L227
L225:
	;
	goto L226
L226:
	;
	v923 = int32(1)
	goto L214
L227:
	;
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 1408, 4)))
	if v911 != 0 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	goto L226
L229:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 112, 4)))
	v913 = int32(2)
	if base.Ui32(v913) < base.Ui32(v912-v913) {
		v923 = v887
		goto L214
	} else {
		goto L232
	}
L230:
	;
	goto L231
L231:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 0, 4)))
	if v917 != 0 {
		v908 = v917
		goto L227
	} else {
		goto L233
	}
L232:
	;
	goto L231
L233:
	;
	goto L228
L234:
	;
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 324, 4)))
	v929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1288, 1))))
	if v929 != 0 {
		goto L237
	} else {
		goto L238
	}
L235:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4, 4))) = v1033
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4080, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4080, 4))) = v1035
	v1037 = int32(1)
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
	if v1038 == int32(0) {
		v1053 = v928
		v1056 = v1037
		goto L211
	} else {
		goto L254
	}
L236:
	;
	v980 = v928
	goto L245
L237:
	;
	if v928 == int32(0) {
		goto L235
	} else {
		goto L240
	}
L238:
	;
	goto L239
L239:
	;
	if v928 == int32(0) {
		goto L235
	} else {
		goto L244
	}
L240:
	;
	v935 = v928
	goto L241
L241:
	;
	v952 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 1288, 1))) = uint8(v952)
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 0, 4)))
	if v954 != 0 {
		v935 = v954
		goto L241
	} else {
		goto L243
	}
L242:
	;
	goto L236
L243:
	;
	goto L242
L244:
	;
	goto L236
L245:
	;
	v997 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 665, 1))))
	if v997 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	goto L235
L247:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 556, 4))) = v1000
	goto L249
L248:
	;
	goto L249
L249:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 24, 4)))
	if v1002 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 0, 4)))
	if v1012 != 0 {
		v980 = v1012
		goto L245
	} else {
		goto L253
	}
L251:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 564, 4)))
	if v1005&int32(8) != 0 {
		goto L250
	} else {
		goto L252
	}
L252:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 756, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 756, 4))) = v1008
	v1010 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 578, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 578, 1))) = uint8(v1010)
	goto L250
L253:
	;
	goto L246
L254:
	;
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 528, 4)))
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 528, 4))) = v1041 + v1043
	v1053 = v928
	v1056 = v1037
	goto L211
L255:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 652, 4)))
	if v1109 != 0 {
		goto L107
	} else {
		goto L280
	}
L256:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4080, 4)))
	switch v1078 - int32(1) {
	case 0:
		goto L264
	case 1:
		goto L265
	default:
		v1085 = v1077
		goto L263
	}
L257:
	;
	v1077 = int32(4)
	goto L256
L258:
	;
	v1077 = int32(2)
	goto L256
L259:
	;
	v1077 = int32(1)
	goto L256
L260:
	;
	if v1068 != int32(147) {
		v1077 = v1066
		goto L256
	} else {
		goto L262
	}
L261:
	;
	v1077 = int32(7)
	goto L256
L262:
	;
	goto L259
L263:
	;
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4732, 4)))
	if v1086 == int32(0) {
		v1095 = v1085
		goto L266
	} else {
		goto L267
	}
L264:
	;
	v1085 = v1077 | int32(4)
	goto L263
L265:
	;
	v1085 = v1077 | int32(2)
	goto L263
L266:
	;
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1096)), 324, 4)))
	if v1097 != 0 {
		goto L271
	} else {
		goto L272
	}
L267:
	;
	switch v1068 - int32(4) {
	case 0, 3:
		goto L268
	case 1, 2:
		v1095 = v1085
		goto L266
	default:
		goto L269
	}
L268:
	;
	v1095 = v1085 | int32(1)
	goto L266
L269:
	;
	if v1068 != int32(40) {
		v1095 = v1085
		goto L266
	} else {
		goto L270
	}
L270:
	;
	goto L268
L271:
	;
	v1098 = v1097
	goto L274
L272:
	;
	goto L273
L273:
	;
	goto L255
L274:
	;
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 556, 4)))
	if int32(7) <= v1101 {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	goto L273
L276:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 732, 1))) = uint8(v1095)
	goto L278
L277:
	;
	goto L278
L278:
	;
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 0, 4)))
	if v1105 != 0 {
		v1098 = v1105
		goto L274
	} else {
		goto L279
	}
L279:
	;
	goto L275
L280:
	;
	v1110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4161, 1))))
	v1111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4161, 1))))
	v1114 = v1110 | v1111 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4161, 1))) = uint8(v1114)
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4058, 4)))
	if v1117&int32(2048) != 0 {
		goto L281
	} else {
		goto L282
	}
L281:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4058, 4)))
	v1123 = v1120 & int32(2048)
	goto L283
L282:
	;
	v1123 = int32(0)
	goto L283
L283:
	;
	v1126 = v1123 | v1117&int32(-2049)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4058, 4))) = v1126
	v1128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v1129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128)), 32, 1))))
	if v1129&int32(64) != 0 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 132, 4)))
	v1133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 32, 8))) = v1133 | int64(64)
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4058, 4)))
	v1139 = v1137
	goto L286
L285:
	;
	v1139 = v1126
	goto L286
L286:
	;
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4058, 4))) = v1139 | v1140&int32(262144)
	if v583 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 2324, 4)))
	if v1194 == int32(0) {
		goto L293
	} else {
		goto L294
	}
L288:
	;
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 4, 4)))
	if v583 == v1147 {
		goto L287
	} else {
		goto L289
	}
L289:
	;
	v1157 = v583
	goto L290
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 308, 4))) = int32(0)
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 4, 4)))
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 4, 4)))
	if v1171 != v1172 {
		v1157 = v1171
		goto L290
	} else {
		goto L292
	}
L291:
	;
	goto L287
L292:
	;
	goto L291
L293:
	;
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 8, 4)))
	v1268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 1480, 1))))
	v1270 = v1268 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 1480, 1))) = uint8(v1270)
	if v1056 == int32(0) {
		goto L302
	} else {
		goto L303
	}
L294:
	;
	v1201 = v1194
	goto L295
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1201)), 84, 4))) = int32(0)
	v1219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1201)), 16, 4)))
	if v1219 != 0 {
		v1201 = v1219
		goto L295
	} else {
		goto L297
	}
L296:
	;
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 2324, 4)))
	if v1220 == int32(0) {
		goto L293
	} else {
		goto L298
	}
L297:
	;
	goto L296
L298:
	;
	v1227 = v1220
	goto L299
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1227)), 72, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1227)), 68, 4))) = int32(11707)
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1227)), 16, 4)))
	if v1246 != 0 {
		v1227 = v1246
		goto L299
	} else {
		goto L301
	}
L300:
	;
	goto L293
L301:
	;
	goto L300
L302:
	;
	v1524 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))) = uint8(v1524)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 24, 4))) = int32(5)
	v1528 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 480, 1))) = uint8(v1528)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 576, 1))) = uint8(v1528)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4))) = v418 + int32(120)
	goto L108
L303:
	;
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1274)), 8, 4)))
	if v1275 == v175+int32(120) {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	switch v1280 {
	case 0, 1, 4, 5, 6, 7, 30, 40, 41, 71, 72:
		v1282 = int32(1)
		goto L307
	default:
		goto L308
	}
L305:
	;
	goto L306
L306:
	;
	v1287 = int32(1)
	v1288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	switch v1288 - int32(13) {
	case 0, 11:
		v1294 = v1287
		goto L311
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto L312
	default:
		goto L313
	}
L307:
	;
	if v1282 == int32(0) {
		goto L302
	} else {
		goto L309
	}
L308:
	;
	v1282 = int32(0)
	goto L307
L309:
	;
	goto L306
L310:
	;
	if v1294 != 0 {
		goto L302
	} else {
		goto L315
	}
L311:
	;
	goto L310
L312:
	;
	v1294 = int32(0)
	goto L311
L313:
	;
	if v1288 == int32(99) {
		v1294 = v1287
		goto L311
	} else {
		goto L314
	}
L314:
	;
	goto L312
L315:
	;
	v1295 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))) = uint8(v1295)
	v1297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 440, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 576, 1))) = uint8(base.B2i32(v1297 != int64(0)))
	v1301 = int32(0)
	v1302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 8, 4)))
	if v1303 != v175+int32(120) {
		v1317 = v1301
		goto L316
	} else {
		goto L317
	}
L316:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 260, 4))) = v1053
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 480, 1))) = uint8(v1317)
	if v1053 != 0 {
		goto L322
	} else {
		goto L323
	}
L317:
	;
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	switch v1309 - int32(4) {
	case 0, 1, 2, 3, 26, 36, 37, 67, 68:
		v1313 = int32(1)
		goto L319
	default:
		goto L320
	}
L318:
	;
	if v1313 == int32(0) {
		v1317 = v1301
		goto L316
	} else {
		goto L321
	}
L319:
	;
	goto L318
L320:
	;
	v1313 = int32(0)
	goto L319
L321:
	;
	v1316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 472, 1))))
	v1317 = v1316
	goto L316
L322:
	;
	v1320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 520, 8)))
	v1325 = v1053
	goto L325
L323:
	;
	goto L324
L324:
	;
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v1364 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 76, 1))) = uint8(v1364)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 48, 4))) = v1053
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 52, 4))) = v1053
	v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 44, 4))) = v1364
	v1371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1371)), 512, 4)))
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1371)), 512, 4))) = v1372 + v1374
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 348, 4))) = v1377
	v1379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 8, 4)))
	v1381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 12, 4)))
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 0, 4)))
	if v1382 != 0 {
		goto L329
	} else {
		goto L330
	}
L325:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 512, 8))) = v1320
	v1342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 0, 4)))
	if v1342 != 0 {
		v1325 = v1342
		goto L325
	} else {
		goto L327
	}
L326:
	;
	goto L324
L327:
	;
	goto L326
L328:
	;
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 396, 4)))
	if v1389 != 0 {
		goto L109
	} else {
		goto L334
	}
L329:
	;
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1382)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v1383-int32(1)) {
		goto L328
	} else {
		goto L332
	}
L330:
	;
	goto L331
L331:
	;
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 152, 4)))
	if v1388 != 0 {
		goto L109
	} else {
		goto L333
	}
L332:
	;
	goto L109
L333:
	;
	goto L328
L334:
	;
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 400, 4)))
	if v1391 != 0 {
		goto L335
	} else {
		goto L336
	}
L335:
	;
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4))) = v1391
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 404, 4))) = v1394
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 396, 4)))
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 396, 4))) = v1396 + v1397
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v1401 = v1400
	goto L337
L336:
	;
	v1401 = v1390
	goto L337
L337:
	;
	v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 400, 4)))
	if v1412 != 0 {
		goto L339
	} else {
		goto L340
	}
L338:
	;
	goto L108
L339:
	;
	v1414 = v1401 + int32(696)
	v1416 = v1412
	goto L342
L340:
	;
	goto L341
L341:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 404, 4))) = v1401 + int32(400)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 396, 8))) = int64(0)
	goto L338
L342:
	;
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 56, 4)))
	if v1426 == int32(18586424) {
		goto L344
	} else {
		goto L345
	}
L343:
	;
	goto L341
L344:
	;
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 0, 4)))
	if v1506 != 0 {
		v1416 = v1506
		goto L342
	} else {
		goto L367
	}
L345:
	;
	v1430 = v1416 + int32(56)
	v1434 = v1414
	v1440 = v1426
	goto L346
L346:
	;
	v1442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 4)))
	v1443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1442)), 4, 4)))
	if v1443 == int32(0) {
		goto L344
	} else {
		goto L348
	}
L347:
	;
	goto L344
L348:
	;
	v1448 = v1430
	goto L350
L349:
	;
	if v1492 != int32(18586424) {
		v1434 = v1489
		v1440 = v1492
		goto L346
	} else {
		goto L366
	}
L350:
	;
	v1457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 4)))
	v1458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1457)), 4, 4)))
	if v1458 == int32(0) {
		goto L352
	} else {
		goto L353
	}
L351:
	;
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1442)), 0, 4)))
	v1463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 704, 4)))
	v1465 = v1463 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 704, 4))) = v1465
	if v1465 != 0 {
		goto L357
	} else {
		goto L358
	}
L352:
	;
	v1489 = v1442
	v1492 = v1440
	goto L349
L353:
	;
	goto L354
L354:
	;
	if v1443 != v1458 {
		v1448 = v1457
		goto L350
	} else {
		goto L355
	}
L355:
	;
	goto L351
L356:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 4))) = v1462
	v1474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 4)))
	v1475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1474)), 0, 4)))
	v1476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 64, 4)))
	v1478 = v1476 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 64, 4))) = v1478
	if v1478 != 0 {
		goto L362
	} else {
		goto L363
	}
L357:
	;
	v1467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 700, 4)))
	v1468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 4)))
	if v1467 != v1468 {
		goto L356
	} else {
		goto L360
	}
L358:
	;
	v1470 = v1414
	goto L359
L359:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 700, 4))) = v1470
	goto L356
L360:
	;
	v1470 = v1434
	goto L359
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 4))) = v1475
	v1487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1430)), 0, 4)))
	v1489 = v1434
	v1492 = v1487
	goto L349
L362:
	;
	v1480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 60, 4)))
	v1481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 4)))
	if v1480 != v1481 {
		goto L361
	} else {
		goto L365
	}
L363:
	;
	v1483 = v1430
	goto L364
L364:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 60, 4))) = v1483
	goto L361
L365:
	;
	v1483 = v1448
	goto L364
L366:
	;
	goto L347
L367:
	;
	goto L343
L368:
	;
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4)))
	if v1560 != 0 {
		goto L369
	} else {
		goto L370
	}
L369:
	;
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1560)), 0, 4)))
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1561)), 4, 4)))
	m.T0[v1562].(func(*base.Module, int32))(m, v1560)
	mBase = m.M
	v1564 = m.ExcPending
	if v1564 != 0 {
		goto L5
	} else {
		goto L372
	}
L370:
	;
	goto L371
L371:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4))) = int32(0)
	v1707 = v215
	goto L49
L372:
	;
	goto L371
L373:
	;
	v1568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4160, 1))))
	if v1568&int32(2) == int32(0) {
		goto L108
	} else {
		goto L374
	}
L374:
	;
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4)))
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 396, 4)))
	if v1574 == int32(0) {
		goto L108
	} else {
		goto L375
	}
L375:
	;
	if v1382 != 0 {
		goto L377
	} else {
		goto L378
	}
L376:
	;
	v1583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v1584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1583)), 0, 4)))
	v1585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1584)), 3704, 4)))
	v1586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v1587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v1587
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v1586
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(1926), v1585, v23+int32(16))
	mBase = m.M
	v1595 = m.ExcPending
	if v1595 != 0 {
		goto L5
	} else {
		goto L382
	}
L377:
	;
	v1577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1382)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v1577-int32(1)) {
		goto L376
	} else {
		goto L380
	}
L378:
	;
	goto L379
L379:
	;
	v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 152, 4)))
	if v1582 != 0 {
		goto L108
	} else {
		goto L381
	}
L380:
	;
	goto L108
L381:
	;
	goto L376
L382:
	;
	goto L108
L383:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 132, 4))) = v514
	v1642 = v514
	goto L387
L384:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1620)), 4, 4))) = v1617
	goto L386
L385:
	;
	goto L386
L386:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 4, 4))) = v1618 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1618)), 12, 4))) = v1617
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1617)), 8, 4))) = v1618
	goto L383
L387:
	;
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1642)), 16, 4)))
	if v1651 != 0 {
		v1642 = v1651
		goto L387
	} else {
		goto L389
	}
L388:
	;
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1642)), 16, 4))) = v1652
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 20, 4))) = v1642 + int32(16)
	v1657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 2324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 2324, 4))) = v1657
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1657)), 20, 4))) = v175 + int32(2324)
	goto L107
L389:
	;
	goto L388
L390:
	;
	v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 264, 4)))
	v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1688)), 0, 4)))
	v1690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1689)), 4, 4)))
	if v1690 != 0 {
		goto L394
	} else {
		goto L395
	}
L391:
	;
	v1700 = v1683
	goto L392
L392:
	;
	F__Z7lex_endP3LEX(m, v418)
	mBase = m.M
	v1702 = m.ExcPending
	if v1702 != 0 {
		goto L5
	} else {
		goto L400
	}
L393:
	;
	v1700 = int32(0)
	goto L392
L394:
	;
	v1691 = v1689
	v1692 = v1690
	goto L397
L395:
	;
	goto L396
L396:
	;
	goto L393
L397:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1692)), 504, 8))) = int64(1099511627775)
	v1695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1691)), 0, 4)))
	v1696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1695)), 4, 4)))
	if v1696 != 0 {
		v1691 = v1695
		v1692 = v1696
		goto L397
	} else {
		goto L399
	}
L398:
	;
	goto L396
L399:
	;
	goto L398
L400:
	;
	v1707 = v1700
	goto L49
L401:
	;
	v1724 = v23 + int32(636)
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = v1725
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v1727
	v1729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4))) = v1729
	v1731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1731
	v1733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v1733
	v1735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v1735
	goto L404
L402:
	;
	goto L403
L403:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v175
	v1738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3612, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3612, 4))) = v1738 + int32(1)
	v1746 = v1707
	goto L1
L404:
	;
	goto L403
}
func F__Z15print_list_itemP6StringP4ListI4ItemE15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 1))) = uint8(v10)
	v15 = F__ZN6String6appendEPKcm(m, l0, v8+int32(13), int32(1))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v18 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v52 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v52)
	v57 = F__ZN6String6appendEPKcm(m, l0, v8+int32(15), int32(1))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4)))
	m.T0[v22].(func(*base.Module, int32, int32, int32))(m, v18, l0, l2)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v26 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v30 = v26
	v33 = v25
	goto L7
L7:
	;
	v34 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v34)
	v39 = F__ZN6String6appendEPKcm(m, l0, v8+int32(14), int32(1))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	goto L3
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 296, 4)))
	m.T0[v42].(func(*base.Module, int32, int32, int32))(m, v30, l0, l2)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	if v46 != 0 {
		v30 = v46
		v33 = v45
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	m.G0 = v8 + int32(16)
	return
}
