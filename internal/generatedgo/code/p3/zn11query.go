package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Query_arena15set_query_arenaEPS_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v3
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7
	return
}
func F__ZN11Query_cache10free_cacheEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int64
	_ = v130
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407548, 0, 4)))
	if v3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = v3
	goto L4
L2:
	;
	goto L3
L3:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407540, 0, 4)))
	F_my_free(m, v123)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L45
	} else {
		goto L46
	}
L4:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 28, 4)))
	v10 = v4 + v5<<(uint(int32(4))%32) + int32(40)
	v13 = F___pthread_rwlock_trywrlock(m, v10)
	mBase = m.M
	if v13 != int32(10) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 28, 4)))
	v84 = v4 + v79<<(uint(int32(4))%32) + int32(40)
	goto L32
L7:
	;
	goto L6
L8:
	;
	v18 = int32(-100)
	goto L9
L9:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v20 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v33 = F___pthread_rwlock_trywrlock(m, v10)
	mBase = m.M
	if v33 != int32(10) {
		goto L7
	} else {
		goto L17
	}
L11:
	;
	goto L10
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v23 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v24 = base.AtomicFence(m)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v25 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v28 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v29 = base.AtomicFence(m)
	v31 = v18 + int32(2)
	if v31 != 0 {
		v18 = v31
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	goto L18
L18:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v39 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L7
L20:
	;
	v73 = F___pthread_rwlock_trywrlock(m, v10)
	mBase = m.M
	if v73 == int32(10) {
		goto L18
	} else {
		goto L30
	}
L21:
	;
	goto L22
L22:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v49 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v45, v45+int32(1))
	if v45 != v49 {
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v52 = v39 | int32(-2147483648)
	v54 = base.AtomicRmwCmpxchg32(m, v10, int32(0), v39, v52)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v56 = F___timedwait(m, v10, v52)
	mBase = m.M
	goto L25
L24:
	;
	goto L23
L25:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v64 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v60, v60-int32(1))
	if v60 != v64 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v56 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if v56 != int32(27) {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	goto L20
L30:
	;
	goto L19
L31:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407548, 0, 4)))
	if v117 != v119 {
		v4 = v117
		goto L4
	} else {
		goto L44
	}
L32:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v96 = int32(1)
	v100 = v95 & int32(2147483647)
	if v100 != v96 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v107 != 0 {
		goto L41
	} else {
		goto L42
	}
L34:
	;
	v103 = v95 - v96
	goto L36
L35:
	;
	v103 = int32(0)
	goto L36
L36:
	;
	if v100 != int32(2147483647) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v107 = v103
	goto L39
L38:
	;
	v107 = int32(0)
	goto L39
L39:
	;
	v109 = base.AtomicRmwCmpxchg32(m, v84, int32(0), v95, v107)
	if v109 != v95 {
		goto L32
	} else {
		goto L40
	}
L40:
	;
	goto L33
L41:
	;
	goto L31
L42:
	;
	v111 = int32(0)
	if base.B2i32(v94 == v111)&base.B2i32(v111 <= v95) != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	F___wasilibc_futex_wake_wasix(m, v84, v100)
	mBase = m.M
	goto L41
L44:
	;
	goto L5
L45:
	;
	return
L46:
	;
	v127 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407404, 0, 4))) = v127
	v130 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27407708, 0, 8))) = v130
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27407540, 0, 8))) = v130
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27407432, 0, 8))) = v130
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27407412, 0, 8))) = v130
	v142, v142__h = 0x0, 0x0
	base.Simd_p_v128_store(m, int32(27407548), v127, v142, v142__h)
	F_my_hash_free(m, int32(27407564))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	F_my_hash_free(m, int32(27407628))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	return
}
func F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	v6 = l5
	v7 = l6
	v10 = l9
	if v10 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 36, 4))) = l3
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 8, 4))) = l3
	v382 = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v372 + v382
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 28, 4)))
	v386 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v372 + v385<<(uint(v386)%32) + v382
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 28, 4)))
	v397 = v372 + v392<<(uint(v386)%32) + int32(56)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4)))
	v399 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4))) = v398 + v399
	return v399
L2:
	;
	v161 = (l1 + int32(87)) & int32(-8)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if base.Ui32(v162) < base.Ui32(v161) {
		goto L39
	} else {
		goto L40
	}
L3:
	;
	v20 = F_my_hash_search(m, l0+int32(224), l2, l1)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v20 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v26<<(uint(int32(4))%32)+int32(48))), 0, 8)))
	if v32 == l8 {
		v372 = v20
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
	v36 = v20 + int32(32)
	if v34 == v36 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v51 = v34
	goto L9
L9:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v56 = int32(4)
	v58 = v51 - v55<<(uint(v56)%32)
	v60 = v58 - int32(32)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58-v56)), 0, 4)))
	v68 = v60 + v63<<(uint(v56)%32) + int32(40)
	v71 = F___pthread_rwlock_trywrlock(m, v68)
	mBase = m.M
	if v71 != int32(10) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L2
L11:
	;
	v137 = F_my_hash_delete(m, l0+int32(160), v60)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L4
	} else {
		goto L36
	}
L12:
	;
	goto L11
L13:
	;
	v76 = int32(-100)
	goto L14
L14:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v78 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v91 = F___pthread_rwlock_trywrlock(m, v68)
	mBase = m.M
	if v91 != int32(10) {
		goto L12
	} else {
		goto L22
	}
L16:
	;
	goto L15
L17:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	if v81 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v82 = base.AtomicFence(m)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v83 == int32(0) {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	if v86 != 0 {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v87 = base.AtomicFence(m)
	v89 = v76 + int32(2)
	if v89 != 0 {
		v76 = v89
		goto L14
	} else {
		goto L21
	}
L21:
	;
	goto L16
L22:
	;
	goto L23
L23:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v97 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L12
L25:
	;
	v131 = F___pthread_rwlock_trywrlock(m, v68)
	mBase = m.M
	if v131 == int32(10) {
		goto L23
	} else {
		goto L35
	}
L26:
	;
	goto L27
L27:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	v107 = base.AtomicRmwCmpxchg32(m, v68, int32(4), v103, v103+int32(1))
	if v103 != v107 {
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v110 = v97 | int32(-2147483648)
	v112 = base.AtomicRmwCmpxchg32(m, v68, int32(0), v97, v110)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	v114 = F___timedwait(m, v68, v110)
	mBase = m.M
	goto L30
L29:
	;
	goto L28
L30:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	v122 = base.AtomicRmwCmpxchg32(m, v68, int32(4), v118, v118-int32(1))
	if v118 != v122 {
		goto L30
	} else {
		goto L32
	}
L31:
	;
	if v114 == int32(0) {
		goto L25
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	if v114 != int32(27) {
		goto L12
	} else {
		goto L34
	}
L34:
	;
	goto L25
L35:
	;
	goto L24
L36:
	;
	F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m, l0, v60)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
	if v141 != v36 {
		v51 = v141
		goto L9
	} else {
		goto L38
	}
L38:
	;
	goto L10
L39:
	;
	v164 = v161
	goto L41
L40:
	;
	v164 = v162
	goto L41
L41:
	;
	v167 = F__ZN11Query_cache14allocate_blockEmcm(m, l0, v164, int32(1), int32(0))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L4
	} else {
		goto L42
	}
L42:
	;
	if v167 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v171 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v171
	return v171
L44:
	;
	goto L45
L45:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 24, 8))) = int64(4294967302)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4))) = l1 + int32(80)
	if l1 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	base.MemoryCopy(m, v167+int32(80), l2, l1)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v183 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v197 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 32, 4))) = v197
	v200 = v167 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 40, 4))) = v200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 36, 4))) = v200
	if v10 == v197 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 4))) = v167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 20, 4))) = v167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v167
	goto L49
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 4))) = v183
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 20, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 16, 4))) = v167
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 20, 4))) = v167
	goto L49
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(76))), 0, 1))) = uint8(v10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167-int32(-64))), 0, 8))) = l8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(60))), 0, 4))) = l7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(57))), 0, 1))) = uint8(v7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(56))), 0, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(52))), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(72))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(48))), 0, 4))) = l4 + v167 + int32(81)
	v372 = v167
	goto L1
L54:
	;
	v207 = F_my_hash_insert(m, l0+int32(224), v167)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L4
	} else {
		goto L55
	}
L55:
	;
	if v207 == int32(0) {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v211 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 24, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4))) = v211
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v218 == v219 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v330 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v330
	return v330
L58:
	;
	if v167 == v271 {
		v325 = v167
		goto L69
	} else {
		goto L70
	}
L59:
	;
	v271 = v218
	goto L58
L60:
	;
	goto L61
L61:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 24, 4)))
	if v221 != 0 {
		v271 = v219
		goto L58
	} else {
		goto L62
	}
L62:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 28, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v222<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 4)))
	if v218 == v229 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v242 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4))) = v241 - v242
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v245 - v246
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v249 - v242
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 24, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4))) = int32(0)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v258 - v242
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v262 + v263
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4))) = v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4))) = v167
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v271 = v269
	goto L58
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4))) = v238
	goto L63
L65:
	;
	v238 = int32(0)
	goto L64
L66:
	;
	goto L67
L67:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 20, 4))) = v232
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4))) = v234
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4)))
	if v218 != v236 {
		goto L63
	} else {
		goto L68
	}
L68:
	;
	v238 = v234
	goto L64
L69:
	;
	F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m, l0, v325)
	mBase = m.M
	goto L57
L70:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 12, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 24, 4)))
	if v275 != 0 {
		v325 = v167
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 28, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v276<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 16, 4)))
	if v274 == v283 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v298 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v297 - v298
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v301 - v302
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v305 - v298
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 24, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 4, 4))) = int32(0)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v314 - v298
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4))) = v318 + v319
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 8, 4))) = v322
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 12, 4))) = v274
	v325 = v274
	goto L69
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4))) = v292
	goto L72
L74:
	;
	v292 = int32(0)
	goto L73
L75:
	;
	goto L76
L76:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = v286
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 4))) = v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	if v274 != v290 {
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v292 = v288
	goto L73
}
func F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v90 int64
	_ = v90
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v101 int64
	_ = v101
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = int32(604)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(8705257)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = int32(8800898)
	v23 = v9 + int32(24)
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = int32(18550156)
	if l0 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	goto L15
L4:
	;
	goto L3
L5:
	;
	v30 = F__current_thd(m)
	mBase = m.M
	v31 = v30
	goto L7
L6:
	;
	v31 = l0
	goto L7
L7:
	;
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 7168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v34
	goto L10
L9:
	;
	goto L10
L10:
	;
	goto L11
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550156, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 7168, 4))) = v36
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550156, 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 7164, 4))) = v38
	goto L13
L13:
	;
	goto L4
L14:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	if v135 != 0 {
		goto L35
	} else {
		goto L36
	}
L15:
	;
	v41 = F___pthread_mutex_lock(m, int32(27407508))
	mBase = m.M
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4)))
	if v43 == int32(2) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v130 = v123
	goto L14
L18:
	;
	v48 = F___pthread_mutex_unlock(m, int32(27407508))
	mBase = m.M
	v130 = int32(1)
	goto L14
L19:
	;
	goto L20
L20:
	;
	v49 = int32(27407496)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407496, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407496, 0, 4))) = v51 + int32(1)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403392, 0, 4)))
	if v56 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4))) = int32(0)
	goto L23
L22:
	;
	goto L23
L23:
	;
	goto L26
L24:
	;
	v125 = F___pthread_mutex_unlock(m, int32(27407508))
	mBase = m.M
	goto L16
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407500, 0, 4))) = int32(2)
	v123 = int32(0)
	goto L24
L26:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407500, 0, 4)))
	switch v68 {
	case 0:
		goto L25
	case 1:
		goto L28
	default:
		goto L29
	}
L27:
	;
	v110 = int32(27407496)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407496, 0, 4)))
	v113 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407496, 0, 4))) = v112 - v113
	v123 = v113
	goto L24
L28:
	;
	goto L27
L29:
	;
	switch l1 {
	case 0:
		goto L31
	case 1:
		goto L30
	default:
		goto L28
	}
L30:
	;
	v76 = m.G0
	v77 = int32(16)
	v78 = v76 - v77
	m.G0 = v78
	v81 = F___clock_gettime(m, int32(0), v78)
	mBase = m.M
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8)))
	v83 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))))
	m.G0 = v78 + v77
	v90 = base.I64_div_u_s(v83, int64(1000))
	goto L33
L31:
	;
	v72 = F___pthread_cond_timedwait(m, int32(27407444), int32(27407508), int32(0))
	mBase = m.M
	goto L32
L32:
	;
	goto L26
L33:
	;
	v95 = (v82*int64(1000000)+v90)*int64(1000) + int64(50000000)
	v96 = int64(1000000000)
	v97 = base.I64_div_u_s(v95, v96)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v97
	v101 = v95 - v97*v96
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = uint32(v101)
	v105 = F___pthread_cond_timedwait(m, int32(27407444), int32(27407508), v9)
	mBase = m.M
	if v105 != int32(73) {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	goto L28
L35:
	;
	goto L38
L36:
	;
	goto L37
L37:
	;
	m.G0 = v9 + int32(48)
	return v130
L38:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v135 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	goto L37
L41:
	;
	goto L39
L42:
	;
	v142 = F__current_thd(m)
	mBase = m.M
	v143 = v142
	goto L44
L43:
	;
	v143 = v135
	goto L44
L44:
	;
	goto L46
L46:
	;
	goto L47
L47:
	;
	if v23 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 7168, 4))) = v148
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 7164, 4))) = v150
	goto L50
L49:
	;
	goto L50
L50:
	;
	goto L41
}
