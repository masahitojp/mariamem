package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z21ddl_log_disable_entryP16st_ddl_log_state(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 == int32(0) {
		m.G0 = v5 + int32(16)
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v11 = int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 15, 1))) = uint8(v11)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
		v25 = F_my_pwrite(m, v14, v5+int32(15), int32(1), base.I64_extend_i32_u(v10*v19+int32(2)), int32(20))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return
		} else {
			if v25 != 0 {
				m.G0 = v5 + int32(16)
				return
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
				v30 = F_my_sync(m, v28, int32(16))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					m.G0 = v5 + int32(16)
					return
				}
			}
		}
	}
}
func F__Z21drop_database_objectsP3THDPK25st_mysql_const_lex_stringS3_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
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
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v286 int64
	_ = v286
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int64
	_ = v297
	var v299 int64
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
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
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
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
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v439 int32
	_ = v439
	var v440 int64
	_ = v440
	v5 = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, v5, int32(3290), int32(1), int32(8), v16)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4)))
	if v20 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	F__ZN11Query_cache4lockEP3THD(m, l0)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	if l3 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407404, 0, 4)))
	if v26 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v226 = F___pthread_mutex_lock(m, int32(27407508))
	mBase = m.M
	v228 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407500, 0, 4))) = v228
	v230 = int32(27407444)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407444, 0, 4)))
	if v232 == v228 {
		goto L63
	} else {
		goto L64
	}
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407552, 0, 4)))
	if v30 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v37 = v30
	v38 = v30
	v39 = v5
	goto L10
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
	v50 = v38 + v45<<(uint(int32(4))%32) - int32(-64)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v55 == int32(0) {
		v78 = v54
		v79 = v55
		goto L14
	} else {
		goto L15
	}
L11:
	;
	goto L7
L12:
	;
	if v192 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L13:
	;
	if v79-v78 != 0 {
		v192 = v37
		goto L12
	} else {
		goto L21
	}
L14:
	;
	goto L13
L15:
	;
	if v54 != v55 {
		v78 = v54
		v79 = v55
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v59 = int32(1)
	v63 = v50 + v59
	v64 = v51 + v59
	goto L17
L17:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v68 == int32(0) {
		v78 = v67
		v79 = v68
		goto L14
	} else {
		goto L19
	}
L18:
	;
	v78 = v67
	v79 = v68
	goto L14
L19:
	;
	v71 = int32(1)
	if v67 == v68 {
		v63 = v63 + v71
		v64 = v64 + v71
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
	v83 = v38 + int32(32)
	if v81 == v83 {
		v192 = v37
		goto L12
	} else {
		goto L22
	}
L22:
	;
	v86 = v81
	goto L23
L23:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v97 = int32(4)
	v99 = v86 - v96<<(uint(v97)%32)
	v101 = v99 - int32(32)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99-v97)), 0, 4)))
	v109 = v101 + v104<<(uint(v97)%32) + int32(40)
	v112 = F___pthread_rwlock_trywrlock(m, v109)
	mBase = m.M
	if v112 != int32(10) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407552, 0, 4)))
	v192 = v187
	goto L12
L25:
	;
	v179 = F_my_hash_delete(m, int32(27407564), v101)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L50
	}
L26:
	;
	goto L25
L27:
	;
	v117 = int32(-100)
	goto L28
L28:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v119 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v132 = F___pthread_rwlock_trywrlock(m, v109)
	mBase = m.M
	if v132 != int32(10) {
		goto L26
	} else {
		goto L36
	}
L30:
	;
	goto L29
L31:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v122 != 0 {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v123 = base.AtomicFence(m)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v124 == int32(0) {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v127 != 0 {
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v128 = base.AtomicFence(m)
	v130 = v117 + int32(2)
	if v130 != 0 {
		v117 = v130
		goto L28
	} else {
		goto L35
	}
L35:
	;
	goto L30
L36:
	;
	goto L37
L37:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v138 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L26
L39:
	;
	v172 = F___pthread_rwlock_trywrlock(m, v109)
	mBase = m.M
	if v172 == int32(10) {
		goto L37
	} else {
		goto L49
	}
L40:
	;
	goto L41
L41:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	v148 = base.AtomicRmwCmpxchg32(m, v109, int32(4), v144, v144+int32(1))
	if v144 != v148 {
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v151 = v138 | int32(-2147483648)
	v153 = base.AtomicRmwCmpxchg32(m, v109, int32(0), v138, v151)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	v155 = F___timedwait(m, v109, v151)
	mBase = m.M
	goto L44
L43:
	;
	goto L42
L44:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	v163 = base.AtomicRmwCmpxchg32(m, v109, int32(4), v159, v159-int32(1))
	if v159 != v163 {
		goto L44
	} else {
		goto L46
	}
L45:
	;
	if v155 == int32(0) {
		goto L39
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	if v155 != int32(27) {
		goto L26
	} else {
		goto L48
	}
L48:
	;
	goto L39
L49:
	;
	goto L38
L50:
	;
	F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m, int32(27407404), v101)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
	if v184 != v83 {
		v86 = v184
		goto L23
	} else {
		goto L52
	}
L52:
	;
	goto L24
L53:
	;
	v210 = base.B2i32(v192 != v208)
	v211 = v209 & v210
	if v192 != v208 {
		v37 = v192
		v38 = v208
		v39 = v211
		goto L10
	} else {
		goto L60
	}
L54:
	;
	v208 = int32(0)
	v209 = v39
	goto L53
L55:
	;
	goto L56
L56:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	if v202 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v203 = v44
	goto L59
L58:
	;
	v203 = v192
	goto L59
L59:
	;
	v208 = v203
	v209 = base.B2i32(v202 == int32(0)) | v39
	goto L53
L60:
	;
	if v209&int32(1) != 0 {
		v37 = v192
		v38 = v208
		v39 = v211
		goto L10
	} else {
		goto L61
	}
L61:
	;
	goto L11
L62:
	;
	v256 = int32(27407496)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407496, 0, 4)))
	v260 = v258 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407496, 0, 4))) = v260
	if v260 != 0 {
		goto L72
	} else {
		goto L73
	}
L63:
	;
	v236 = F___private_cond_signal(m, v230, int32(1))
	mBase = m.M
	goto L62
L64:
	;
	goto L65
L65:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407444, 12, 4)))
	if v237 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v239 = int32(27407452)
	goto L69
L67:
	;
	goto L68
L68:
	;
	goto L62
L69:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407452, 0, 4)))
	v246 = base.AtomicRmwCmpxchg32(m, v239, int32(0), v242, v242+int32(1))
	if v242 != v246 {
		goto L69
	} else {
		goto L71
	}
L70:
	;
	F___wasilibc_futex_wake_wasix(m, v239, int32(1))
	mBase = m.M
	goto L68
L71:
	;
	goto L70
L72:
	;
	v272 = F___pthread_mutex_unlock(m, int32(27407508))
	mBase = m.M
	goto L5
L73:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4)))
	if v263 != int32(1) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	F__ZN11Query_cache10free_cacheEv(m)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L1
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4))) = int32(2)
	goto L72
L76:
	;
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v286&int64(-4398046773249) | int64(4398046511104)
	v293 = m.G0
	v295 = v293 - int32(3184)
	m.G0 = v295
	v297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 3176, 8))) = v297
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v299 & int64(-2147483649)
	goto L80
L77:
	;
	goto L78
L78:
	;
	return
L79:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v299
	m.G0 = v295 + int32(3184)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v286
	goto L78
L80:
	;
	v303 = F__ZL26open_proc_table_for_updateP3THD(m, l0)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L79
L82:
	;
	v439 = int32(m.ExcTag)
	v440 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v295
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v299
	{
		m.ExcTag = uint32(v439)
		m.ExcVals[0] = uint64(v440)
		m.ExcPending = 1
	}
	goto L1
L83:
	;
	if v303 == int32(0) {
		goto L79
	} else {
		goto L84
	}
L84:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 116, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 48, 4)))
	v315 = m.T0[v314].(func(*base.Module, int32, int32, int32, int32) int32)(m, v308, v309, v310, v312)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L82
	} else {
		goto L85
	}
L85:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 116, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 112, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 72, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 16, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 396, 4)))
	v326 = m.T0[v325].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v318, v295, v321, v322, int32(0))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	v331 = F__ZN7handler13ha_index_initEjb(m, v328, int32(0), int32(1))
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L82
	} else {
		goto L87
	}
L87:
	;
	if v331 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 36, 4)))
	v339 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v335, v336, v295, int32(1), int32(0))
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L82
	} else {
		goto L92
	}
L89:
	;
	goto L90
L90:
	;
	v418 = F__Z17trans_commit_stmtP3THD(m, l0)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L82
	} else {
		goto L106
	}
L91:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 388, 4))) = int32(64)
	v397 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 404, 4))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 352, 4))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 332, 4))) = v397
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 636, 4)))
	v405 = m.T0[v404].(func(*base.Module, int32) int32)(m, v394)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L82
	} else {
		goto L105
	}
L92:
	;
	if v339 != 0 {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v346 = int32(0)
	goto L96
L94:
	;
	v367 = int32(27473240)
	v368 = F___pthread_mutex_lock(m, v367)
	mBase = m.M
	v369 = int32(18561400)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561400, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561400, 0, 4))) = v371 + int32(1)
	v376 = F___pthread_mutex_unlock(m, v367)
	mBase = m.M
	goto L103
L95:
	;
	if v346 == int32(0) {
		goto L91
	} else {
		goto L102
	}
L96:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 36, 4)))
	v354 = F__ZN7handler13ha_delete_rowEPKh(m, v352, v353)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L82
	} else {
		goto L98
	}
L97:
	;
	goto L94
L98:
	;
	if v354 != 0 {
		goto L95
	} else {
		goto L99
	}
L99:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 36, 4)))
	v358 = F__ZN7handler18ha_index_next_sameEPhPKhj(m, v356, v357, v295, v321)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L82
	} else {
		goto L100
	}
L100:
	;
	if v358 == int32(0) {
		v346 = int32(1)
		goto L96
	} else {
		goto L101
	}
L101:
	;
	goto L97
L102:
	;
	goto L94
L103:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 340, 4)))
	v381 = m.T0[v380].(func(*base.Module, int32, int32) int32)(m, v377, int32(22))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L82
	} else {
		goto L104
	}
L104:
	;
	goto L91
L105:
	;
	goto L90
L106:
	;
	v420 = F__Z19close_thread_tablesP3THD(m, l0)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L82
	} else {
		goto L107
	}
L107:
	;
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, l0+int32(296), v295+int32(3176))
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L82
	} else {
		goto L108
	}
L108:
	;
	goto L81
}
func F__Z21fsp_shrink_temp_spacev(m *base.Module) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v125 int32
	_ = v125
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v140 int32
	_ = v140
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v227 int64
	_ = v227
	var v229 int64
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v252 int64
	_ = v252
	var v258 int32
	_ = v258
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v299 int64
	_ = v299
	var v302 int64
	_ = v302
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v341 int32
	_ = v341
	var v345 int64
	_ = v345
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v426 int64
	_ = v426
	var v433 int32
	_ = v433
	var v434 int64
	_ = v434
	var v436 int64
	_ = v436
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int64
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v466 int32
	_ = v466
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int64
	_ = v608
	var v610 int64
	_ = v610
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v660 int32
	_ = v660
	var v661 int64
	_ = v661
	var v665 int32
	_ = v665
	var v684 int32
	_ = v684
	v1 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(768)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 764, 4))) = v1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	goto L2
L1:
	;
	F__ZN5mtr_tD2Ev(m, v26)
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L140
	} else {
		goto L142
	}
L2:
	;
	goto L5
L3:
	;
	goto L1
L4:
	;
	v660 = int32(m.ExcTag)
	v661 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	F__ZN5mtr_tD2Ev(m, v26)
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L140
	} else {
		goto L141
	}
L5:
	;
	v26 = v19 + int32(40)
	v27 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 688, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = v19 + int32(72)
	v42 = v19 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 176, 4))) = v42
	v45 = v19 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 164, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 172, 4))) = v42
	goto L8
L6:
	;
	v49 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 688, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = v49
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 2))) = uint16(v49)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v49
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 712, 4))) = v49
	v66 = v19 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 176, 4))) = v66
	v69 = v19 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 164, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 172, 4))) = v66
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))))
	v75 = v73 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))) = uint8(v75)
	goto L9
L8:
	;
	goto L6
L9:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))))
	v79 = v77 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))) = uint8(v79)
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v26, v24)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v86 = F__Z20fsp_traverse_extentsP11fil_space_tPjP5mtr_tP17fsp_xdes_old_page(m, v24, v19+int32(764), v26, int32(0))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v86
	if v86 != 0 {
		v620 = v86
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v636 = F__Z9ut_strerr7dberr_t(m, v620)
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L4
	} else {
		goto L137
	}
L13:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550024, 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550020, 0, 4)))
	if v90 == v92 {
		v201 = v1
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4)))
	if base.Ui32(v201) < base.Ui32(v210) {
		goto L27
	} else {
		goto L28
	}
L15:
	;
	v96 = base.I32_div_s(v90-v92, int32(208))
	if base.Ui32(int32(4)) <= base.Ui32(v96) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v102 = v96 & int32(-4)
	v103 = v92 + int32(648)
	v110 = v102
	v112, v112__h = 0x0, 0x0
	goto L19
L17:
	;
	v157 = v1
	v158 = v1
	goto L18
L18:
	;
	v172 = v158*int32(208) + v92 + int32(24)
	v173 = v96 - v158
	v179 = v157
	goto L23
L19:
	;
	v125 = int32(0)
	v136, v136__h = base.Simd_p_fx176(m, v103-int32(624), v103-int32(416), v103-int32(208), v103, v112, v112__h)
	v140 = v110 - int32(4)
	if v140 != 0 {
		v103 = v103 + int32(832)
		v110 = v140
		v112, v112__h = v136, v136__h
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v143, v143__h = base.Simd_p_fx96(m, v136, v136__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v143, v143__h)
	v148 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v96 == v102 {
		v201 = v148
		goto L14
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	v157 = v148
	v158 = v102
	goto L18
L23:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v189 = v188 + v179
	v193 = v173 - int32(1)
	if v193 != 0 {
		v172 = v172 + int32(208)
		v173 = v193
		v179 = v189
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v201 = v189
	goto L14
L25:
	;
	goto L24
L26:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 4)))
	if base.Ui32(v212) < base.Ui32(v201) {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 764, 4)))
	if base.Ui32(v212) < base.Ui32(v210) {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	F__ZN5mtr_t6commitEv(m, v26)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L4
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	goto L1
L32:
	;
	v219 = v201
	goto L34
L33:
	;
	v219 = v212
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v217
	F__Z21sql_print_informationPKcz(m, int32(8497446), v19+int32(16))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L4
	} else {
		goto L35
	}
L35:
	;
	v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4))))
	v229 = v227 << (uint(int64(32)) % 64)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	if v233 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 168, 4)))
	v285 = int32(8)
	v289 = int32(base.Ui32((v219^base.I32_rotr(v219, int32(16)))&int32(-16711936))>>(uint(v285)%32)) ^ base.I32_rotr(v219, v285)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 46, 4))) = v289
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 76, 4)))
	if base.Ui32(v219) < base.Ui32(v291) {
		goto L52
	} else {
		goto L53
	}
L37:
	;
	if v268 != 0 {
		v278 = v268
		goto L36
	} else {
		goto L49
	}
L38:
	;
	goto L37
L39:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	v235 = v234
	v239 = v233
	goto L42
L40:
	;
	goto L41
L41:
	;
	v268 = int32(0)
	goto L38
L42:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(4))), 0, 4)))
	v244 = v242 & int32(-17)
	if base.B2i32(v244 != int32(2))&base.B2i32(int32(4) != v244) == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 8)))
	if v252 == v229 {
		v268 = v251
		goto L38
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v258 = v239 - int32(1)
	if v258 != 0 {
		v235 = v235 + int32(8)
		v239 = v258
		goto L42
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	goto L43
L49:
	;
	v275 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v229, int32(4), int32(0), int32(16), v26, v19+int32(36))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L4
	} else {
		goto L50
	}
L50:
	;
	if v275 != 0 {
		v278 = v275
		goto L36
	} else {
		goto L51
	}
L51:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	v620 = v277
	goto L12
L52:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 50, 4))) = v289
	goto L54
L53:
	;
	goto L54
L54:
	;
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v299) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v374 = F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t(m, v278, int32(62), v219, v26)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L4
	} else {
		goto L73
	}
L56:
	;
	v302 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v278, int32(16), 8))), uint64(v302))
	goto L55
L57:
	;
	goto L58
L58:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))))
	v307 = v305 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))) = uint8(v307)
	if v305&int32(3) == int32(1) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	goto L55
L60:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	if v313 == int32(0) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	v321 = v318
	v322 = v313 << (uint(int32(3)) % 32)
	goto L62
L62:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	if v325 != v278 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L59
L64:
	;
	v357 = int32(8)
	v360 = v322 - v357
	if v360 != 0 {
		v321 = v321 + v357
		v322 = v360
		goto L62
	} else {
		goto L72
	}
L65:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(4))), 0, 4)))
	if v329&int32(6) == int32(0) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	if v329&int32(16) != 0 {
		goto L59
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(4))), 0, 4))) = v329 | int32(16)
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))))
	if v341&int32(8) != 0 {
		goto L59
	} else {
		goto L68
	}
L68:
	;
	v345 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v278, int32(16), 8)))))
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))))
	if base.Ui64(v345) < base.Ui64(int64(2)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v353 = int32(8)
	goto L71
L70:
	;
	v353 = int32(0)
	goto L71
L71:
	;
	v354 = v346&int32(247) | v353
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))) = uint8(v354)
	goto L55
L72:
	;
	goto L63
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v374
	if v374 != 0 {
		v620 = v374
		goto L12
	} else {
		goto L74
	}
L74:
	;
	v378 = F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t(m, v278, int32(78), v219, v26)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L4
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v378
	if v378 != 0 {
		v620 = v378
		goto L12
	} else {
		goto L76
	}
L76:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
	v382 = F__ZL14fsp_xdes_resetjjP5mtr_t(m, v381, v219, v26)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L4
	} else {
		goto L77
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v382
	if v382 != 0 {
		v620 = v382
		goto L12
	} else {
		goto L78
	}
L78:
	;
	v385 = m.G0
	v387 = v385 - int32(48)
	m.G0 = v387
	v390 = v24 + int32(140)
	F__ZNSt3__25mutex4lockEv(m, v390)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L4
	} else {
		goto L79
	}
L79:
	;
	v394 = v387 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 36, 4))) = v394
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 40, 8))) = int64(0)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 164, 4)))
	v400 = v24 + int32(168)
	if v398 != v400 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v404 = v398
	goto L83
L81:
	;
	goto L82
L82:
	;
	v528 = v24 + int32(164)
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4)))
	if v529 != 0 {
		goto L114
	} else {
		goto L115
	}
L83:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 16, 4)))
	if base.Ui32(v420) < base.Ui32(v219) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L82
L85:
	;
	goto L89
L86:
	;
	goto L87
L87:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 4)))
	if v457 != 0 {
		goto L103
	} else {
		goto L104
	}
L88:
	;
	goto L87
L89:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 20, 4)))
	if base.Ui32(v219) <= base.Ui32(v422) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L88
L91:
	;
	v442 = int32(m.ExcTag)
	v443 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v387
	v447 = v387 + int32(36)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 40, 4)))
	if v448 != 0 {
		goto L98
	} else {
		goto L99
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 32, 4))) = v219 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 28, 4))) = v420
	v426 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 8, 8))) = v426
	F__ZN9range_set9add_rangeE7range_t(m, v387+int32(36), v387+int32(8))
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L91
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v434 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 16, 8))) = v434
	v436 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 8))) = v436
	F__ZN9range_set9add_rangeE7range_t(m, v387+int32(36), v387)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L91
	} else {
		goto L96
	}
L95:
	;
	goto L88
L96:
	;
	goto L90
L97:
	;
	F__ZNSt3__25mutex6unlockEv(m, v390)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L4
	} else {
		goto L101
	}
L98:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v447, v449)
	mBase = m.M
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v447, v451)
	mBase = m.M
	F___wrap_free(m, v448)
	mBase = m.M
	goto L100
L99:
	;
	goto L100
L100:
	;
	goto L97
L101:
	;
	{
		m.ExcTag = uint32(v442)
		m.ExcVals[0] = uint64(v443)
		m.ExcPending = 1
	}
	goto L4
L102:
	;
	if v494 != v400 {
		v404 = v494
		goto L83
	} else {
		goto L112
	}
L103:
	;
	v466 = v457
	goto L106
L104:
	;
	goto L105
L105:
	;
	v475 = v404
	goto L109
L106:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4)))
	if v474 != 0 {
		v466 = v474
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v494 = v466
	goto L102
L109:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 8, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4)))
	if v475 != v492 {
		v475 = v491
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v494 = v491
	goto L102
L111:
	;
	goto L110
L112:
	;
	goto L84
L113:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 164, 4))) = v535
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4))) = v537
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4))) = v539
	if v539 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L114:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v528, v530)
	mBase = m.M
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v528, v532)
	mBase = m.M
	F___wrap_free(m, v529)
	mBase = m.M
	goto L116
L115:
	;
	goto L116
L116:
	;
	goto L113
L117:
	;
	v553 = v387 + int32(36)
	if v551 != 0 {
		goto L122
	} else {
		goto L123
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4))) = v400
	v551 = v537
	goto L117
L119:
	;
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 8, 4))) = v400
	v545 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 40, 4))) = v545
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 36, 4))) = v394
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 44, 4))) = v545
	v551 = v545
	goto L117
L121:
	;
	F__ZNSt3__25mutex6unlockEv(m, v390)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L4
	} else {
		goto L125
	}
L122:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v553, v554)
	mBase = m.M
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v553, v556)
	mBase = m.M
	F___wrap_free(m, v551)
	mBase = m.M
	goto L124
L123:
	;
	goto L124
L124:
	;
	goto L121
L125:
	;
	m.G0 = v387 + int32(48)
	F__Z21buf_LRU_truncate_tempj(m, v219)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L4
	} else {
		goto L126
	}
L126:
	;
	v567 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 4))) = v219
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 76, 4)))
	if base.Ui32(v219) < base.Ui32(v569) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 76, 4))) = v219
	goto L129
L128:
	;
	goto L129
L129:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 168, 4)))
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 62, 4)))
	v579 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 72, 4))) = int32(base.Ui32((v573^base.I32_rotr(v573, int32(16)))&int32(-16711936))>>(uint(v579)%32)) ^ base.I32_rotr(v573, v579)
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550024, 0, 4)))
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550020, 0, 4)))
	if v586 == v588 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L4
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586-int32(184))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4))) = v219
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
	v598 = v594 - v201 + v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 16, 4))) = v598
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586-int32(188))), 0, 4))) = v598
	v604 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 4, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 8, 4)))
	v608 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 16, 4))))
	v610 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4))))
	F__Z16os_file_truncatePKciyb(m, v606, v607, v608<<(uint(v610)%64))
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L4
	} else {
		goto L134
	}
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	F__ZN5mtr_t6commitEv(m, v26)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L4
	} else {
		goto L135
	}
L135:
	;
	F__Z21sql_print_informationPKcz(m, int32(8414519), int32(0))
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L4
	} else {
		goto L136
	}
L136:
	;
	goto L1
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v636
	F__Z17sql_print_warningPKcz(m, int32(8509007), v19)
	mBase = m.M
	v641 = m.ExcPending
	if v641 != 0 {
		goto L4
	} else {
		goto L138
	}
L138:
	;
	F__ZN5mtr_t6commitEv(m, v26)
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L4
	} else {
		goto L139
	}
L139:
	;
	goto L3
L140:
	;
	return
L141:
	;
	{
		m.ExcTag = uint32(v660)
		m.ExcVals[0] = uint64(v661)
		m.ExcPending = 1
	}
	goto L140
L142:
	;
	m.G0 = v19 + int32(768)
	return
}
func F__Z21fts_drop_index_tablesP5trx_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v16 int64
	_ = v16
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	v6 = m.G0
	v8 = v6 - int32(704)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 664, 4))) = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 692, 4))) = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 672, 8))) = v13
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 680, 8))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8818811)
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(1))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		v27 = int32(0)
		v29 = F__ZL14fts_drop_tableP5trx_tPKcb(m, l0, v8, v27)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			if v29 == int32(0) {
				v35 = v27
			} else {
				if v29 == int32(1000) {
					v35 = v27
				} else {
					v35 = v29
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8817093)
			F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(1))
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				v44 = F__ZL14fts_drop_tableP5trx_tPKcb(m, l0, v8, int32(0))
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					if v44 == int32(0) {
						v50 = v35
					} else {
						if v44 == int32(1000) {
							v50 = v35
						} else {
							v50 = v44
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8815328)
					F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(1))
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						v59 = F__ZL14fts_drop_tableP5trx_tPKcb(m, l0, v8, int32(0))
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							if v59 == int32(0) {
								v65 = v50
							} else {
								if v59 == int32(1000) {
									v65 = v50
								} else {
									v65 = v59
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8813927)
							F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(1))
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								v74 = F__ZL14fts_drop_tableP5trx_tPKcb(m, l0, v8, int32(0))
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									if v74 == int32(0) {
										v80 = v65
									} else {
										if v74 == int32(1000) {
											v80 = v65
										} else {
											v80 = v74
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8813235)
									F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(1))
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										return int32(0)
									} else {
										v89 = F__ZL14fts_drop_tableP5trx_tPKcb(m, l0, v8, int32(0))
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return int32(0)
										} else {
											if v89 == int32(0) {
												v95 = v80
											} else {
												if v89 == int32(1000) {
													v95 = v80
												} else {
													v95 = v89
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8810937)
											F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(1))
											mBase = m.M
											v102 = m.ExcPending
											if v102 != 0 {
												return int32(0)
											} else {
												v104 = F__ZL14fts_drop_tableP5trx_tPKcb(m, l0, v8, int32(0))
												mBase = m.M
												v105 = m.ExcPending
												if v105 != 0 {
													return int32(0)
												} else {
													if v104 == int32(0) {
														v110 = v95
													} else {
														if v104 == int32(1000) {
															v110 = v95
														} else {
															v110 = v104
														}
													}
													m.G0 = v8 + int32(704)
													return v110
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
		}
	}
}
func F__Z21fts_optimize_shutdownv(m *base.Module) {
	mBase := m.M
	_ = mBase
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
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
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
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v285 int64
	_ = v285
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int64
	_ = v297
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	goto L1
L1:
	;
	v6 = int32(18741824)
	v9 = F___pthread_rwlock_tryrdlock(m, v6)
	mBase = m.M
	if v9 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v82 = F___pthread_mutex_lock(m, v81)
	mBase = m.M
	v84 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570216, 0, 1))) = uint8(v84)
	goto L29
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v14 = int32(-100)
	goto L7
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v16 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v29 = F___pthread_rwlock_tryrdlock(m, v6)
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
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v19 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v20 = base.AtomicFence(m)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v21 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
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
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v36 = int32(2147483647)
	if v35&v36 != v36 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v71 = F___pthread_rwlock_tryrdlock(m, v6)
	mBase = m.M
	if v71 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v47 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v43, v43+int32(1))
	if v43 != v47 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v49 = int32(-1)
	v51 = base.AtomicRmwCmpxchg32(m, v6, int32(0), v35, v49)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v54 = F___timedwait(m, v6, v49)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v62 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v58, v58-int32(1))
	if v58 != v62 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v54 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v54 != int32(27) {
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
	v86 = int32(18741824)
	goto L33
L30:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570220, 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	m.T0[v125].(func(*base.Module, int32))(m, v123)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L45
	} else {
		goto L46
	}
L32:
	;
	goto L30
L33:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v98 = int32(1)
	v102 = v97 & int32(2147483647)
	if v102 != v98 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v109 != 0 {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	v105 = v97 - v98
	goto L37
L36:
	;
	v105 = int32(0)
	goto L37
L37:
	;
	if v102 != int32(2147483647) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v109 = v105
	goto L40
L39:
	;
	v109 = int32(0)
	goto L40
L40:
	;
	v111 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v97, v109)
	if v111 != v97 {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	goto L34
L42:
	;
	goto L32
L43:
	;
	v113 = int32(0)
	if base.B2i32(v96 == v113)&base.B2i32(v113 <= v97) != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	F___wasilibc_futex_wake_wasix(m, v86, v102)
	mBase = m.M
	goto L42
L45:
	;
	return
L46:
	;
	F__ZN5tpool10task_group14cancel_pendingEPNS_4taskE(m, int32(27569984), int32(27570112))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v132 = int32(0)
	v135 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v132, int32(40), v132)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L45
	} else {
		goto L49
	}
L48:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(36))), 0, 4)))
	v154 = v152 + int32(16)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(24))), 0, 4)))
	if base.Ui32(v157) < base.Ui32(v154) {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	if v135 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v149 = v140
	goto L48
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v135
	v149 = v135
	goto L48
L53:
	;
	v160 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v135, int32(12))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L45
	} else {
		goto L56
	}
L54:
	;
	v167 = v149
	v168 = v154
	v169 = v152
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(36))), 0, 4))) = v168
	v173 = v167 + v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = v135
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8))) = int64(0)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb(m, v178, v173, v135, int32(1))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L45
	} else {
		goto L57
	}
L56:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(36))), 0, 4)))
	v167 = v160
	v168 = v164 + int32(16)
	v169 = v164
	goto L55
L57:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
	m.T0[v186].(func(*base.Module, int32, int32))(m, v183, int32(27570112))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L45
	} else {
		goto L58
	}
L58:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	if v190 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	goto L62
L60:
	;
	goto L61
L61:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570228, 0, 4)))
	F__Z22destroy_background_thdP3THD(m, v207)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L45
	} else {
		goto L66
	}
L62:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v199 = F___pthread_cond_timedwait(m, int32(27570232), v197, int32(0))
	mBase = m.M
	goto L64
L63:
	;
	goto L61
L64:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	if v201 != 0 {
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v211 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570228, 0, 4))) = v211
	v213 = int32(27570232)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570232, 0, 4)))
	if v216 == v211 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v263 = int32(27569976)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v265 = F___pthread_mutex_unlock(m, v264)
	mBase = m.M
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	goto L82
L68:
	;
	goto L67
L69:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570232, 12, 4)))
	if v219 == int32(0) {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v223 = int32(27570244)
	goto L71
L71:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570244, 0, 4)))
	v231 = base.AtomicRmwCmpxchg32(m, v223, int32(0), v227, v227|int32(-2147483648))
	if v227 != v231 {
		goto L71
	} else {
		goto L73
	}
L72:
	;
	v234 = int32(27570240)
	goto L74
L73:
	;
	goto L72
L74:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570240, 0, 4)))
	v242 = base.AtomicRmwCmpxchg32(m, v234, int32(0), v238, v238+int32(1))
	if v238 != v242 {
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v244 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v234, v244)
	mBase = m.M
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570244, 0, 4)))
	if v246&v244 == int32(0) {
		goto L68
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v252 = v246
	goto L78
L78:
	;
	F___wait(m, v223, int32(0), v252)
	mBase = m.M
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570244, 0, 4)))
	if v256&int32(2147483647) != 0 {
		v252 = v256
		goto L78
	} else {
		goto L80
	}
L79:
	;
	goto L68
L80:
	;
	goto L79
L81:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 28, 4)))
	if v274 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	goto L84
L84:
	;
	goto L81
L85:
	;
	if v267 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L86:
	;
	F_dlfree(m, v274)
	mBase = m.M
	goto L85
L87:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v278 == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v282 = F_malloc_usable_size(m, v274)
	mBase = m.M
	v285 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v282))
	goto L86
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4))) = int32(0)
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570220, 0, 4)))
	if v303 != 0 {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	F_dlfree(m, v267)
	mBase = m.M
	goto L89
L91:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v290 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v294 = F_malloc_usable_size(m, v267)
	mBase = m.M
	v297 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v294))
	goto L90
L93:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 12, 4)))
	m.T0[v305].(func(*base.Module, int32))(m, v303)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L45
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570220, 0, 4))) = int32(0)
	return
L96:
	;
	goto L95
}
func F__Z21innobase_trx_allocateP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int64
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	v4 = F__Z10trx_createv(m)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1464, 4))) = l0
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755724, 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755744, 0, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, l0, v10)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1432, 1))))
			v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
			if v20&int64(67108864) == int64(0) {
				v25 = int32(8)
			} else {
				v25 = int32(0)
			}
			v26 = v15&int32(-9) | v25
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1432, 1))) = uint8(v26)
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
			if v32&int64(134217728) == int64(0) {
				v37 = int32(16)
			} else {
				v37 = int32(0)
			}
			v38 = v26&int32(239) | v37
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1432, 1))) = uint8(v38)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756564, 0, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756572, 0, 4)))
			v44 = m.T0[v43].(func(*base.Module, int32, int32) int32)(m, l0, v41)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1432, 1))))
				v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
				v54 = v46&int32(251) | v49<<(uint(int32(2))%32)&int32(4)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1432, 1))) = uint8(v54)
				return v4
			}
		}
	}
}
func F__Z21join_init_read_recordP13st_join_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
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
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v170 int64
	_ = v170
	var v173 int64
	_ = v173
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
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v272 int32
	_ = v272
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v310 int32
	_ = v310
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v366 int64
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int64
	_ = v369
	var v370 int32
	_ = v370
	var v371 int64
	_ = v371
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391, v391__h uint64
	_, _ = v391, v391__h
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v419 int32
	_ = v419
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v530 int32
	_ = v530
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var __phi617 int32
	_ = __phi617
	var v618 int32
	_ = v618
	var __phi618 int32
	_ = __phi618
	var v620 int32
	_ = v620
	var __phi620 int32
	_ = __phi620
	var v622 int32
	_ = v622
	var __phi622 int32
	_ = __phi622
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v667 int32
	_ = v667
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v759 int32
	_ = v759
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v839 int32
	_ = v839
	var v840 int64
	_ = v840
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v850 int32
	_ = v850
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v907, v907__h uint64
	_, _ = v907, v907__h
	var v910 int32
	_ = v910
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v944 int32
	_ = v944
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v958 int32
	_ = v958
	var v983 int32
	_ = v983
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1041 int64
	_ = v1041
	var v1043 int64
	_ = v1043
	var v1045 int64
	_ = v1045
	var v1048 int64
	_ = v1048
	var v1053 int64
	_ = v1053
	var v1055 int64
	_ = v1055
	var v1056 int64
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1077 int32
	_ = v1077
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var __phi1110 int32
	_ = __phi1110
	var v1111 int32
	_ = v1111
	var __phi1111 int32
	_ = __phi1111
	var v1113 int32
	_ = v1113
	var __phi1113 int32
	_ = __phi1113
	var v1115 int32
	_ = v1115
	var __phi1115 int32
	_ = __phi1115
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1156 int32
	_ = v1156
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1194 int32
	_ = v1194
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1264 int32
	_ = v1264
	var __phi1264 int32
	_ = __phi1264
	var v1265 int32
	_ = v1265
	var __phi1265 int32
	_ = __phi1265
	var v1267 int32
	_ = v1267
	var __phi1267 int32
	_ = __phi1267
	var v1269 int32
	_ = v1269
	var __phi1269 int32
	_ = __phi1269
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1310 int32
	_ = v1310
	var v1340 int32
	_ = v1340
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1431 int32
	_ = v1431
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1438 int32
	_ = v1438
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1445 int32
	_ = v1445
	var v1450 int32
	_ = v1450
	var v1455 int32
	_ = v1455
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1489 int32
	_ = v1489
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1499 int32
	_ = v1499
	var v1526 int32
	_ = v1526
	var v1527 int32
	_ = v1527
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1542 int32
	_ = v1542
	var v1573 int32
	_ = v1573
	var v1599 int32
	_ = v1599
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1642 int32
	_ = v1642
	var v1643 int64
	_ = v1643
	var v1646 int32
	_ = v1646
	var v1649 int32
	_ = v1649
	var v1651 int32
	_ = v1651
	var v1653 int32
	_ = v1653
	var v1659 int32
	_ = v1659
	var v1662 int32
	_ = v1662
	var v1688 int32
	_ = v1688
	var v1691 int32
	_ = v1691
	var v1693 int32
	_ = v1693
	var v1695 int32
	_ = v1695
	var v1701 int32
	_ = v1701
	var v1703 int32
	_ = v1703
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1732 int32
	_ = v1732
	var v1734 int32
	_ = v1734
	var v1735 int32
	_ = v1735
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1740 int64
	_ = v1740
	var v1741 int32
	_ = v1741
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1756 int32
	_ = v1756
	var v1758 int32
	_ = v1758
	var v1781 int32
	_ = v1781
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1787 int32
	_ = v1787
	var v1788 int32
	_ = v1788
	var v1821 int32
	_ = v1821
	var v1822 int32
	_ = v1822
	var v1823 int32
	_ = v1823
	var v1829 int32
	_ = v1829
	var v1838 int32
	_ = v1838
	var v1848 int32
	_ = v1848
	var v1852 int32
	_ = v1852
	var v1868 int32
	_ = v1868
	var v1878 int32
	_ = v1878
	var v1879 int32
	_ = v1879
	var v1880 int32
	_ = v1880
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1890 int32
	_ = v1890
	var v1894 int32
	_ = v1894
	var v1895 int32
	_ = v1895
	var v1896 int32
	_ = v1896
	var v1899 int32
	_ = v1899
	var v1900 int32
	_ = v1900
	var v1901 int32
	_ = v1901
	var v1904 int32
	_ = v1904
	var v1905 int32
	_ = v1905
	var v1907 int64
	_ = v1907
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1914 int32
	_ = v1914
	var v1915 int32
	_ = v1915
	var v1916 int32
	_ = v1916
	var v1917 int32
	_ = v1917
	var v1918 int32
	_ = v1918
	var v1919 int32
	_ = v1919
	var v1926 int32
	_ = v1926
	var v1927 int32
	_ = v1927
	var v1928 int32
	_ = v1928
	var v1933 int32
	_ = v1933
	var v1936 int32
	_ = v1936
	var v1939 int32
	_ = v1939
	var v1940 int32
	_ = v1940
	var v1941 int32
	_ = v1941
	var v1942 int32
	_ = v1942
	var v1945 int32
	_ = v1945
	var v1948 int32
	_ = v1948
	var v1949 int32
	_ = v1949
	var v1950 int32
	_ = v1950
	var v1951 int32
	_ = v1951
	var v1952 int32
	_ = v1952
	var v1953 int32
	_ = v1953
	var v1958 int32
	_ = v1958
	var v1959 int32
	_ = v1959
	var v1960 int32
	_ = v1960
	var v1961 int32
	_ = v1961
	var v1964 int32
	_ = v1964
	var v1965 int32
	_ = v1965
	var v1966 int32
	_ = v1966
	var v1967 int32
	_ = v1967
	var v1969 int32
	_ = v1969
	var v1970 int32
	_ = v1970
	var v1971 int32
	_ = v1971
	var v1972 int32
	_ = v1972
	var v1974 int32
	_ = v1974
	var v1975 int32
	_ = v1975
	var v1976 int32
	_ = v1976
	var v1977 int32
	_ = v1977
	var v1978 int32
	_ = v1978
	var v1979 int32
	_ = v1979
	var v1980 int32
	_ = v1980
	var v1981 int32
	_ = v1981
	var v1985 int32
	_ = v1985
	var v1986 int32
	_ = v1986
	var v1991 int32
	_ = v1991
	var v1992 int32
	_ = v1992
	var v1996 int32
	_ = v1996
	var v1997 int32
	_ = v1997
	var v1998 int32
	_ = v1998
	var v2006 int32
	_ = v2006
	v2 = int32(0)
	v28 = int32(1)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 1))))
	if v30 == v28 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v2006
L2:
	;
	v33 = m.G0
	v35 = v33 - int32(160)
	m.G0 = v35
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(72))), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 368, 4)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549844, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 7164, 8))) = base.I64_rotl(v43, int64(32))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	v48 = int32(40)
	v53 = F_my_malloc(m, v47*v48+v48, int32(48))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v1852 = l0
	v1868 = v29
	v1878 = v2
	goto L4
L4:
	;
	v1879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1868)), 60, 4)))
	v1880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1868)), 56, 4)))
	if v1879 == v1880 {
		v1894 = v1878
		goto L324
	} else {
		goto L325
	}
L5:
	;
	m.G0 = v35 + int32(160)
	if v1823 != 0 {
		v2006 = v1829
		goto L1
	} else {
		goto L323
	}
L6:
	;
	return int32(0)
L7:
	;
	if v53 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v1822 = l0
	v1823 = int32(1)
	v1829 = v28
	v1838 = v29
	v1848 = v2
	goto L5
L9:
	;
	goto L10
L10:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v61 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v63 = v61
	v64 = v60
	v68 = v53
	v71 = v2
	v79 = v2
	goto L14
L12:
	;
	v135 = v53
	v138 = v2
	v146 = v2
	goto L13
L13:
	;
	v156 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 32, 4))) = v156
	if v146 != v156-v138 {
		goto L28
	} else {
		goto L29
	}
L14:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 284, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L6
	} else {
		goto L17
	}
L15:
	;
	v135 = v124
	v138 = v125
	v146 = v126
	goto L13
L16:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	if v128 != 0 {
		v63 = v128
		v64 = v127
		v68 = v124
		v71 = v125
		v79 = v126
		goto L14
	} else {
		goto L27
	}
L17:
	;
	if v91 != 0 {
		v124 = v68
		v125 = v71
		v126 = v79
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 196, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v95 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v124 = v68
	v125 = v71
	v126 = v79 + int32(1)
	goto L16
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4))) = v63
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 92, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 428, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v102)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = v106
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 92, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 424, 4)))
	m.T0[v116].(func(*base.Module, int32, int32, int32, int32))(m, v111, v41, v63+int32(4), v68)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v124 = v68 + int32(40)
	v125 = v71 + int32(1)
	v126 = v79
	goto L16
L27:
	;
	goto L15
L28:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 116, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 588, 4)))
	v183 = int32(2)
	v188 = v180 + v182<<(uint(v183)%32) - v146<<(uint(v183)%32)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	if v189 != 0 {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	if v162 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 416, 1))))
	if v164&int32(32) != 0 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 564, 4)))
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 1392, 8)))
	v170 = v168 + int64(1)
	if v170 == int64(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v173 = v168
	goto L34
L33:
	;
	v173 = v170
	goto L34
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 1384, 8))) = v173
	F_my_free(m, v53)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	v1822 = l0
	v1823 = int32(0)
	v1829 = v28
	v1838 = v29
	v1848 = v2
	goto L5
L36:
	;
	v191 = v189
	v192 = v188
	v194 = v156
	goto L39
L37:
	;
	v238 = v156
	goto L38
L38:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 4)))
	if v261 != 0 {
		goto L46
	} else {
		goto L47
	}
L39:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 176, 4)))
	v219 = m.T0[v218].(func(*base.Module, int32) int32)(m, v191)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L6
	} else {
		goto L41
	}
L40:
	;
	v238 = v230
	goto L38
L41:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 4)))
	if v222 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v228 = int32(1)
	goto L44
L43:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 12, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 484, 4)))
	v228 = base.B2i32(v225 != int32(0))
	goto L44
L44:
	;
	v230 = v228 + (v194 + v219)
	v232 = v192 + int32(4)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if v233 != 0 {
		v191 = v233
		v192 = v232
		v194 = v230
		goto L39
	} else {
		goto L45
	}
L45:
	;
	goto L40
L46:
	;
	v263 = v53
	v264 = v261
	v272 = v2
	goto L49
L47:
	;
	v310 = v2
	goto L48
L48:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 48, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4544, 8))) = int64(-1)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 10404, 4)))
	if v330 == int32(6) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 68, 2))))
	v294 = v289 + v272 + v291&int32(1)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+int32(72))), 0, 4)))
	if v299 != 0 {
		v263 = v263 + int32(40)
		v264 = v299
		v272 = v294
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v310 = v294
	goto L48
L51:
	;
	goto L50
L52:
	;
	F__ZN3THD12reset_killedEv(m, v41)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L6
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 320, 4)))
	v340 = m.T0[v339].(func(*base.Module, int32, int32) int32)(m, v336, int32(16))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L6
	} else {
		goto L56
	}
L55:
	;
	goto L54
L56:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 552, 4))) = int32(13)
	v346 = v53 + int32(32)
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 727, 1))))
	if v350 != 0 {
		v359 = int32(1)
		goto L60
	} else {
		goto L61
	}
L57:
	;
	v1729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v1730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1729)), 568, 4)))
	v1731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1730)), 8, 4)))
	v1732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1731)), 1432, 4)))
	if v1730 == v1732 {
		goto L308
	} else {
		goto L309
	}
L58:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 36, 4)))
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4))) = int32(18521900)
	v907, v907__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v35, int32(88), v907, v907__h)
	v910 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 2))) = uint16(v910)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(56))), 0, 4))) = v910
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(52))), 0, 4))) = v310 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(48))), 0, 4))) = v35 + int32(152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4))) = v35 + int32(156)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4))) = v35 + int32(60)
	goto L166
L59:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348+int32(36))), 0, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4))) = int32(18521900)
	v391, v391__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v35, int32(64), v391, v391__h)
	v394 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 2))) = uint16(v394)
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414828, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(24))), 0, 4))) = v394
	v404 = v238 + v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(20))), 0, 4))) = v404 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(16))), 0, 4))) = v35 + int32(152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v146 << (uint(int32(2)) % 32)
	v419 = (v404 + int32(7)) & int32(-8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v419 * base.I32_wrap_i64(v382)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v35 + int32(148)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v35 + int32(156)
	goto L71
L60:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397892, 0, 4)))
	if v359 == v361 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	v351 = int32(0)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 432, 4)))
	if v352 == v351 {
		v359 = v351
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(36))), 0, 4)))
	v359 = v357
	goto L60
L63:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348+int32(4))), 0, 4)))
	v366 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 192, 8)))
	v381 = v365
	v382 = v366
	goto L59
L64:
	;
	goto L65
L65:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 608, 4)))
	if v367 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 4, 4)))
	v899 = v368
	goto L58
L67:
	;
	goto L68
L68:
	;
	v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1976, 8)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 4, 4)))
	v371 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 192, 8)))
	if base.Ui64(v369) <= base.Ui64(v371*base.I64_extend_i32_u((v238+int32(7))&int32(-8)+int32(8))) {
		v899 = v370
		goto L58
	} else {
		goto L69
	}
L69:
	;
	v381 = v370
	v382 = v371
	goto L59
L70:
	;
	v885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 1))))
	if v885 != int32(1) {
		v1703 = v859
		goto L57
	} else {
		goto L159
	}
L71:
	;
	v430 = F_my_multi_malloc(m, int32(16), v35)
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v859 = v804
	goto L70
L73:
	;
	v839 = int32(m.ExcTag)
	v840 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v35
	v843 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 1))))
	if v843 == int32(1) {
		goto L151
	} else {
		goto L152
	}
L74:
	;
	if v430 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v859 = int32(1)
	goto L70
L76:
	;
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 72, 4))) = v404
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 4))) = v404
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4))) = v438
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4))) = int32(18521900)
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4)))
	v444 = v188
	v447 = v442
	goto L78
L78:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	if v470 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 640, 4)))
	v504 = m.T0[v503].(func(*base.Module, int32, int32) int32)(m, v381, int32(1))
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L73
	} else {
		goto L88
	}
L80:
	;
	goto L79
L81:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414828, 0, 4)))
	v477 = int32(0)
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 192, 4)))
	v484 = F_my_hash_init2(m, v474, v35+int32(84), v477, int32(18521900), v479, v477, v404, v477, v477, v477)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L73
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 176, 4)))
	v494 = m.T0[v493].(func(*base.Module, int32) int32)(m, v470)
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L73
	} else {
		goto L87
	}
L84:
	;
	if v484 == int32(0) {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 156, 4)))
	F_my_free(m, v488)
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L73
	} else {
		goto L86
	}
L86:
	;
	v859 = int32(1)
	goto L70
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4))) = v494
	v497 = int32(4)
	v444 = v444 + v497
	v447 = v447 + v497
	goto L78
L88:
	;
	v506 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 352, 4))) = v506
	if v504 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v510 = v506
	goto L91
L90:
	;
	v510 = int32(2)
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 404, 4))) = v510
	if v504 != 0 {
		v759 = v504
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 156, 4)))
	F_my_free(m, v784)
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		goto L73
	} else {
		goto L145
	}
L93:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 156, 4)))
	v530 = v514
	goto L94
L94:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 10404, 4)))
	if v542 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v530 = v667 + (v419 - v404)
	goto L94
L97:
	;
	v759 = int32(0)
	goto L92
L98:
	;
	F__ZN3THD17send_kill_messageEv(m, v388)
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L73
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 10632, 4)))
	if v545 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	goto L97
L102:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, v388+int32(10624), int32(0))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L73
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v549 = F__ZN7handler11ha_rnd_nextEPh(m, v381, v385)
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L73
	} else {
		goto L106
	}
L105:
	;
	goto L104
L106:
	;
	if v549 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	if v549 != int32(137) {
		v759 = v549
		goto L92
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	if v386 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L110:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 156, 4)))
	F_my_free(m, v553)
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L73
	} else {
		goto L111
	}
L111:
	;
	F_my_hash_free(m, v35+int32(84))
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L73
	} else {
		goto L112
	}
L112:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 340, 4)))
	v563 = m.T0[v562].(func(*base.Module, int32, int32) int32)(m, v381, int32(4))
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L73
	} else {
		goto L113
	}
L113:
	;
	v565 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 352, 4))) = v565
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 404, 4))) = v565
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 644, 4)))
	v572 = m.T0[v571].(func(*base.Module, int32) int32)(m, v381)
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L73
	} else {
		goto L114
	}
L114:
	;
	v859 = v565
	goto L70
L115:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4)))
	v586 = v530
	v587 = v188
	v589 = v584
	goto L121
L116:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 172, 4)))
	v578 = m.T0[v577].(func(*base.Module, int32) int32)(m, v386)
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L73
	} else {
		goto L117
	}
L117:
	;
	if v578 != 0 {
		goto L115
	} else {
		goto L118
	}
L118:
	;
	v580 = F__ZN7handler13ha_delete_rowEPKh(m, v381, v385)
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L73
	} else {
		goto L119
	}
L119:
	;
	if v580 == int32(0) {
		goto L94
	} else {
		goto L120
	}
L120:
	;
	v759 = v580
	goto L92
L121:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 4)))
	if v612 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v723 = F_my_hash_insert(m, v35+int32(84), v530)
	mBase = m.M
	v724 = m.ExcPending
	if v724 != 0 {
		goto L73
	} else {
		goto L143
	}
L123:
	;
	goto L122
L124:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	if v615 != 0 {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	goto L126
L126:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 4)))
	F__ZN5Field18make_sort_key_partEPhj(m, v612, v586, v701)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L73
	} else {
		goto L139
	}
L127:
	;
	__phi617 = v586
	__phi618 = v53
	__phi620 = v615
	__phi622 = v346
	v617 = __phi617
	v618 = __phi618
	v620 = __phi620
	v622 = __phi622
	goto L130
L128:
	;
	v667 = v586
	goto L129
L129:
	;
	v695 = F_my_hash_search(m, v35+int32(84), v530, v404)
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L73
	} else {
		goto L135
	}
L130:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 0, 4)))
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 92, 4)))
	v645 = m.T0[v644].(func(*base.Module, int32) int32)(m, v620)
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L73
	} else {
		goto L132
	}
L131:
	;
	v667 = v660
	goto L129
L132:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 416, 4)))
	m.T0[v651].(func(*base.Module, int32, int32, int32, int32, int32))(m, v645, v617, v647, v618, v35+int32(60))
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L73
	} else {
		goto L133
	}
L133:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4)))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
	v657 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 68, 2))))
	v660 = v617 + v654 + v657&int32(1)
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 72, 4)))
	if v663 != 0 {
		__phi617 = v660
		__phi618 = v618 + int32(40)
		__phi620 = v663
		__phi622 = v618 + int32(72)
		v617 = __phi617
		v618 = __phi618
		v620 = __phi620
		v622 = __phi622
		goto L130
	} else {
		goto L134
	}
L134:
	;
	goto L131
L135:
	;
	if v695 == int32(0) {
		goto L123
	} else {
		goto L136
	}
L136:
	;
	v699 = F__ZN7handler13ha_delete_rowEPKh(m, v381, v385)
	mBase = m.M
	v700 = m.ExcPending
	if v700 != 0 {
		goto L73
	} else {
		goto L137
	}
L137:
	;
	if v699 != 0 {
		v759 = v699
		goto L92
	} else {
		goto L138
	}
L138:
	;
	goto L96
L139:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 4)))
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 8, 4)))
	if v706 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 12, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 484, 4)))
	v713 = base.B2i32(v710 != int32(0))
	goto L142
L141:
	;
	v713 = int32(1)
	goto L142
L142:
	;
	v714 = int32(4)
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 4)))
	v586 = v586 + v716 + v713
	v587 = v587 + v714
	v589 = v589 + v714
	goto L121
L143:
	;
	if v723 == int32(0) {
		goto L96
	} else {
		goto L144
	}
L144:
	;
	goto L97
L145:
	;
	F_my_hash_free(m, v35+int32(84))
	mBase = m.M
	v790 = m.ExcPending
	if v790 != 0 {
		goto L73
	} else {
		goto L146
	}
L146:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 340, 4)))
	v794 = m.T0[v793].(func(*base.Module, int32, int32) int32)(m, v381, int32(4))
	mBase = m.M
	v795 = m.ExcPending
	if v795 != 0 {
		goto L73
	} else {
		goto L147
	}
L147:
	;
	v796 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 352, 4))) = v796
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 404, 4))) = v796
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 644, 4)))
	v802 = m.T0[v801].(func(*base.Module, int32) int32)(m, v381)
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L73
	} else {
		goto L148
	}
L148:
	;
	v804 = int32(1)
	if v759 == int32(0) {
		v859 = v804
		goto L70
	} else {
		goto L149
	}
L149:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 40, 4)))
	m.T0[v809].(func(*base.Module, int32, int32, int32))(m, v381, v759, int32(0))
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L73
	} else {
		goto L150
	}
L150:
	;
	goto L72
L151:
	;
	v846 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 1))) = uint8(v846)
	goto L154
L152:
	;
	goto L153
L153:
	;
	{
		m.ExcTag = uint32(v839)
		m.ExcVals[0] = uint64(v840)
		m.ExcPending = 1
	}
	goto L6
L154:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4)))
	F_my_free(m, v848)
	mBase = m.M
	v850 = m.ExcPending
	if v850 != 0 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	goto L153
L156:
	;
	m.ExcPending = 0
	m.G0 = v35
	F__ZSt9terminatev(m)
	mBase = m.M
	v856 = m.ExcPending
	if v856 != 0 {
		goto L6
	} else {
		goto L158
	}
L157:
	;
	goto L155
L158:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L159:
	;
	v888 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 1))) = uint8(v888)
	goto L160
L160:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4)))
	F_my_free(m, v890)
	mBase = m.M
	v892 = m.ExcPending
	if v892 != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	m.ExcPending = 0
	m.G0 = v35
	F__ZSt9terminatev(m)
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
		goto L6
	} else {
		goto L164
	}
L163:
	;
	v1703 = v859
	goto L57
L164:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L165:
	;
	v1688 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 1))))
	if v1688 != int32(1) {
		v1703 = v1662
		goto L57
	} else {
		goto L302
	}
L166:
	;
	v937 = F_my_multi_malloc(m, int32(16), v35+int32(32))
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	v1662 = v1573
	goto L165
L168:
	;
	v1642 = int32(m.ExcTag)
	v1643 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v35
	v1646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 1))))
	if v1646 == int32(1) {
		goto L294
	} else {
		goto L295
	}
L169:
	;
	if v937 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v1662 = int32(1)
	goto L165
L171:
	;
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4))) = v310
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 88, 4))) = v944
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4))) = int32(18521900)
	v948 = int32(1)
	v950 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v899, v948)
	mBase = m.M
	v951 = m.ExcPending
	if v951 != 0 {
		goto L168
	} else {
		goto L173
	}
L173:
	;
	if v950 != 0 {
		v1662 = v948
		goto L165
	} else {
		goto L174
	}
L174:
	;
	v952 = F__ZN7handler11ha_rnd_nextEPh(m, v899, v901)
	mBase = m.M
	v953 = m.ExcPending
	if v953 != 0 {
		goto L168
	} else {
		goto L175
	}
L175:
	;
	v958 = v952
	goto L179
L176:
	;
	v1599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
	F_my_free(m, v1599)
	mBase = m.M
	v1601 = m.ExcPending
	if v1601 != 0 {
		goto L168
	} else {
		goto L291
	}
L177:
	;
	v1573 = int32(0)
	goto L176
L178:
	;
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 148, 4)))
	v1532 = v1530 + int32(4)
	if v1532 != 0 {
		goto L287
	} else {
		goto L288
	}
L179:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 10404, 4)))
	if v983 != 0 {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 4)))
	v1527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1526)), 40, 4)))
	m.T0[v1527].(func(*base.Module, int32, int32, int32))(m, v899, v1499, int32(0))
	mBase = m.M
	v1529 = m.ExcPending
	if v1529 != 0 {
		goto L168
	} else {
		goto L286
	}
L181:
	;
	F__ZN3THD17send_kill_messageEv(m, v904)
	mBase = m.M
	v985 = m.ExcPending
	if v985 != 0 {
		goto L168
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 10632, 4)))
	if v987 != 0 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v1573 = int32(1)
	goto L176
L185:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, v904+int32(10624), int32(0))
	mBase = m.M
	v990 = m.ExcPending
	if v990 != 0 {
		goto L168
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	if v958 != 0 {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	goto L187
L189:
	;
	goto L180
L190:
	;
	if v958 != int32(137) {
		v1499 = v958
		goto L189
	} else {
		goto L193
	}
L191:
	;
	goto L192
L192:
	;
	if v902 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	goto L177
L194:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	if v1003 != 0 {
		goto L201
	} else {
		goto L202
	}
L195:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4)))
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 172, 4)))
	v997 = m.T0[v996].(func(*base.Module, int32) int32)(m, v902)
	mBase = m.M
	v998 = m.ExcPending
	if v998 != 0 {
		goto L168
	} else {
		goto L196
	}
L196:
	;
	if v997 != 0 {
		goto L194
	} else {
		goto L197
	}
L197:
	;
	v999 = F__ZN7handler13ha_delete_rowEPKh(m, v899, v901)
	mBase = m.M
	v1000 = m.ExcPending
	if v1000 != 0 {
		goto L168
	} else {
		goto L198
	}
L198:
	;
	if v999 != 0 {
		v1499 = v999
		goto L189
	} else {
		goto L199
	}
L199:
	;
	v1001 = F__ZN7handler11ha_rnd_nextEPh(m, v899, v901)
	mBase = m.M
	v1002 = m.ExcPending
	if v1002 != 0 {
		goto L168
	} else {
		goto L200
	}
L200:
	;
	v958 = v1001
	goto L179
L201:
	;
	v1005 = v1003
	v1006 = v188
	goto L204
L202:
	;
	goto L203
L203:
	;
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	if v1107 != 0 {
		goto L220
	} else {
		goto L221
	}
L204:
	;
	v1031 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 96, 1))))
	if v1031&int32(16) != 0 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	goto L203
L206:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 4, 4)))
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 148, 4)))
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034+v1035)), 0, 4)))
	switch v1035 - int32(1) {
	case 0:
		goto L215
	case 1:
		goto L214
	case 2:
		goto L213
	case 3:
		goto L212
	default:
		v1056 = int64(0)
		goto L210
	case 7:
		goto L211
	}
L207:
	;
	goto L208
L208:
	;
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1006)), 4, 4)))
	if v1077 != 0 {
		v1005 = v1077
		v1006 = v1006 + int32(4)
		goto L204
	} else {
		goto L219
	}
L209:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 0, 4)))
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 444, 4)))
	v1062 = m.T0[v1061].(func(*base.Module, int32) int32)(m, v1005)
	mBase = m.M
	v1063 = m.ExcPending
	if v1063 != 0 {
		goto L168
	} else {
		goto L216
	}
L210:
	;
	v1059 = base.I32_wrap_i64(v1056)
	goto L209
L211:
	;
	v1055 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 0, 8)))
	v1056 = v1055
	goto L210
L212:
	;
	v1053 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 0, 4))))
	v1059 = base.I32_wrap_i64(v1053)
	goto L209
L213:
	;
	v1045 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 0, 2))))
	v1048 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034+int32(2))), 0, 1))))
	v1059 = base.I32_wrap_i64(v1045 | v1048<<(uint(int64(16))%64))
	goto L209
L214:
	;
	v1043 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 0, 2))))
	v1059 = base.I32_wrap_i64(v1043)
	goto L209
L215:
	;
	v1041 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 0, 1))))
	v1059 = base.I32_wrap_i64(v1041)
	goto L209
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 152, 4))) = v1062
	v1067 = F__ZN13Binary_string4copyEPKcm(m, v1005+int32(156), v1037, v1059)
	mBase = m.M
	v1068 = m.ExcPending
	if v1068 != 0 {
		goto L168
	} else {
		goto L217
	}
L217:
	;
	if v1067 != 0 {
		goto L178
	} else {
		goto L218
	}
L218:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 4, 4)))
	v1070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 148, 4)))
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1069+v1070)), 0, 4))) = v1072
	goto L208
L219:
	;
	goto L205
L220:
	;
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
	__phi1110 = v53
	__phi1111 = v1107
	__phi1113 = v1108
	__phi1115 = v346
	v1110 = __phi1110
	v1111 = __phi1111
	v1113 = __phi1113
	v1115 = __phi1115
	goto L223
L221:
	;
	goto L222
L222:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1186)), 424, 4)))
	if v1187 != 0 {
		goto L228
	} else {
		goto L229
	}
L223:
	;
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 0, 4)))
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 92, 4)))
	v1138 = m.T0[v1137].(func(*base.Module, int32) int32)(m, v1111)
	mBase = m.M
	v1139 = m.ExcPending
	if v1139 != 0 {
		goto L168
	} else {
		goto L225
	}
L224:
	;
	goto L222
L225:
	;
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1115)), 0, 4)))
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 4)))
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 416, 4)))
	m.T0[v1144].(func(*base.Module, int32, int32, int32, int32, int32))(m, v1138, v1113, v1140, v1110, v35+int32(84))
	mBase = m.M
	v1146 = m.ExcPending
	if v1146 != 0 {
		goto L168
	} else {
		goto L226
	}
L226:
	;
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 4)))
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1115)), 0, 4)))
	v1150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 68, 2))))
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 72, 4)))
	if v1156 != 0 {
		__phi1110 = v1110 + int32(40)
		__phi1111 = v1156
		__phi1113 = v1113 + v1147 + v1150&int32(1)
		__phi1115 = v1110 + int32(72)
		v1110 = __phi1110
		v1111 = __phi1111
		v1113 = __phi1113
		v1115 = __phi1115
		goto L223
	} else {
		goto L227
	}
L227:
	;
	goto L224
L228:
	;
	v1188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 40, 4)))
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 36, 4)))
	base.MemoryCopy(m, v1188, v1189, v1187)
	goto L230
L229:
	;
	goto L230
L230:
	;
	v1194 = int32(0)
	goto L231
L231:
	;
	goto L233
L232:
	;
	v1499 = v1494
	goto L189
L233:
	;
	v1246 = F__ZN7handler11ha_rnd_nextEPh(m, v899, v901)
	mBase = m.M
	v1247 = m.ExcPending
	if v1247 != 0 {
		goto L168
	} else {
		goto L235
	}
L234:
	;
	v1489 = int32(1)
	if v1194&v1489 != 0 {
		v1194 = v1489
		goto L231
	} else {
		goto L283
	}
L235:
	;
	if v1246 != 0 {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	if v1246 != int32(137) {
		v1499 = v1246
		goto L189
	} else {
		goto L239
	}
L237:
	;
	goto L238
L238:
	;
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	if v1261 != 0 {
		goto L243
	} else {
		goto L244
	}
L239:
	;
	if v1194&int32(1) == int32(0) {
		goto L177
	} else {
		goto L240
	}
L240:
	;
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 4)))
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 308, 4)))
	v1256 = m.T0[v1255].(func(*base.Module, int32, int32) int32)(m, v899, v901)
	mBase = m.M
	v1257 = m.ExcPending
	if v1257 != 0 {
		goto L168
	} else {
		goto L241
	}
L241:
	;
	v1258 = int32(0)
	if v1256 == v1258 {
		v958 = v1258
		goto L179
	} else {
		goto L242
	}
L242:
	;
	v1499 = v1256
	goto L189
L243:
	;
	v1262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 156, 4)))
	__phi1264 = v53
	__phi1265 = v1261
	__phi1267 = v1262
	__phi1269 = v346
	v1264 = __phi1264
	v1265 = __phi1265
	v1267 = __phi1267
	v1269 = __phi1269
	goto L246
L244:
	;
	goto L245
L245:
	;
	v1340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	if v1340 != 0 {
		goto L252
	} else {
		goto L253
	}
L246:
	;
	v1290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 0, 4)))
	v1291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 92, 4)))
	v1292 = m.T0[v1291].(func(*base.Module, int32) int32)(m, v1265)
	mBase = m.M
	v1293 = m.ExcPending
	if v1293 != 0 {
		goto L168
	} else {
		goto L248
	}
L247:
	;
	goto L245
L248:
	;
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 0, 4)))
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1292)), 0, 4)))
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1297)), 416, 4)))
	m.T0[v1298].(func(*base.Module, int32, int32, int32, int32, int32))(m, v1292, v1267, v1294, v1264, v35+int32(84))
	mBase = m.M
	v1300 = m.ExcPending
	if v1300 != 0 {
		goto L168
	} else {
		goto L249
	}
L249:
	;
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 0, 4)))
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 0, 4)))
	v1304 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 68, 2))))
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 72, 4)))
	if v1310 != 0 {
		__phi1264 = v1264 + int32(40)
		__phi1265 = v1310
		__phi1267 = v1267 + v1301 + v1304&int32(1)
		__phi1269 = v1264 + int32(72)
		v1264 = __phi1264
		v1265 = __phi1265
		v1267 = __phi1267
		v1269 = __phi1269
		goto L246
	} else {
		goto L250
	}
L250:
	;
	goto L247
L251:
	;
	goto L234
L252:
	;
	v1342 = v1340
	v1343 = v188
	goto L255
L253:
	;
	goto L254
L254:
	;
	if v310 != 0 {
		goto L268
	} else {
		goto L269
	}
L255:
	;
	v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 8, 4)))
	if v1368 != 0 {
		goto L258
	} else {
		goto L259
	}
L256:
	;
	goto L254
L257:
	;
	if v1388&int32(255) == int32(0) {
		goto L262
	} else {
		goto L263
	}
L258:
	;
	v1369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 102, 1))))
	v1370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 0, 1))))
	v1371 = v1369 & v1370
	v1372 = int32(0)
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v1375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 640, 4)))
	v1377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368+v1375)), 0, 1))))
	if base.B2i32(v1371 != v1372)^base.B2i32(v1369&v1377 != v1372) == v1372 {
		v1388 = v1371
		v1389 = v1375
		goto L257
	} else {
		goto L261
	}
L259:
	;
	goto L260
L260:
	;
	v1384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 12, 4)))
	v1385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1384)), 506, 1))))
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 640, 4)))
	v1388 = v1385
	v1389 = v1387
	goto L257
L261:
	;
	goto L251
L262:
	;
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 0, 4)))
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1395)), 276, 4)))
	v1397 = m.T0[v1396].(func(*base.Module, int32, int32) int32)(m, v1342, v1389)
	mBase = m.M
	v1398 = m.ExcPending
	if v1398 != 0 {
		goto L168
	} else {
		goto L265
	}
L263:
	;
	goto L264
L264:
	;
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 4, 4)))
	if v1399 != 0 {
		v1342 = v1399
		v1343 = v1343 + int32(4)
		goto L255
	} else {
		goto L267
	}
L265:
	;
	if v1397 != 0 {
		goto L251
	} else {
		goto L266
	}
L266:
	;
	goto L264
L267:
	;
	goto L256
L268:
	;
	v1429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
	v1430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 156, 4)))
	v1431 = int32(0)
	if v310 == v1431 {
		v1455 = v1431
		goto L272
	} else {
		goto L273
	}
L269:
	;
	goto L270
L270:
	;
	v1458 = F__ZN7handler13ha_delete_rowEPKh(m, v899, v901)
	mBase = m.M
	v1459 = m.ExcPending
	if v1459 != 0 {
		goto L168
	} else {
		goto L281
	}
L271:
	;
	if v1455 != 0 {
		goto L251
	} else {
		goto L280
	}
L272:
	;
	goto L271
L273:
	;
	v1436 = v1429
	v1437 = v1430
	v1438 = v310
	goto L274
L274:
	;
	v1442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1436)), 0, 1))))
	v1443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1437)), 0, 1))))
	if v1442 == v1443 {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	v1455 = v1442 - v1443
	goto L272
L276:
	;
	v1445 = int32(1)
	v1450 = v1438 - v1445
	if v1450 != 0 {
		v1436 = v1436 + v1445
		v1437 = v1437 + v1445
		v1438 = v1450
		goto L274
	} else {
		goto L279
	}
L277:
	;
	goto L278
L278:
	;
	goto L275
L279:
	;
	v1455 = v1431
	goto L272
L280:
	;
	goto L270
L281:
	;
	if v1458 == int32(0) {
		goto L233
	} else {
		goto L282
	}
L282:
	;
	v1499 = v1458
	goto L189
L283:
	;
	v1492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 4)))
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 304, 4)))
	v1494 = m.T0[v1493].(func(*base.Module, int32) int32)(m, v899)
	mBase = m.M
	v1495 = m.ExcPending
	if v1495 != 0 {
		goto L168
	} else {
		goto L284
	}
L284:
	;
	if v1494 == int32(0) {
		v1194 = v1489
		goto L231
	} else {
		goto L285
	}
L285:
	;
	goto L232
L286:
	;
	v1573 = v1499
	goto L176
L287:
	;
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 4, 4)))
	base.MemoryFill(m, v1533, int32(0), v1532)
	goto L289
L288:
	;
	goto L289
L289:
	;
	v1537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 2516, 4)))
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1537)), 0, 4)))
	v1539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1538)), 148, 4)))
	F_my_message(m, int32(1037), v1539, int32(4096))
	mBase = m.M
	v1542 = m.ExcPending
	if v1542 != 0 {
		goto L168
	} else {
		goto L290
	}
L290:
	;
	v1573 = int32(1)
	goto L176
L291:
	;
	v1603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 4)))
	v1604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 340, 4)))
	v1605 = m.T0[v1604].(func(*base.Module, int32, int32) int32)(m, v899, int32(4))
	mBase = m.M
	v1606 = m.ExcPending
	if v1606 != 0 {
		goto L168
	} else {
		goto L292
	}
L292:
	;
	v1607 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 352, 4))) = v1607
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 404, 4))) = v1607
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 4)))
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 644, 4)))
	v1613 = m.T0[v1612].(func(*base.Module, int32) int32)(m, v899)
	mBase = m.M
	v1614 = m.ExcPending
	if v1614 != 0 {
		goto L168
	} else {
		goto L293
	}
L293:
	;
	goto L167
L294:
	;
	v1649 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 1))) = uint8(v1649)
	goto L297
L295:
	;
	goto L296
L296:
	;
	{
		m.ExcTag = uint32(v1642)
		m.ExcVals[0] = uint64(v1643)
		m.ExcPending = 1
	}
	goto L6
L297:
	;
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 88, 4)))
	F_my_free(m, v1651)
	mBase = m.M
	v1653 = m.ExcPending
	if v1653 != 0 {
		goto L299
	} else {
		goto L300
	}
L298:
	;
	goto L296
L299:
	;
	m.ExcPending = 0
	m.G0 = v35
	F__ZSt9terminatev(m)
	mBase = m.M
	v1659 = m.ExcPending
	if v1659 != 0 {
		goto L6
	} else {
		goto L301
	}
L300:
	;
	goto L298
L301:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L302:
	;
	v1691 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 1))) = uint8(v1691)
	goto L303
L303:
	;
	v1693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 88, 4)))
	F_my_free(m, v1693)
	mBase = m.M
	v1695 = m.ExcPending
	if v1695 != 0 {
		goto L305
	} else {
		goto L306
	}
L304:
	;
	v1703 = v1662
	goto L57
L305:
	;
	m.ExcPending = 0
	m.G0 = v35
	F__ZSt9terminatev(m)
	mBase = m.M
	v1701 = m.ExcPending
	if v1701 != 0 {
		goto L6
	} else {
		goto L307
	}
L306:
	;
	goto L304
L307:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L308:
	;
	v1745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	if v1745 != 0 {
		goto L312
	} else {
		goto L313
	}
L309:
	;
	v1734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 48, 4)))
	v1735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 4536, 4)))
	if v1735 == int32(0) {
		goto L308
	} else {
		goto L310
	}
L310:
	;
	v1738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1735)), 0, 4)))
	v1739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1738)), 132, 4)))
	v1740 = m.T0[v1739].(func(*base.Module, int32) int64)(m, v1735)
	mBase = m.M
	v1741 = m.ExcPending
	if v1741 != 0 {
		goto L6
	} else {
		goto L311
	}
L311:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 4544, 8))) = v1740
	goto L308
L312:
	;
	v1746 = int32(2)
	v1756 = v1745
	v1758 = v182<<(uint(v1746)%32) - v146<<(uint(v1746)%32) + v180 + int32(4)
	goto L315
L313:
	;
	goto L314
L314:
	;
	F_my_free(m, v53)
	mBase = m.M
	v1821 = m.ExcPending
	if v1821 != 0 {
		goto L6
	} else {
		goto L322
	}
L315:
	;
	v1781 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 96, 1))))
	if v1781&int32(16) != 0 {
		goto L317
	} else {
		goto L318
	}
L316:
	;
	goto L314
L317:
	;
	v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 0, 4)))
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1784)), 372, 4)))
	m.T0[v1785].(func(*base.Module, int32))(m, v1756)
	mBase = m.M
	v1787 = m.ExcPending
	if v1787 != 0 {
		goto L6
	} else {
		goto L320
	}
L318:
	;
	goto L319
L319:
	;
	v1788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 0, 4)))
	if v1788 != 0 {
		v1756 = v1788
		v1758 = v1758 + int32(4)
		goto L315
	} else {
		goto L321
	}
L320:
	;
	goto L319
L321:
	;
	goto L316
L322:
	;
	v1822 = l0
	v1823 = base.B2i32(v1703 != int32(0))
	v1829 = v28
	v1838 = v29
	v1848 = v2
	goto L5
L323:
	;
	v1852 = v1822
	v1868 = v1838
	v1878 = v1848
	goto L4
L324:
	;
	v1895 = int32(1)
	v1896 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 816, 1))))
	if v1896 == v1895 {
		goto L331
	} else {
		goto L332
	}
L325:
	;
	v1882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 0, 4)))
	v1883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 144, 4)))
	if v1883 == int32(0) {
		v1894 = v1878
		goto L324
	} else {
		goto L326
	}
L326:
	;
	v1887 = F__ZN10TABLE_LIST13is_active_sjmEv(m, v1883)
	mBase = m.M
	if v1887 != 0 {
		goto L328
	} else {
		goto L329
	}
L327:
	;
	v1894 = v1890 & int32(1)
	goto L324
L328:
	;
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1883)), 108, 4)))
	v1889 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1888)), 50, 1))))
	v1890 = v1889
	goto L330
L329:
	;
	v1890 = int32(0)
	goto L330
L330:
	;
	goto L327
L331:
	;
	v1899 = F__ZN13st_join_table24build_range_rowid_filterEv(m, v1852)
	mBase = m.M
	v1900 = m.ExcPending
	if v1900 != 0 {
		goto L6
	} else {
		goto L334
	}
L332:
	;
	goto L333
L333:
	;
	v1901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 740, 4)))
	if v1901 == int32(0) {
		goto L336
	} else {
		goto L337
	}
L334:
	;
	if v1899 != 0 {
		v2006 = v1895
		goto L1
	} else {
		goto L335
	}
L335:
	;
	goto L333
L336:
	;
	v1926 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 796, 1))))
	if v1926 != 0 {
		goto L343
	} else {
		goto L344
	}
L337:
	;
	v1904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 664, 4)))
	v1905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1904)), 368, 4)))
	v1907 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549496, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 7164, 8))) = base.I64_rotl(v1907, int64(32))
	v1911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 664, 4)))
	v1912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1911)), 368, 4)))
	v1914 = F__Z17create_sort_indexP3THDP4JOINP13st_join_tableP8Filesort(m, v1912, v1911, v1852, int32(0))
	mBase = m.M
	v1915 = m.ExcPending
	if v1915 != 0 {
		goto L6
	} else {
		goto L338
	}
L338:
	;
	v1916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 812, 4)))
	if v1916 != 0 {
		goto L339
	} else {
		goto L340
	}
L339:
	;
	v1917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 0, 4)))
	v1918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1917)), 4, 4)))
	v1919 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 1080, 1))) = uint8(v1919)
	goto L341
L340:
	;
	goto L341
L341:
	;
	if v1914 == int32(0) {
		goto L336
	} else {
		goto L342
	}
L342:
	;
	return int32(1)
L343:
	;
	v1933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 16, 4)))
	if v1933 == int32(0) {
		goto L347
	} else {
		goto L348
	}
L344:
	;
	v1927 = F__ZN13st_join_table12preread_initEv(m, v1852)
	mBase = m.M
	v1928 = m.ExcPending
	if v1928 != 0 {
		goto L6
	} else {
		goto L345
	}
L345:
	;
	if v1927 == int32(0) {
		goto L343
	} else {
		goto L346
	}
L346:
	;
	return int32(1)
L347:
	;
	v1958 = v1852 + int32(104)
	v1959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 192, 4)))
	v1960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 188, 4)))
	v1961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 532, 4)))
	if v1961 != int32(8) {
		goto L358
	} else {
		goto L359
	}
L348:
	;
	v1936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1933)), 0, 4)))
	if v1936 == int32(0) {
		goto L347
	} else {
		goto L349
	}
L349:
	;
	v1939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1936)), 0, 4)))
	v1940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1939)), 12, 4)))
	v1941 = m.T0[v1940].(func(*base.Module, int32) int32)(m, v1936)
	mBase = m.M
	v1942 = m.ExcPending
	if v1942 != 0 {
		goto L6
	} else {
		goto L350
	}
L350:
	;
	if v1941 == int32(0) {
		goto L347
	} else {
		goto L351
	}
L351:
	;
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 0, 4)))
	v1948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 664, 4)))
	v1949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1948)), 368, 4)))
	v1950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1949)), 10404, 4)))
	if v1950 != 0 {
		goto L352
	} else {
		goto L353
	}
L352:
	;
	v1951 = int32(188)
	goto L354
L353:
	;
	v1951 = int32(128)
	goto L354
L354:
	;
	v1952 = F__Z12report_errorP5TABLEi(m, v1945, v1951)
	mBase = m.M
	v1953 = m.ExcPending
	if v1953 != 0 {
		goto L6
	} else {
		goto L355
	}
L355:
	;
	return int32(1)
L356:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 192, 4))) = v1959
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 188, 4))) = v1960
	v1991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 112, 4)))
	if v1894 != 0 {
		goto L370
	} else {
		goto L371
	}
L357:
	;
	v1977 = int32(1)
	v1978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 664, 4)))
	v1979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1978)), 368, 4)))
	v1980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 0, 4)))
	v1981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 744, 4)))
	v1985 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v1958, v1979, v1980, v1976, v1981, v1977, v1977, int32(0))
	mBase = m.M
	v1986 = m.ExcPending
	if v1986 != 0 {
		goto L6
	} else {
		goto L368
	}
L358:
	;
	v1964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 16, 4)))
	v1976 = v1964
	goto L357
L359:
	;
	goto L360
L360:
	;
	v1965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 16, 4)))
	v1966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 740, 4)))
	if v1966 != 0 {
		v1976 = v1965
		goto L357
	} else {
		goto L361
	}
L361:
	;
	if v1965 != 0 {
		goto L362
	} else {
		goto L363
	}
L362:
	;
	v1967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1965)), 0, 4)))
	if v1967 != 0 {
		v1976 = v1965
		goto L357
	} else {
		goto L365
	}
L363:
	;
	goto L364
L364:
	;
	v1969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 664, 4)))
	v1970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1969)), 368, 4)))
	v1971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 0, 4)))
	v1972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 492, 4)))
	v1974 = F__Z20init_read_record_idxP11READ_RECORDP3THDP5TABLEbjb(m, v1958, v1970, v1971, v1972, int32(0))
	mBase = m.M
	v1975 = m.ExcPending
	if v1975 != 0 {
		goto L6
	} else {
		goto L366
	}
L365:
	;
	goto L364
L366:
	;
	if v1974 != 0 {
		v2006 = int32(1)
		goto L1
	} else {
		goto L367
	}
L367:
	;
	goto L356
L368:
	;
	if v1985 != 0 {
		v2006 = v1977
		goto L1
	} else {
		goto L369
	}
L369:
	;
	goto L356
L370:
	;
	v1992 = int32(11417)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 112, 4))) = v1992
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 116, 4))) = v1991
	v1996 = v1992
	goto L372
L371:
	;
	v1996 = v1991
	goto L372
L372:
	;
	v1997 = m.T0[v1996].(func(*base.Module, int32) int32)(m, v1958)
	mBase = m.M
	v1998 = m.ExcPending
	if v1998 != 0 {
		goto L6
	} else {
		goto L373
	}
L373:
	;
	v2006 = v1997
	goto L1
}
func F__Z21normalize_binlog_namePcPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v190 int32
	_ = v190
	v5 = m.G0
	v7 = v5 - int32(1552)
	m.G0 = v7
	if l2&int32(1) != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v7 + int32(1552)
	return v190
L2:
	;
	v190 = int32(0)
	goto L1
L3:
	;
	v159 = F_strlen(m, v157)
	mBase = m.M
	if v159 != 0 {
		goto L68
	} else {
		goto L69
	}
L4:
	;
	if l1 == int32(0) {
		goto L2
	} else {
		goto L65
	}
L5:
	;
	v13 = int32(27407248)
	goto L7
L6:
	;
	v13 = int32(27407264)
	goto L7
L7:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v14 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	if l1 == int32(0) {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if v19 == int32(0) {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v22 = int32(0)
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893928, 0, 4)))
	if v27 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	if v52 != 0 {
		v157 = l1
		goto L3
	} else {
		goto L24
	}
L12:
	;
	goto L11
L13:
	;
	v52 = base.B2i32(v48 == int32(47))
	goto L12
L14:
	;
	if v25 != int32(126) {
		v48 = v25
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if v25 != int32(126) {
		v48 = v25
		goto L13
	} else {
		goto L22
	}
L17:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v31 != int32(47) {
		v48 = int32(126)
		goto L13
	} else {
		goto L18
	}
L18:
	;
	if l1 == v27 {
		v52 = v22
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v35 != int32(126) {
		v48 = v35
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 1))))
	if v39 != int32(47) {
		v48 = int32(126)
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v52 = v22
	goto L12
L22:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v45 == int32(47) {
		v52 = v22
		goto L12
	} else {
		goto L23
	}
L23:
	;
	v48 = int32(126)
	goto L13
L24:
	;
	v54 = v7 + int32(528)
	v65 = v14 - int32(1)
	v67 = v14
	goto L27
L25:
	;
	v96 = v7 + int32(16)
	v107 = l1 - int32(1)
	v109 = l1
	goto L45
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(12))), 0, 4))) = v92 - v54
	goto L25
L27:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	if v68 != int32(47) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	if v82 == int32(47) {
		goto L40
	} else {
		goto L41
	}
L29:
	;
	goto L28
L30:
	;
	v65 = v83
	v67 = v67 + int32(1)
	goto L27
L31:
	;
	if v68 != 0 {
		v83 = v65
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v83 = v67
	goto L30
L34:
	;
	v71 = int32(510)
	v74 = v65 - v14 + int32(1)
	if v71 <= v74 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v77 = v71
	goto L37
L36:
	;
	v77 = v74
	goto L37
L37:
	;
	v78 = F_strmake(m, v54, v14, v77)
	mBase = m.M
	if v78 == v54 {
		v92 = v54
		goto L26
	} else {
		goto L38
	}
L38:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78-int32(1))), 0, 1))))
	if v82 != 0 {
		goto L29
	} else {
		goto L39
	}
L39:
	;
	v92 = v78
	goto L26
L40:
	;
	v92 = v78
	goto L26
L41:
	;
	goto L42
L42:
	;
	v88 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))) = uint16(v88)
	v92 = v78 + int32(1)
	goto L26
L43:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if v137 == int32(0) {
		v157 = l1
		goto L3
	} else {
		goto L61
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 4))) = v134 - v96
	goto L43
L45:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	if v110 != int32(47) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	if v124 == int32(47) {
		goto L58
	} else {
		goto L59
	}
L47:
	;
	goto L46
L48:
	;
	v107 = v125
	v109 = v109 + int32(1)
	goto L45
L49:
	;
	if v110 != 0 {
		v125 = v107
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v125 = v109
	goto L48
L52:
	;
	v113 = int32(510)
	v116 = v107 - l1 + int32(1)
	if v113 <= v116 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v119 = v113
	goto L55
L54:
	;
	v119 = v116
	goto L55
L55:
	;
	v120 = F_strmake(m, v96, l1, v119)
	mBase = m.M
	if v120 == v96 {
		v134 = v96
		goto L44
	} else {
		goto L56
	}
L56:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(1))), 0, 1))))
	if v124 != 0 {
		goto L47
	} else {
		goto L57
	}
L57:
	;
	v134 = v120
	goto L44
L58:
	;
	v134 = v120
	goto L44
L59:
	;
	goto L60
L60:
	;
	v130 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))) = uint16(v130)
	v134 = v120 + int32(1)
	goto L44
L61:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v143 = v7 + int32(1040)
	v150 = F_fn_format(m, v143, l1+v140, v7+int32(528), int32(8953159), int32(68))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	return int32(0)
L63:
	;
	if v150 != 0 {
		v157 = v143
		goto L3
	} else {
		goto L64
	}
L64:
	;
	v190 = int32(1)
	goto L1
L65:
	;
	v157 = l1
	goto L3
L66:
	;
	goto L2
L67:
	;
	goto L66
L68:
	;
	v161 = l0
	v162 = v157
	v163 = v159
	goto L71
L69:
	;
	v175 = l0
	goto L70
L70:
	;
	v179 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))) = uint8(v179)
	goto L67
L71:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v165)
	if v165 == int32(0) {
		goto L67
	} else {
		goto L73
	}
L72:
	;
	v175 = v170
	goto L70
L73:
	;
	v169 = int32(1)
	v170 = v161 + v169
	v174 = v163 - v169
	if v174 != 0 {
		v161 = v170
		v162 = v162 + v169
		v163 = v174
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
}
func F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v13 = int32(24)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v13)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(36))), 0, 4)))
	v20 = v18 + v13
	if base.Ui32(v15) < base.Ui32(v20) {
		v23 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(24))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(36))), 0, 4)))
			v30 = v23
			v31 = v27 + int32(24)
			v32 = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(36))), 0, 4))) = v31
			v36 = v30 + v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4))) = l5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = l4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = l1
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v42 == int32(0) {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(24))), 0, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(36))), 0, 4)))
				v54 = v52 + int32(16)
				if base.Ui32(v49) < base.Ui32(v54) {
					v57 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v45, int32(16))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return
					} else {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4)))
						v64 = v61 + int32(16)
						v65 = v61
						v66 = v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(36))), 0, 4))) = v64
						v70 = v65 + v66
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = int32(12419)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v45
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = int32(12420)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(12421)
						v80 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v70, int32(24), int32(8))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v80
							v85 = v80
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
							if base.Ui32(v88) <= base.Ui32(v87) {
								F__Z16ib_vector_resizeP11ib_vector_t(m, v85)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									return
								} else {
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
									v93 = v92
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
									if v94 != 0 {
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
										base.MemoryCopy(m, v95+v93*v94, v36, v94)
									} else {
									}
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
									return
								}
							} else {
								v93 = v87
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
								if v94 != 0 {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
									base.MemoryCopy(m, v95+v93*v94, v36, v94)
								} else {
								}
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
								return
							}
						}
					}
				} else {
					v64 = v54
					v65 = v52
					v66 = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(36))), 0, 4))) = v64
					v70 = v65 + v66
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = int32(12419)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = int32(12420)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(12421)
					v80 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v70, int32(24), int32(8))
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v80
						v85 = v80
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
						if base.Ui32(v88) <= base.Ui32(v87) {
							F__Z16ib_vector_resizeP11ib_vector_t(m, v85)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								return
							} else {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
								v93 = v92
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
								if v94 != 0 {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
									base.MemoryCopy(m, v95+v93*v94, v36, v94)
								} else {
								}
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
								return
							}
						} else {
							v93 = v87
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
							if v94 != 0 {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
								base.MemoryCopy(m, v95+v93*v94, v36, v94)
							} else {
							}
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
							return
						}
					}
				}
			} else {
				v85 = v42
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
				if base.Ui32(v88) <= base.Ui32(v87) {
					F__Z16ib_vector_resizeP11ib_vector_t(m, v85)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return
					} else {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
						v93 = v92
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
						if v94 != 0 {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
							base.MemoryCopy(m, v95+v93*v94, v36, v94)
						} else {
						}
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
						return
					}
				} else {
					v93 = v87
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
					if v94 != 0 {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
						base.MemoryCopy(m, v95+v93*v94, v36, v94)
					} else {
					}
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
					return
				}
			}
		}
	} else {
		v30 = v12
		v31 = v20
		v32 = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(36))), 0, 4))) = v31
		v36 = v30 + v32
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4))) = l5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = l4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = l1
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v42 == int32(0) {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(24))), 0, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(36))), 0, 4)))
			v54 = v52 + int32(16)
			if base.Ui32(v49) < base.Ui32(v54) {
				v57 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v45, int32(16))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return
				} else {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4)))
					v64 = v61 + int32(16)
					v65 = v61
					v66 = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(36))), 0, 4))) = v64
					v70 = v65 + v66
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = int32(12419)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = int32(12420)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(12421)
					v80 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v70, int32(24), int32(8))
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v80
						v85 = v80
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
						if base.Ui32(v88) <= base.Ui32(v87) {
							F__Z16ib_vector_resizeP11ib_vector_t(m, v85)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								return
							} else {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
								v93 = v92
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
								if v94 != 0 {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
									base.MemoryCopy(m, v95+v93*v94, v36, v94)
								} else {
								}
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
								return
							}
						} else {
							v93 = v87
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
							if v94 != 0 {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
								base.MemoryCopy(m, v95+v93*v94, v36, v94)
							} else {
							}
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
							return
						}
					}
				}
			} else {
				v64 = v54
				v65 = v52
				v66 = v46
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(36))), 0, 4))) = v64
				v70 = v65 + v66
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = int32(12419)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v45
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = int32(12420)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(12421)
				v80 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v70, int32(24), int32(8))
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v80
					v85 = v80
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
					if base.Ui32(v88) <= base.Ui32(v87) {
						F__Z16ib_vector_resizeP11ib_vector_t(m, v85)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return
						} else {
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
							v93 = v92
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
							if v94 != 0 {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
								base.MemoryCopy(m, v95+v93*v94, v36, v94)
							} else {
							}
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
							return
						}
					} else {
						v93 = v87
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
						if v94 != 0 {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
							base.MemoryCopy(m, v95+v93*v94, v36, v94)
						} else {
						}
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
						return
					}
				}
			}
		} else {
			v85 = v42
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
			if base.Ui32(v88) <= base.Ui32(v87) {
				F__Z16ib_vector_resizeP11ib_vector_t(m, v85)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					return
				} else {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
					v93 = v92
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
					if v94 != 0 {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
						base.MemoryCopy(m, v95+v93*v94, v36, v94)
					} else {
					}
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
					return
				}
			} else {
				v93 = v87
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
				if v94 != 0 {
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
					base.MemoryCopy(m, v95+v93*v94, v36, v94)
				} else {
				}
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v99 + int32(1)
				return
			}
		}
	}
}
func F__Z21pars_select_statementP10sel_node_tP10sym_node_tPvP15pars_res_word_tS5_P12order_node_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v131 int32
	_ = v131
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v245 int32
	_ = v245
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v296 int32
	_ = v296
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	var v327 int32
	_ = v327
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v382 int32
	_ = v382
	var v413 int32
	_ = v413
	var v424 int32
	_ = v424
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v448 int32
	_ = v448
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v513 int32
	_ = v513
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v657 int32
	_ = v657
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v736 int32
	_ = v736
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v757 int32
	_ = v757
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v780 int32
	_ = v780
	var v788 int32
	_ = v788
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v869 int32
	_ = v869
	var v881 int32
	_ = v881
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v907 int32
	_ = v907
	var v910 int32
	_ = v910
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v921 int32
	_ = v921
	var v926 int32
	_ = v926
	var v941 int32
	_ = v941
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v990 int32
	_ = v990
	var v996 int32
	_ = v996
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1015 int32
	_ = v1015
	var v1021 int32
	_ = v1021
	var v1027 int32
	_ = v1027
	var v1035 int32
	_ = v1035
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1046 int32
	_ = v1046
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int64
	_ = v1084
	var v1086 int64
	_ = v1086
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1125 int32
	_ = v1125
	var v1128 int32
	_ = v1128
	var v1134 int32
	_ = v1134
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1165 int32
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1187 int32
	_ = v1187
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1211 int32
	_ = v1211
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1220 int32
	_ = v1220
	var v1234 int32
	_ = v1234
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1280 int32
	_ = v1280
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1306 int32
	_ = v1306
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1323 int32
	_ = v1323
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1331 int32
	_ = v1331
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1350 int32
	_ = v1350
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1382 int32
	_ = v1382
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1400 int32
	_ = v1400
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1408 int32
	_ = v1408
	var v1411 int32
	_ = v1411
	var v1415 int32
	_ = v1415
	var v1418 int32
	_ = v1418
	var v1422 int32
	_ = v1422
	var v1427 int32
	_ = v1427
	var v1442 int32
	_ = v1442
	var v1454 int32
	_ = v1454
	var v1457 int32
	_ = v1457
	var v1460 int32
	_ = v1460
	var v1462 int32
	_ = v1462
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1476 int32
	_ = v1476
	var v1478 int32
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1480 int32
	_ = v1480
	var v1488 int32
	_ = v1488
	var v1493 int32
	_ = v1493
	var v1496 int32
	_ = v1496
	var v1497 int32
	_ = v1497
	var v1502 int32
	_ = v1502
	var v1516 int32
	_ = v1516
	var v1519 int32
	_ = v1519
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1537 int32
	_ = v1537
	var v1539 int32
	_ = v1539
	var v1541 int32
	_ = v1541
	var v1545 int32
	_ = v1545
	var v1549 int32
	_ = v1549
	var v1551 int32
	_ = v1551
	var v1554 int32
	_ = v1554
	var v1564 int32
	_ = v1564
	var v1570 int32
	_ = v1570
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1583 int32
	_ = v1583
	var v1586 int32
	_ = v1586
	var v1598 int32
	_ = v1598
	var v1600 int32
	_ = v1600
	var v1602 int32
	_ = v1602
	var v1608 int32
	_ = v1608
	var v1610 int32
	_ = v1610
	var v1612 int32
	_ = v1612
	var v1615 int32
	_ = v1615
	var v1625 int32
	_ = v1625
	var v1634 int32
	_ = v1634
	var v1642 int32
	_ = v1642
	var v1643 int64
	_ = v1643
	var v1646 int32
	_ = v1646
	var v1650 int32
	_ = v1650
	var v1655 int32
	_ = v1655
	var v1657 int32
	_ = v1657
	var v1663 int32
	_ = v1663
	var v1669 int32
	_ = v1669
	var v1670 int32
	_ = v1670
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1675 int32
	_ = v1675
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1682 int32
	_ = v1682
	var v1683 int32
	_ = v1683
	var v1685 int32
	_ = v1685
	var v1686 int64
	_ = v1686
	var v1690 int32
	_ = v1690
	var v1696 int32
	_ = v1696
	var v1698 int32
	_ = v1698
	var v1701 int32
	_ = v1701
	var v1709 int32
	_ = v1709
	var v1730 int32
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1736 int32
	_ = v1736
	var v1751 int32
	_ = v1751
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1758 int32
	_ = v1758
	var v1761 int32
	_ = v1761
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1784 int32
	_ = v1784
	var v1787 int32
	_ = v1787
	var v1790 int32
	_ = v1790
	var v1800 int32
	_ = v1800
	var v1801 int32
	_ = v1801
	var v1805 int32
	_ = v1805
	var v1808 int32
	_ = v1808
	var v1811 int32
	_ = v1811
	var v1819 int32
	_ = v1819
	var v1823 int32
	_ = v1823
	var v1826 int32
	_ = v1826
	var v1835 int32
	_ = v1835
	var v1862 int32
	_ = v1862
	var v1867 int32
	_ = v1867
	var v1876 int32
	_ = v1876
	var v1881 int32
	_ = v1881
	var v1886 int32
	_ = v1886
	var v1891 int32
	_ = v1891
	var v1896 int32
	_ = v1896
	var v1901 int32
	_ = v1901
	v7 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(1)
	if l1 != 0 {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8680857), int32(8702836), int32(946))
	mBase = m.M
	v1901 = m.ExcPending
	if v1901 != 0 {
		goto L17
	} else {
		goto L367
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8498069), int32(8702836), int32(893))
	mBase = m.M
	v1896 = m.ExcPending
	if v1896 != 0 {
		goto L17
	} else {
		goto L366
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8869337), int32(8702836), int32(928))
	mBase = m.M
	v1891 = m.ExcPending
	if v1891 != 0 {
		goto L17
	} else {
		goto L365
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760857), int32(8702836), int32(771))
	mBase = m.M
	v1886 = m.ExcPending
	if v1886 != 0 {
		goto L17
	} else {
		goto L364
	}
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760245), int32(8702836), int32(763))
	mBase = m.M
	v1881 = m.ExcPending
	if v1881 != 0 {
		goto L17
	} else {
		goto L363
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8758984), int32(8702836), int32(758))
	mBase = m.M
	v1876 = m.ExcPending
	if v1876 != 0 {
		goto L17
	} else {
		goto L362
	}
L7:
	;
	v32 = l1
	v36 = v7
	goto L10
L8:
	;
	v79 = v7
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v79
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v88 != int32(18639688) {
		v317 = v88
		goto L21
	} else {
		goto L22
	}
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v44 != int32(16) {
		goto L6
	} else {
		goto L12
	}
L11:
	;
	v79 = v65
	goto L9
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 4)))
	if v47 != int32(94) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 80, 4)))
	if v50 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v65 = v36 + int32(1)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(8))), 0, 4)))
	if v68 != 0 {
		v32 = v68
		v36 = v65
		goto L10
	} else {
		goto L20
	}
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 8))) = int64(403726925825)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 4)))
	v56 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v53, int32(1), int32(0))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 80, 4))) = v56
	if v56 == int32(0) {
		goto L4
	} else {
		goto L19
	}
L19:
	;
	goto L15
L20:
	;
	goto L11
L21:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v327 != 0 {
		goto L63
	} else {
		goto L64
	}
L22:
	;
	v91 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v91
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v94 == v91 {
		v317 = v91
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v105 = v91
	v108 = v94
	goto L24
L24:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 80, 4)))
	v117 = v115 + int32(40)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v118&int32(1047552) != int32(3072) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v317 = v296
	goto L21
L26:
	;
	v131 = int32(0)
	goto L29
L27:
	;
	v296 = v105
	goto L28
L28:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(8))), 0, 4)))
	if v308 != 0 {
		v105 = v296
		v108 = v308
		goto L24
	} else {
		goto L62
	}
L29:
	;
	v143 = v21 + int32(8)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 52, 4)))
	v147 = v144 + v131*int32(20)
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1, 1))))
	if v152&int32(32) != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v296 = v267
	goto L28
L31:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v232 = F__Z14sym_tab_add_idP9sym_tab_tPhm(m, v229, v230, v231)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L17
	} else {
		goto L53
	}
L32:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 72, 4)))
	if v155 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 52, 4)))
	v191 = base.I32_div_s(v147-v188, int32(20))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 68, 4)))
	if v192 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8))) = int64(0)
	goto L31
L36:
	;
	goto L37
L37:
	;
	v160 = F_strlen(m, v155)
	mBase = m.M
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 56, 4)))
	if v161 != v147 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v169 = v155
	v170 = v160
	v171 = (v147 - v161) >> (uint(int32(5)) % 32)
	goto L41
L39:
	;
	v182 = v155
	v183 = v160
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = v183
	goto L31
L41:
	;
	v174 = int32(1)
	v175 = v169 + v170 + v174
	v176 = F_strlen(m, v175)
	mBase = m.M
	v178 = v171 - v174
	if v178 != 0 {
		v169 = v175
		v170 = v176
		v171 = v178
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v182 = v175
	v183 = v176
	goto L40
L43:
	;
	goto L42
L44:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8))) = int64(0)
	goto L31
L45:
	;
	goto L46
L46:
	;
	v197 = F_strlen(m, v192)
	mBase = m.M
	if v147 != v188 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v202 = v192
	v203 = v197
	v204 = v191
	goto L50
L48:
	;
	v215 = v192
	v216 = v197
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = v216
	goto L31
L50:
	;
	v207 = int32(1)
	v208 = v202 + v203 + v207
	v209 = F_strlen(m, v208)
	mBase = m.M
	v211 = v204 - v207
	if v211 != 0 {
		v202 = v208
		v203 = v209
		v204 = v211
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v215 = v208
	v216 = v209
	goto L49
L52:
	;
	goto L51
L53:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v235 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = v235
	if v234 == v235 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v267
	v279 = v131 + int32(1)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if base.Ui32(v279) < base.Ui32(int32(base.Ui32(v280)>>(uint(int32(10))%32))&int32(1023)-int32(3)) {
		v131 = v279
		goto L29
	} else {
		goto L61
	}
L55:
	;
	v267 = v232
	goto L54
L56:
	;
	goto L57
L57:
	;
	v245 = v234
	goto L58
L58:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 4)))
	if v257 != 0 {
		v245 = v257
		goto L58
	} else {
		goto L60
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 4))) = v232
	v267 = v234
	goto L54
L60:
	;
	goto L59
L61:
	;
	goto L30
L62:
	;
	goto L25
L63:
	;
	v335 = int32(0)
	v339 = v327
	goto L66
L64:
	;
	goto L65
L65:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 8))) = int64(188978561024)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 8))) = int64(0)
	v413 = int32(0)
	if v317 == v413 {
		v513 = v413
		goto L76
	} else {
		goto L77
	}
L66:
	;
	v348 = v335 + int32(1)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4)))
	if v349 != 0 {
		v335 = v348
		v339 = v349
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v350 = int32(0)
	if v317 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L67
L69:
	;
	v358 = v317
	v361 = v350
	goto L72
L70:
	;
	v382 = v350
	goto L71
L71:
	;
	if v348 != v382 {
		goto L3
	} else {
		goto L75
	}
L72:
	;
	v370 = v361 + int32(1)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 8, 4)))
	if v371 != 0 {
		v358 = v371
		v361 = v370
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v382 = v370
	goto L71
L74:
	;
	goto L73
L75:
	;
	goto L65
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v513
	if l2 != 0 {
		goto L96
	} else {
		goto L97
	}
L77:
	;
	v424 = v317
	goto L78
L78:
	;
	F__ZL24pars_resolve_exp_columnsP10sym_node_tPv(m, l1, v424)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L17
	} else {
		goto L80
	}
L79:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v439 == int32(0) {
		v513 = v413
		goto L76
	} else {
		goto L82
	}
L80:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(8))), 0, 4)))
	if v438 != 0 {
		v424 = v438
		goto L78
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	v448 = v439
	goto L83
L83:
	;
	F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, l0, v448)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L17
	} else {
		goto L85
	}
L84:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v465 == int32(0) {
		v513 = v413
		goto L76
	} else {
		goto L87
	}
L85:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+int32(8))), 0, 4)))
	if v464 != 0 {
		v448 = v464
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	v468 = int32(0)
	v476 = v465
	v478 = v468
	v480 = v468
	goto L88
L88:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4)))
	if v488 == int32(18) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v501 = int32(0)
	v502 = base.B2i32(v495 != v501)
	if v495 == v501 {
		v513 = v502
		goto L76
	} else {
		goto L94
	}
L90:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 40, 4)))
	v495 = v478 + base.B2i32(v491 == int32(5))
	goto L92
L91:
	;
	v495 = v478
	goto L92
L92:
	;
	v497 = v480 + int32(1)
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476+int32(8))), 0, 4)))
	if v500 != 0 {
		v476 = v500
		v478 = v495
		v480 = v497
		goto L88
	} else {
		goto L93
	}
L93:
	;
	goto L89
L94:
	;
	if v495 != v497 {
		goto L2
	} else {
		goto L95
	}
L95:
	;
	v513 = v502
	goto L76
L96:
	;
	F__ZL24pars_resolve_exp_columnsP10sym_node_tPv(m, l1, l2)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L17
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	if l3 != 0 {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, l0, l2)
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L17
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l5
	if l5 != 0 {
		goto L109
	} else {
		goto L110
	}
L102:
	;
	if l4 != 0 {
		goto L1
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(8589934592)
	if l4 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(12884901889)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = int64(0)
	goto L101
L106:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = int64(0)
	goto L101
L107:
	;
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(1)
	goto L101
L109:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	F__ZL24pars_resolve_exp_columnsP10sym_node_tPv(m, l1, v541)
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L17
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	v546 = int32(0)
	v548 = m.G0
	v550 = v548 - int32(2064)
	m.G0 = v550
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 52, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 8, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555+int32(24))), 0, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555+int32(36))), 0, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v564 = v562 * int32(336)
	v565 = v561 + v564
	if base.Ui32(v558) < base.Ui32(v565) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	goto L111
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v582
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v588 != 0 {
		goto L119
	} else {
		goto L120
	}
L114:
	;
	v567 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v554, v564)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L17
	} else {
		goto L117
	}
L115:
	;
	v575 = v555
	v576 = v561
	v577 = v565
	goto L116
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575+int32(36))), 0, 4))) = v577
	v582 = v575 + v576
	goto L113
L117:
	;
	if v567 == int32(0) {
		v582 = v546
		goto L113
	} else {
		goto L118
	}
L118:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567+int32(36))), 0, 4)))
	v575 = v567
	v576 = v573
	v577 = v573 + v564
	goto L116
L119:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 40, 4)))
	v591 = v589
	goto L121
L120:
	;
	v591 = int32(1)
	goto L121
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v591
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v593 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v1751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v1751 == int32(0) {
		goto L345
	} else {
		goto L346
	}
L123:
	;
	v1736 = int32(0)
	goto L122
L124:
	;
	goto L125
L125:
	;
	v609 = v546
	v612 = v587
	goto L127
L126:
	;
	if v1214 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L127:
	;
	v616 = v609 * int32(336)
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v618 = v616 + v617
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4))) = v619
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 116, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 112, 4))) = v621
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 4, 4))) = v625
	v627 = int32(0)
	v631 = v625
	v637 = v627
	v639 = v627
	goto L129
L128:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8593367), int32(8702402), int32(844))
	mBase = m.M
	v1220 = m.ExcPending
	if v1220 != 0 {
		goto L17
	} else {
		goto L246
	}
L129:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 24, 4)))
	if v647&int32(15360) != 0 {
		v800 = v637
		v802 = v639
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v812 = v800 & int32(1022)
	v813 = int32(2)
	v814 = v812 + v813
	v816 = int32(base.Ui32(v814) >> (uint(v813) % 32))
	if v816 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L131:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 60, 4)))
	if v810 != 0 {
		v631 = v810
		v637 = v800
		v639 = v802
		goto L129
	} else {
		goto L165
	}
L132:
	;
	v650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 37, 1))))
	if v650&int32(16) != 0 {
		v800 = v637
		v802 = v639
		goto L131
	} else {
		goto L133
	}
L133:
	;
	if v647&int32(64) != 0 {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(28))), 0, 4)))
	if base.Ui32(int32(base.Ui32(v757)>>(uint(int32(10))%32))&int32(1023)) <= base.Ui32(int32(base.Ui32(v741)>>(uint(int32(2))%32))) {
		goto L154
	} else {
		goto L155
	}
L135:
	;
	v665 = v663 & int32(1023)
	if v665 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(28))), 0, 4)))
	v663 = int32(base.Ui32(v657) >> (uint(int32(10)) % 32))
	goto L135
L137:
	;
	goto L138
L138:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631+int32(32))), 0, 4)))
	v663 = v662
	goto L135
L139:
	;
	v668 = int32(0)
	v741 = v668
	v743 = v668
	goto L134
L140:
	;
	goto L141
L141:
	;
	v671 = v665 << (uint(int32(2)) % 32)
	v672 = int32(0)
	v676 = v672
	v678 = v672
	v681 = v672
	goto L142
L142:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 40, 4)))
	v694 = v693 + v678
	v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694+int32(10))), 0, 1))))
	if v697&int32(64) != 0 {
		v800 = v637
		v802 = v639
		goto L131
	} else {
		goto L144
	}
L143:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v726 = F__ZL31opt_look_for_col_in_cond_beforemmP11func_node_tP10sel_node_tmPm(m, int32(2), v706, v723, l0, v609, v550+int32(2060))
	mBase = m.M
	v727 = m.ExcPending
	if v727 != 0 {
		goto L17
	} else {
		goto L150
	}
L144:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701+int32(8))), 0, 4)))
	v706 = v704 & int32(1023)
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v710 = F__ZL31opt_look_for_col_in_cond_beforemmP11func_node_tP10sel_node_tmPm(m, int32(1), v706, v707, l0, v609, v550+int32(2060))
	mBase = m.M
	v711 = m.ExcPending
	if v711 != 0 {
		goto L17
	} else {
		goto L145
	}
L145:
	;
	if v710 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550+int32(1024)+v676)), 0, 4))) = v710
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 2060, 4)))
	v720 = v676 + int32(4)
	if v671 != v720 {
		v676 = v720
		v678 = v678 + int32(12)
		v681 = v718
		goto L142
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	goto L143
L149:
	;
	v741 = v671
	v743 = v718
	goto L134
L150:
	;
	if v726 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v741 = v676
	v743 = v681
	goto L134
L152:
	;
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550+int32(1024)+v676)), 0, 4))) = v726
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 2060, 4)))
	v741 = v676 + int32(2)
	v743 = v736
	goto L134
L154:
	;
	v767 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 24, 1))))
	if v767&int32(64) != 0 {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	v772 = v741
	goto L156
L156:
	;
	if v772 == int32(0) {
		v800 = v637
		v802 = v639
		goto L131
	} else {
		goto L160
	}
L157:
	;
	v770 = int32(2048)
	goto L159
L158:
	;
	v770 = int32(1024)
	goto L159
L159:
	;
	v772 = v770 + v741
	goto L156
L160:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 24, 4)))
	v780 = int32(base.Ui32(v775)>>(uint(int32(6))%32))&int32(1) + v772
	if base.Ui32(v780) <= base.Ui32(v637) {
		v800 = v637
		v802 = v639
		goto L131
	} else {
		goto L161
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 4, 4))) = v631
	v788 = (v780&int32(1022) + int32(2)) & int32(2044)
	if v788 != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	base.MemoryCopy(m, v550, v550+int32(1024), v788)
	goto L164
L163:
	;
	goto L164
L164:
	;
	v800 = v780
	v802 = v743
	goto L131
L165:
	;
	goto L130
L166:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 4, 4)))
	v1057 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 24, 1))))
	if v1057&int32(64) != 0 {
		goto L217
	} else {
		goto L218
	}
L167:
	;
	v819 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 140, 4))) = v819
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 132, 4))) = v819
	v1046 = v819
	goto L166
L168:
	;
	goto L169
L169:
	;
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 52, 4)))
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 8, 4)))
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827+int32(24))), 0, 4)))
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827+int32(36))), 0, 4)))
	v834 = int32(20)
	v835 = v816 * v834
	v839 = (v835 + v834) & int32(32760)
	v840 = v833 + v839
	if base.Ui32(v830) < base.Ui32(v840) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v844 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v826, v835+int32(16))
	mBase = m.M
	v845 = m.ExcPending
	if v845 != 0 {
		goto L17
	} else {
		goto L173
	}
L171:
	;
	v850 = v827
	v851 = v833
	v852 = v840
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850+int32(36))), 0, 4))) = v852
	v856 = v850 + v851
	v857 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 6, 2))) = uint16(v857)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 2, 2))) = uint16(v816)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 0, 1))) = uint8(v857)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 12, 4))) = v857
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 8, 4))) = v856 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 4, 2))) = uint16(v816)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 132, 4))) = v856
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 4, 4)))
	if v816 != 0 {
		goto L175
	} else {
		goto L176
	}
L173:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844+int32(36))), 0, 4)))
	v850 = v844
	v851 = v848
	v852 = v848 + v839
	goto L172
L174:
	;
	v954 = v814 & int32(2044)
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 52, 4)))
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 8, 4)))
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958+int32(24))), 0, 4)))
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958+int32(36))), 0, 4)))
	v968 = (v812 + int32(6)) & int32(2040)
	v969 = v964 + v968
	if base.Ui32(v961) < base.Ui32(v969) {
		goto L185
	} else {
		goto L186
	}
L175:
	;
	v881 = v816
	v885 = v857
	v886 = int32(16)
	goto L178
L176:
	;
	goto L177
L177:
	;
	goto L174
L178:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 8, 4)))
	v891 = v890 + v886
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 40, 4)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+v885)), 0, 4)))
	v895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 4, 1))))
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4)))
	v899 = v895 | v896&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4))) = v899
	v902 = v891 - int32(4)
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4))) = v903
	v907 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 5, 2))))
	v910 = v899&int32(-16776961) | v907<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4))) = v910
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 4, 4)))
	v917 = v910&int32(-117440513) | v914&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4))) = v917
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4))) = v917&int32(-939524097) | v921&int32(939524096)
	v926 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 25, 1))))
	if v926&int32(16) == int32(0) {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	goto L177
L180:
	;
	v941 = v881 - int32(1)
	if v941 != 0 {
		v881 = v941
		v885 = v885 + int32(12)
		v886 = v886 + int32(20)
		goto L178
	} else {
		goto L183
	}
L181:
	;
	if v895 != int32(14) {
		goto L180
	} else {
		goto L182
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4))) = v903 | int32(2048)
	goto L180
L183:
	;
	goto L179
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 128, 4))) = v990
	if v954 != 0 {
		goto L190
	} else {
		goto L191
	}
L185:
	;
	v972 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v957, v954)
	mBase = m.M
	v973 = m.ExcPending
	if v973 != 0 {
		goto L17
	} else {
		goto L188
	}
L186:
	;
	v980 = v958
	v981 = v964
	v982 = v969
	goto L187
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980+int32(36))), 0, 4))) = v982
	v990 = v980 + v981
	goto L184
L188:
	;
	if v972 == int32(0) {
		v990 = int32(0)
		goto L184
	} else {
		goto L189
	}
L189:
	;
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972+int32(36))), 0, 4)))
	v980 = v972
	v981 = v978
	v982 = v978 + v968
	goto L187
L190:
	;
	base.MemoryCopy(m, v990, v550, v954)
	goto L192
L191:
	;
	goto L192
L192:
	;
	v996 = base.B2i32(base.Ui32(v802-int32(329)) < base.Ui32(int32(4)))
	if base.Ui32(v802-int32(329)) < base.Ui32(int32(4)) {
		v1001 = v816
		goto L193
	} else {
		goto L194
	}
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 140, 4))) = v1001
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if base.Ui32(v802-int32(329)) < base.Ui32(int32(4)) {
		goto L197
	} else {
		goto L198
	}
L194:
	;
	if v802 == int32(61) {
		v1001 = v816
		goto L193
	} else {
		goto L195
	}
L195:
	;
	v1001 = v816 - int32(1)
	goto L193
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 136, 4))) = v1044
	v1046 = v1001
	goto L166
L197:
	;
	if v1003 != 0 {
		goto L214
	} else {
		goto L215
	}
L198:
	;
	switch v802 - int32(60) {
	case 0:
		goto L203
	case 1:
		goto L197
	case 2:
		goto L202
	default:
		goto L204
	}
L199:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702402), int32(460))
	mBase = m.M
	v1040 = m.ExcPending
	if v1040 != 0 {
		goto L17
	} else {
		goto L213
	}
L200:
	;
	if v1003 == int32(0) {
		v1044 = int32(4)
		goto L196
	} else {
		goto L211
	}
L201:
	;
	if v1003 != 0 {
		v1044 = int32(2)
		goto L196
	} else {
		goto L209
	}
L202:
	;
	if v1003 != 0 {
		v1044 = int32(1)
		goto L196
	} else {
		goto L207
	}
L203:
	;
	if v1003 == int32(0) {
		v1044 = int32(3)
		goto L196
	} else {
		goto L205
	}
L204:
	;
	switch v802 - int32(266) {
	case 0:
		goto L201
	case 1:
		goto L200
	default:
		goto L199
	}
L205:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8698470), int32(8702402), int32(448))
	mBase = m.M
	v1015 = m.ExcPending
	if v1015 != 0 {
		goto L17
	} else {
		goto L206
	}
L206:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L207:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8698471), int32(8702402), int32(451))
	mBase = m.M
	v1021 = m.ExcPending
	if v1021 != 0 {
		goto L17
	} else {
		goto L208
	}
L208:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L209:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8698471), int32(8702402), int32(454))
	mBase = m.M
	v1027 = m.ExcPending
	if v1027 != 0 {
		goto L17
	} else {
		goto L210
	}
L210:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L211:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8698470), int32(8702402), int32(457))
	mBase = m.M
	v1035 = m.ExcPending
	if v1035 != 0 {
		goto L17
	} else {
		goto L212
	}
L212:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L213:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L214:
	;
	v1043 = int32(2)
	goto L216
L215:
	;
	v1043 = int32(4)
	goto L216
L216:
	;
	v1044 = v1043
	goto L196
L217:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 28, 4)))
	v1066 = base.B2i32(base.Ui32(int32(base.Ui32(v1060)>>(uint(int32(10))%32))&int32(1023)) <= base.Ui32(v1046))
	goto L219
L218:
	;
	v1066 = int32(0)
	goto L219
L219:
	;
	v1067 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 328, 4))) = v1067
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 144, 4))) = v1066
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 100, 4))) = v1067
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 56, 4))) = v1067
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 316, 4))) = v1067
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 48, 4))) = v1067
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 272, 4))) = v1067
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 264, 4))) = v1067
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v1083 = v1082 + v616
	v1084 = int64(206158430208)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 204, 8))) = v1084
	v1086 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 196, 8))) = v1086
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 188, 8))) = v1084
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 180, 8))) = v1086
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	F__ZL19opt_find_test_condsP10sel_node_tmP11func_node_t(m, l0, v609, v1092)
	mBase = m.M
	v1094 = m.ExcPending
	if v1094 != 0 {
		goto L17
	} else {
		goto L220
	}
L220:
	;
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 184, 4)))
	if v1095 != 0 {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 0, 4)))
	v1098 = v1095
	goto L224
L222:
	;
	goto L223
L223:
	;
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 180, 4)))
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 140, 4)))
	if base.Ui32(v1207) <= base.Ui32(v1206) {
		goto L242
	} else {
		goto L243
	}
L224:
	;
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 44, 4)))
	v1117 = v1115 + int32(8)
	v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1117)), 0, 4)))
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 0, 4)))
	if v1119 != int32(16) {
		goto L226
	} else {
		goto L227
	}
L225:
	;
	goto L223
L226:
	;
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 52, 4)))
	if v1187 != 0 {
		v1098 = v1187
		goto L224
	} else {
		goto L241
	}
L227:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 68, 4)))
	if v1122 != int32(96) {
		goto L226
	} else {
		goto L228
	}
L228:
	;
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 80, 4)))
	if v1125 != v1096 {
		goto L226
	} else {
		goto L229
	}
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 44, 4))) = v1118
	v1128 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 8, 4))) = v1128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1117)), 0, 4))) = v1128
	v1134 = v1118
	goto L230
L230:
	;
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 8, 4)))
	if v1150 != 0 {
		v1134 = v1150
		goto L230
	} else {
		goto L232
	}
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 8, 4))) = v1115
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 36, 4)))
	switch v1153 - int32(60) {
	case 0:
		v1167 = int32(62)
		goto L233
	case 1:
		goto L238
	case 2:
		goto L234
	default:
		goto L239
	}
L232:
	;
	goto L231
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 36, 4))) = v1167
	goto L226
L234:
	;
	v1167 = int32(60)
	goto L233
L235:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702402), int32(68))
	mBase = m.M
	v1165 = m.ExcPending
	if v1165 != 0 {
		goto L17
	} else {
		goto L240
	}
L236:
	;
	v1167 = int32(267)
	goto L233
L237:
	;
	v1167 = int32(266)
	goto L233
L238:
	;
	v1167 = int32(61)
	goto L233
L239:
	;
	switch v1153 - int32(266) {
	case 0:
		goto L236
	case 1:
		goto L237
	default:
		goto L235
	}
L240:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L241:
	;
	goto L225
L242:
	;
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612+int32(8))), 0, 4)))
	v1213 = v609 + int32(1)
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v1214) <= base.Ui32(v1213) {
		goto L126
	} else {
		goto L245
	}
L243:
	;
	goto L244
L244:
	;
	goto L128
L245:
	;
	v609 = v1213
	v612 = v1211
	goto L127
L246:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L247:
	;
	v1736 = int32(0)
	goto L122
L248:
	;
	goto L249
L249:
	;
	v1234 = int32(0)
	goto L250
L250:
	;
	v1244 = v1234 * int32(336)
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v1246 = v1244 + v1245
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 172, 8))) = int64(188978561024)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 164, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 212, 4))) = int32(0)
	v1254 = v1246 + int32(164)
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v1255 != 0 {
		goto L252
	} else {
		goto L253
	}
L251:
	;
	v1736 = v1731
	goto L122
L252:
	;
	v1258 = v1255
	goto L255
L253:
	;
	goto L254
L254:
	;
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	F__ZL18opt_find_copy_colsP10sel_node_tmP11func_node_t(m, l0, v1234, v1299)
	mBase = m.M
	v1301 = m.ExcPending
	if v1301 != 0 {
		goto L17
	} else {
		goto L259
	}
L255:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 4, 4)))
	F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv(m, int32(1), v1275, v1254, v1246, v1258)
	mBase = m.M
	v1277 = m.ExcPending
	if v1277 != 0 {
		goto L17
	} else {
		goto L257
	}
L256:
	;
	goto L254
L257:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258+int32(8))), 0, 4)))
	if v1280 != 0 {
		v1258 = v1280
		goto L255
	} else {
		goto L258
	}
L258:
	;
	goto L256
L259:
	;
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 4, 4)))
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv(m, int32(0), v1303, v1254, v1246, v1304)
	mBase = m.M
	v1306 = m.ExcPending
	if v1306 != 0 {
		goto L17
	} else {
		goto L260
	}
L260:
	;
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v1308 = v1307 + v1244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 160, 4))) = int32(0)
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 4, 4)))
	v1312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 24, 1))))
	if v1312&int32(64) != 0 {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	v1730 = v1234 + int32(1)
	v1731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v1730) < base.Ui32(v1731) {
		v1234 = v1730
		goto L250
	} else {
		goto L341
	}
L262:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 216, 8))) = int64(0)
	goto L261
L263:
	;
	goto L264
L264:
	;
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 52, 4)))
	v1320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 8, 4)))
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320+int32(24))), 0, 4)))
	v1326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320+int32(36))), 0, 4)))
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 16, 4)))
	v1328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1327)), 92, 4)))
	v1331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328+int32(28))), 0, 4)))
	v1335 = int32(base.Ui32(v1331)>>(uint(int32(10))%32)) & int32(1023)
	v1336 = int32(20)
	v1337 = v1335 * v1336
	v1341 = (v1337 + v1336) & int32(65528)
	v1342 = v1326 + v1341
	if base.Ui32(v1323) < base.Ui32(v1342) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1346 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v1319, v1337+int32(16))
	mBase = m.M
	v1347 = m.ExcPending
	if v1347 != 0 {
		goto L17
	} else {
		goto L268
	}
L266:
	;
	v1352 = v1320
	v1353 = v1342
	v1354 = v1326
	goto L267
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1352+int32(36))), 0, 4))) = v1353
	v1358 = v1352 + v1354
	v1359 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 6, 2))) = uint16(v1359)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 2, 2))) = uint16(v1335)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 0, 1))) = uint8(v1359)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 12, 4))) = v1359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 8, 4))) = v1358 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 4, 2))) = uint16(v1335)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 220, 4))) = v1358
	if v1335 != 0 {
		goto L270
	} else {
		goto L271
	}
L268:
	;
	v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346+int32(36))), 0, 4)))
	v1352 = v1346
	v1353 = v1350 + v1341
	v1354 = v1350
	goto L267
L269:
	;
	v1454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 8, 4)))
	v1457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454+int32(24))), 0, 4)))
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454+int32(36))), 0, 4)))
	v1462 = v1335 << (uint(int32(2)) % 32)
	v1466 = (v1462 + int32(4)) & int32(8184)
	v1467 = v1460 + v1466
	if base.Ui32(v1457) < base.Ui32(v1467) {
		goto L280
	} else {
		goto L281
	}
L270:
	;
	v1382 = v1335
	v1386 = v1359
	v1387 = int32(16)
	goto L273
L271:
	;
	goto L272
L272:
	;
	goto L269
L273:
	;
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 8, 4)))
	v1392 = v1391 + v1387
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 40, 4)))
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1393+v1386)), 0, 4)))
	v1396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1395)), 4, 1))))
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4)))
	v1400 = v1396 | v1397&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4))) = v1400
	v1403 = v1392 - int32(4)
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1395)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1403)), 0, 4))) = v1404
	v1408 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1395)), 5, 2))))
	v1411 = v1400&int32(-16776961) | v1408<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4))) = v1411
	v1415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1395)), 4, 4)))
	v1418 = v1411&int32(-117440513) | v1415&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4))) = v1418
	v1422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1395)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4))) = v1418&int32(-939524097) | v1422&int32(939524096)
	v1427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 25, 1))))
	if v1427&int32(16) == int32(0) {
		goto L275
	} else {
		goto L276
	}
L274:
	;
	goto L272
L275:
	;
	v1442 = v1382 - int32(1)
	if v1442 != 0 {
		v1382 = v1442
		v1386 = v1386 + int32(12)
		v1387 = v1387 + int32(20)
		goto L273
	} else {
		goto L278
	}
L276:
	;
	if v1396 != int32(14) {
		goto L275
	} else {
		goto L277
	}
L277:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1403)), 0, 4))) = v1404 | int32(2048)
	goto L275
L278:
	;
	goto L274
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 216, 4))) = v1488
	if v1335 == int32(0) {
		goto L261
	} else {
		goto L285
	}
L280:
	;
	v1470 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v1319, v1462)
	mBase = m.M
	v1471 = m.ExcPending
	if v1471 != 0 {
		goto L17
	} else {
		goto L283
	}
L281:
	;
	v1478 = v1454
	v1479 = v1467
	v1480 = v1460
	goto L282
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1478+int32(36))), 0, 4))) = v1479
	v1488 = v1478 + v1480
	goto L279
L283:
	;
	if v1470 == int32(0) {
		v1488 = int32(0)
		goto L279
	} else {
		goto L284
	}
L284:
	;
	v1476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470+int32(36))), 0, 4)))
	v1478 = v1470
	v1479 = v1476 + v1466
	v1480 = v1476
	goto L282
L285:
	;
	v1493 = int32(0)
	v1496 = v1493
	v1497 = v1493
	v1502 = int32(8)
	goto L286
L286:
	;
	v1516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 40, 4)))
	v1519 = v1516 + v1497*int32(12)
	v1522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311+int32(32))), 0, 4)))
	v1524 = v1522 & int32(1023)
	if v1497 == int32(0) {
		goto L294
	} else {
		goto L295
	}
L287:
	;
	goto L261
L288:
	;
	v1701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701+v1496)), 0, 4))) = v1634
	v1709 = v1497 + int32(1)
	if v1335 != v1709 {
		v1496 = v1496 + int32(4)
		v1497 = v1709
		v1502 = v1502 + int32(12)
		goto L286
	} else {
		goto L340
	}
L289:
	;
	F__ZN2ib5errorD2Ev(m, v1669)
	mBase = m.M
	v1698 = m.ExcPending
	if v1698 != 0 {
		goto L17
	} else {
		goto L339
	}
L290:
	;
	if v1634 != int32(-1) {
		goto L322
	} else {
		goto L323
	}
L291:
	;
	goto L290
L292:
	;
	v1634 = int32(-1)
	goto L291
L293:
	;
	v1574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 25, 1))))
	if v1574&int32(16) != 0 {
		goto L308
	} else {
		goto L309
	}
L294:
	;
	if v1524 == int32(0) {
		goto L292
	} else {
		goto L297
	}
L295:
	;
	goto L296
L296:
	;
	if v1524 == int32(0) {
		goto L292
	} else {
		goto L307
	}
L297:
	;
	v1530 = v1519 + int32(8)
	v1531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 40, 4)))
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 24, 4)))
	if v1532&int32(4096) == int32(0) {
		v1572 = v1530
		v1573 = v1531
		goto L293
	} else {
		goto L298
	}
L298:
	;
	v1537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1519)), 0, 4)))
	v1539 = int32(0)
	v1541 = v1531
	goto L299
L299:
	;
	v1545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541)), 0, 4)))
	if v1537 == v1545 {
		goto L301
	} else {
		goto L302
	}
L300:
	;
	goto L292
L301:
	;
	v1549 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1541+int32(8))), 0, 2))))
	v1551 = v1549 & int32(4095)
	if v1551 == int32(0) {
		v1634 = v1539
		goto L291
	} else {
		goto L304
	}
L302:
	;
	goto L303
L303:
	;
	v1564 = v1539 + int32(1)
	if v1524 != v1564 {
		v1539 = v1564
		v1541 = v1541 + int32(12)
		goto L299
	} else {
		goto L306
	}
L304:
	;
	v1554 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1530)), 0, 2))))
	if base.Ui32(v1554&int32(4095)-int32(1)) < base.Ui32(v1551) {
		v1634 = v1539
		goto L291
	} else {
		goto L305
	}
L305:
	;
	goto L303
L306:
	;
	goto L300
L307:
	;
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 40, 4)))
	v1572 = v1519 + int32(8)
	v1573 = v1570
	goto L293
L308:
	;
	if v1524 == int32(1) {
		goto L292
	} else {
		goto L313
	}
L309:
	;
	v1577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 0, 4)))
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1519)), 0, 4)))
	if v1577 != v1578 {
		goto L308
	} else {
		goto L310
	}
L310:
	;
	v1580 = int32(0)
	v1581 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 8, 2))))
	v1583 = v1581 & int32(4095)
	if v1583 == v1580 {
		v1634 = v1580
		goto L291
	} else {
		goto L311
	}
L311:
	;
	v1586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 0, 2))))
	if base.Ui32(v1586&int32(4095)-int32(1)) < base.Ui32(v1583) {
		v1634 = v1580
		goto L291
	} else {
		goto L312
	}
L312:
	;
	goto L308
L313:
	;
	v1598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1519)), 0, 4)))
	v1600 = int32(1)
	v1602 = v1573 + int32(20)
	goto L314
L314:
	;
	v1608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602-int32(8))), 0, 4)))
	if v1598 == v1608 {
		goto L316
	} else {
		goto L317
	}
L315:
	;
	goto L292
L316:
	;
	v1610 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 0, 2))))
	v1612 = v1610 & int32(4095)
	if v1612 == int32(0) {
		v1634 = v1600
		goto L291
	} else {
		goto L319
	}
L317:
	;
	goto L318
L318:
	;
	v1625 = v1600 + int32(1)
	if v1524 != v1625 {
		v1600 = v1625
		v1602 = v1602 + int32(12)
		goto L314
	} else {
		goto L321
	}
L319:
	;
	v1615 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 0, 2))))
	if base.Ui32(v1615&int32(4095)-int32(1)) < base.Ui32(v1612) {
		v1634 = v1600
		goto L291
	} else {
		goto L320
	}
L320:
	;
	goto L318
L321:
	;
	goto L315
L322:
	;
	v1642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 16, 4)))
	v1643 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1642)), 0, 8)))
	if base.Ui64(int64(9)) < base.Ui64(v1643) {
		goto L288
	} else {
		goto L325
	}
L323:
	;
	goto L324
L324:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8792926), int32(8702402), int32(1105))
	mBase = m.M
	v1696 = m.ExcPending
	if v1696 != 0 {
		goto L17
	} else {
		goto L338
	}
L325:
	;
	v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 40, 4)))
	v1650 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1646+v1634*int32(12))), 8, 2))))
	if v1650&int32(4095) == int32(0) {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 40, 4)))
	v1657 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655+v1502)), 0, 2))))
	if v1657&int32(4095) == int32(0) {
		goto L288
	} else {
		goto L329
	}
L327:
	;
	goto L328
L328:
	;
	v1663 = v550 + int32(1024)
	base.MemoryFill(m, v1663, int32(0), int32(140))
	v1669 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1663)
	mBase = m.M
	v1670 = m.ExcPending
	if v1670 != 0 {
		goto L17
	} else {
		goto L330
	}
L329:
	;
	goto L328
L330:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4))) = int32(8925410)
	goto L331
L331:
	;
	v1673 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1669, v550)
	mBase = m.M
	v1674 = m.ExcPending
	if v1674 != 0 {
		goto L333
	} else {
		goto L334
	}
L333:
	;
	v1685 = int32(m.ExcTag)
	v1686 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v550
	F__ZN2ib5errorD2Ev(m, v1669)
	mBase = m.M
	v1690 = m.ExcPending
	if v1690 != 0 {
		goto L17
	} else {
		goto L337
	}
L334:
	;
	v1675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1311)), 16, 4)))
	v1678 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v1673, v1675+int32(12))
	mBase = m.M
	v1679 = m.ExcPending
	if v1679 != 0 {
		goto L333
	} else {
		goto L335
	}
L335:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4))) = int32(8825809)
	v1682 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1678, v550)
	mBase = m.M
	v1683 = m.ExcPending
	if v1683 != 0 {
		goto L333
	} else {
		goto L336
	}
L336:
	;
	goto L289
L337:
	;
	{
		m.ExcTag = uint32(v1685)
		m.ExcVals[0] = uint64(v1686)
		m.ExcPending = 1
	}
	goto L17
L338:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L339:
	;
	goto L288
L340:
	;
	goto L287
L341:
	;
	goto L251
L342:
	;
	m.G0 = v21 + int32(16)
	return l0
L343:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8875635), int32(8702402), int32(539))
	mBase = m.M
	v1867 = m.ExcPending
	if v1867 != 0 {
		goto L17
	} else {
		goto L361
	}
L344:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8643010), int32(8702402), int32(533))
	mBase = m.M
	v1862 = m.ExcPending
	if v1862 != 0 {
		goto L17
	} else {
		goto L360
	}
L345:
	;
	m.G0 = v550 + int32(2064)
	goto L342
L346:
	;
	if v1736 == int32(0) {
		goto L345
	} else {
		goto L347
	}
L347:
	;
	v1756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1751)), 36, 4)))
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 80, 4)))
	v1758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 84, 4)))
	v1761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v1764 = int32(0)
	v1765 = v1761
	goto L348
L348:
	;
	if base.Ui32(v1764) < base.Ui32(v1736-int32(1)) {
		goto L351
	} else {
		goto L352
	}
L349:
	;
	goto L345
L350:
	;
	v1835 = v1764 + int32(1)
	if v1736 != v1835 {
		v1764 = v1835
		v1765 = v1765 + int32(336)
		goto L348
	} else {
		goto L359
	}
L351:
	;
	v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765+int32(140))), 0, 4)))
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765+int32(4))), 0, 4)))
	v1790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1787+int32(28))), 0, 4)))
	if base.Ui32(int32(base.Ui32(v1790)>>(uint(int32(10))%32))&int32(1023)) <= base.Ui32(v1784) {
		goto L350
	} else {
		goto L354
	}
L352:
	;
	goto L353
L353:
	;
	v1801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765)), 0, 4)))
	if v1801 != v1757 {
		goto L344
	} else {
		goto L356
	}
L354:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8593423), int32(8702402), int32(531))
	mBase = m.M
	v1800 = m.ExcPending
	if v1800 != 0 {
		goto L17
	} else {
		goto L355
	}
L355:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L356:
	;
	v1805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765+int32(140))), 0, 4)))
	v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1765+int32(4))), 0, 4)))
	v1811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1808+int32(28))), 0, 4)))
	if base.Ui32(int32(base.Ui32(v1811)>>(uint(int32(10))%32))&int32(1023)) <= base.Ui32(v1805) {
		goto L350
	} else {
		goto L357
	}
L357:
	;
	v1819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1808+int32(40))), 0, 4)))
	v1823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1819+v1805*int32(12))), 0, 4)))
	v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1823+int32(8))), 0, 4)))
	if v1826&int32(1023) != v1758 {
		goto L343
	} else {
		goto L358
	}
L358:
	;
	goto L350
L359:
	;
	goto L349
L360:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L361:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L362:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L363:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L364:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L365:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L366:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L367:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z21plugin_opt_set_limitsP9my_optionPK16st_mysql_sys_var(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v41 int64
	_ = v41
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v61 int64
	_ = v61
	var v63 int64
	_ = v63
	var v65 int64
	_ = v65
	var v67 int64
	_ = v67
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v112 int64
	_ = v112
	var v120 int32
	_ = v120
	var v122 int64
	_ = v122
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v132 float64
	_ = v132
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v143 int32
	_ = v143
	var v147 int64
	_ = v147
	var v149 int64
	_ = v149
	var v151 int64
	_ = v151
	var v153 int32
	_ = v153
	var v157 int64
	_ = v157
	var v159 int64
	_ = v159
	var v161 int64
	_ = v161
	var v163 int32
	_ = v163
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v171 int64
	_ = v171
	var v173 int32
	_ = v173
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v183 int64
	_ = v183
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v191 int64
	_ = v191
	var v193 int64
	_ = v193
	var v197 int64
	_ = v197
	var v199 int64
	_ = v199
	var v201 int64
	_ = v201
	var v203 float64
	_ = v203
	var v208 int32
	_ = v208
	var v210 int64
	_ = v210
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v225 int64
	_ = v225
	var v231 int64
	_ = v231
	var v232 int64
	_ = v232
	var v239 int64
	_ = v239
	var v247 int32
	_ = v247
	var v249 int64
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = v6 & int32(511)
	if base.Ui32(v8) <= base.Ui32(int32(256)) {
		switch v8 - int32(1) {
		case 0:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(2)
			v112 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(18633068)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v112
		case 1:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(3)
			v21 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v21
			v23 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v23
			v25 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v25
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v27
		case 2:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(5)
			v41 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v41
			v43 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v43
			v45 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v45
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v47
		case 3:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(7)
			v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v61
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v63
			v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v65
			v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = uint32(v67)
		case 4:
			if v6&int32(32768) != 0 {
				v120 = int32(10)
			} else {
				v120 = int32(9)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v120
			v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v122
		case 5:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(12)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v81
			v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v83
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = base.I64_extend_i32_u(v89 - int32(1))
		case 6:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(13)
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v96
			v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v98
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
			v104 = int64(-1)
			v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v104<<(uint(v105)%64) ^ v104
		case 7:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(14)
			v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v126
			v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v128
			v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v130
			v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = base.I32_trunc_sat_f64_s(v132)
		default:
			switch v8 - int32(130) {
			case 0:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(4)
				v31 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v31
				v33 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v33
				v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v35
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v37
			case 1:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(6)
				v51 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v51
				v53 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v53
				v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v55
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v57
			case 2:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(8)
				v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v71
				v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v73
				v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v75
				v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = uint32(v77)
			default:
			}
		}
	} else {
		switch v8 - int32(257) {
		case 0:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(2)
			v239 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(18633068)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v239
		case 1:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(3)
			v137 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v137
			v139 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v139
			v141 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v141
			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v143
		case 2:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(5)
			v157 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v157
			v159 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v159
			v161 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v161
			v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v163
		case 3:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(7)
			v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v177
			v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v179
			v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v181
			v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = uint32(v183)
		case 4:
			if v6&int32(32768) != 0 {
				v247 = int32(10)
			} else {
				v247 = int32(9)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v247
			v249 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v249
		case 5:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(12)
			v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v208
			v210 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v210
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
			v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = base.I64_extend_i32_u(v216 - int32(1))
		case 6:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(13)
			v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v223
			v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v225
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
			v231 = int64(-1)
			v232 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v231<<(uint(v232)%64) ^ v231
		case 7:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(14)
			v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v197
			v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v199
			v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v201
			v203 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = base.I32_trunc_sat_f64_s(v203)
		default:
			switch v8 - int32(386) {
			case 0:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(4)
				v147 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v147
				v149 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v149
				v151 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v151
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v153
			case 1:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(6)
				v167 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v167
				v169 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v169
				v171 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v171
				v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v173
			case 2:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(8)
				v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v187
				v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v189
				v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v191
				v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = uint32(v193)
			default:
			}
		}
	}
	v253 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v253
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v261 = int32(base.Ui32(v255^int32(-1))>>(uint(int32(11))%32)) & v253
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v261
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v264&int32(8192) != 0 {
		v267 = int32(1)
	} else {
		v267 = v261
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v267
	return
}
func F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l1
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 1))))
	if v11&int32(4) == int32(0) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, v8+int32(12))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 8))) = int64(0)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 320, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, v26, int32(16))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 192, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 392, 8))) = v33
				v35 = int32(0)
				v36 = int64(0)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v40 = F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi(m, l2, v36, v36, v38, v35, l3)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v40 == int32(0) {
						v65 = v35
						m.G0 = v8 + int32(16)
						return v65
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						if v44 != 0 {
							F__ZN10SQL_SELECTD2Ev(m, v40)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								v65 = v35
								m.G0 = v8 + int32(16)
								return v65
							}
						} else {
							v45 = int64(-1)
							v48 = int32(0)
							v53 = F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE(m, v40, l0, v45, int64(0), v45, v48, v48, v48, v48, v45)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
								if v55 == int32(0) {
									v65 = v40
									m.G0 = v8 + int32(16)
									return v65
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
									v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v55)
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										if v60 != 0 {
											F__ZN10SQL_SELECTD2Ev(m, v40)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return int32(0)
											} else {
												v65 = v35
												m.G0 = v8 + int32(16)
												return v65
											}
										} else {
											v65 = v40
											m.G0 = v8 + int32(16)
											return v65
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
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 8))) = int64(0)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 320, 4)))
		v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, v26, int32(16))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 192, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 392, 8))) = v33
			v35 = int32(0)
			v36 = int64(0)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v40 = F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi(m, l2, v36, v36, v38, v35, l3)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				if v40 == int32(0) {
					v65 = v35
					m.G0 = v8 + int32(16)
					return v65
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					if v44 != 0 {
						F__ZN10SQL_SELECTD2Ev(m, v40)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v65 = v35
							m.G0 = v8 + int32(16)
							return v65
						}
					} else {
						v45 = int64(-1)
						v48 = int32(0)
						v53 = F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE(m, v40, l0, v45, int64(0), v45, v48, v48, v48, v48, v45)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
							if v55 == int32(0) {
								v65 = v40
								m.G0 = v8 + int32(16)
								return v65
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
								v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v55)
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									return int32(0)
								} else {
									if v60 != 0 {
										F__ZN10SQL_SELECTD2Ev(m, v40)
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return int32(0)
										} else {
											v65 = v35
											m.G0 = v8 + int32(16)
											return v65
										}
									} else {
										v65 = v40
										m.G0 = v8 + int32(16)
										return v65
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
func F__Z21rename_in_schema_fileP3THDPKcS2_S2_S2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	v7 = m.G0
	v9 = v7 - int32(1584)
	m.G0 = v9
	v16 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v9+int32(1056), int32(512), l1, l2, int32(27401568), int32(0))
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v25 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v9+int32(528), int32(512), l3, l4, int32(27401568), int32(0))
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v33 = F_my_rename(m, v9+int32(1056), v9+int32(528), int32(16))
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				if v33 == int32(0) {
					v41 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v9, int32(512), l1, int32(8698550), int32(8953159), int32(0))
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v44 = F_my_dir(m, v9, int32(0))
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							if v44 != 0 {
								v46 = F__Z18mysql_rm_arc_filesP3THDP9st_my_dirPKc(m, l0, v44, v9)
								v47 = m.ExcPending
								if v47 != 0 {
									return int32(0)
								} else {
									v50 = int32(0)
									m.G0 = v9 + int32(1584)
									return v50
								}
							} else {
								v50 = int32(0)
								m.G0 = v9 + int32(1584)
								return v50
							}
						}
					}
				} else {
					v50 = int32(1)
					m.G0 = v9 + int32(1584)
					return v50
				}
			}
		}
	}
}
func F__Z21trans_commit_implicitP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v6 != 0 {
		v8 = int32(0)
		F_my_error(m, int32(1422), v8, v8)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return int32(1)
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
		if v17 != 0 {
			F__ZNK9XID_STATE14er_xaer_rmfailEv(m, v16+int32(40))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				return int32(1)
			}
		} else {
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
			if v24&int64(3670016) == int64(0) {
				v56 = v16
				v57 = v24
				v60 = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v57 & int64(-9437185)
				v64 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4))) = v64
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 1))) = uint8(v64)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))) = uint8(v64)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10356, 4))) = v70
				v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2444, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))) = uint8(base.B2i32(v72 != v64))
				return v60
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4)))
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549820, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v33, int64(32))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
				if v37 == int32(0) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v24 & int64(-2097153)
				} else {
				}
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v43 & int32(-8194)
				v48 = F__Z15ha_commit_transP3THDb(m, l0, int32(1))
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4))) = v31
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4))) = v30
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
					v56 = v52
					v57 = v53
					v60 = base.B2i32(v48 != int32(0))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v57 & int64(-9437185)
					v64 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4))) = v64
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 1))) = uint8(v64)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))) = uint8(v64)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10356, 4))) = v70
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2444, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))) = uint8(base.B2i32(v72 != v64))
					return v60
				}
			}
		}
	}
}
func F__Z21trx_undo_get_prev_recRP11buf_block_ttjtbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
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
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v160 int32
	_ = v160
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4)))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	if base.I32_wrap_i64(v11) == l2 {
		v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v10)), 18, 2))))
		v16 = int32(8)
		v25 = (v15<<(uint(v16)%32) | int32(base.Ui32(v15)>>(uint(v16)%32))) & int32(65535)
	} else {
		v25 = int32(56)
	}
	if v25 != l1 {
		v145 = v10
		v147 = l1 + v10
		v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(2))), 0, 2))))
		v151 = int32(8)
		v160 = (v150<<(uint(v151)%32)|int32(base.Ui32(v150)>>(uint(v151)%32)))&int32(65535) + v145
		return v160
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
		if v28 == int32(-1) {
			return int32(0)
		} else {
			v33 = int32(0)
			v39 = int32(8)
			v52 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(int32(base.Ui32((v28^base.I32_rotr(v28, int32(16)))&int32(-16711936))>>(uint(v39)%32))^base.I32_rotr(v28, v39))|v11&int64(-4294967296), int32(1), v33, int32(10), l4, v33)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v52
				if v52 == int32(0) {
					v160 = v33
					return v160
				} else {
					v63 = base.AtomicLoad32_16u(m, v52, int32(30))
					if v63 == int32(0) {
						v68 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
						base.AtomicStore32_16(m, v52, int32(30), v68)
					} else {
					}
					v72 = base.AtomicLoad32_16u(m, v52, int32(178))
					if v72&int32(16) != 0 {
					} else {
						v77 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
						if v77 != 0 {
							v79 = base.AtomicLoad32_16u(m, v52, int32(30))
							if v79 == int32(0) {
							} else {
								v84 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
								if base.Ui32((v84-v79)&int32(65535)) <= base.Ui32(v77) {
								} else {
									v92 = base.AtomicRmwOr32_16u(m, v52, int32(178), int32(16))
								}
							}
						} else {
							v92 = base.AtomicRmwOr32_16u(m, v52, int32(178), int32(16))
						}
					}
					if base.B2i32(v63 != int32(0)) == int32(0) {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
						F__Z21buf_read_ahead_linear9page_id_t(m, v100)
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							return int32(0)
						} else {
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
							if v104 != l2 {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 168, 4)))
								v124 = int32(56)
								v125 = v106
								v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 42, 2))))
								v128 = int32(8)
								v133 = v124
								v134 = v125
								v136 = v127<<(uint(v128)%32) | int32(base.Ui32(v127)>>(uint(v128)%32))
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 168, 4)))
								v109 = v108 + l3
								v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 18, 2))))
								v111 = int32(8)
								v115 = v110<<(uint(v111)%32) | int32(base.Ui32(v110)>>(uint(v111)%32))
								v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 30, 2))))
								if v116 == int32(0) {
									v124 = v115
									v125 = v108
									v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 42, 2))))
									v128 = int32(8)
									v133 = v124
									v134 = v125
									v136 = v127<<(uint(v128)%32) | int32(base.Ui32(v127)>>(uint(v128)%32))
								} else {
									v119 = int32(8)
									v133 = v115
									v134 = v108
									v136 = v116<<(uint(v119)%32) | int32(base.Ui32(v116)>>(uint(v119)%32))
								}
							}
							v137 = int32(65535)
							v140 = v136 & v137
							if base.Ui32(v140) <= base.Ui32(v133&v137) {
								v160 = v33
							} else {
								v145 = v134
								v147 = v140 + v134
								v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(2))), 0, 2))))
								v151 = int32(8)
								v160 = (v150<<(uint(v151)%32)|int32(base.Ui32(v150)>>(uint(v151)%32)))&int32(65535) + v145
							}
							return v160
						}
					} else {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
						if v104 != l2 {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 168, 4)))
							v124 = int32(56)
							v125 = v106
							v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 42, 2))))
							v128 = int32(8)
							v133 = v124
							v134 = v125
							v136 = v127<<(uint(v128)%32) | int32(base.Ui32(v127)>>(uint(v128)%32))
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 168, 4)))
							v109 = v108 + l3
							v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 18, 2))))
							v111 = int32(8)
							v115 = v110<<(uint(v111)%32) | int32(base.Ui32(v110)>>(uint(v111)%32))
							v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 30, 2))))
							if v116 == int32(0) {
								v124 = v115
								v125 = v108
								v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 42, 2))))
								v128 = int32(8)
								v133 = v124
								v134 = v125
								v136 = v127<<(uint(v128)%32) | int32(base.Ui32(v127)>>(uint(v128)%32))
							} else {
								v119 = int32(8)
								v133 = v115
								v134 = v108
								v136 = v116<<(uint(v119)%32) | int32(base.Ui32(v116)>>(uint(v119)%32))
							}
						}
						v137 = int32(65535)
						v140 = v136 & v137
						if base.Ui32(v140) <= base.Ui32(v133&v137) {
							v160 = v33
						} else {
							v145 = v134
							v147 = v140 + v134
							v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(2))), 0, 2))))
							v151 = int32(8)
							v160 = (v150<<(uint(v151)%32)|int32(base.Ui32(v150)>>(uint(v151)%32)))&int32(65535) + v145
						}
						return v160
					}
				}
			}
		}
	}
}
