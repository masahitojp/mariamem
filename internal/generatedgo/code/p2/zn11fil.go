package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11fil_space_t3getEj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	v2 = int32(0)
	v5 = m.G0
	goto L1
L1:
	;
	v7 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
	v12 = base.I32_rem_u_s(l0, v11)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v12<<(uint(int32(2))%32))), 0, 4)))
	if v16 == int32(0) {
		v49 = v2
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v49
L3:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L24
	} else {
		goto L25
	}
L4:
	;
	v52 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L2
L5:
	;
	v20 = v16
	goto L6
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(32))), 0, 4)))
	if l0 != v25 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v29 = int32(0)
	goto L13
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
	if v27 != 0 {
		v20 = v27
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
	v49 = v2
	goto L4
L12:
	;
	if base.Ui32(v29) < base.Ui32(int32(536870912)) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v36 = base.AtomicRmwCmpxchg32(m, v20, int32(92), v29, v29+int32(1))
	if v36 == v29 {
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v49 = int32(0)
	goto L4
L15:
	;
	if base.Ui32(v36) < base.Ui32(int32(1073741824)) {
		v29 = v36
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v49 = v20
	goto L4
L18:
	;
	goto L19
L19:
	;
	v44 = F__ZN11fil_space_t16prepare_acquiredEv(m, v20)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	if v44 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v46 = v20
	goto L23
L22:
	;
	v46 = int32(0)
	goto L23
L23:
	;
	v49 = v46
	goto L4
L24:
	;
	return int32(0)
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11fil_space_t4dropEjP13pfs_os_file_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int64
	_ = v108
	var v112 int64
	_ = v112
	var v116 int64
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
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
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v328 int32
	_ = v328
	var v329 int64
	_ = v329
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v370 int64
	_ = v370
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v430 int64
	_ = v430
	var v434 int64
	_ = v434
	var v438 int64
	_ = v438
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v549 int32
	_ = v549
	var v558 int64
	_ = v558
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(752)
	m.G0 = v11
	switch l0 + int32(2) {
	case 0, 2:
		goto L2
	default:
		goto L1
	}
L1:
	;
	v23 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
	v28 = base.I32_rem_u_s(l0, v27)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v28<<(uint(int32(2))%32))), 0, 4)))
	if v32 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8879354), int32(8704066), int32(1613))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L5:
	;
	m.G0 = v11 + int32(752)
	return v622
L6:
	;
	v57 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v35, int32(92), 4)))))
	if base.Ui32(int32(1073741824)) <= base.Ui32(v57) {
		goto L15
	} else {
		goto L16
	}
L7:
	;
	v35 = v32
	goto L10
L8:
	;
	goto L9
L9:
	;
	v55 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v622 = v3
	goto L5
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(32))), 0, 4)))
	if v43 == l0 {
		goto L6
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4)))
	if v45 != 0 {
		v35 = v45
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v617 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v622 = int32(0)
	goto L5
L15:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
	v64 = base.I32_rem_u_s(l0, v63)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v64<<(uint(int32(2))%32))), 0, 4)))
	if v68 == int32(0) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v158 = base.AtomicRmwAdd32(m, v35, int32(92), int32(-2147483647))
	v160 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 132, 4)))
	if v161 != 0 {
		goto L40
	} else {
		goto L41
	}
L18:
	;
	v73 = v68
	v74 = v3
	goto L19
L19:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(32))), 0, 4)))
	if l0 != v81 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L14
L21:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4)))
	if v83 != 0 {
		v73 = v83
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v85 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	if v74&int32(511) == int32(128) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L14
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = l0
	F__Z17sql_print_warningPKcz(m, int32(8673687), v11+int32(16))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L3
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = int64(20000000)
	v104 = m.G0
	v106 = v104 - int32(16)
	m.G0 = v106
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(32))), 0, 8)))
	if v108 <= int64(0) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L27
L29:
	;
	v144 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
	v151 = base.I32_rem_u_s(l0, v150)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v151<<(uint(int32(2))%32))), 0, 4)))
	if v155 != 0 {
		v73 = v155
		v74 = v74 + int32(1)
		goto L19
	} else {
		goto L39
	}
L30:
	;
	m.G0 = v106 + int32(16)
	goto L29
L31:
	;
	v112 = base.I64_div_u_s(v108, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v112
	v116 = v112*int64(3294967296) + v108
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4))) = uint32(v116)
	v118 = m.G1
	goto L32
L32:
	;
	v124 = F_clock_nanosleep(m, v106)
	mBase = m.M
	if v124 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L30
L34:
	;
	v125 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v124
	v129 = int32(-1)
	goto L36
L35:
	;
	v129 = int32(0)
	goto L36
L36:
	;
	if v129 != int32(-1) {
		goto L30
	} else {
		goto L37
	}
L37:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v132 == int32(27) {
		goto L32
	} else {
		goto L38
	}
L38:
	;
	goto L33
L39:
	;
	goto L20
L40:
	;
	F__Z32fil_space_crypt_close_tablespacePK11fil_space_t(m, v35)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L3
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 138, 1))))
	if v164 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L42
L44:
	;
	v381 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v384 = base.AtomicRmwAdd32(m, v35, int32(92), int32(1073741823))
	if v384&int32(268435455) == int32(1) {
		goto L94
	} else {
		goto L95
	}
L45:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(l0) < base.Ui32(v168) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = int64(0)
	v353 = F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m, v346, v11+int32(32), int32(3), int32(0))
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L3
	} else {
		goto L87
	}
L48:
	;
	goto L52
L49:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if base.Ui32(v171+v168) <= base.Ui32(l0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
	F__Z19os_file_delete_funcPKc(m, v175)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L3
	} else {
		goto L51
	}
L51:
	;
	goto L44
L52:
	;
	goto L55
L53:
	;
	F__ZN5mtr_tD2Ev(m, v179)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L3
	} else {
		goto L86
	}
L54:
	;
	v328 = int32(m.ExcTag)
	v329 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	F__ZN5mtr_tD2Ev(m, v179)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L3
	} else {
		goto L85
	}
L55:
	;
	v179 = v11 + int32(32)
	v180 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 688, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 160, 4))) = v180
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 12, 4))) = v180
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 20, 4))) = v11 + int32(64)
	v195 = v11 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 176, 4))) = v195
	v198 = v11 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 168, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 164, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 172, 4))) = v195
	goto L58
L56:
	;
	v202 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 688, 4))) = v202
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 160, 4))) = v202
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 2))) = uint16(v202)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v202
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 4))) = v202
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 712, 4))) = v202
	v219 = v11 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 176, 4))) = v219
	v222 = v11 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 168, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 164, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 172, 4))) = v219
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 6, 1))))
	v228 = v226 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 6, 1))) = uint8(v228)
	goto L59
L58:
	;
	goto L56
L59:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	v234 = F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_(m, v179, int32(144), l0, v232, int32(0))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L54
	} else {
		goto L60
	}
L60:
	;
	v237 = F__ZN5mtr_t11commit_fileER11fil_space_tPKc(m, v179, v35, int32(0))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L54
	} else {
		goto L61
	}
L61:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 195, 1))))
	if v239&int32(8) != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(32))), 0, 4)))
	switch v246 + int32(2) {
	case 0:
		goto L67
	default:
		goto L66
	case 2:
		v294 = int32(13)
		v300 = int32(8571903)
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4)))
	F__Z19os_file_delete_funcPKc(m, v317)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L54
	} else {
		goto L84
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v300
	F__ZN14RemoteDatafile16delete_link_fileEN3st_4spanIKcEE(m, v11+int32(24))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L54
	} else {
		goto L83
	}
L66:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(v253-int32(1)) < base.Ui32(v246) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v294 = int32(16)
	v300 = int32(8412101)
	goto L65
L68:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if base.Ui32(v246) < base.Ui32(v259+v253) {
		v294 = int32(0)
		v300 = int32(0)
		goto L65
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	v265 = int32(47)
	v266 = F___strchrnul(m, v264, v265)
	mBase = m.M
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	if v268 == v265 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L70
L72:
	;
	v273 = v264
	v278 = v272
	goto L76
L73:
	;
	v272 = v266
	goto L75
L74:
	;
	v272 = int32(0)
	goto L75
L75:
	;
	goto L72
L76:
	;
	v282 = v278 + int32(1)
	v283 = int32(47)
	v284 = F___strchrnul(m, v282, v283)
	mBase = m.M
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	if v286 == v283 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v291 = F_strlen(m, v273)
	mBase = m.M
	v294 = v291 - int32(4)
	v300 = v273
	goto L65
L78:
	;
	if v290 != 0 {
		v273 = v282
		v278 = v290
		goto L76
	} else {
		goto L82
	}
L79:
	;
	v290 = v284
	goto L81
L80:
	;
	v290 = int32(0)
	goto L81
L81:
	;
	goto L78
L82:
	;
	goto L77
L83:
	;
	goto L64
L84:
	;
	goto L53
L85:
	;
	{
		m.ExcTag = uint32(v328)
		m.ExcVals[0] = uint64(v329)
		m.ExcPending = 1
	}
	goto L3
L86:
	;
	goto L47
L87:
	;
	if v353 == int32(0) {
		goto L44
	} else {
		goto L88
	}
L88:
	;
	v358 = F__Z29os_file_delete_if_exists_funcPKcPb(m, v353, int32(0))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L3
	} else {
		goto L89
	}
L89:
	;
	if v353 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L44
L91:
	;
	F_dlfree(m, v353)
	mBase = m.M
	goto L90
L92:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v363 == int32(0) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v367 = F_malloc_usable_size(m, v353)
	mBase = m.M
	v370 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v367))
	goto L91
L94:
	;
	v482 = F__ZN12fil_system_t6detachEP11fil_space_tb(m, v35, int32(1))
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L3
	} else {
		goto L114
	}
L95:
	;
	v390 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v35, int32(92), 4)))))
	v392 = v390 & int32(268435455)
	if v392 == int32(0) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v396 = int32(0)
	v399 = v392
	goto L97
L97:
	;
	v405 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	if v396&int32(511) == int32(128) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L94
L99:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v399
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v411
	F__Z17sql_print_warningPKcz(m, int32(8473722), v11)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L3
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = int64(20000000)
	v426 = m.G0
	v428 = v426 - int32(16)
	m.G0 = v428
	v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(32))), 0, 8)))
	if v430 <= int64(0) {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L101
L103:
	;
	v466 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v470 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v35, int32(92), 4)))))
	v472 = v470 & int32(268435455)
	if v472 != 0 {
		v396 = v396 + int32(1)
		v399 = v472
		goto L97
	} else {
		goto L113
	}
L104:
	;
	m.G0 = v428 + int32(16)
	goto L103
L105:
	;
	v434 = base.I64_div_u_s(v430, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 8))) = v434
	v438 = v434*int64(3294967296) + v430
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 8, 4))) = uint32(v438)
	v440 = m.G1
	goto L106
L106:
	;
	v446 = F_clock_nanosleep(m, v428)
	mBase = m.M
	if v446 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	goto L104
L108:
	;
	v447 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4))) = v446
	v451 = int32(-1)
	goto L110
L109:
	;
	v451 = int32(0)
	goto L110
L110:
	;
	if v451 != int32(-1) {
		goto L104
	} else {
		goto L111
	}
L111:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	if v454 == int32(27) {
		goto L106
	} else {
		goto L112
	}
L112:
	;
	goto L107
L113:
	;
	goto L98
L114:
	;
	v485 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L115
L115:
	;
	v486 = int32(27744040)
	v489 = F___pthread_rwlock_trywrlock(m, v486)
	mBase = m.M
	if v489 != int32(10) {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	v558 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 8)))
	if v558 != int64(0) {
		goto L143
	} else {
		goto L144
	}
L118:
	;
	goto L116
L119:
	;
	goto L118
L120:
	;
	v494 = int32(-100)
	goto L121
L121:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v496 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v509 = F___pthread_rwlock_trywrlock(m, v486)
	mBase = m.M
	if v509 != int32(10) {
		goto L119
	} else {
		goto L129
	}
L123:
	;
	goto L122
L124:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v499 != 0 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v500 = base.AtomicFence(m)
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v501 == int32(0) {
		goto L123
	} else {
		goto L126
	}
L126:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v504 != 0 {
		goto L123
	} else {
		goto L127
	}
L127:
	;
	v505 = base.AtomicFence(m)
	v507 = v494 + int32(2)
	if v507 != 0 {
		v494 = v507
		goto L121
	} else {
		goto L128
	}
L128:
	;
	goto L123
L129:
	;
	goto L130
L130:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v515 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	goto L119
L132:
	;
	v549 = F___pthread_rwlock_trywrlock(m, v486)
	mBase = m.M
	if v549 == int32(10) {
		goto L130
	} else {
		goto L142
	}
L133:
	;
	goto L134
L134:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v525 = base.AtomicRmwCmpxchg32(m, v486, int32(4), v521, v521+int32(1))
	if v521 != v525 {
		goto L134
	} else {
		goto L136
	}
L135:
	;
	v528 = v515 | int32(-2147483648)
	v530 = base.AtomicRmwCmpxchg32(m, v486, int32(0), v515, v528)
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v532 = F___timedwait(m, v486, v528)
	mBase = m.M
	goto L137
L136:
	;
	goto L135
L137:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v540 = base.AtomicRmwCmpxchg32(m, v486, int32(4), v536, v536-int32(1))
	if v536 != v540 {
		goto L137
	} else {
		goto L139
	}
L138:
	;
	if v532 == int32(0) {
		goto L132
	} else {
		goto L140
	}
L139:
	;
	goto L138
L140:
	;
	if v532 != int32(27) {
		goto L119
	} else {
		goto L141
	}
L141:
	;
	goto L132
L142:
	;
	goto L131
L143:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 8))) = int64(0)
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4))) = v564
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 4, 4))) = v563
	goto L145
L144:
	;
	goto L145
L145:
	;
	goto L146
L146:
	;
	v569 = int32(27744040)
	goto L150
L147:
	;
	if l1 != 0 {
		goto L163
	} else {
		goto L164
	}
L149:
	;
	goto L147
L150:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v581 = int32(1)
	v585 = v580 & int32(2147483647)
	if v585 != v581 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	if v592 != 0 {
		goto L159
	} else {
		goto L160
	}
L152:
	;
	v588 = v580 - v581
	goto L154
L153:
	;
	v588 = int32(0)
	goto L154
L154:
	;
	if v585 != int32(2147483647) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v592 = v588
	goto L157
L156:
	;
	v592 = int32(0)
	goto L157
L157:
	;
	v594 = base.AtomicRmwCmpxchg32(m, v569, int32(0), v580, v592)
	if v594 != v580 {
		goto L150
	} else {
		goto L158
	}
L158:
	;
	goto L151
L159:
	;
	goto L149
L160:
	;
	v596 = int32(0)
	if base.B2i32(v579 == v596)&base.B2i32(v596 <= v580) != 0 {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	F___wasilibc_futex_wake_wasix(m, v569, v585)
	mBase = m.M
	goto L159
L162:
	;
	v622 = v35
	goto L5
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v482
	goto L162
L164:
	;
	goto L165
L165:
	;
	v606 = F__Z18os_file_close_funci(m, v482)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L3
	} else {
		goto L166
	}
L166:
	;
	goto L162
}
func F__ZN11fil_space_t5closeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	if v5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v9 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v12 = l0 + int32(52)
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v14 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L5:
	;
	v18 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L1
L6:
	;
	goto L7
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v19 != int32(-1) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L4
L9:
	;
	F__ZN10fil_node_t26prepare_to_close_or_detachEv(m, v14)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v12 = v14 + int32(32)
	goto L3
L12:
	;
	return
L13:
	;
	goto L15
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(-1)
	goto L11
L15:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v25 = F__Z18os_file_close_funci(m, v24)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L12
	} else {
		goto L21
	}
L18:
	;
	if v25 != 0 {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8454260), int32(8704066), int32(480))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L8
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11fil_space_t8get_sizeEv(m *base.Module, l0 int32) int32 {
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
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v4 != 0 {
		v22 = v4
		return v22
	} else {
		v5 = m.G0
		v6 = int32(18739396)
		v7 = F___pthread_mutex_lock(m, v6)
		mBase = m.M
		F__ZN11fil_space_t10read_page0EPKhb(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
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
			v10 = F___pthread_mutex_unlock(m, v6)
			mBase = m.M
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			v22 = v19
			return v22
		}
	}
}
