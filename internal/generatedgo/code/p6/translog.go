package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_translog_advance_pointer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v117 int32
	_ = v117
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v181 int64
	_ = v181
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v196 int64
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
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
	var v232 int32
	_ = v232
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v307 int64
	_ = v307
	var v309 int64
	_ = v309
	var v311 int64
	_ = v311
	var v312 int64
	_ = v312
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int64
	_ = v459
	var v461 int64
	_ = v461
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v514 int32
	_ = v514
	var v516 int64
	_ = v516
	var v521 int32
	_ = v521
	v4 = int32(0)
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27395168, 0, 2))))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19004112, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 2))) = uint16(v4)
	if l0 != int32(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v488 = int32(27395160)
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395160, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395160, 0, 4))) = v490 + v476
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 1048624, 4))) = v493 + v476
	v496 = int32(27395164)
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 1048688, 4)))
	v499 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 1048688, 4))) = v498 + v499
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))))
	v506 = v504 + v499
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v506)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v504<<(uint(int32(2))%32))), 0, 4))) = v503
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27395168, 0, 2))) = uint16(v485)
	v514 = int32(27395136)
	v516 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8))) = v516 + base.I64_extend_i32_u(v476)
	v521 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395176, 0, 1))) = uint8(v521)
	return v521
L2:
	;
	v22 = l1 + v17
	v30 = v22 + (l0<<(uint(int32(13))%32) - v15) - int32(-8192)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27395168, 0, 2))))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v476 = l1
	v480 = v474
	v485 = v471 + l1
	goto L1
L5:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1048624, 4)))
	v46 = int32(1048576) - v45
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004092, 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 4)))
	if base.Ui32(v51) <= base.Ui32(v49) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395170, 0, 4))) = int32(0)
	v476 = v30
	v480 = v44
	v485 = v22
	goto L1
L7:
	;
	if base.B2i32(base.Ui32(v30) <= base.Ui32(v46))&base.B2i32(base.Ui32(v30) <= base.Ui32(v58)) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v58 = v49 - v51
	goto L7
L9:
	;
	goto L10
L10:
	;
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27395168, 0, 2))))
	v58 = int32(8192) - v56
	goto L7
L11:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v68 = (v64 + int32(1)) & int32(7)
	v70 = v68 * int32(1048800)
	v72 = v70 + int32(20053408)
	v73 = F___pthread_mutex_lock(m, v72)
	mBase = m.M
	v75 = v70 + int32(19004704)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20053437, 1))))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20053336, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20053392, 4)))
	if v78 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L13
L13:
	;
	goto L6
L14:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 1048624, 4)))
	if base.Ui32(v46) < base.Ui32(v58) {
		goto L30
	} else {
		goto L31
	}
L15:
	;
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20053296, 8)))
	goto L18
L16:
	;
	goto L17
L17:
	;
	if v77 == int32(0) {
		goto L14
	} else {
		goto L24
	}
L18:
	;
	v96 = F___pthread_cond_timedwait(m, v70+int32(20053340), v72, int32(0))
	mBase = m.M
	goto L20
L19:
	;
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048592, 8)))
	if v79 != v98 {
		goto L14
	} else {
		goto L22
	}
L20:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048688, 4)))
	if v97 != 0 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048632, 4)))
	if v77 != v100 {
		goto L14
	} else {
		goto L23
	}
L23:
	;
	goto L17
L24:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048733, 1))))
	if v76 != v117 {
		goto L14
	} else {
		goto L25
	}
L25:
	;
	goto L26
L26:
	;
	v135 = F___pthread_cond_timedwait(m, v70+int32(20053340), v72, int32(0))
	mBase = m.M
	goto L28
L27:
	;
	goto L14
L28:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048632, 4)))
	if v136 != 0 {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v154 = v46
	goto L32
L31:
	;
	v154 = v58
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 1048624, 4))) = v152 + v154
	v157 = int32(27395160)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395160, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395160, 0, 4))) = v159 + v154
	v162 = int32(27395164)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 1048688, 4)))
	v165 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 1048688, 4))) = v164 + v165
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))))
	v172 = v170 + v165
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v170<<(uint(int32(2))%32))), 0, 4))) = v169
	if base.Ui32(v58) <= base.Ui32(v46) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v312 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048616, 8))) = v312
	v314, v314__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v75, int32(1048576), v314, v314__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048600, 8))) = v312
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048592, 8))) = v311
	v320 = int32(19004664)
	v323 = F___pthread_rwlock_tryrdlock(m, v320)
	mBase = m.M
	if v323 != int32(10) {
		goto L62
	} else {
		goto L63
	}
L34:
	;
	v179 = int32(27395136)
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8))) = (v181+int64(4294967296))&int64(72057589742960640) | int64(8192)
	v189 = F_translog_create_new_file(m)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v305 = int32(27395136)
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	v309 = v307 + base.I64_extend_i32_u(v154)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8))) = v309
	v311 = v309
	goto L33
L37:
	;
	return int32(0)
L38:
	;
	if v189 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	v311 = v196
	goto L33
L40:
	;
	goto L41
L41:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v200 = v198 + int32(1048704)
	v201 = F___pthread_mutex_unlock(m, v200)
	mBase = m.M
	v207 = int32(27395174)
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v212 = v208*int32(1048800) + int32(20053408)
	v213 = F___pthread_mutex_lock(m, v212)
	mBase = m.M
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v215 != v208 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v302 = F___pthread_mutex_lock(m, v200)
	mBase = m.M
	return int32(1)
L43:
	;
	v219 = v212
	goto L46
L44:
	;
	goto L45
L45:
	;
	v241 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 0, 1))) = uint8(v241)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004088, 0, 4))) = int32(67108864)
	v246 = int32(19001504)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v250 != int32(3) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	v223 = F___pthread_mutex_unlock(m, v219)
	mBase = m.M
	v224 = int32(27395174)
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v229 = v225*int32(1048800) + int32(20053408)
	v230 = F___pthread_mutex_lock(m, v229)
	mBase = m.M
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v225 != v232 {
		v219 = v229
		goto L46
	} else {
		goto L48
	}
L47:
	;
	goto L45
L48:
	;
	goto L47
L49:
	;
	v253 = int32(2)
	goto L51
L50:
	;
	v253 = int32(0)
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4))) = v253
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v259 = F___pthread_mutex_unlock(m, v256+int32(1048704))
	mBase = m.M
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 13, 1))))
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))))
	if base.Ui32(v260) < base.Ui32(v261) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v268 = l2 + v260<<(uint(int32(2))%32)
	v269 = v260
	goto L55
L53:
	;
	goto L54
L54:
	;
	v300 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 2))) = uint16(v300)
	goto L42
L55:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	v274 = v272 + int32(1048704)
	v275 = F___pthread_mutex_lock(m, v274)
	mBase = m.M
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 1048688, 4)))
	v278 = v276 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 1048688, 4))) = v278
	if v278 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	v284 = F_pthread_cond_broadcast(m, v272+int32(1048636))
	mBase = m.M
	goto L59
L58:
	;
	goto L59
L59:
	;
	v285 = F___pthread_mutex_unlock(m, v274)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = int32(0)
	v291 = v269 + int32(1)
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))))
	if base.Ui32(v291) < base.Ui32(v292) {
		v268 = v268 + int32(4)
		v269 = v291
		goto L55
	} else {
		goto L60
	}
L60:
	;
	goto L56
L61:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	v394 = int32(19004664)
	goto L87
L62:
	;
	goto L61
L63:
	;
	v328 = int32(-100)
	goto L64
L64:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v330 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v343 = F___pthread_rwlock_tryrdlock(m, v320)
	mBase = m.M
	if v343 != int32(10) {
		goto L62
	} else {
		goto L72
	}
L66:
	;
	goto L65
L67:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v333 != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v334 = base.AtomicFence(m)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v335 == int32(0) {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v338 != 0 {
		goto L66
	} else {
		goto L70
	}
L70:
	;
	v339 = base.AtomicFence(m)
	v341 = v328 + int32(2)
	if v341 != 0 {
		v328 = v341
		goto L64
	} else {
		goto L71
	}
L71:
	;
	goto L66
L72:
	;
	goto L73
L73:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v350 = int32(2147483647)
	if v349&v350 != v350 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L62
L75:
	;
	v385 = F___pthread_rwlock_tryrdlock(m, v320)
	mBase = m.M
	if v385 == int32(10) {
		goto L73
	} else {
		goto L85
	}
L76:
	;
	goto L77
L77:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v361 = base.AtomicRmwCmpxchg32(m, v320, int32(4), v357, v357+int32(1))
	if v357 != v361 {
		goto L77
	} else {
		goto L79
	}
L78:
	;
	v363 = int32(-1)
	v365 = base.AtomicRmwCmpxchg32(m, v320, int32(0), v349, v363)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 8, 4)))
	v368 = F___timedwait(m, v320, v363)
	mBase = m.M
	goto L80
L79:
	;
	goto L78
L80:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v376 = base.AtomicRmwCmpxchg32(m, v320, int32(4), v372, v372-int32(1))
	if v372 != v376 {
		goto L80
	} else {
		goto L82
	}
L81:
	;
	if v368 == int32(0) {
		goto L75
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	if v368 != int32(27) {
		goto L62
	} else {
		goto L84
	}
L84:
	;
	goto L75
L85:
	;
	goto L74
L86:
	;
	v427 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048696, 1))) = uint8(v427)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048632, 4))) = v393
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048624, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))) = uint8(v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395160, 0, 4))) = v75
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27395168, 0, 2))) = uint16(v427)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27395175, 0, 2))) = uint16(v427)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395170, 0, 4))) = v427
	v447 = int32(27395108)
	v448 = F___pthread_mutex_lock(m, v447)
	mBase = m.M
	v449 = int32(27395104)
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395104, 0, 1))))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048700, 4)))
	v455 = v451 | int32(1)<<(uint(v453)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395104, 0, 1))) = uint8(v455)
	v458 = F___pthread_mutex_unlock(m, v447)
	mBase = m.M
	v459 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1048600, 8))) = v459
	v461 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1048592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1048608, 8))) = v461
	v465 = F___pthread_mutex_unlock(m, v44+int32(1048704))
	mBase = m.M
	v30 = v30 - v154
	goto L5
L87:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v406 = int32(1)
	v410 = v405 & int32(2147483647)
	if v410 != v406 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if v417 != 0 {
		goto L96
	} else {
		goto L97
	}
L89:
	;
	v413 = v405 - v406
	goto L91
L90:
	;
	v413 = int32(0)
	goto L91
L91:
	;
	if v410 != int32(2147483647) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v417 = v413
	goto L94
L93:
	;
	v417 = int32(0)
	goto L94
L94:
	;
	v419 = base.AtomicRmwCmpxchg32(m, v394, int32(0), v405, v417)
	if v419 != v405 {
		goto L87
	} else {
		goto L95
	}
L95:
	;
	goto L88
L96:
	;
	goto L86
L97:
	;
	v421 = int32(0)
	if base.B2i32(v404 == v421)&base.B2i32(v421 <= v405) != 0 {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	F___wasilibc_futex_wake_wasix(m, v394, v410)
	mBase = m.M
	goto L96
}
func F_translog_check_sector_protection(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v558 int32
	_ = v558
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 1))))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8<<(uint(int32(2))%32))), 27395552, 4)))
	v12 = l0 + v11
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(16))), 0, 1))))
	if base.Ui32(v7) < base.Ui32(v15) {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	return v558
L2:
	;
	v558 = int32(0)
	goto L1
L3:
	;
	v272 = base.I32_extend8_s(v11)
	if base.Ui32(v271) <= base.Ui32(v272) {
		v398 = v272
		goto L96
	} else {
		goto L97
	}
L4:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(15))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 1))) = uint8(v29)
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if base.Ui32(v7) <= base.Ui32(v31) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v271 = int32(512)
	goto L3
L6:
	;
	if base.Ui32(int32(170)) < base.Ui32(v15^int32(255)+v7) {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	if base.Ui32(v7) < base.Ui32(v15) {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	goto L8
L10:
	;
	if base.Ui32(v7-v15) < base.Ui32(int32(171)) {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L5
L12:
	;
	if base.Ui32(v31) < base.Ui32(v7) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if base.Ui32(v7^int32(255)+v31) <= base.Ui32(int32(170)) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v271 = int32(1024)
	goto L3
L15:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(14))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))) = uint8(v46)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1536, 1))))
	if base.Ui32(v31) <= base.Ui32(v48) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	if base.Ui32(v31-v7) <= base.Ui32(int32(170)) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v271 = int32(1024)
	goto L3
L18:
	;
	if base.Ui32(v48) < base.Ui32(v31) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	if base.Ui32(v31^int32(255)+v48) <= base.Ui32(int32(170)) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v271 = int32(1536)
	goto L3
L21:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(13))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1536, 1))) = uint8(v63)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2048, 1))))
	if base.Ui32(v48) <= base.Ui32(v65) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	if base.Ui32(v48-v31) <= base.Ui32(int32(170)) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v271 = int32(1536)
	goto L3
L24:
	;
	if base.Ui32(v65) < base.Ui32(v48) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	if base.Ui32(v48^int32(255)+v65) <= base.Ui32(int32(170)) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v271 = int32(2048)
	goto L3
L27:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(12))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2048, 1))) = uint8(v80)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2560, 1))))
	if base.Ui32(v65) <= base.Ui32(v82) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	if base.Ui32(v65-v48) <= base.Ui32(int32(170)) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v271 = int32(2048)
	goto L3
L30:
	;
	if base.Ui32(v82) < base.Ui32(v65) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	if base.Ui32(v65^int32(255)+v82) <= base.Ui32(int32(170)) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v271 = int32(2560)
	goto L3
L33:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(11))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2560, 1))) = uint8(v97)
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3072, 1))))
	if base.Ui32(v82) <= base.Ui32(v99) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	if base.Ui32(v82-v65) <= base.Ui32(int32(170)) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v271 = int32(2560)
	goto L3
L36:
	;
	if base.Ui32(v99) < base.Ui32(v82) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	if base.Ui32(v82^int32(255)+v99) <= base.Ui32(int32(170)) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v271 = int32(3072)
	goto L3
L39:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(10))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3072, 1))) = uint8(v114)
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3584, 1))))
	if base.Ui32(v99) <= base.Ui32(v116) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	if base.Ui32(v99-v82) <= base.Ui32(int32(170)) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v271 = int32(3072)
	goto L3
L42:
	;
	if base.Ui32(v116) < base.Ui32(v99) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	if base.Ui32(v99^int32(255)+v116) <= base.Ui32(int32(170)) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v271 = int32(3584)
	goto L3
L45:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(9))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3584, 1))) = uint8(v131)
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4096, 1))))
	if base.Ui32(v116) <= base.Ui32(v133) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	if base.Ui32(v116-v99) <= base.Ui32(int32(170)) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v271 = int32(3584)
	goto L3
L48:
	;
	if base.Ui32(v133) < base.Ui32(v116) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	if base.Ui32(v116^int32(255)+v133) <= base.Ui32(int32(170)) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v271 = int32(4096)
	goto L3
L51:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(8))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4096, 1))) = uint8(v148)
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4608, 1))))
	if base.Ui32(v133) <= base.Ui32(v150) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	if base.Ui32(v133-v116) <= base.Ui32(int32(170)) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v271 = int32(4096)
	goto L3
L54:
	;
	if base.Ui32(v150) < base.Ui32(v133) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	if base.Ui32(v133^int32(255)+v150) <= base.Ui32(int32(170)) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v271 = int32(4608)
	goto L3
L57:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(7))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4608, 1))) = uint8(v165)
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5120, 1))))
	if base.Ui32(v150) <= base.Ui32(v167) {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	if base.Ui32(v150-v133) <= base.Ui32(int32(170)) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v271 = int32(4608)
	goto L3
L60:
	;
	if base.Ui32(v167) < base.Ui32(v150) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	if base.Ui32(v150^int32(255)+v167) <= base.Ui32(int32(170)) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v271 = int32(5120)
	goto L3
L63:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(6))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5120, 1))) = uint8(v182)
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5632, 1))))
	if base.Ui32(v167) <= base.Ui32(v184) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	if base.Ui32(v167-v150) <= base.Ui32(int32(170)) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v271 = int32(5120)
	goto L3
L66:
	;
	if base.Ui32(v184) < base.Ui32(v167) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	if base.Ui32(v167^int32(255)+v184) <= base.Ui32(int32(170)) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v271 = int32(5632)
	goto L3
L69:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(5))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5632, 1))) = uint8(v199)
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6144, 1))))
	if base.Ui32(v184) <= base.Ui32(v201) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	if base.Ui32(v184-v167) <= base.Ui32(int32(170)) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v271 = int32(5632)
	goto L3
L72:
	;
	if base.Ui32(v201) < base.Ui32(v184) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	if base.Ui32(v184^int32(255)+v201) <= base.Ui32(int32(170)) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v271 = int32(6144)
	goto L3
L75:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(4))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6144, 1))) = uint8(v216)
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6656, 1))))
	if base.Ui32(v201) <= base.Ui32(v218) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	if base.Ui32(v201-v184) <= base.Ui32(int32(170)) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v271 = int32(6144)
	goto L3
L78:
	;
	if base.Ui32(v218) < base.Ui32(v201) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	if base.Ui32(v201^int32(255)+v218) <= base.Ui32(int32(170)) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v271 = int32(6656)
	goto L3
L81:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6656, 1))) = uint8(v233)
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 1))))
	if base.Ui32(v218) <= base.Ui32(v235) {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	if base.Ui32(v218-v201) <= base.Ui32(int32(170)) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v271 = int32(6656)
	goto L3
L84:
	;
	if base.Ui32(v235) < base.Ui32(v218) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	if base.Ui32(v218^int32(255)+v235) <= base.Ui32(int32(170)) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v271 = int32(7168)
	goto L3
L87:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(2))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 1))) = uint8(v250)
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7680, 1))))
	if base.Ui32(v235) <= base.Ui32(v252) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	if base.Ui32(v235-v218) <= base.Ui32(int32(170)) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v271 = int32(7168)
	goto L3
L90:
	;
	if base.Ui32(v252) < base.Ui32(v235) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	if base.Ui32(v235^int32(255)+v252) <= base.Ui32(int32(170)) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v271 = int32(7680)
	goto L3
L93:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(1))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7680, 1))) = uint8(v267)
	goto L2
L94:
	;
	if base.Ui32(v252-v235) <= base.Ui32(int32(170)) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v271 = int32(7680)
	goto L3
L96:
	;
	v403 = v398 & int32(65535)
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v403)), 0, 1))))
	if v405 != int32(255) {
		goto L134
	} else {
		goto L135
	}
L97:
	;
	v276 = v272
	goto L98
L98:
	;
	v281 = v276 & int32(65535)
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v281)), 0, 1))))
	if v283 == int32(255) {
		v398 = v276
		goto L96
	} else {
		goto L100
	}
L99:
	;
	v398 = v392
	goto L96
L100:
	;
	v286 = int32(1)
	v290 = l0 + v281
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))))
	switch int32(base.Ui32(v291)>>(uint(int32(6))%32)) - v286 {
	case 0:
		goto L105
	case 1:
		goto L104
	case 2:
		goto L103
	default:
		goto L106
	}
L101:
	;
	if v389 == int32(0) {
		v558 = v286
		goto L1
	} else {
		goto L131
	}
L102:
	;
	v389 = v385 & int32(65535)
	goto L101
L103:
	;
	v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 1, 2))))
	v385 = v380 + int32(3)
	goto L102
L104:
	;
	v385 = int32(8192) - v281
	goto L102
L105:
	;
	v337 = v291 & int32(63) * int32(40)
	v338 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 19001524, 2))))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 19001520, 4)))
	if v339 == int32(3) {
		goto L118
	} else {
		goto L119
	}
L106:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 3, 1))))
	switch v298 - int32(251) {
	case 0:
		goto L111
	case 1:
		goto L110
	case 2:
		goto L109
	case 3, 4:
		v318 = v290 + int32(3)
		v319 = int32(0)
		goto L107
	default:
		goto L108
	}
L107:
	;
	v322 = v318 - v290 + int32(2)
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 2))))
	if v323 != 0 {
		goto L112
	} else {
		goto L113
	}
L108:
	;
	v318 = v290 + int32(4)
	v319 = v298
	goto L107
L109:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 4)))
	v318 = v290 + int32(8)
	v319 = v315
	goto L107
L110:
	;
	v306 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 2))))
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(6))), 0, 1))))
	v318 = v290 + int32(7)
	v319 = v306 | v309<<(uint(int32(16))%32)
	goto L107
L111:
	;
	v303 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 2))))
	v318 = v290 + int32(6)
	v319 = v303
	goto L107
L112:
	;
	v385 = v322 + v323
	goto L102
L113:
	;
	goto L114
L114:
	;
	v325 = int32(65535)
	v327 = v319 + v322&v325
	v331 = (int32(8192) - v281) & v325
	if base.Ui32(v327) < base.Ui32(v331) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v333 = v327
	goto L117
L116:
	;
	v333 = v331
	goto L117
L117:
	;
	v385 = v333
	goto L102
L118:
	;
	v385 = v338 + int32(3)
	goto L102
L119:
	;
	goto L120
L120:
	;
	v345 = v338 + int32(3)
	v348 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+int32(19001520))), 20, 2))))
	if v348 <= int32(0) {
		v385 = v345
		goto L102
	} else {
		goto L121
	}
L121:
	;
	v354 = v290 + int32(3)
	v355 = v345
	v356 = v348
	goto L122
L122:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
	v360 = int32(base.Ui32(v358) >> (uint(int32(6)) % 32))
	v362 = v360 + int32(2)
	if v358 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v385 = v375
	goto L102
L124:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 1, 1))))
	if v367 == int32(1) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	v371 = v362
	goto L126
L126:
	;
	v375 = v371 + v355 - int32(7)
	v377 = v356 - int32(1)
	if v377 != 0 {
		v354 = v371 + v354
		v355 = v375
		v356 = v377
		goto L122
	} else {
		goto L130
	}
L127:
	;
	v370 = v360 + int32(9)
	goto L129
L128:
	;
	v370 = v362
	goto L129
L129:
	;
	v371 = v370
	goto L126
L130:
	;
	goto L123
L131:
	;
	v392 = v389 + v281
	if base.Ui32(int32(8192)) < base.Ui32(v392) {
		v558 = v286
		goto L1
	} else {
		goto L132
	}
L132:
	;
	if base.Ui32(v392) < base.Ui32(v271) {
		v276 = v392
		goto L98
	} else {
		goto L133
	}
L133:
	;
	goto L99
L134:
	;
	v412 = v398
	v413 = v403
	goto L137
L135:
	;
	v536 = v403
	goto L136
L136:
	;
	v540 = int32(8192) - v536
	if v540 != 0 {
		goto L173
	} else {
		goto L174
	}
L137:
	;
	v417 = v412 & int32(65535)
	v421 = l0 + v417
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 1))))
	switch int32(base.Ui32(v422)>>(uint(int32(6))%32)) - int32(1) {
	case 0:
		goto L144
	case 1:
		goto L143
	case 2:
		goto L142
	default:
		goto L145
	}
L138:
	;
	v536 = v529 & int32(65535)
	goto L136
L139:
	;
	goto L138
L140:
	;
	if v520 == int32(0) {
		v529 = v412
		goto L139
	} else {
		goto L170
	}
L141:
	;
	v520 = v516 & int32(65535)
	goto L140
L142:
	;
	v511 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 1, 2))))
	v516 = v511 + int32(3)
	goto L141
L143:
	;
	v516 = int32(8192) - v417
	goto L141
L144:
	;
	v468 = v422 & int32(63) * int32(40)
	v469 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 19001524, 2))))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 19001520, 4)))
	if v470 == int32(3) {
		goto L157
	} else {
		goto L158
	}
L145:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 3, 1))))
	switch v429 - int32(251) {
	case 0:
		goto L150
	case 1:
		goto L149
	case 2:
		goto L148
	case 3, 4:
		v449 = v421 + int32(3)
		v450 = int32(0)
		goto L146
	default:
		goto L147
	}
L146:
	;
	v453 = v449 - v421 + int32(2)
	v454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 2))))
	if v454 != 0 {
		goto L151
	} else {
		goto L152
	}
L147:
	;
	v449 = v421 + int32(4)
	v450 = v429
	goto L146
L148:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 4)))
	v449 = v421 + int32(8)
	v450 = v446
	goto L146
L149:
	;
	v437 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 2))))
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+int32(6))), 0, 1))))
	v449 = v421 + int32(7)
	v450 = v437 | v440<<(uint(int32(16))%32)
	goto L146
L150:
	;
	v434 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 2))))
	v449 = v421 + int32(6)
	v450 = v434
	goto L146
L151:
	;
	v516 = v453 + v454
	goto L141
L152:
	;
	goto L153
L153:
	;
	v456 = int32(65535)
	v458 = v450 + v453&v456
	v462 = (int32(8192) - v417) & v456
	if base.Ui32(v458) < base.Ui32(v462) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v464 = v458
	goto L156
L155:
	;
	v464 = v462
	goto L156
L156:
	;
	v516 = v464
	goto L141
L157:
	;
	v516 = v469 + int32(3)
	goto L141
L158:
	;
	goto L159
L159:
	;
	v476 = v469 + int32(3)
	v479 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468+int32(19001520))), 20, 2))))
	if v479 <= int32(0) {
		v516 = v476
		goto L141
	} else {
		goto L160
	}
L160:
	;
	v485 = v421 + int32(3)
	v486 = v476
	v487 = v479
	goto L161
L161:
	;
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 1))))
	v491 = int32(base.Ui32(v489) >> (uint(int32(6)) % 32))
	v493 = v491 + int32(2)
	if v489 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v516 = v506
	goto L141
L163:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 1, 1))))
	if v498 == int32(1) {
		goto L166
	} else {
		goto L167
	}
L164:
	;
	v502 = v493
	goto L165
L165:
	;
	v506 = v502 + v486 - int32(7)
	v508 = v487 - int32(1)
	if v508 != 0 {
		v485 = v502 + v485
		v486 = v506
		v487 = v508
		goto L161
	} else {
		goto L169
	}
L166:
	;
	v501 = v491 + int32(9)
	goto L168
L167:
	;
	v501 = v493
	goto L168
L168:
	;
	v502 = v501
	goto L165
L169:
	;
	goto L162
L170:
	;
	v523 = v413 + v520
	if base.Ui32(v271+int32(512)) < base.Ui32(v523) {
		v529 = v412
		goto L139
	} else {
		goto L171
	}
L171:
	;
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523+l0)), 0, 1))))
	if v526 != int32(255) {
		v412 = v523
		v413 = v523
		goto L137
	} else {
		goto L172
	}
L172:
	;
	v529 = v523
	goto L139
L173:
	;
	base.MemoryFill(m, l0+v536, int32(255), v540)
	goto L175
L174:
	;
	goto L175
L175:
	;
	v544 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 1))) = uint8(v544)
	goto L2
}
func F_translog_get_last_page_addr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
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
	var v169 int32
	_ = v169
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
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int64
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int64
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v236 int64
	_ = v236
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	v10 = m.G0
	v12 = v10 - int32(512)
	m.G0 = v12
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v15 = int32(19004664)
	v18 = F___pthread_rwlock_tryrdlock(m, v15)
	mBase = m.M
	if v18 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004656, 0, 4)))
	v90 = base.I32_wrap_i64(int64(base.Ui64(v14) >> (uint(int64(32)) % 64)))
	v91 = v87 - v90
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004632, 0, 4)))
	if base.Ui32(v93) <= base.Ui32(v91) {
		goto L30
	} else {
		goto L31
	}
L2:
	;
	goto L1
L3:
	;
	v23 = int32(-100)
	goto L4
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v25 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v38 = F___pthread_rwlock_tryrdlock(m, v15)
	mBase = m.M
	if v38 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v28 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v29 = base.AtomicFence(m)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v30 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v33 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v34 = base.AtomicFence(m)
	v36 = v23 + int32(2)
	if v36 != 0 {
		v23 = v36
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	goto L13
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v45 = int32(2147483647)
	if v44&v45 != v45 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v80 = F___pthread_rwlock_tryrdlock(m, v15)
	mBase = m.M
	if v80 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v56 = base.AtomicRmwCmpxchg32(m, v15, int32(4), v52, v52+int32(1))
	if v52 != v56 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v58 = int32(-1)
	v60 = base.AtomicRmwCmpxchg32(m, v15, int32(0), v44, v58)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 8, 4)))
	v63 = F___timedwait(m, v15, v58)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v71 = base.AtomicRmwCmpxchg32(m, v15, int32(4), v67, v67-int32(1))
	if v67 != v71 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v63 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v63 != int32(27) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	goto L14
L26:
	;
	m.G0 = v12 + int32(512)
	return v252
L27:
	;
	v242 = m.G1
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v244 = m.G1
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+int32(368))), 0, 4)))
	goto L73
L28:
	;
	if v219 == int64(-1) {
		goto L67
	} else {
		goto L68
	}
L29:
	;
	v179 = m.G0
	v180 = int32(32)
	v181 = v179 - v180
	m.G0 = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4))) = int32(0)
	v188 = F_strxmov(m, v12, int32(19004116), v181)
	mBase = m.M
	v190 = v181 + int32(21)
	v192 = F_int10_to_str(m, v90, v190, int32(10))
	mBase = m.M
	v199 = F_strcpy(m, v188+(v181-v192)+int32(22), v190)
	mBase = m.M
	m.G0 = v181 + v180
	goto L62
L30:
	;
	v95 = int32(19004664)
	goto L34
L31:
	;
	goto L32
L32:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v91<<(uint(int32(2))%32))), 0, 4)))
	v134 = int32(19004664)
	goto L47
L33:
	;
	goto L29
L34:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v107 = int32(1)
	v111 = v106 & int32(2147483647)
	if v111 != v107 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v118 != 0 {
		goto L43
	} else {
		goto L44
	}
L36:
	;
	v114 = v106 - v107
	goto L38
L37:
	;
	v114 = int32(0)
	goto L38
L38:
	;
	if v111 != int32(2147483647) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v118 = v114
	goto L41
L40:
	;
	v118 = int32(0)
	goto L41
L41:
	;
	v120 = base.AtomicRmwCmpxchg32(m, v95, int32(0), v106, v118)
	if v120 != v106 {
		goto L34
	} else {
		goto L42
	}
L42:
	;
	goto L35
L43:
	;
	goto L33
L44:
	;
	v122 = int32(0)
	if base.B2i32(v105 == v122)&base.B2i32(v122 <= v106) != 0 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	F___wasilibc_futex_wake_wasix(m, v95, v111)
	mBase = m.M
	goto L43
L46:
	;
	if v133 == int32(0) {
		goto L29
	} else {
		goto L59
	}
L47:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v146 = int32(1)
	v150 = v145 & int32(2147483647)
	if v150 != v146 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v157 != 0 {
		goto L56
	} else {
		goto L57
	}
L49:
	;
	v153 = v145 - v146
	goto L51
L50:
	;
	v153 = int32(0)
	goto L51
L51:
	;
	if v150 != int32(2147483647) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v157 = v153
	goto L54
L53:
	;
	v157 = int32(0)
	goto L54
L54:
	;
	v159 = base.AtomicRmwCmpxchg32(m, v134, int32(0), v145, v157)
	if v159 != v145 {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	goto L48
L56:
	;
	goto L46
L57:
	;
	v161 = int32(0)
	if base.B2i32(v144 == v161)&base.B2i32(v161 <= v145) != 0 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	F___wasilibc_futex_wake_wasix(m, v134, v150)
	mBase = m.M
	goto L56
L59:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
	v173 = F_my_seek(m, v169, int64(0), int32(2), int32(0))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	return int32(0)
L61:
	;
	v219 = v173
	goto L28
L62:
	;
	v205 = F_my_open(m, v12, int32(1140850688), int32(16))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L60
	} else {
		goto L63
	}
L63:
	;
	if v205 < int32(0) {
		goto L27
	} else {
		goto L64
	}
L64:
	;
	v212 = F_my_seek(m, v205, int64(0), int32(2), int32(0))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v215 = F_my_close(m, v205, int32(0))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L60
	} else {
		goto L66
	}
L66:
	;
	v219 = v212
	goto L28
L67:
	;
	v252 = int32(1)
	goto L26
L68:
	;
	goto L69
L69:
	;
	v223 = int32(0)
	v225 = base.I32_wrap_i64(v219)
	if base.Ui32(int32(8193)) <= base.Ui32(v225) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v228 = int32(-8192)
	v229 = v225 & v228
	v235 = base.B2i32(v225 == v229)
	v236 = base.I64_extend_i32_u(v229 + v228)
	goto L72
L71:
	;
	v235 = v223
	v236 = int64(0)
	goto L72
L72:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v235)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v236 | v14&int64(-4294967296)
	v252 = v223
	goto L26
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4))) = v243
	v252 = int32(1)
	goto L26
}
func F_translog_lock(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v3 = int32(27395174)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v8 = v4*int32(1048800) + int32(20053408)
	v9 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v11 != v4 {
		v14 = v8
		for {
			v15 = F___pthread_mutex_unlock(m, v14)
			mBase = m.M
			v16 = int32(27395174)
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
			v21 = v17*int32(1048800) + int32(20053408)
			v22 = F___pthread_mutex_lock(m, v21)
			mBase = m.M
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
			if v17 != v24 {
				v14 = v21
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F_translog_set_group_commit_interval(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395600, 0, 4))) = l0
	return
}
func F_translog_truncate_log(m *base.Module, l0 int64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int64
	_ = v298
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int64
	_ = v330
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v351 int64
	_ = v351
	var v355 int32
	_ = v355
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	v10 = m.G0
	v12 = v10 - int32(9264)
	m.G0 = v12
	v16 = base.I32_wrap_i64(int64(base.Ui64(l0) >> (uint(int64(32)) % 64)))
	v21 = v16 + int32(1)
	goto L3
L1:
	;
	m.G0 = v12 + int32(9264)
	return v400
L2:
	;
	v162 = base.I32_wrap_i64(l0)
	v164 = int32(-8192)
	v165 = int32(0) - v162 | v164
	v167 = v165 - v164
	if v167 != 0 {
		goto L33
	} else {
		goto L34
	}
L3:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395140, 0, 4)))
	if base.Ui32(v29) < base.Ui32(v21) {
		goto L2
	} else {
		goto L5
	}
L4:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v159 = F___pthread_mutex_unlock(m, v156+int32(1048704))
	mBase = m.M
	v400 = int32(1)
	goto L1
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(0)
	v38 = int32(16)
	v42 = m.G0
	v44 = v42 - v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v12 + v38
	goto L7
L6:
	;
	v70 = v12 + int32(32)
	v74 = m.G0
	v76 = v74 - int32(80)
	if v21&int32(10) < int32(0) {
		goto L17
	} else {
		goto L18
	}
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v47 = v12 + int32(8224)
	v48 = int32(19004116)
	v49 = v46
	goto L10
L9:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v67)
	goto L6
L10:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v52)
	if v52 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v54 = int32(1)
	v47 = v47 + v54
	v48 = v48 + v54
	goto L10
L13:
	;
	goto L14
L14:
	;
	v59 = v49 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v61 != 0 {
		v48 = v61
		v49 = v59
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	v143 = F___stpcpy(m, v47+(v12-v132)+int32(33), v12+int32(32))
	mBase = m.M
	goto L29
L17:
	;
	v80 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v80)
	v86 = int32(0) - v21
	v87 = v12 + int32(33)
	goto L19
L18:
	;
	v86 = v21
	v87 = v70
	goto L19
L19:
	;
	v88 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 64, 1))) = uint8(v88)
	v90 = int32(10)
	v91 = base.I32_div_u_s(v86, v90)
	v96 = v91*int32(246) + v86 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 63, 1))) = uint8(v96)
	v99 = v76 + int32(63)
	if base.Ui32(v90) <= base.Ui32(v86) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v104 = v91
	v105 = v99
	goto L23
L21:
	;
	v122 = v99
	goto L22
L22:
	;
	v128 = v87 - int32(1)
	v129 = v122
	goto L26
L23:
	;
	v108 = v105 - int32(1)
	v110 = base.I32_div_u_s(v104, int32(10))
	v115 = v110*int32(246) + v104 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v115)
	if base.Ui32(int32(9)) < base.Ui32(v104) {
		v104 = v110
		v105 = v108
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v122 = v108
	goto L22
L25:
	;
	goto L24
L26:
	;
	v131 = int32(1)
	v132 = v128 + v131
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))) = uint8(v133)
	if v133 != 0 {
		v128 = v132
		v129 = v129 + v131
		goto L26
	} else {
		goto L28
	}
L27:
	;
	goto L16
L28:
	;
	goto L27
L29:
	;
	v149 = F_my_delete(m, v12+int32(8224), int32(16))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return int32(0)
L31:
	;
	if v149 == int32(0) {
		v21 = v21 + int32(1)
		goto L3
	} else {
		goto L32
	}
L32:
	;
	goto L4
L33:
	;
	base.MemoryFill(m, v12+int32(32), int32(255), v167)
	goto L35
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
	v176 = int32(1)
	v182 = m.G0
	v184 = v182 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4))) = v12
	goto L37
L36:
	;
	v210 = v12 + int32(9252)
	v214 = m.G0
	v216 = v214 - int32(80)
	if v16&int32(10) < int32(0) {
		goto L47
	} else {
		goto L48
	}
L37:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
	v187 = v12 + int32(8736)
	v188 = int32(19004116)
	v189 = v186
	goto L40
L39:
	;
	v207 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v207)
	goto L36
L40:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v192)
	if v192 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	v194 = int32(1)
	v187 = v187 + v194
	v188 = v188 + v194
	goto L40
L43:
	;
	goto L44
L44:
	;
	v199 = v189 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4))) = v199
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	if v201 != 0 {
		v188 = v201
		v189 = v199
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L41
L46:
	;
	v283 = F___stpcpy(m, v187+(v12-v272)+int32(9253), v12+int32(9252))
	mBase = m.M
	goto L59
L47:
	;
	v220 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v220)
	v226 = int32(0) - v16
	v227 = v12 + int32(9253)
	goto L49
L48:
	;
	v226 = v16
	v227 = v210
	goto L49
L49:
	;
	v228 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 64, 1))) = uint8(v228)
	v230 = int32(10)
	v231 = base.I32_div_u_s(v226, v230)
	v236 = v231*int32(246) + v226 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 63, 1))) = uint8(v236)
	v239 = v216 + int32(63)
	if base.Ui32(v230) <= base.Ui32(v226) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v244 = v231
	v245 = v239
	goto L53
L51:
	;
	v262 = v239
	goto L52
L52:
	;
	v268 = v227 - int32(1)
	v269 = v262
	goto L56
L53:
	;
	v248 = v245 - int32(1)
	v250 = base.I32_div_u_s(v244, int32(10))
	v255 = v250*int32(246) + v244 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v255)
	if base.Ui32(int32(9)) < base.Ui32(v244) {
		v244 = v250
		v245 = v248
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v262 = v248
	goto L52
L55:
	;
	goto L54
L56:
	;
	v271 = int32(1)
	v272 = v268 + v271
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))) = uint8(v273)
	if v273 != 0 {
		v268 = v272
		v269 = v269 + v271
		goto L56
	} else {
		goto L58
	}
L57:
	;
	goto L46
L58:
	;
	goto L57
L59:
	;
	v284 = v165 + v162
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004088, 0, 4)))
	v292 = F_my_open(m, v12+int32(8736), v288|int32(1073741824), int32(16))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L30
	} else {
		goto L61
	}
L60:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545204, 0, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v346) {
		goto L76
	} else {
		goto L77
	}
L61:
	;
	if v292 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v296 = int32(19001512)
	v298 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8))) = v298 + int64(1)
	v342 = v176
	goto L60
L63:
	;
	goto L64
L64:
	;
	v304 = v292 | v292>>(uint(int32(31))%32)
	v306 = v284 - int32(-8192)
	v310 = F_my_chsize(m, v304, base.I64_extend_i32_u(v306), int32(255), int32(16))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L30
	} else {
		goto L66
	}
L65:
	;
	v328 = int32(19001512)
	v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8))) = v330 + int64(1)
	if v292 == int32(0) {
		v342 = v327
		goto L60
	} else {
		goto L74
	}
L66:
	;
	if int32(0) < v310 {
		v327 = v176
		goto L65
	} else {
		goto L67
	}
L67:
	;
	if v162 != v306 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v320 = F_my_pwrite(m, v304, v12+int32(32), v167, l0&int64(4294967295), int32(52))
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L30
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v323 = F_my_sync(m, v304, int32(16))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L30
	} else {
		goto L73
	}
L71:
	;
	if v320 != 0 {
		v327 = v176
		goto L65
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	v327 = base.B2i32(v323 != int32(0))
	goto L65
L74:
	;
	v337 = F_my_close(m, v304, int32(16))
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L30
	} else {
		goto L75
	}
L75:
	;
	v342 = v327 | base.B2i32(v337 != int32(0))
	goto L60
L76:
	;
	v349 = int32(19001512)
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8))) = v351 + int64(1)
	goto L78
L77:
	;
	goto L78
L78:
	;
	v355 = int32(1)
	if v342 != 0 {
		v400 = v355
		goto L1
	} else {
		goto L79
	}
L79:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8736, 8))) = base.I64_extend_i32_u(v284) | l0&int64(-4294967296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 9252, 4))) = v12 + int32(8736)
	v370 = F_translog_get_page(m, v12+int32(9252), int32(19004704), int32(0))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L30
	} else {
		goto L80
	}
L80:
	;
	if v370 == int32(0) {
		v400 = v355
		goto L1
	} else {
		goto L81
	}
L81:
	;
	if v370 != int32(19004704) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	base.MemoryCopy(m, int32(19004704), v370, int32(8192))
	goto L84
L83:
	;
	goto L84
L84:
	;
	v380 = int32(27395164)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8736, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 1048592, 8))) = v382
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 1048624, 4))) = v162 - base.I32_wrap_i64(v382)
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395160, 0, 4))) = v392 + int32(19004704)
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 1048624, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27395168, 0, 2))) = uint16(v397)
	v400 = int32(0)
	goto L1
}
