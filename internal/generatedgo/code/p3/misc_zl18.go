package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL18check_collation_dbP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v4 = F__ZL24check_collation_not_nullP7sys_varP3THDP7set_var(m, l2, l1, l2)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v8 != 0 {
			} else {
				v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10124, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v9
			}
		}
		return v4
	}
}
func F__ZL18checkpoint_now_setP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v127 int64
	_ = v127
	var v130 int64
	_ = v130
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v186 int32
	_ = v186
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v13 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return
L2:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v21 == int32(6) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
	v34 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	v35 = F_thd_kill_level(m, l0)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L9
	} else {
		goto L12
	}
L6:
	;
	v24 = int32(8859033)
	goto L8
L7:
	;
	v24 = int32(8859153)
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v24
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(138), int32(8509677), v11)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return
L10:
	;
	goto L1
L11:
	;
	v186 = F___pthread_mutex_lock(m, int32(27404240))
	mBase = m.M
	goto L1
L12:
	;
	if v35 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v32 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v41 = int64(24)
	goto L16
L15:
	;
	v41 = int64(16)
	goto L16
L16:
	;
	v42 = int32(27744040)
	goto L17
L17:
	;
	goto L19
L18:
	;
	goto L11
L19:
	;
	v53 = F___pthread_rwlock_trywrlock(m, v42)
	mBase = m.M
	if v53 != int32(10) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v123 = int32(0)
	v124 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	v127 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v130 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	goto L47
L22:
	;
	goto L20
L23:
	;
	goto L22
L24:
	;
	v58 = int32(-100)
	goto L25
L25:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v60 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v73 = F___pthread_rwlock_trywrlock(m, v42)
	mBase = m.M
	if v73 != int32(10) {
		goto L23
	} else {
		goto L33
	}
L27:
	;
	goto L26
L28:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v63 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v64 = base.AtomicFence(m)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v65 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v68 != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	v69 = base.AtomicFence(m)
	v71 = v58 + int32(2)
	if v71 != 0 {
		v58 = v71
		goto L25
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	goto L34
L34:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v79 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L23
L36:
	;
	v113 = F___pthread_rwlock_trywrlock(m, v42)
	mBase = m.M
	if v113 == int32(10) {
		goto L34
	} else {
		goto L46
	}
L37:
	;
	goto L38
L38:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v89 = base.AtomicRmwCmpxchg32(m, v42, int32(4), v85, v85+int32(1))
	if v85 != v89 {
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v92 = v79 | int32(-2147483648)
	v94 = base.AtomicRmwCmpxchg32(m, v42, int32(0), v79, v92)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v96 = F___timedwait(m, v42, v92)
	mBase = m.M
	goto L41
L40:
	;
	goto L39
L41:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v104 = base.AtomicRmwCmpxchg32(m, v42, int32(4), v100, v100-int32(1))
	if v100 != v104 {
		goto L41
	} else {
		goto L43
	}
L42:
	;
	if v96 == int32(0) {
		goto L36
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	if v96 != int32(27) {
		goto L23
	} else {
		goto L45
	}
L45:
	;
	goto L36
L46:
	;
	goto L35
L47:
	;
	goto L51
L48:
	;
	if base.Ui64(v130&int64(8589934591)+v127) <= base.Ui64(v41+v124) {
		goto L11
	} else {
		goto L63
	}
L50:
	;
	goto L48
L51:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v142 = int32(1)
	v146 = v141 & int32(2147483647)
	if v146 != v142 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v153 != 0 {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	v149 = v141 - v142
	goto L55
L54:
	;
	v149 = int32(0)
	goto L55
L55:
	;
	if v146 != int32(2147483647) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v153 = v149
	goto L58
L57:
	;
	v153 = int32(0)
	goto L58
L58:
	;
	v155 = base.AtomicRmwCmpxchg32(m, v42, int32(0), v141, v153)
	if v155 != v141 {
		goto L51
	} else {
		goto L59
	}
L59:
	;
	goto L52
L60:
	;
	goto L50
L61:
	;
	v157 = int32(0)
	if base.B2i32(v140 == v157)&base.B2i32(v157 <= v141) != 0 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	F___wasilibc_futex_wake_wasix(m, v42, v146)
	mBase = m.M
	goto L60
L63:
	;
	F__Z19log_make_checkpointv(m)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L9
	} else {
		goto L64
	}
L64:
	;
	v173 = F_thd_kill_level(m, l0)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L9
	} else {
		goto L65
	}
L65:
	;
	if v173 == int32(0) {
		goto L17
	} else {
		goto L66
	}
L66:
	;
	goto L18
}
func F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v299 int64
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v362 int32
	_ = v362
	var v371 int32
	_ = v371
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v17 == v5 {
		v326 = v5
		v327 = v5
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 + int32(48)
	return v371
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v127
	F_my_error(m, int32(1180), int32(0), v15+int32(32))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L40
	} else {
		goto L88
	}
L3:
	;
	if l3 == int32(0) {
		v371 = v327
		goto L1
	} else {
		goto L85
	}
L4:
	;
	v25 = v17
	goto L6
L5:
	;
	if l3 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v32 != int32(27468872) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if l1 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v35 != 0 {
		v25 = v35
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	goto L5
L12:
	;
	if l3 != 0 {
		goto L34
	} else {
		goto L35
	}
L13:
	;
	v43 = v17
	v44 = v5
	goto L16
L14:
	;
	goto L15
L15:
	;
	v77 = v17
	v78 = v5
	v80 = v5
	goto L22
L16:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 1))))
	if v50&int32(1) == int32(0) {
		v69 = v44
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v109 = v69
	goto L12
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v71 != 0 {
		v43 = v71
		v44 = v69
		goto L16
	} else {
		goto L21
	}
L19:
	;
	v56 = v44 + int32(1)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v61 = l0 + v58<<(uint(int32(5))%32)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 7572, 4)))
	if v62 == int32(0) {
		v69 = v56
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 7576, 1))))
	v67 = v65 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 7576, 1))) = uint8(v67)
	v69 = v56
	goto L18
L21:
	;
	goto L17
L22:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 1))))
	if v84&int32(1) != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v109 = v100
	goto L12
L24:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v102 != 0 {
		v77 = v102
		v78 = v100
		v80 = v101
		goto L22
	} else {
		goto L33
	}
L25:
	;
	v87 = int32(1)
	v89 = v78 + v87
	if v84&int32(2) != 0 {
		v100 = v89
		v101 = v87
		goto L24
	} else {
		goto L28
	}
L26:
	;
	v92 = v78
	goto L27
L27:
	;
	if base.Ui32(v92) < base.Ui32(int32(2)) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v92 = v89
	goto L27
L29:
	;
	v100 = v92
	v101 = v80
	goto L24
L30:
	;
	goto L31
L31:
	;
	if v80&int32(255) == int32(0) {
		v109 = v92
		goto L12
	} else {
		goto L32
	}
L32:
	;
	v100 = v92
	v101 = v80
	goto L24
L33:
	;
	goto L23
L34:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v115&int32(4) != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v126 = int32(1)
	goto L36
L36:
	;
	v127 = F__Z13binlog_commitP3THDbb(m, l0, l1, v126)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	v123 = base.B2i32(v119 != int32(1))
	goto L39
L38:
	;
	v123 = int32(0)
	goto L39
L39:
	;
	v126 = base.B2i32(base.Ui32(v109) <= base.Ui32(v123))
	goto L36
L40:
	;
	return int32(0)
L41:
	;
	if v127 != 0 {
		goto L2
	} else {
		goto L42
	}
L42:
	;
	goto L5
L43:
	;
	if l3 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L44:
	;
	v150 = v17
	v153 = int32(0)
	goto L47
L45:
	;
	goto L46
L46:
	;
	v181 = int32(0)
	v187 = v17
	v189 = v181
	v190 = v181
	goto L55
L47:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 32, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L40
	} else {
		goto L49
	}
L48:
	;
	v228 = v175
	v229 = v170
	goto L43
L49:
	;
	if v160 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v160
	F_my_error(m, int32(1180), int32(0), v15+int32(16))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L40
	} else {
		goto L53
	}
L51:
	;
	v170 = v153
	goto L52
L52:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3492, 4))) = v171 + int32(1)
	v175 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 1))) = uint8(v175)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8))) = int64(0)
	if v178 != 0 {
		v150 = v178
		v153 = v170
		goto L47
	} else {
		goto L54
	}
L53:
	;
	v170 = int32(1)
	goto L52
L54:
	;
	goto L48
L55:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 32, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L40
	} else {
		goto L57
	}
L56:
	;
	v228 = v216
	v229 = v205
	goto L43
L57:
	;
	if v197 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v197
	F_my_error(m, int32(1180), int32(0), v15)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L40
	} else {
		goto L61
	}
L59:
	;
	v205 = v190
	goto L60
L60:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3492, 4))) = v206 + int32(1)
	if v195 != int32(27468872) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v205 = int32(1)
	goto L60
L62:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 1))))
	v216 = v189 + v212&int32(1)
	goto L64
L63:
	;
	v216 = v189
	goto L64
L64:
	;
	v217 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 1))) = uint8(v217)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 8))) = int64(0)
	if v219 != 0 {
		v187 = v219
		v189 = v216
		v190 = v205
		goto L55
	} else {
		goto L65
	}
L65:
	;
	goto L56
L66:
	;
	v272 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v272)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v272
	if l1 == v272 {
		v326 = v228
		v327 = v229
		goto L3
	} else {
		goto L76
	}
L67:
	;
	if v32 != int32(27468872) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v239 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	goto L66
L70:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v243<<(uint(int32(5))%32))), 7552, 4)))
	goto L71
L71:
	;
	if v247 == int32(0) {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 1227, 1))))
	if v250 != int32(1) {
		goto L69
	} else {
		goto L73
	}
L73:
	;
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 1227, 1))) = uint8(v253)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 224, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(40))), 0, 4)))
	goto L74
L74:
	;
	m.T0[v257].(func(*base.Module, int32, int32))(m, v261+int32(12), v247+int32(448))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L40
	} else {
		goto L75
	}
L75:
	;
	goto L69
L76:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 264, 4)))
	if v279 == int32(0) {
		v326 = v228
		v327 = v229
		goto L3
	} else {
		goto L77
	}
L77:
	;
	if v279 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v326 = v228
	v327 = v229
	goto L3
L79:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405328, 0, 4)))
	if v285 != 0 {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v290 = v279
	goto L81
L81:
	;
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547500, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v299, int64(32))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 8, 4)))
	F__ZN11Query_cache16invalidate_tableEP3THDPhm(m, l0, v303, v304)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L40
	} else {
		goto L83
	}
L82:
	;
	goto L78
L83:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	if v307 != 0 {
		v290 = v307
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	v334 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10467, 1))) = uint8(v334)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 44, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = v334
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 264, 4))) = v334
	F_free_root(m, v336+int32(268), int32(1))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L40
	} else {
		goto L86
	}
L86:
	;
	if base.Ui32(v326) < base.Ui32(int32(2)) {
		v371 = v327
		goto L1
	} else {
		goto L87
	}
L87:
	;
	v350 = int32(27396076)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396076, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396076, 0, 4))) = v352 + int32(1)
	v371 = v327
	goto L1
L88:
	;
	v371 = int32(1)
	goto L1
}
func F__ZL18create_func_concatP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v57 int32
	_ = v57
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(152))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = F__ZN4ItemC2EP3THD(m, v9, v21)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4))) = int32(2)
			v25 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = v25
			v27 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 1))) = uint8(v27)
			v29 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 104, 8))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4))) = v19
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 8))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = v22 + int32(88)
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))))
			v42 = v40 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))) = uint16(v42)
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 70, 2))))
			v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 70, 2))))
			v46 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 2))) = uint16(v46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16535836)
			v52, v52__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v22, int32(132), v52, v52__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 2))) = uint16(v25)
			v57 = v44 | v45
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 2))) = uint16(v57)
		} else {
		}
		return v9
	}
}
func F__ZL18create_func_numberP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int64
	_ = v27
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(128))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v20 = F__ZN4ItemC2EP3THD(m, v8, v19)
			mBase = m.M
			v21 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 1))) = uint8(v21)
			v27 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 8))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 8))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4))) = v20 + int32(88)
			v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))))
			v39 = v37 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))) = uint16(v39)
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(18519836)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 70, 2))) = uint16(v41)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16704588)
		} else {
		}
		return v8
	}
}
func F__ZL18decrypt_decompressP17fil_space_crypt_tjN3st_4spanIhEEjPhS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	if l0 == int32(0) {
		v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
		if l1&int32(16) == int32(0) {
			v40 = int32(8)
			v48 = (v29<<(uint(v40)%32) | int32(base.Ui32(v29&int32(65280))>>(uint(v40)%32))) & int32(65535)
			if v48 == int32(37401) {
				v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					if v54 != 0 {
						return int32(0)
					} else {
						v59 = int32(37)
						return v59
					}
				}
			} else {
				if v48 != int32(34354) {
					return int32(0)
				} else {
					v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						if v54 != 0 {
							return int32(0)
						} else {
							v59 = int32(37)
							return v59
						}
					}
				}
			}
		} else {
			if l1&int32(65760) == int32(0) {
				v40 = int32(8)
				v48 = (v29<<(uint(v40)%32) | int32(base.Ui32(v29&int32(65280))>>(uint(v40)%32))) & int32(65535)
				if v48 == int32(37401) {
					v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						if v54 != 0 {
							return int32(0)
						} else {
							v59 = int32(37)
							return v59
						}
					}
				} else {
					if v48 != int32(34354) {
						return int32(0)
					} else {
						v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							if v54 != 0 {
								return int32(0)
							} else {
								v59 = int32(37)
								return v59
							}
						}
					}
				}
			} else {
				if v29&int32(128) != 0 {
					v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						if v54 != 0 {
							return int32(0)
						} else {
							v59 = int32(37)
							return v59
						}
					}
				} else {
					return int32(0)
				}
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		if v11 != int32(1) {
			if v11 != 0 {
				v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
				if l1&int32(16) == int32(0) {
					v40 = int32(8)
					v48 = (v29<<(uint(v40)%32) | int32(base.Ui32(v29&int32(65280))>>(uint(v40)%32))) & int32(65535)
					if v48 == int32(37401) {
						v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							if v54 != 0 {
								return int32(0)
							} else {
								v59 = int32(37)
								return v59
							}
						}
					} else {
						if v48 != int32(34354) {
							return int32(0)
						} else {
							v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								if v54 != 0 {
									return int32(0)
								} else {
									v59 = int32(37)
									return v59
								}
							}
						}
					}
				} else {
					if l1&int32(65760) == int32(0) {
						v40 = int32(8)
						v48 = (v29<<(uint(v40)%32) | int32(base.Ui32(v29&int32(65280))>>(uint(v40)%32))) & int32(65535)
						if v48 == int32(37401) {
							v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								if v54 != 0 {
									return int32(0)
								} else {
									v59 = int32(37)
									return v59
								}
							}
						} else {
							if v48 != int32(34354) {
								return int32(0)
							} else {
								v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									if v54 != 0 {
										return int32(0)
									} else {
										v59 = int32(37)
										return v59
									}
								}
							}
						}
					} else {
						if v29&int32(128) != 0 {
							v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								if v54 != 0 {
									return int32(0)
								} else {
									v59 = int32(37)
									return v59
								}
							}
						} else {
							return int32(0)
						}
					}
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
				if v15 == int32(0) {
					v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
					if l1&int32(16) == int32(0) {
						v40 = int32(8)
						v48 = (v29<<(uint(v40)%32) | int32(base.Ui32(v29&int32(65280))>>(uint(v40)%32))) & int32(65535)
						if v48 == int32(37401) {
							v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								if v54 != 0 {
									return int32(0)
								} else {
									v59 = int32(37)
									return v59
								}
							}
						} else {
							if v48 != int32(34354) {
								return int32(0)
							} else {
								v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									if v54 != 0 {
										return int32(0)
									} else {
										v59 = int32(37)
										return v59
									}
								}
							}
						}
					} else {
						if l1&int32(65760) == int32(0) {
							v40 = int32(8)
							v48 = (v29<<(uint(v40)%32) | int32(base.Ui32(v29&int32(65280))>>(uint(v40)%32))) & int32(65535)
							if v48 == int32(37401) {
								v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									if v54 != 0 {
										return int32(0)
									} else {
										v59 = int32(37)
										return v59
									}
								}
							} else {
								if v48 != int32(34354) {
									return int32(0)
								} else {
									v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										if v54 != 0 {
											return int32(0)
										} else {
											v59 = int32(37)
											return v59
										}
									}
								}
							}
						} else {
							if v29&int32(128) != 0 {
								v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									if v54 != 0 {
										return int32(0)
									} else {
										v59 = int32(37)
										return v59
									}
								}
							} else {
								return int32(0)
							}
						}
					}
				} else {
					v18 = F__Z30buf_page_verify_crypt_checksumPKhj(m, l2, l1)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						if v18 == int32(0) {
							v59 = int32(37)
							return v59
						} else {
							v24 = F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_(m, l4, l1, l0, l6, l3, l2)
							mBase = m.M
							v25 = m.ExcPending
							if v25 != 0 {
								return int32(0)
							} else {
								if l3 != 0 {
									base.MemoryCopy(m, l2, l6, l3)
								} else {
								}
								if v24 != 0 {
									v59 = v24
									return v59
								} else {
									v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
									if l1&int32(16) == int32(0) {
										v40 = int32(8)
										v48 = (v29<<(uint(v40)%32) | int32(base.Ui32(v29&int32(65280))>>(uint(v40)%32))) & int32(65535)
										if v48 == int32(37401) {
											v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												return int32(0)
											} else {
												if v54 != 0 {
													return int32(0)
												} else {
													v59 = int32(37)
													return v59
												}
											}
										} else {
											if v48 != int32(34354) {
												return int32(0)
											} else {
												v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
												mBase = m.M
												v55 = m.ExcPending
												if v55 != 0 {
													return int32(0)
												} else {
													if v54 != 0 {
														return int32(0)
													} else {
														v59 = int32(37)
														return v59
													}
												}
											}
										}
									} else {
										if l1&int32(65760) == int32(0) {
											v40 = int32(8)
											v48 = (v29<<(uint(v40)%32) | int32(base.Ui32(v29&int32(65280))>>(uint(v40)%32))) & int32(65535)
											if v48 == int32(37401) {
												v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
												mBase = m.M
												v55 = m.ExcPending
												if v55 != 0 {
													return int32(0)
												} else {
													if v54 != 0 {
														return int32(0)
													} else {
														v59 = int32(37)
														return v59
													}
												}
											} else {
												if v48 != int32(34354) {
													return int32(0)
												} else {
													v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
													mBase = m.M
													v55 = m.ExcPending
													if v55 != 0 {
														return int32(0)
													} else {
														if v54 != 0 {
															return int32(0)
														} else {
															v59 = int32(37)
															return v59
														}
													}
												}
											}
										} else {
											if v29&int32(128) != 0 {
												v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
												mBase = m.M
												v55 = m.ExcPending
												if v55 != 0 {
													return int32(0)
												} else {
													if v54 != 0 {
														return int32(0)
													} else {
														v59 = int32(37)
														return v59
													}
												}
											} else {
												return int32(0)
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
			v18 = F__Z30buf_page_verify_crypt_checksumPKhj(m, l2, l1)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				if v18 == int32(0) {
					v59 = int32(37)
					return v59
				} else {
					v24 = F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_(m, l4, l1, l0, l6, l3, l2)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						if l3 != 0 {
							base.MemoryCopy(m, l2, l6, l3)
						} else {
						}
						if v24 != 0 {
							v59 = v24
							return v59
						} else {
							v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
							if l1&int32(16) == int32(0) {
								v40 = int32(8)
								v48 = (v29<<(uint(v40)%32) | int32(base.Ui32(v29&int32(65280))>>(uint(v40)%32))) & int32(65535)
								if v48 == int32(37401) {
									v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										if v54 != 0 {
											return int32(0)
										} else {
											v59 = int32(37)
											return v59
										}
									}
								} else {
									if v48 != int32(34354) {
										return int32(0)
									} else {
										v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return int32(0)
										} else {
											if v54 != 0 {
												return int32(0)
											} else {
												v59 = int32(37)
												return v59
											}
										}
									}
								}
							} else {
								if l1&int32(65760) == int32(0) {
									v40 = int32(8)
									v48 = (v29<<(uint(v40)%32) | int32(base.Ui32(v29&int32(65280))>>(uint(v40)%32))) & int32(65535)
									if v48 == int32(37401) {
										v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return int32(0)
										} else {
											if v54 != 0 {
												return int32(0)
											} else {
												v59 = int32(37)
												return v59
											}
										}
									} else {
										if v48 != int32(34354) {
											return int32(0)
										} else {
											v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												return int32(0)
											} else {
												if v54 != 0 {
													return int32(0)
												} else {
													v59 = int32(37)
													return v59
												}
											}
										}
									}
								} else {
									if v29&int32(128) != 0 {
										v54 = F__Z19fil_page_decompressPhS_j(m, l5, l2, l1)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return int32(0)
										} else {
											if v54 != 0 {
												return int32(0)
											} else {
												v59 = int32(37)
												return v59
											}
										}
									} else {
										return int32(0)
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
func F__ZL18fil_node_open_fileP10fil_node_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v66 int64
	_ = v66
	var v70 int64
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619144, 0, 4)))
	if base.Ui32(v13) < base.Ui32(v15) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v133
L2:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v121 != int32(-1) {
		v133 = int32(1)
		goto L1
	} else {
		goto L28
	}
L3:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739464, 0, 8)))
	v23 = int32(0)
	goto L4
L4:
	;
	v26 = int32(0)
	v30 = F__ZN11fil_space_t12try_to_closeEPS_b(m, v26, base.B2i32(base.Ui32(int32(1)) < base.Ui32(v23)))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L2
L6:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619144, 0, 4)))
	if base.Ui32(v111) <= base.Ui32(v109) {
		v23 = v105 + int32(1)
		goto L4
	} else {
		goto L27
	}
L7:
	;
	return int32(0)
L8:
	;
	if v30 != 0 {
		v105 = v26
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v23) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739464, 0, 8)))
	if v18 == v37 {
		goto L2
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v49 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(20000000)
	v58 = m.G0
	v60 = v58 - int32(16)
	m.G0 = v60
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 8)))
	if v62 <= int64(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619144, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v40
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739456, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v43
	F__Z17sql_print_warningPKcz(m, int32(8875186), v10)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L2
L15:
	;
	F__Z21fil_flush_file_spacesv(m)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L7
	} else {
		goto L25
	}
L16:
	;
	m.G0 = v60 + int32(16)
	goto L15
L17:
	;
	v66 = base.I64_div_u_s(v62, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v66
	v70 = v66*int64(3294967296) + v62
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = uint32(v70)
	v72 = m.G1
	goto L18
L18:
	;
	v78 = F_clock_nanosleep(m, v60)
	mBase = m.M
	if v78 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L16
L20:
	;
	v79 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v78
	v83 = int32(-1)
	goto L22
L21:
	;
	v83 = int32(0)
	goto L22
L22:
	;
	if v83 != int32(-1) {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	if v86 == int32(27) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	goto L19
L25:
	;
	v100 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v101 == int32(-1) {
		v105 = v23
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v133 = int32(1)
	goto L1
L27:
	;
	goto L5
L28:
	;
	v124 = F__ZL22fil_node_open_file_lowP10fil_node_tPKhb(m, l0, l1, l2)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	v133 = v124
	goto L1
}
func F__ZL18fil_space_free_lowP11fil_space_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v6 != 0 {
		v8 = v6
		for {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			if v11 == int32(0) {
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v15 == int32(0) {
				} else {
					v19 = F_malloc_usable_size(m, v11)
					mBase = m.M
					v22 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v19))
				}
			}
			F_dlfree(m, v11)
			mBase = m.M
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
			if v8 == int32(0) {
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v28 == int32(0) {
				} else {
					v32 = F_malloc_usable_size(m, v8)
					mBase = m.M
					v35 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v32))
				}
			}
			F_dlfree(m, v8)
			mBase = m.M
			if v24 != 0 {
				v8 = v24
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t(m, l0+int32(132))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v52 = l0 + int32(164)
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		if v53 != 0 {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
			F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v52, v54)
			mBase = m.M
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
			F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v52, v56)
			mBase = m.M
			F___wrap_free(m, v53)
			mBase = m.M
		} else {
		}
		v61 = F__ZNSt3__25mutexD2Ev(m, l0+int32(140))
		mBase = m.M
		v62 = m.ExcPending
		if v62 != 0 {
			return
		} else {
			if l0 == int32(0) {
			} else {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v66 == int32(0) {
				} else {
					v70 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v73 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v70))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		}
	}
}
func F__ZL18fsp_fill_free_listbP11fil_space_tP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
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
	var v174 int64
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int64
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int64
	_ = v376
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v467 int64
	_ = v467
	var v470 int64
	_ = v470
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v509 int32
	_ = v509
	var v513 int64
	_ = v513
	var v514 int32
	_ = v514
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v541 int32
	_ = v541
	var v544 int64
	_ = v544
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v560 int32
	_ = v560
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	v5 = int32(0)
	v21 = m.G0
	v22 = int32(16)
	v23 = v21 - v22
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 50, 4)))
	v30 = int32(-16711936)
	v32 = int32(8)
	v36 = int32(base.Ui32((v26^base.I32_rotr(v26, v22))&v30)>>(uint(v32)%32)) ^ base.I32_rotr(v26, v32)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 46, 4)))
	v47 = int32(base.Ui32((v37^base.I32_rotr(v37, v22))&v30)>>(uint(v32)%32)) ^ base.I32_rotr(v37, v32)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	if v48&v22 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v57 = int32(base.Ui32(v48)>>(uint(int32(1))%32)) & int32(7)
	if v57 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v62 = v5
	goto L3
L3:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v67 = int32(base.Ui32(int32(1048576)) >> (uint(v66) % 32))
	if base.Ui32(int32(14)) <= base.Ui32(v66) {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v60 = int32(512) << (uint(v57) % 32)
	goto L6
L5:
	;
	v60 = int32(0)
	goto L6
L6:
	;
	v62 = v60
	goto L3
L7:
	;
	if base.Ui32(int32(14)) <= base.Ui32(v91) {
		goto L21
	} else {
		goto L22
	}
L8:
	;
	v72 = int32(256)
	goto L10
L9:
	;
	v72 = v67 << (uint(int32(2)) % 32)
	goto L10
L10:
	;
	if base.Ui32(v72+v36) <= base.Ui32(v47) {
		v91 = v66
		v92 = v67
		v93 = v47
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	switch v75 + int32(2) {
	case 0:
		goto L14
	default:
		goto L13
	case 2:
		goto L15
	}
L12:
	;
	v82 = F__ZL24fsp_try_extend_data_fileP11fil_space_tP11buf_block_tP5mtr_t(m, l1, l2, l3)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	if l0 != 0 {
		v91 = v66
		v92 = v67
		v93 = v47
		goto L7
	} else {
		goto L18
	}
L14:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27547877, 0, 1))))
	if v81 != 0 {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27547813, 0, 1))))
	if v79 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v91 = v66
	v92 = v67
	v93 = v47
	goto L7
L17:
	;
	v91 = v66
	v92 = v67
	v93 = v47
	goto L7
L18:
	;
	goto L12
L19:
	;
	return int32(0)
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v91 = v88
	v92 = int32(base.Ui32(int32(1048576)) >> (uint(v88) % 32))
	v93 = v90
	goto L7
L21:
	;
	v97 = int32(64)
	goto L23
L22:
	;
	v97 = v92
	goto L23
L23:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	if v99&int32(16) != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v131 = v36
	v138 = v5
	goto L36
L25:
	;
	v105 = v99&int32(15) - int32(3)
	if base.Ui32(v105) < base.Ui32(int32(5)) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v116 = int32(base.Ui32(v99)>>(uint(int32(1))%32)) & int32(7)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v116 != 0 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105<<(uint(int32(2))%32))), 16874144, 4)))
	v111 = v110
	goto L30
L29:
	;
	v111 = int32(0)
	goto L30
L30:
	;
	v122 = v111
	goto L24
L31:
	;
	v120 = int32(512) << (uint(v116) % 32)
	goto L33
L32:
	;
	v120 = v119
	goto L33
L33:
	;
	v122 = v120
	goto L24
L34:
	;
	m.G0 = v23 + int32(16)
	return v608
L35:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v608 = v603
	goto L34
L36:
	;
	if l0 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v599 + v138
	v608 = int32(0)
	goto L34
L38:
	;
	goto L37
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v157 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l3, l2, v154+int32(50), v152)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L19
	} else {
		goto L46
	}
L40:
	;
	if v131 == int32(0) {
		v152 = v97
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v148 = v131 + v97
	if base.Ui32(v93) < base.Ui32(v148) {
		goto L38
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	if base.Ui32(int32(3)) < base.Ui32(v138) {
		goto L38
	} else {
		goto L45
	}
L45:
	;
	v152 = v148
	goto L39
L46:
	;
	v159 = v131 & (v122 - int32(1))
	if v159 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v325 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v325
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 50, 4)))
	v335 = int32(8)
	if base.Ui32(int32(base.Ui32((v329^base.I32_rotr(v329, int32(16)))&int32(-16711936))>>(uint(v335)%32))^base.I32_rotr(v329, v335)) <= base.Ui32(v131) {
		v608 = v325
		goto L34
	} else {
		goto L93
	}
L48:
	;
	if v131 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v161 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L19
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v240 == int32(-2) {
		goto L47
	} else {
		goto L72
	}
L52:
	;
	v163 = F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t(m, l1, v131, v62, l3, v161)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L19
	} else {
		goto L53
	}
L53:
	;
	if v161 != v163 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v161)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L19
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v169 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L56
L58:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 168, 4)))
	base.MemoryFill(m, v170, int32(0), v169)
	goto L60
L59:
	;
	goto L60
L60:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 168, 4)))
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8)))
	v175 = base.I32_wrap_i64(v174)
	v176 = int32(16)
	v179 = int32(-16711936)
	v181 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4))) = int32(base.Ui32((v175^base.I32_rotr(v175, v176))&v179)>>(uint(v181)%32)) ^ base.I32_rotr(v175, v181)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 8))) = int64(-1)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 168, 4)))
	v193 = base.I32_wrap_i64(int64(base.Ui64(v174) >> (uint(int64(32)) % 64)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 34, 4))) = int32(base.Ui32((v193^base.I32_rotr(v193, v176))&v179)>>(uint(v181)%32)) ^ base.I32_rotr(v193, v181)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 172, 4)))
	if v205 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v208 = base.AtomicLoad32_16u(m, v163, int32(178))
	v210 = v208 & int32(7)
	if v210 != 0 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	F__ZN5mtr_t4initEP11buf_block_t(m, l3, v163)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L19
	} else {
		goto L70
	}
L64:
	;
	v213 = int32(512) << (uint(v210) % 32)
	goto L66
L65:
	;
	v213 = int32(0)
	goto L66
L66:
	;
	if v213 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	base.MemoryFill(m, v205, int32(0), v213)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 172, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 168, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4))) = v218
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 172, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 8))) = int64(-1)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 172, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 168, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 34, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 34, 4))) = v225
	goto L63
L70:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 168, 4)))
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, l3, v163, v230+int32(24), int32(9))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L19
	} else {
		goto L71
	}
L71:
	;
	goto L51
L72:
	;
	v244 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L19
	} else {
		goto L73
	}
L73:
	;
	v248 = F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t(m, l1, v131+int32(1), v62, l3, v244)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L19
	} else {
		goto L74
	}
L74:
	;
	if v244 != v248 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v244)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L19
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v254 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L77
L79:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 168, 4)))
	base.MemoryFill(m, v255, int32(0), v254)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 168, 4)))
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 8)))
	v260 = base.I32_wrap_i64(v259)
	v261 = int32(16)
	v264 = int32(-16711936)
	v266 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4))) = int32(base.Ui32((v260^base.I32_rotr(v260, v261))&v264)>>(uint(v266)%32)) ^ base.I32_rotr(v260, v266)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 8))) = int64(-1)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 168, 4)))
	v278 = base.I32_wrap_i64(int64(base.Ui64(v259) >> (uint(int64(32)) % 64)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 34, 4))) = int32(base.Ui32((v278^base.I32_rotr(v278, v261))&v264)>>(uint(v266)%32)) ^ base.I32_rotr(v278, v266)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 172, 4)))
	if v290 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v293 = base.AtomicLoad32_16u(m, v248, int32(178))
	v295 = v293 & int32(7)
	if v295 != 0 {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	goto L84
L84:
	;
	F__ZN5mtr_t4initEP11buf_block_t(m, l3, v248)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L19
	} else {
		goto L91
	}
L85:
	;
	v298 = int32(512) << (uint(v295) % 32)
	goto L87
L86:
	;
	v298 = int32(0)
	goto L87
L87:
	;
	if v298 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	base.MemoryFill(m, v290, int32(0), v298)
	goto L90
L89:
	;
	goto L90
L90:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 172, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 168, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 4, 4))) = v303
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 172, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 8, 8))) = int64(-1)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 172, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 168, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 34, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 34, 4))) = v310
	goto L84
L91:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 168, 4)))
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, l3, v248, v315+int32(24), int32(5))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L19
	} else {
		goto L92
	}
L92:
	;
	goto L47
L93:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 46, 4)))
	v347 = int32(8)
	if base.Ui32(int32(base.Ui32((v341^base.I32_rotr(v341, int32(16)))&int32(-16711936))>>(uint(v347)%32))^base.I32_rotr(v341, v347)) <= base.Ui32(v131) {
		v608 = v325
		goto L34
	} else {
		goto L94
	}
L94:
	;
	v353 = int32(0)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	if v354&int32(16) == v353 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v363 = int32(base.Ui32(v354)>>(uint(int32(1))%32)) & int32(7)
	if v363 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v368 = v353
	goto L97
L97:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v368 != 0 {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	v366 = int32(512) << (uint(v363) % 32)
	goto L100
L99:
	;
	v366 = int32(0)
	goto L100
L100:
	;
	v368 = v366
	goto L97
L101:
	;
	v372 = v368
	goto L103
L102:
	;
	v372 = v371
	goto L103
L103:
	;
	v374 = v131 & (int32(0) - v372)
	if v374 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v376 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v385 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v374)|v376<<(uint(int64(32))%64), int32(4), int32(0), int32(16), l3, v23+int32(12))
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L19
	} else {
		goto L107
	}
L105:
	;
	v394 = l2
	v395 = v328
	v396 = v325
	v397 = v372
	goto L106
L106:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v410 = base.B2i32(base.Ui32(v400) < base.Ui32(int32(14)))
	if base.Ui32(v400) < base.Ui32(int32(14)) {
		goto L112
	} else {
		goto L113
	}
L107:
	;
	if v385 == int32(0) {
		goto L35
	} else {
		goto L108
	}
L108:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v368 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v391 = v368
	goto L111
L110:
	;
	v391 = v390
	goto L111
L111:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 168, 4)))
	v394 = v385
	v395 = v393
	v396 = v392
	v397 = v391
	goto L106
L112:
	;
	v411 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v400)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
	goto L114
L113:
	;
	v411 = int32(40)
	goto L114
L114:
	;
	if base.Ui32(v400) < base.Ui32(int32(14)) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v418 = int32(20) - v400
	goto L117
L116:
	;
	v418 = int32(6)
	goto L117
L117:
	;
	v421 = v395 + v411*int32(base.Ui32((v397-int32(1))&v131)>>(uint(v418)%32))
	v423 = v421 + int32(150)
	if v423 == int32(0) {
		v608 = v396
		goto L34
	} else {
		goto L118
	}
L118:
	;
	if l2 == v394 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	F__Z9xdes_initRK11buf_block_tPhP5mtr_t(m, v394, v423, l3)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L19
	} else {
		goto L124
	}
L120:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 1))))
	if v427&int32(16) != 0 {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v430 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 24, 2))))
	if v430 == int32(2304) {
		goto L119
	} else {
		goto L122
	}
L122:
	;
	F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m, v394, int32(9), l3)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L19
	} else {
		goto L123
	}
L123:
	;
	goto L119
L124:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 168, 4)))
	v441 = v423 - v438 + int32(8)
	if v159 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	F__Z13xdes_set_freeILb0EEvRK11buf_block_tPhmP5mtr_t(m, v394, v423, int32(0), l3)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L19
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	v595 = F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m, l2, int32(62), v394, v441&int32(65535), v594, l3)
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L19
	} else {
		goto L158
	}
L128:
	;
	F__Z13xdes_set_freeILb0EEvRK11buf_block_tPhmP5mtr_t(m, v394, v423, int32(1), l3)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L19
	} else {
		goto L129
	}
L129:
	;
	v451 = v421 + int32(173)
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v452&int32(1) == int32(0) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	v569 = F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m, l2, int32(78), v394, v441&int32(65535), v568, l3)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L19
	} else {
		goto L155
	}
L131:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))))
	if v457 == int32(2) {
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v460 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))) = uint8(v460)
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 168, 4)))
	v467 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v467) {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	goto L133
L135:
	;
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v541&int32(1) != 0 {
		goto L130
	} else {
		goto L153
	}
L136:
	;
	v470 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v394, int32(16), 8))), uint64(v470))
	goto L135
L137:
	;
	goto L138
L138:
	;
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v475 = v473 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v475)
	if v473&int32(3) == int32(1) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	goto L135
L140:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v481 == int32(0) {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v489 = v486
	v490 = v481 << (uint(int32(3)) % 32)
	goto L142
L142:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
	if v493 != v394 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	goto L139
L144:
	;
	v525 = int32(8)
	v528 = v490 - v525
	if v528 != 0 {
		v489 = v489 + v525
		v490 = v528
		goto L142
	} else {
		goto L152
	}
L145:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+int32(4))), 0, 4)))
	if v497&int32(6) == int32(0) {
		goto L144
	} else {
		goto L146
	}
L146:
	;
	if v497&int32(16) != 0 {
		goto L139
	} else {
		goto L147
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+int32(4))), 0, 4))) = v497 | int32(16)
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v509&int32(8) != 0 {
		goto L139
	} else {
		goto L148
	}
L148:
	;
	v513 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v394, int32(16), 8)))))
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v513) < base.Ui64(int64(2)) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v521 = int32(8)
	goto L151
L150:
	;
	v521 = int32(0)
	goto L151
L151:
	;
	v522 = v514&int32(247) | v521
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v522)
	goto L135
L152:
	;
	goto L143
L153:
	;
	v544 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 8)))
	v545 = int32(1)
	v547 = v451 - v462
	v550 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v544, v394, v545, v545, v547&int32(65535))
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L19
	} else {
		goto L154
	}
L154:
	;
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 1))) = uint8(v552)
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 516, 4))) = v550 - v554 - int32(7)
	v560 = v547 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v560)
	goto L130
L155:
	;
	if v569 != 0 {
		v608 = v569
		goto L34
	} else {
		goto L156
	}
L156:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 58, 4)))
	v580 = int32(8)
	v587 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l3, l2, v571+int32(58), int32(base.Ui32((v574^base.I32_rotr(v574, int32(16)))&int32(-16711936))>>(uint(v580)%32))^base.I32_rotr(v574, v580)+int32(2))
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L19
	} else {
		goto L157
	}
L157:
	;
	v131 = v152
	goto L36
L158:
	;
	if v595 == int32(0) {
		v131 = v152
		v138 = v138 + int32(1)
		goto L36
	} else {
		goto L159
	}
L159:
	;
	v608 = v595
	goto L34
}
func F__ZL18mark_as_eliminatedP4JOINP10TABLE_LISTP17Json_writer_array(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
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
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 4)))
	if v14 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v175 != 0 {
		goto L31
	} else {
		goto L32
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v19 = v15
	goto L5
L3:
	;
	goto L4
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	if v31 == int32(0) {
		goto L1
	} else {
		goto L10
	}
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v25 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	F__ZL18mark_as_eliminatedP4JOINP10TABLE_LISTP17Json_writer_array(m, l0, v25, l2)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v19 = v30
	goto L5
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 548, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 440, 8)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	if v36&v37 != int64(0) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 532, 4))) = int32(2)
	v43 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 514, 1))) = uint8(v43)
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = v45 | v46
	v50 = v31 + int32(168)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 172, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 168, 4)))
	if v52 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v65 != 0 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v62 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v60)), 0, 1))) = uint8(v62)
	goto L12
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 176, 4)))
	if base.Ui32(v51) < base.Ui32(v53) {
		v60 = v52
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v57 = F__ZN13Binary_string11realloc_rawEm(m, v50, v51+int32(1))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L8
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	if v57 != 0 {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v60 = v59
	goto L13
L20:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v66, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L8
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v70 | v71
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v74 + int32(1)
	v78 = int32(0)
	v83 = v74 * int32(296)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v84)), 0, 4))) = v34
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v83)), 80, 4))) = v78
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v93 = int64(4607182418800017408)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v83)), 16, 8))) = v93
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v83)), 24, 8))) = v93
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v83)), 8, 8))) = v93
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v83)), 40, 8))) = v93
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v83)), 120, 8))) = int64(0)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v83)), 88, 8))) = v93
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v83)), 272, 4))) = v78
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v83)), 288, 1))) = uint8(v78)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v83)), 112, 4))) = v78
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v129 = v74 << (uint(int32(2)) % 32)
	v130 = v127 + v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	if v34 != v131 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L22
L24:
	;
	goto L1
L25:
	;
	v136 = v130 + int32(4)
	v140 = v131
	goto L28
L26:
	;
	v155 = v127
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v129)), 0, 4))) = v34
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+v83)), 96, 4))) = int32(0)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v83)), 104, 8))) = int64(0)
	goto L24
L28:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = v140
	if v34 != v142 {
		v136 = v136 + int32(4)
		v140 = v142
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v155 = v147
	goto L27
L30:
	;
	goto L29
L31:
	;
	v176 = int64(4294967812)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v176
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v176
	v182 = int32(0)
	v184 = m.T0[v179].(func(*base.Module, int32, int32, int32, int32) int32)(m, v175, v12, v182, v182)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L8
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	m.G0 = v12 + int32(16)
	return
L34:
	;
	goto L33
}
func F__ZL18mysql_getopt_valuePKcjPK9my_optionPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	} else {
	}
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	switch v7 - int32(262) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		v44 = F__Z29get_or_create_optimizer_costsPKcm(m, l0, l1)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return int32(0)
		} else {
			if v44 == int32(0) {
				v48 = int32(0)
				if l3 == v48 {
					v93 = v48
					return v93
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(8)
					return int32(0)
				}
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				switch v55 - int32(262) {
				case 0:
					v93 = v44
					return v93
				case 1:
					return v44 + int32(8)
				case 2:
					return v44 + int32(16)
				case 3:
					return v44 + int32(24)
				case 4:
					return v44 + int32(32)
				case 5:
					return v44 + int32(40)
				case 6:
					return v44 + int32(48)
				case 7:
					return v44 + int32(56)
				case 8:
					return v44 - int32(-64)
				case 9:
					return v44 + int32(72)
				case 10:
					return v44 + int32(80)
				case 11:
					return v44 + int32(88)
				default:
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
					v93 = v92
					return v93
				}
			}
		}
	default:
		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
		v93 = v92
		return v93
	case 20, 21, 22, 23, 24, 25:
		v10 = F__Z23get_or_create_key_cachePKcm(m, l0, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 == int32(0) {
				v16 = int32(0)
				if l3 == v16 {
					v93 = v16
					return v93
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(8)
					return int32(0)
				}
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				switch v23 - int32(282) {
				case 0:
					return v10 + int32(16)
				case 1:
					return v10 + int32(40)
				case 2:
					return v10 + int32(24)
				case 3:
					return v10 + int32(32)
				case 4:
					return v10 + int32(48)
				case 5:
					return v10 + int32(56)
				default:
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
					v93 = v92
					return v93
				}
			}
		}
	}
}
func F__ZL18only_eq_ref_tablesP4JOINP8st_ordery(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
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
	var v63 int64
	_ = v63
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v169 int64
	_ = v169
	var v175 int64
	_ = v175
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int64
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v233 int32
	_ = v233
	var v252 int64
	_ = v252
	var v270 int32
	_ = v270
	var v287 int32
	_ = v287
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v21 = l2 & int64(2305843009213693951)
	if v21 == int64(0) {
		v287 = int32(1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v287
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v27 = v21
	v35 = v24
	goto L4
L3:
	;
	v270 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 542, 1))) = uint8(v270)
	v287 = v270
	goto L1
L4:
	;
	if v27&int64(1) == int64(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v287 = int32(1)
	goto L1
L6:
	;
	v252 = int64(base.Ui64(v27) >> (uint(int64(1)) % 64))
	if v252 != int64(0) {
		v27 = v252
		v35 = v35 + int32(4)
		goto L4
	} else {
		goto L59
	}
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 541, 1))))
	if v44 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v233 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 542, 1))) = uint8(v233)
	goto L6
L9:
	;
	v186 = v58
	v187 = v59
	goto L49
L10:
	;
	if v136 == int32(0) {
		goto L8
	} else {
		goto L38
	}
L11:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 44, 4)))
	if v148 == int32(0) {
		goto L8
	} else {
		goto L37
	}
L12:
	;
	v47 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 541, 1))) = uint8(v47)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 532, 4)))
	switch v49 - int32(2) {
	case 0:
		goto L11
	case 1:
		goto L15
	default:
		goto L3
	}
L13:
	;
	goto L14
L14:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 542, 1))))
	if v146 != 0 {
		goto L6
	} else {
		goto L36
	}
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 484, 4)))
	if v53 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 564, 4)))
	if v54 == int32(0) {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v58 = v54 << (uint(int32(2)) % 32)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 592, 4)))
	if l1 == int32(0) {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 440, 8)))
	v69 = v59
	v72 = int32(0)
	goto L19
L19:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 284, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, v79)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L10
L21:
	;
	v144 = v69 + int32(4)
	if v58+v59 != v144 {
		v69 = v144
		v72 = v136
		goto L19
	} else {
		goto L35
	}
L22:
	;
	return int32(0)
L23:
	;
	if v82 != 0 {
		v136 = v72
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v89 = l1
	goto L26
L25:
	;
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 40, 8)))
	if v121&v63 != int64(0) {
		v136 = v72
		goto L21
	} else {
		goto L34
	}
L26:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v103 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v103)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 13, 2))) = uint16(v103)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 88, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v102, v101, v17+int32(13))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L22
	} else {
		goto L28
	}
L27:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 236, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32) int64)(m, v114)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L22
	} else {
		goto L31
	}
L28:
	;
	if v111 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v113 != 0 {
		v89 = v113
		goto L26
	} else {
		goto L30
	}
L30:
	;
	goto L27
L31:
	;
	v119 = F__ZL18only_eq_ref_tablesP4JOINP8st_ordery(m, l0, l1, v117)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L22
	} else {
		goto L32
	}
L32:
	;
	if v119 != 0 {
		v136 = v72
		goto L21
	} else {
		goto L33
	}
L33:
	;
	goto L3
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 40, 8))) = v63 | v121
	v136 = v72 + int32(1)
	goto L21
L35:
	;
	goto L20
L36:
	;
	v287 = int32(0)
	goto L1
L37:
	;
	goto L3
L38:
	;
	if l1 == int32(0) {
		goto L8
	} else {
		goto L39
	}
L39:
	;
	v158 = l1
	v162 = v136
	goto L40
L40:
	;
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 40, 8)))
	if v169&v63 != int64(0) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L8
L42:
	;
	if v179 == int32(0) {
		goto L8
	} else {
		goto L47
	}
L43:
	;
	v179 = v162 - int32(1)
	goto L42
L44:
	;
	goto L45
L45:
	;
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 48, 8)))
	if v175&v63 != int64(0) {
		goto L3
	} else {
		goto L46
	}
L46:
	;
	v179 = v162
	goto L42
L47:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	if v182 != 0 {
		v158 = v182
		v162 = v179
		goto L40
	} else {
		goto L48
	}
L48:
	;
	goto L41
L49:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 284, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32) int32)(m, v197)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L22
	} else {
		goto L51
	}
L50:
	;
	goto L8
L51:
	;
	if v200 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 236, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32) int64)(m, v205)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L22
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v215 = int32(4)
	v218 = v186 - v215
	if v218 != 0 {
		v186 = v218
		v187 = v187 + v215
		goto L49
	} else {
		goto L58
	}
L55:
	;
	v210 = F__ZL18only_eq_ref_tablesP4JOINP8st_ordery(m, l0, int32(0), v208)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L22
	} else {
		goto L56
	}
L56:
	;
	if v210 == int32(0) {
		goto L3
	} else {
		goto L57
	}
L57:
	;
	goto L54
L58:
	;
	goto L50
L59:
	;
	goto L5
}
func F__ZL18trace_engine_statsP7handlerP11Json_writer(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v51 int64
	_ = v51
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v5 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8464857))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	F__ZN11Json_writer12start_objectEv(m, v9)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8)))
	if v13 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v17 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8678901))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8)))
	if v22 != int64(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8)))
	F__ZN11Json_writer7add_ullEy(m, v17, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v26 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8675118))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8)))
	if v31 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8)))
	F__ZN11Json_writer7add_ullEy(m, v26, v28)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v35 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8444421))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L4
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 8)))
	if v40 != int64(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8)))
	F__ZN11Json_writer7add_ullEy(m, v35, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v44 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8478242))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 8)))
	if v56 != int64(0) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 8)))
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395216, 0, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v44, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v46), float64(1000)), base.F64_convert_i64_u(v51)))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v60 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8444438))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 8)))
	if v65 != int64(0) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 8)))
	F__ZN11Json_writer7add_ullEy(m, v60, v62)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L4
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	v69 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8694425))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L4
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	F__ZN11Json_writer10end_objectEv(m, l1)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L4
	} else {
		goto L37
	}
L35:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 8)))
	F__ZN11Json_writer7add_ullEy(m, v69, v71)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	goto L1
}
func F__ZL18tz_init_table_listP10TABLE_LIST(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v16 int64
	_ = v16
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v45 int64
	_ = v45
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v75 int64
	_ = v75
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v101 int64
	_ = v101
	var v105 int64
	_ = v105
	var v117 int32
	_ = v117
	base.MemoryFill(m, l0, int32(0), int32(1304))
	v9 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v9
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16843248, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8))) = v12
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = v16
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l0+int32(756), int32(2), base.I32_wrap_i64(v16), base.I32_wrap_i64(v12), v9, int32(1), int32(8595233), int32(2687))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return
	} else {
		v30 = l0 + int32(4)
		v31 = int32(1304)
		v32 = l0 + v31
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v32
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32
		base.MemoryFill(m, v32, int32(0), v31)
		v38 = int32(3)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1860, 4))) = v38
		v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16843256, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 8))) = v41
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1332, 8))) = v41
		v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 8))) = v45
		F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l0+int32(2060), int32(2), base.I32_wrap_i64(v45), base.I32_wrap_i64(v41), v38, int32(1), int32(8595233), int32(2687))
		mBase = m.M
		v57 = m.ExcPending
		if v57 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4))) = v30
			v60 = l0 + int32(1308)
			v62 = l0 + int32(2608)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v62
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v62
			base.MemoryFill(m, v62, int32(0), int32(1304))
			v68 = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3164, 4))) = v68
			v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16843264, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2652, 8))) = v71
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2636, 8))) = v71
			v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2628, 8))) = v75
			F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l0+int32(3364), int32(2), base.I32_wrap_i64(v75), base.I32_wrap_i64(v71), v68, int32(1), int32(8595233), int32(2687))
			mBase = m.M
			v87 = m.ExcPending
			if v87 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2616, 4))) = v60
				v90 = l0 + int32(2612)
				v92 = l0 + int32(3912)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v92
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2608, 4))) = v92
				base.MemoryFill(m, v92, int32(0), int32(1304))
				v98 = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4468, 4))) = v98
				v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16843272, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3956, 8))) = v101
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3940, 8))) = v101
				v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3932, 8))) = v105
				F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l0+int32(4668), int32(2), base.I32_wrap_i64(v105), base.I32_wrap_i64(v101), v98, int32(1), int32(8595233), int32(2687))
				mBase = m.M
				v117 = m.ExcPending
				if v117 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3920, 4))) = v90
					return
				}
			}
		}
	}
}
func F__ZL18update_func_doubleP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 float64
	_ = v5
	v5 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v5
	return
}
