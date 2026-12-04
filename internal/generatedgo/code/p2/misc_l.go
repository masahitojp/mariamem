package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"math"
	"unsafe"
)

func F___lock(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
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
	var v152 int32
	_ = v152
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	v6 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18772161, 0, 1))))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v9 = int32(0)
	v12 = base.AtomicRmwCmpxchg32(m, l0, v9, v9, int32(-2147483647))
	if v6 < v9 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v18 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18772161, 0, 1))) = uint8(v18)
	goto L5
L4:
	;
	goto L5
L5:
	;
	if v12 == v9 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if v12 < int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v24 = v12 + int32(2147483647)
	goto L9
L8:
	;
	v24 = v12
	goto L9
L9:
	;
	v28 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v24, v24-int32(2147483647))
	if v28 == v24 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if v28 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v34 = v28 + int32(2147483647)
	goto L13
L12:
	;
	v34 = v28
	goto L13
L13:
	;
	v38 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v34, v34-int32(2147483647))
	if v38 == v34 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	if v38 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v44 = v38 + int32(2147483647)
	goto L17
L16:
	;
	v44 = v38
	goto L17
L17:
	;
	v48 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v44, v44-int32(2147483647))
	if v48 == v44 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if v48 < int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v54 = v48 + int32(2147483647)
	goto L21
L20:
	;
	v54 = v48
	goto L21
L21:
	;
	v58 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v54, v54-int32(2147483647))
	if v58 == v54 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	if v58 < int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v64 = v58 + int32(2147483647)
	goto L25
L24:
	;
	v64 = v58
	goto L25
L25:
	;
	v68 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v64, v64-int32(2147483647))
	if v68 == v64 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	if v68 < int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v74 = v68 + int32(2147483647)
	goto L29
L28:
	;
	v74 = v68
	goto L29
L29:
	;
	v78 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v74, v74-int32(2147483647))
	if v78 == v74 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	if v78 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v84 = v78 + int32(2147483647)
	goto L33
L32:
	;
	v84 = v78
	goto L33
L33:
	;
	v88 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v84, v84-int32(2147483647))
	if v88 == v84 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	if v88 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v94 = v88 + int32(2147483647)
	goto L37
L36:
	;
	v94 = v88
	goto L37
L37:
	;
	v98 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v94, v94-int32(2147483647))
	if v98 == v94 {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	if v98 < int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v104 = v98 + int32(2147483647)
	goto L41
L40:
	;
	v104 = v98
	goto L41
L41:
	;
	v108 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v104, v104-int32(2147483647))
	if v108 == v104 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	if v108 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v114 = v108 + int32(2147483647)
	goto L45
L44:
	;
	v114 = v108
	goto L45
L45:
	;
	v118 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v114, v114-int32(2147483647))
	if v118 == v114 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	goto L47
L47:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v126 = v124 + int32(1)
	v128 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v124, v126)
	if v124 != v128 {
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v132 = v126
	goto L50
L49:
	;
	goto L48
L50:
	;
	if int32(0) <= v132 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L1
L52:
	;
	v201 = v132
	goto L54
L53:
	;
	v142 = int32(-100)
	goto L59
L54:
	;
	v205 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v201, v201|int32(-2147483648))
	if v201 != v205 {
		v132 = v205
		goto L50
	} else {
		goto L86
	}
L55:
	;
	v201 = v132 + int32(2147483647)
	goto L54
L56:
	;
	goto L55
L57:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v132 == v171 {
		goto L76
	} else {
		goto L77
	}
L59:
	;
	goto L62
L60:
	;
	goto L72
L62:
	;
	goto L63
L63:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v144 != v132 {
		goto L56
	} else {
		goto L65
	}
L65:
	;
	v146 = base.AtomicFence(m)
	goto L67
L67:
	;
	goto L68
L68:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v148 != v132 {
		goto L56
	} else {
		goto L70
	}
L70:
	;
	v150 = base.AtomicFence(m)
	v152 = v142 + int32(2)
	if v152 != 0 {
		v142 = v152
		goto L59
	} else {
		goto L71
	}
L71:
	;
	goto L60
L72:
	;
	goto L57
L76:
	;
	goto L79
L77:
	;
	goto L78
L78:
	;
	goto L56
L79:
	;
	v178 = F___wasilibc_futex_wait_wasix(m, l0, v132, int64(-1))
	mBase = m.M
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v179 == v132 {
		goto L79
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	goto L80
L86:
	;
	goto L51
}
func F___lseek(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v13 = m.Wasi_snapshot_preview1.Fd_seek(m, l0, l1, l2&int32(255), v7+int32(8))
	mBase = m.M
	v15 = v13 & int32(65535)
	if v15 != 0 {
		v16 = m.G1
		if v15 == int32(76) {
			v20 = int32(70)
		} else {
			v20 = v15
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v20
		v24 = int64(-1)
	} else {
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
		v24 = v23
	}
	m.G0 = v7 + int32(16)
	return v24
}
func F_list_add(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	if l0 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v4 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = l1
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v8 = v6
		} else {
			v8 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l0
		return l1
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l0
		return l1
	}
}
func F_list_delete(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v7 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v6
		v9 = l0
	} else {
		v9 = v6
	}
	if v6 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v10
	} else {
	}
	return v9
}
func F_loadX509orX509REQFromPemBio(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v388 int32
	_ = v388
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v530 int32
	_ = v530
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v583 int32
	_ = v583
	var v590 int32
	_ = v590
	v6 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v6
	if l0 == v6 {
		v590 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 + int32(16)
	return v590
L2:
	;
	switch l4 {
	case 0, 10:
		goto L3
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		v590 = v6
		goto L1
	default:
		goto L4
	}
L3:
	;
	v29 = F_wolfSSL_BIO_get_len(m, l0)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if l4 != int32(44) {
		v590 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L3
L6:
	;
	return int32(0)
L7:
	;
	if v29 <= int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v35 = int32(2048)
	goto L10
L9:
	;
	v35 = v29
	goto L10
L10:
	;
	v36 = F_wolfSSL_Malloc(m, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	if v36 == int32(0) {
		v590 = v6
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if v35 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	base.MemoryFill(m, v36, int32(0), v35)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v44 = v18 + int32(12)
	switch l4 {
	case 0, 6, 17, 42:
		goto L33
	case 1, 13:
		goto L27
	default:
		v142 = int32(-173)
		goto L18
	case 3:
		goto L31
	case 5:
		goto L32
	case 7, 12:
		goto L29
	case 14, 16:
		goto L25
	case 15:
		goto L24
	case 18, 19:
		goto L26
	case 22, 25:
		goto L23
	case 23:
		goto L22
	case 26:
		goto L30
	case 41:
		goto L28
	case 44:
		goto L21
	}
L16:
	;
	F_wolfSSL_Free(m, v574)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L6
	} else {
		goto L254
	}
L17:
	;
	if v142 != 0 {
		v573 = v6
		v574 = v36
		goto L16
	} else {
		goto L86
	}
L18:
	;
	goto L17
L19:
	;
	v142 = v141
	goto L18
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v139
	v141 = v138
	goto L19
L21:
	;
	goto L83
L22:
	;
	goto L79
L23:
	;
	goto L75
L24:
	;
	goto L71
L25:
	;
	goto L67
L26:
	;
	goto L63
L27:
	;
	goto L59
L28:
	;
	goto L55
L29:
	;
	goto L51
L30:
	;
	goto L47
L31:
	;
	goto L43
L32:
	;
	goto L39
L33:
	;
	goto L35
L35:
	;
	goto L36
L36:
	;
	v49 = int32(0)
	if v44 == v49 {
		v141 = v49
		goto L19
	} else {
		goto L37
	}
L37:
	;
	v138 = v49
	v139 = int32(15940896)
	goto L20
L39:
	;
	goto L40
L40:
	;
	v56 = int32(0)
	if v44 == v56 {
		v141 = v56
		goto L19
	} else {
		goto L41
	}
L41:
	;
	v138 = v56
	v139 = int32(15940960)
	goto L20
L43:
	;
	goto L44
L44:
	;
	v63 = int32(0)
	if v44 == v63 {
		v141 = v63
		goto L19
	} else {
		goto L45
	}
L45:
	;
	v138 = v63
	v139 = int32(15941024)
	goto L20
L47:
	;
	goto L48
L48:
	;
	v70 = int32(0)
	if v44 == v70 {
		v141 = v70
		goto L19
	} else {
		goto L49
	}
L49:
	;
	v138 = v70
	v139 = int32(15941104)
	goto L20
L51:
	;
	goto L52
L52:
	;
	v77 = int32(0)
	if v44 == v77 {
		v141 = v77
		goto L19
	} else {
		goto L53
	}
L53:
	;
	v138 = v77
	v139 = int32(15941184)
	goto L20
L55:
	;
	goto L56
L56:
	;
	v84 = int32(0)
	if v44 == v84 {
		v141 = v84
		goto L19
	} else {
		goto L57
	}
L57:
	;
	v138 = v84
	v139 = int32(15941248)
	goto L20
L59:
	;
	goto L60
L60:
	;
	v91 = int32(0)
	if v44 == v91 {
		v141 = v91
		goto L19
	} else {
		goto L61
	}
L61:
	;
	v138 = v91
	v139 = int32(15941312)
	goto L20
L63:
	;
	goto L64
L64:
	;
	v98 = int32(0)
	if v44 == v98 {
		v141 = v98
		goto L19
	} else {
		goto L65
	}
L65:
	;
	v138 = v98
	v139 = int32(15941392)
	goto L20
L67:
	;
	goto L68
L68:
	;
	v105 = int32(0)
	if v44 == v105 {
		v141 = v105
		goto L19
	} else {
		goto L69
	}
L69:
	;
	v138 = v105
	v139 = int32(15941456)
	goto L20
L71:
	;
	goto L72
L72:
	;
	v112 = int32(0)
	if v44 == v112 {
		v141 = v112
		goto L19
	} else {
		goto L73
	}
L73:
	;
	v138 = v112
	v139 = int32(15941520)
	goto L20
L75:
	;
	goto L76
L76:
	;
	v119 = int32(0)
	if v44 == v119 {
		v141 = v119
		goto L19
	} else {
		goto L77
	}
L77:
	;
	v138 = v119
	v139 = int32(15941584)
	goto L20
L79:
	;
	goto L80
L80:
	;
	v126 = int32(0)
	if v44 == v126 {
		v141 = v126
		goto L19
	} else {
		goto L81
	}
L81:
	;
	v138 = v126
	v139 = int32(15941664)
	goto L20
L83:
	;
	goto L84
L84:
	;
	v133 = int32(0)
	if v44 == v133 {
		v141 = v133
		goto L19
	} else {
		goto L85
	}
L85:
	;
	v138 = v133
	v139 = int32(15941760)
	goto L20
L86:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v144 = F_strlen(m, v143)
	mBase = m.M
	if l4 != int32(44) {
		v254 = v6
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v256 = F_wolfSSL_BIO_read(m, l0, v36, int32(1))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L6
	} else {
		goto L161
	}
L88:
	;
	v150 = v18 + int32(8)
	switch int32(0) {
	case 0, 6, 17, 42:
		goto L105
	case 1, 13:
		goto L99
	default:
		goto L90
	case 3:
		goto L103
	case 5:
		goto L104
	case 7, 12:
		goto L101
	case 14, 16:
		goto L97
	case 15:
		goto L96
	case 18, 19:
		goto L98
	case 22, 25:
		goto L95
	case 23:
		goto L94
	case 26:
		goto L102
	case 41:
		goto L100
	case 44:
		goto L93
	}
L89:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v249 == int32(0) {
		v254 = v6
		goto L87
	} else {
		goto L158
	}
L90:
	;
	goto L89
L91:
	;
	goto L90
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = v245
	goto L91
L93:
	;
	goto L155
L94:
	;
	goto L151
L95:
	;
	goto L147
L96:
	;
	goto L143
L97:
	;
	goto L139
L98:
	;
	goto L135
L99:
	;
	goto L131
L100:
	;
	goto L127
L101:
	;
	goto L123
L102:
	;
	goto L119
L103:
	;
	goto L115
L104:
	;
	goto L111
L105:
	;
	goto L107
L107:
	;
	goto L108
L108:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L109
	}
L109:
	;
	v245 = int32(15940896)
	goto L92
L111:
	;
	goto L112
L112:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L113
	}
L113:
	;
	v245 = int32(15940960)
	goto L92
L115:
	;
	goto L116
L116:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L117
	}
L117:
	;
	v245 = int32(15941024)
	goto L92
L119:
	;
	goto L120
L120:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L121
	}
L121:
	;
	v245 = int32(15941104)
	goto L92
L123:
	;
	goto L124
L124:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L125
	}
L125:
	;
	v245 = int32(15941184)
	goto L92
L127:
	;
	goto L128
L128:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L129
	}
L129:
	;
	v245 = int32(15941248)
	goto L92
L131:
	;
	goto L132
L132:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L133
	}
L133:
	;
	v245 = int32(15941312)
	goto L92
L135:
	;
	goto L136
L136:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L137
	}
L137:
	;
	v245 = int32(15941392)
	goto L92
L139:
	;
	goto L140
L140:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L141
	}
L141:
	;
	v245 = int32(15941456)
	goto L92
L143:
	;
	goto L144
L144:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L145
	}
L145:
	;
	v245 = int32(15941520)
	goto L92
L147:
	;
	goto L148
L148:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L149
	}
L149:
	;
	v245 = int32(15941584)
	goto L92
L151:
	;
	goto L152
L152:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L153
	}
L153:
	;
	v245 = int32(15941664)
	goto L92
L155:
	;
	goto L156
L156:
	;
	if v150 == int32(0) {
		goto L91
	} else {
		goto L157
	}
L157:
	;
	v245 = int32(15941760)
	goto L92
L158:
	;
	v252 = F_strlen(m, v249)
	mBase = m.M
	v254 = v252
	goto L87
L159:
	;
	if v543 <= v548 {
		goto L246
	} else {
		goto L247
	}
L160:
	;
	if v519|v520 != 0 {
		v543 = v519
		v545 = v521
		v548 = v524
		goto L159
	} else {
		goto L244
	}
L161:
	;
	if v256 != int32(1) {
		v519 = v6
		v520 = v256
		v521 = v36
		v524 = v35
		goto L160
	} else {
		goto L162
	}
L162:
	;
	if v29 <= int32(0) {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	if v489 <= v484 {
		v543 = v484
		v545 = v486
		v548 = v489
		goto L159
	} else {
		goto L238
	}
L164:
	;
	v262 = int32(0)
	v275 = v36
	v276 = int32(1)
	v278 = int32(2048)
	goto L167
L165:
	;
	goto L166
L166:
	;
	v378 = int32(1)
	if v29 == v378 {
		v543 = v378
		v545 = v36
		v548 = v35
		goto L159
	} else {
		goto L205
	}
L167:
	;
	if base.Ui32(v276) < base.Ui32(v278) {
		goto L170
	} else {
		goto L171
	}
L168:
	;
	v519 = v369 - int32(1)
	v520 = v372
	v521 = v294
	v524 = v295
	goto L160
L169:
	;
	v297 = v276 - int32(1)
	if v144 <= v297 {
		goto L178
	} else {
		goto L179
	}
L170:
	;
	v294 = v275
	v295 = v278
	goto L169
L171:
	;
	goto L172
L172:
	;
	v284 = int32(0)
	if base.Ui32(int32(16384)) < base.Ui32(v278) {
		v573 = v284
		v574 = v275
		goto L16
	} else {
		goto L173
	}
L173:
	;
	v288 = v278 << (uint(int32(1)) % 32)
	v289 = F_wolfSSL_Realloc(m, v275, v288)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L6
	} else {
		goto L174
	}
L174:
	;
	if v289 == int32(0) {
		v573 = v284
		v574 = v275
		goto L16
	} else {
		goto L175
	}
L175:
	;
	v294 = v289
	v295 = v288
	goto L169
L176:
	;
	v368 = int32(1)
	v369 = v276 + v368
	v372 = F_wolfSSL_BIO_read(m, l0, v276+v294, v368)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L6
	} else {
		goto L203
	}
L177:
	;
	v484 = v276
	v486 = v294
	v489 = v295
	v494 = v276 - int32(1)
	goto L163
L178:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v302 = int32(0)
	if v144 == v302 {
		v326 = v302
		goto L182
	} else {
		goto L183
	}
L179:
	;
	goto L180
L180:
	;
	if v297 < v254 {
		goto L176
	} else {
		goto L191
	}
L181:
	;
	if v326 == int32(0) {
		goto L177
	} else {
		goto L190
	}
L182:
	;
	goto L181
L183:
	;
	v307 = v294 + (v262 - v144) + v276
	v308 = v301
	v309 = v144
	goto L184
L184:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))))
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))))
	if v313 == v314 {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	v326 = v313 - v314
	goto L182
L186:
	;
	v316 = int32(1)
	v321 = v309 - v316
	if v321 != 0 {
		v307 = v307 + v316
		v308 = v308 + v316
		v309 = v321
		goto L184
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	goto L185
L189:
	;
	v326 = v302
	goto L182
L190:
	;
	goto L180
L191:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v332 == int32(0) {
		goto L176
	} else {
		goto L192
	}
L192:
	;
	v337 = int32(0)
	if v254 == v337 {
		v361 = v337
		goto L194
	} else {
		goto L195
	}
L193:
	;
	if v361 != 0 {
		goto L176
	} else {
		goto L202
	}
L194:
	;
	goto L193
L195:
	;
	v342 = v294 + (v262 - v254) + v276
	v343 = v332
	v344 = v254
	goto L196
L196:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))))
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	if v348 == v349 {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	v361 = v348 - v349
	goto L194
L198:
	;
	v351 = int32(1)
	v356 = v344 - v351
	if v356 != 0 {
		v342 = v342 + v351
		v343 = v343 + v351
		v344 = v356
		goto L196
	} else {
		goto L201
	}
L199:
	;
	goto L200
L200:
	;
	goto L197
L201:
	;
	v361 = v337
	goto L194
L202:
	;
	goto L177
L203:
	;
	if v372 == int32(1) {
		v275 = v294
		v276 = v369
		v278 = v295
		goto L167
	} else {
		goto L204
	}
L204:
	;
	goto L168
L205:
	;
	v388 = v378
	goto L206
L206:
	;
	v399 = v388 - int32(1)
	if v144 <= v399 {
		goto L209
	} else {
		goto L210
	}
L207:
	;
	v484 = v388
	v486 = v36
	v489 = v35
	v494 = v388 - int32(1)
	goto L163
L208:
	;
	goto L207
L209:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v403 = int32(0)
	if v144 == v403 {
		v427 = v403
		goto L213
	} else {
		goto L214
	}
L210:
	;
	goto L211
L211:
	;
	if v399 < v254 {
		goto L222
	} else {
		goto L223
	}
L212:
	;
	if v427 == int32(0) {
		goto L208
	} else {
		goto L221
	}
L213:
	;
	goto L212
L214:
	;
	v408 = v388 + (v36 - v144)
	v409 = v402
	v410 = v144
	goto L215
L215:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))))
	if v414 == v415 {
		goto L217
	} else {
		goto L218
	}
L216:
	;
	v427 = v414 - v415
	goto L213
L217:
	;
	v417 = int32(1)
	v422 = v410 - v417
	if v422 != 0 {
		v408 = v408 + v417
		v409 = v409 + v417
		v410 = v422
		goto L215
	} else {
		goto L220
	}
L218:
	;
	goto L219
L219:
	;
	goto L216
L220:
	;
	v427 = v403
	goto L213
L221:
	;
	goto L211
L222:
	;
	v469 = F_wolfSSL_BIO_read(m, l0, v388+v36, int32(1))
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L6
	} else {
		goto L235
	}
L223:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v433 == int32(0) {
		goto L222
	} else {
		goto L224
	}
L224:
	;
	v437 = int32(0)
	if v254 == v437 {
		v461 = v437
		goto L226
	} else {
		goto L227
	}
L225:
	;
	if v461 == int32(0) {
		goto L208
	} else {
		goto L234
	}
L226:
	;
	goto L225
L227:
	;
	v442 = v388 + (v36 - v254)
	v443 = v433
	v444 = v254
	goto L228
L228:
	;
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 1))))
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))))
	if v448 == v449 {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	v461 = v448 - v449
	goto L226
L230:
	;
	v451 = int32(1)
	v456 = v444 - v451
	if v456 != 0 {
		v442 = v442 + v451
		v443 = v443 + v451
		v444 = v456
		goto L228
	} else {
		goto L233
	}
L231:
	;
	goto L232
L232:
	;
	goto L229
L233:
	;
	v461 = v437
	goto L226
L234:
	;
	goto L222
L235:
	;
	if v469 != int32(1) {
		v519 = v388
		v520 = v469
		v521 = v36
		v524 = v35
		goto L160
	} else {
		goto L236
	}
L236:
	;
	v474 = v388 + int32(1)
	if v474 != v29 {
		v388 = v474
		goto L206
	} else {
		goto L237
	}
L237:
	;
	v543 = v474
	v545 = v36
	v548 = v35
	goto L159
L238:
	;
	v496 = v484 + v486
	v498 = F_wolfSSL_BIO_read(m, l0, v496, int32(1))
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L6
	} else {
		goto L239
	}
L239:
	;
	if v498 != int32(1) {
		v543 = v484
		v545 = v486
		v548 = v489
		goto L159
	} else {
		goto L240
	}
L240:
	;
	v503 = v494 + int32(2)
	if v489 <= v503 {
		v543 = v503
		v545 = v486
		v548 = v489
		goto L159
	} else {
		goto L241
	}
L241:
	;
	v505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 1))))
	if v505 != int32(13) {
		v543 = v503
		v545 = v486
		v548 = v489
		goto L159
	} else {
		goto L242
	}
L242:
	;
	v510 = F_wolfSSL_BIO_read(m, l0, v503+v486, int32(1))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L6
	} else {
		goto L243
	}
L243:
	;
	v543 = v494 + int32(3)
	v545 = v486
	v548 = v489
	goto L159
L244:
	;
	v530 = int32(0)
	F_WOLFSSL_ERROR_LINE(m, int32(-162), int32(8544111), int32(13242), int32(8707391), v530)
	mBase = m.M
	v537 = m.ExcPending
	if v537 != 0 {
		goto L6
	} else {
		goto L245
	}
L245:
	;
	v543 = v530
	v545 = v521
	v548 = v524
	goto L159
L246:
	;
	v556 = int32(44)
	if l4 == v556 {
		goto L249
	} else {
		goto L250
	}
L247:
	;
	v563 = int32(0)
	goto L248
L248:
	;
	if l1 == int32(0) {
		v573 = v563
		v574 = v545
		goto L16
	} else {
		goto L253
	}
L249:
	;
	v560 = v556
	goto L251
L250:
	;
	v560 = int32(0)
	goto L251
L251:
	;
	v561 = F_loadX509orX509REQFromBuffer(m, v545, v543, int32(1), v560, l2, l3)
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L6
	} else {
		goto L252
	}
L252:
	;
	v563 = v561
	goto L248
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v563
	v573 = v563
	v574 = v545
	goto L16
L254:
	;
	v590 = v573
	goto L1
}
func F_log2(m *base.Module, l0 float64) float64 {
	mBase := m.M
	_ = mBase
	var v12 int64
	_ = v12
	var v18 float64
	_ = v18
	var v20 float64
	_ = v20
	var v24 float64
	_ = v24
	var v25 float64
	_ = v25
	var v26 float64
	_ = v26
	var v28 float64
	_ = v28
	var v31 float64
	_ = v31
	var v33 float64
	_ = v33
	var v34 float64
	_ = v34
	var v35 float64
	_ = v35
	var v37 float64
	_ = v37
	var v40 float64
	_ = v40
	var v44 float64
	_ = v44
	var v47 float64
	_ = v47
	var v52 float64
	_ = v52
	var v55 float64
	_ = v55
	var v59 float64
	_ = v59
	var v62 float64
	_ = v62
	var v70 float64
	_ = v70
	var v81 int32
	_ = v81
	var v92 int32
	_ = v92
	var v101 float64
	_ = v101
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v118 int32
	_ = v118
	var v119 float64
	_ = v119
	var v124 float64
	_ = v124
	var v126 float64
	_ = v126
	var v127 float64
	_ = v127
	var v132 float64
	_ = v132
	var v134 float64
	_ = v134
	var v136 float64
	_ = v136
	var v140 float64
	_ = v140
	var v141 float64
	_ = v141
	var v142 float64
	_ = v142
	var v143 float64
	_ = v143
	var v146 float64
	_ = v146
	var v149 float64
	_ = v149
	var v153 float64
	_ = v153
	var v156 float64
	_ = v156
	var v160 float64
	_ = v160
	var v163 float64
	_ = v163
	var v171 float64
	_ = v171
	var v179 float64
	_ = v179
	v12 = base.I64_reinterpret_f64(l0)
	if base.Ui64(v12-int64(4606800540372828160)) <= base.Ui64(int64(581272283906047)) {
		v18 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068584, 0, 8)))
		v20 = base.F64_add(l0, float64(-1))
		v24 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v20) & int64(-4294967296))
		v25 = base.F64_mul(v18, v24)
		v26 = base.F64_mul(v20, v20)
		v28 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068656, 0, 8)))
		v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068648, 0, 8)))
		v33 = base.F64_mul(v26, base.F64_add(base.F64_mul(v20, v28), v31))
		v34 = base.F64_add(v25, v33)
		v35 = base.F64_mul(v26, v26)
		v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068720, 0, 8)))
		v40 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068712, 0, 8)))
		v44 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068704, 0, 8)))
		v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068696, 0, 8)))
		v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068688, 0, 8)))
		v55 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068680, 0, 8)))
		v59 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068672, 0, 8)))
		v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068664, 0, 8)))
		v70 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068592, 0, 8)))
		return base.F64_add(v34, base.F64_add(base.F64_mul(v35, base.F64_add(base.F64_mul(v35, base.F64_add(base.F64_mul(v26, base.F64_add(base.F64_mul(v20, v37), v40)), base.F64_add(base.F64_mul(v20, v44), v47))), base.F64_add(base.F64_mul(v26, base.F64_add(base.F64_mul(v20, v52), v55)), base.F64_add(base.F64_mul(v20, v59), v62)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(v20, v24), v18), base.F64_mul(v20, v70)), base.F64_add(v33, base.F64_sub(v25, v34)))))
	} else {
		v81 = base.I32_wrap_i64(int64(base.Ui64(v12) >> (uint(int64(48)) % 64)))
		if base.Ui32(v81-int32(32752)) <= base.Ui32(int32(-32737)) {
			if base.F64_eq(l0, float64(0)) != 0 {
				return math.Float64frombits(uint64(0xfff0000000000000))
			} else {
				if v12 == int64(9218868437227405312) {
					v179 = l0
					return v179
				} else {
					v92 = int32(32752)
					if base.B2i32(v81&v92 != v92)&base.B2i32(int64(0) <= v12) == int32(0) {
						v101 = base.F64_sub(l0, l0)
						return base.F64_div(v101, v101)
					} else {
						v109 = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - int64(234187180623265792)
						v111 = v109 - int64(4604367669032910848)
						v118 = base.I32_wrap_i64(int64(base.Ui64(v111)>>(uint(int64(46))%64))) & int32(63) << (uint(int32(4)) % 32)
						v119 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16068736, 8)))
						v124 = base.F64_add(v119, base.F64_convert_i32_s(base.I32_wrap_i64(v111>>(uint(int64(52))%64))))
						v126 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068584, 0, 8)))
						v127 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16068728, 8)))
						v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16069752, 8)))
						v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16069760, 8)))
						v136 = base.F64_mul(v127, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(v109-v111&int64(-4503599627370496)), v132), v134))
						v140 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v136) & int64(-4294967296))
						v141 = base.F64_mul(v126, v140)
						v142 = base.F64_add(v124, v141)
						v143 = base.F64_mul(v136, v136)
						v146 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068640, 0, 8)))
						v149 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068632, 0, 8)))
						v153 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068624, 0, 8)))
						v156 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068616, 0, 8)))
						v160 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068608, 0, 8)))
						v163 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068600, 0, 8)))
						v171 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068592, 0, 8)))
						v179 = base.F64_add(v142, base.F64_add(base.F64_mul(v143, base.F64_add(base.F64_mul(base.F64_mul(v143, v143), base.F64_add(base.F64_mul(v136, v146), v149)), base.F64_add(base.F64_mul(v143, base.F64_add(base.F64_mul(v136, v153), v156)), base.F64_add(base.F64_mul(v136, v160), v163)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(v136, v140), v126), base.F64_mul(v171, v136)), base.F64_add(v141, base.F64_sub(v124, v142)))))
						return v179
					}
				}
			}
		} else {
			v109 = v12
			v111 = v109 - int64(4604367669032910848)
			v118 = base.I32_wrap_i64(int64(base.Ui64(v111)>>(uint(int64(46))%64))) & int32(63) << (uint(int32(4)) % 32)
			v119 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16068736, 8)))
			v124 = base.F64_add(v119, base.F64_convert_i32_s(base.I32_wrap_i64(v111>>(uint(int64(52))%64))))
			v126 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068584, 0, 8)))
			v127 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16068728, 8)))
			v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16069752, 8)))
			v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16069760, 8)))
			v136 = base.F64_mul(v127, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(v109-v111&int64(-4503599627370496)), v132), v134))
			v140 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v136) & int64(-4294967296))
			v141 = base.F64_mul(v126, v140)
			v142 = base.F64_add(v124, v141)
			v143 = base.F64_mul(v136, v136)
			v146 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068640, 0, 8)))
			v149 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068632, 0, 8)))
			v153 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068624, 0, 8)))
			v156 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068616, 0, 8)))
			v160 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068608, 0, 8)))
			v163 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068600, 0, 8)))
			v171 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16068592, 0, 8)))
			v179 = base.F64_add(v142, base.F64_add(base.F64_mul(v143, base.F64_add(base.F64_mul(base.F64_mul(v143, v143), base.F64_add(base.F64_mul(v136, v146), v149)), base.F64_add(base.F64_mul(v143, base.F64_add(base.F64_mul(v136, v153), v156)), base.F64_add(base.F64_mul(v136, v160), v163)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(v136, v140), v126), base.F64_mul(v171, v136)), base.F64_add(v141, base.F64_sub(v124, v142)))))
			return v179
		}
	}
}
