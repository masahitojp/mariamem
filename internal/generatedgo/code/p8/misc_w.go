package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_WriteSEQ(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v4 = int32(0)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v6&int32(64) != 0 {
		v30 = v4
		v31 = v4
	} else {
		if l1 != 0 {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
			v11 = v9 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v11
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
			if v11 != 0 {
				v30 = v13
				v31 = v9
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v13 + int32(1)
				v26 = v13
				v30 = v26
				v31 = int32(-1)
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
			v19 = v17 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v19
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
			if v19 != 0 {
				v30 = v21
				v31 = v17
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v21 + int32(1)
				v26 = v21
				v30 = v26
				v31 = int32(-1)
			}
		}
	}
	v32 = int32(16)
	v35 = int32(-16711936)
	v37 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(base.Ui32((v31^base.I32_rotr(v31, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v31, v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(base.Ui32((v30^base.I32_rotr(v30, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v30, v37)
	return
}
func F___wasilibc_find_relpath_alloc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v221 int32
	_ = v221
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v342 int32
	_ = v342
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v407 int32
	_ = v407
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	v5 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(256)
	m.G0 = v21
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771912, 0, 1))))
	if v24 == v5 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v21 + int32(256)
	return v541
L2:
	;
	v221 = int32(-1)
	goto L69
L3:
	;
	v204 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = int32(48)
	v541 = int32(-1)
	goto L1
L4:
	;
	v28 = F_getcwd(m, v21, int32(256))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	switch v87 - int32(46) {
	case 0:
		goto L30
	case 1:
		v208 = l0
		goto L2
	default:
		v97 = l0
		goto L29
	}
L7:
	;
	return int32(0)
L8:
	;
	if v28 == int32(0) {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	v34 = F_strlen(m, v21)
	mBase = m.M
	v37 = F___wrap_malloc(m, v34+int32(1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v37 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v39 = F___stpcpy(m, v37, v21)
	mBase = m.M
	goto L14
L12:
	;
	goto L13
L13:
	;
	F___lock(m, int32(18771884))
	mBase = m.M
	v42 = int32(18126540)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126540, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126540, 0, 4))) = v37
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771908, 0, 1))))
	if v47 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L13
L15:
	;
	if v43 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v61 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771908, 0, 1))) = uint8(v61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771912, 0, 1))) = uint8(v61)
	v66 = int32(18771884)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771884, 0, 4)))
	if int32(0) <= v68 {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	goto L17
L19:
	;
	F_dlfree(m, v43)
	mBase = m.M
	goto L18
L20:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v51 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v55 = F_malloc_usable_size(m, v43)
	mBase = m.M
	v58 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v55))
	goto L19
L22:
	;
	goto L6
L23:
	;
	goto L22
L24:
	;
	goto L25
L25:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771884, 0, 4)))
	v77 = base.AtomicRmwCmpxchg32(m, v66, int32(0), v73, v73+int32(2147483647))
	if v73 != v77 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v73 == int32(-2147483647) {
		goto L23
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	F___wasilibc_futex_wake_wasix(m, v66, int32(1))
	mBase = m.M
	goto L23
L29:
	;
	F___lock(m, int32(18771884))
	mBase = m.M
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771916, 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126540, 0, 4)))
	v104 = F_strlen(m, v103)
	mBase = m.M
	v105 = F_strlen(m, v97)
	mBase = m.M
	v108 = int32(1)
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v104-v108)), 0, 1))))
	v112 = base.B2i32(v110 != int32(47))
	v115 = v104 + v105 + v112 + v108
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771920, 0, 4)))
	if base.Ui32(v117) < base.Ui32(v115) {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v92 == int32(47) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v95 = int32(2)
	goto L33
L32:
	;
	v95 = int32(0)
	goto L33
L33:
	;
	v97 = l0 + v95
	goto L29
L34:
	;
	v119 = F___wrap_realloc(m, v101, v115)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L7
	} else {
		goto L37
	}
L35:
	;
	v148 = v101
	v149 = v103
	goto L36
L36:
	;
	v150 = F___stpcpy(m, v148, v149)
	mBase = m.M
	goto L48
L37:
	;
	if v119 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v123 = int32(18771884)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771884, 0, 4)))
	if int32(0) <= v125 {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771920, 0, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771916, 0, 4))) = v119
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126540, 0, 4)))
	v148 = v119
	v149 = v147
	goto L36
L41:
	;
	goto L3
L42:
	;
	goto L41
L43:
	;
	goto L44
L44:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771884, 0, 4)))
	v134 = base.AtomicRmwCmpxchg32(m, v123, int32(0), v130, v130+int32(2147483647))
	if v130 != v134 {
		goto L44
	} else {
		goto L46
	}
L45:
	;
	if v130 == int32(-2147483647) {
		goto L42
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	F___wasilibc_futex_wake_wasix(m, v123, int32(1))
	mBase = m.M
	goto L42
L48:
	;
	v151 = int32(18771884)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771884, 0, 4)))
	if int32(0) <= v153 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if v170 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L50:
	;
	goto L49
L51:
	;
	goto L52
L52:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771884, 0, 4)))
	v162 = base.AtomicRmwCmpxchg32(m, v151, int32(0), v158, v158+int32(2147483647))
	if v158 != v162 {
		goto L52
	} else {
		goto L54
	}
L53:
	;
	if v158 == int32(-2147483647) {
		goto L50
	} else {
		goto L55
	}
L54:
	;
	goto L53
L55:
	;
	F___wasilibc_futex_wake_wasix(m, v151, int32(1))
	mBase = m.M
	goto L50
L56:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771916, 0, 4)))
	if v196 != 0 {
		v208 = v196
		goto L2
	} else {
		goto L67
	}
L57:
	;
	if v170 != int32(46) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771916, 0, 4)))
	if v110 != int32(47) {
		goto L63
	} else {
		goto L64
	}
L59:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 1))))
	if v175 == int32(0) {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	if v175 != int32(47) {
		goto L58
	} else {
		goto L61
	}
L61:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
	if v180 == int32(0) {
		goto L56
	} else {
		goto L62
	}
L62:
	;
	goto L58
L63:
	;
	v189 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v104)), 0, 2))) = uint16(v189)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v193 = F___stpcpy(m, v185+v104+v112, v97)
	mBase = m.M
	goto L66
L66:
	;
	v208 = v185
	goto L2
L67:
	;
	goto L3
L68:
	;
	if v515 == int32(-1) {
		goto L130
	} else {
		goto L131
	}
L69:
	;
	v235 = int32(1)
	v236 = v221 + v235
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v221+v235)), 0, 1))))
	if v239 == int32(47) {
		v221 = v236
		goto L69
	} else {
		goto L71
	}
L70:
	;
	F___lock(m, int32(18771888))
	mBase = m.M
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771892, 0, 4)))
	if v245 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	goto L70
L72:
	;
	v492 = v208 + v443
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 1))))
	if v494 != 0 {
		goto L127
	} else {
		goto L128
	}
L73:
	;
	v488 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = int32(44)
	v515 = int32(-1)
	goto L68
L74:
	;
	v248 = int32(18771888)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771888, 0, 4)))
	if int32(0) <= v250 {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	goto L76
L76:
	;
	v267 = v208 + v236
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771896, 0, 4)))
	v283 = v245
	v284 = int32(-1)
	v287 = v5
	goto L84
L77:
	;
	goto L73
L78:
	;
	goto L77
L79:
	;
	goto L80
L80:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771888, 0, 4)))
	v259 = base.AtomicRmwCmpxchg32(m, v248, int32(0), v255, v255+int32(2147483647))
	if v255 != v259 {
		goto L80
	} else {
		goto L82
	}
L81:
	;
	if v255 == int32(-2147483647) {
		goto L78
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	F___wasilibc_futex_wake_wasix(m, v248, int32(1))
	mBase = m.M
	goto L78
L84:
	;
	v295 = v271 + v283<<(uint(int32(3))%32)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295-int32(8))), 0, 4)))
	v299 = F_strlen(m, v298)
	mBase = m.M
	if base.B2i32(v284 != int32(-1))&base.B2i32(base.Ui32(v299) <= base.Ui32(v287)) != 0 {
		v440 = v284
		v443 = v287
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v449 = int32(18771888)
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771888, 0, 4)))
	if int32(0) <= v451 {
		goto L120
	} else {
		goto L121
	}
L86:
	;
	v448 = v283 - int32(1)
	if v448 != 0 {
		v283 = v448
		v284 = v440
		v287 = v443
		goto L84
	} else {
		goto L118
	}
L87:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))))
	if base.B2i32(v299 == int32(0))&base.B2i32(v304 != int32(47)) != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v298
	v440 = v420
	v443 = v427
	goto L86
L89:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295-int32(4))), 0, 4)))
	v420 = v407
	v427 = int32(0)
	goto L88
L90:
	;
	v308 = int32(0)
	if v299 == v308 {
		v332 = v308
		goto L92
	} else {
		goto L93
	}
L91:
	;
	if v332 != 0 {
		v440 = v284
		v443 = v287
		goto L86
	} else {
		goto L100
	}
L92:
	;
	goto L91
L93:
	;
	v313 = v267
	v314 = v298
	v315 = v299
	goto L94
L94:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))))
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	if v319 == v320 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v332 = v319 - v320
	goto L92
L96:
	;
	v322 = int32(1)
	v327 = v315 - v322
	if v327 != 0 {
		v313 = v313 + v322
		v314 = v314 + v322
		v315 = v327
		goto L94
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	goto L95
L99:
	;
	v332 = v308
	goto L92
L100:
	;
	if v299 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v342 = v299
	goto L105
L102:
	;
	goto L103
L103:
	;
	if v304 == int32(0) {
		goto L89
	} else {
		goto L116
	}
L104:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+v267)), 0, 1))))
	if v364 != int32(47) {
		goto L109
	} else {
		goto L110
	}
L105:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+(v298-int32(1)))), 0, 1))))
	if v356 != int32(47) {
		v362 = v342
		goto L104
	} else {
		goto L107
	}
L106:
	;
	v362 = int32(0)
	goto L104
L107:
	;
	v360 = v342 - int32(1)
	if v360 != 0 {
		v342 = v360
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v368 = v364
	goto L111
L110:
	;
	v368 = int32(0)
	goto L111
L111:
	;
	if v368 != 0 {
		v440 = v284
		v443 = v287
		goto L86
	} else {
		goto L112
	}
L112:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295-int32(4))), 0, 4)))
	v380 = v299 + v236 + int32(1)
	goto L113
L113:
	;
	v395 = v380 + int32(1)
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+(v208-int32(1)))), 0, 1))))
	if v396 == int32(47) {
		v380 = v395
		goto L113
	} else {
		goto L115
	}
L114:
	;
	v420 = v374
	v427 = v395 - int32(2)
	goto L88
L115:
	;
	goto L114
L116:
	;
	if v304 != int32(47) {
		v440 = v284
		v443 = v287
		goto L86
	} else {
		goto L117
	}
L117:
	;
	goto L89
L118:
	;
	goto L85
L119:
	;
	if v440 != int32(-1) {
		goto L72
	} else {
		goto L126
	}
L120:
	;
	goto L119
L121:
	;
	goto L122
L122:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771888, 0, 4)))
	v460 = base.AtomicRmwCmpxchg32(m, v449, int32(0), v456, v456+int32(2147483647))
	if v456 != v460 {
		goto L122
	} else {
		goto L124
	}
L123:
	;
	if v456 == int32(-2147483647) {
		goto L120
	} else {
		goto L125
	}
L124:
	;
	goto L123
L125:
	;
	F___wasilibc_futex_wake_wasix(m, v449, int32(1))
	mBase = m.M
	goto L120
L126:
	;
	goto L73
L127:
	;
	v495 = v492
	goto L129
L128:
	;
	v495 = int32(8861934)
	goto L129
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v495
	v515 = v440
	goto L68
L130:
	;
	v541 = int32(-1)
	goto L1
L131:
	;
	goto L132
L132:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v521 = F_strlen(m, v520)
	mBase = m.M
	v523 = v521 + int32(1)
	if base.Ui32(v523) <= base.Ui32(v519) {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v540 = F___stpcpy(m, v539, v538)
	mBase = m.M
	goto L141
L134:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v538 = v520
	v539 = v525
	goto L133
L135:
	;
	goto L136
L136:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v527 = F___wrap_realloc(m, v526, v523)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L7
	} else {
		goto L137
	}
L137:
	;
	if v527 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v531 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 4))) = int32(48)
	v541 = int32(-1)
	goto L1
L139:
	;
	goto L140
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v523
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v527
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v538 = v537
	v539 = v527
	goto L133
L141:
	;
	v541 = v515
	goto L1
}
func F___wcsxfrm_l(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	v8 = int32(0)
	for {
		v12 = v8 + int32(4)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v8)), 0, 4)))
		if v13 != 0 {
			v8 = v12
			continue
		} else {
			break
		}
		break
	}
	v17 = (v12 - int32(4)) >> (uint(int32(2)) % 32)
	if base.Ui32(v17) < base.Ui32(l2) {
		v20 = v17 + int32(1)
		if v20 == int32(0) {
		} else {
			v24 = v20 << (uint(int32(2)) % 32)
			if v24 == int32(0) {
			} else {
				base.MemoryCopy(m, l0, l1, v24)
			}
		}
		return v17
	} else {
		if l2 != 0 {
			v31 = l2 - int32(1)
			if v31 == int32(0) {
			} else {
				v35 = v31 << (uint(int32(2)) % 32)
				if v35 == int32(0) {
				} else {
					base.MemoryCopy(m, l0, l1, v35)
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v31<<(uint(int32(2))%32))), 0, 4))) = int32(0)
		} else {
		}
		return v17
	}
}
func F_w_search_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v174 int64
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int64
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v242 int64
	_ = v242
	var v243 int64
	_ = v243
	var v252 int64
	_ = v252
	var v260 int64
	_ = v260
	var v266 int64
	_ = v266
	var v274 int64
	_ = v274
	var v275 int64
	_ = v275
	var v285 int64
	_ = v285
	var v296 int64
	_ = v296
	var v310 int64
	_ = v310
	var v311 int64
	_ = v311
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v331 int64
	_ = v331
	var v332 int64
	_ = v332
	var v333 int64
	_ = v333
	var v337 int64
	_ = v337
	var v341 int64
	_ = v341
	var v347 int64
	_ = v347
	var v348 int64
	_ = v348
	var v349 int64
	_ = v349
	var v353 int64
	_ = v353
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int64
	_ = v372
	var v375 int64
	_ = v375
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v425 int64
	_ = v425
	var v427 int64
	_ = v427
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	v17 = m.G0
	v19 = v17 - int32(128)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = v19 + int32(124) - v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 2))))
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 46, 2))))
	v32 = v28*int32(3) + v31
	if base.Ui32(v26) <= base.Ui32(v32+int32(32768)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v19 + int32(128)
	return v458
L2:
	;
	v67 = F__ma_fetch_keypage(m, v19-int32(-64), l0, v27, l3, int32(4), v62)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L13
	}
L3:
	;
	v51 = F_my_malloc(m, v32, int32(65552))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if base.B2i32(base.Ui32(int32(4096)) < base.Ui32(v32))&base.B2i32(base.Ui32(v26) <= base.Ui32(v32+int32(65536))) != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v46 = v19 - (v32+int32(15))&int32(1048560)
	m.G0 = v46
	v60 = v31
	v61 = v28
	v62 = v46
	v63 = int32(1)
	goto L2
L6:
	;
	return int32(0)
L7:
	;
	if v51 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v458 = int32(1)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 2))))
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 46, 2))))
	v60 = v59
	v61 = v58
	v62 = v51
	v63 = int32(0)
	goto L2
L11:
	;
	F_my_free(m, v62)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L6
	} else {
		goto L76
	}
L12:
	;
	v444 = int32(-1)
	if v63 != 0 {
		v458 = v444
		goto L1
	} else {
		goto L75
	}
L13:
	;
	if v67 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v76 = v62 + v61<<(uint(int32(1))%32) + v60
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	v80 = m.T0[v79].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l2, v19-int32(-64), l1, v19+int32(120), v76, v19+int32(119))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L6
	} else {
		goto L18
	}
L15:
	;
	v410 = v19 + int32(44)
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 18, 1))))
	if v412&int32(24) == int32(0) {
		goto L71
	} else {
		goto L72
	}
L16:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 119, 1))))
	if v232 != 0 {
		goto L47
	} else {
		goto L48
	}
L17:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 3, 1))))
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 2, 1))))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8))) = v97
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v156 != int32(255) {
		goto L36
	} else {
		goto L37
	}
L18:
	;
	if v80 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v131 = l1
	v135 = v80
	goto L21
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v27
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32) int32)(m, v19+int32(44), v86, v87, v19+int32(120))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L6
	} else {
		goto L22
	}
L21:
	;
	if v135 != int32(2147483647) {
		goto L16
	} else {
		goto L33
	}
L22:
	;
	if v91 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v95 = F__ma_row_pos_from_key(m, v19+int32(44))
	mBase = m.M
	v97 = v95
	goto L25
L24:
	;
	v97 = int64(-1)
	goto L25
L25:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 1))))
	if v98 != int32(4) {
		goto L15
	} else {
		goto L26
	}
L26:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if v101 != int32(255) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v114 = v113 + v76
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	v117 = v115 << (uint(int32(24)) % 32)
	if v117 < int32(0) {
		goto L17
	} else {
		goto L31
	}
L28:
	;
	v113 = v101 + int32(1)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2, 1))))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 1))))
	v113 = v106 | v107<<(uint(int32(8))%32) + int32(3)
	goto L27
L31:
	;
	v120 = int32(4)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	v129 = m.T0[v128].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l2, v19-int32(-64), v120, v19+int32(120), v76, v19+int32(119))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L6
	} else {
		goto L32
	}
L32:
	;
	v131 = v120
	v135 = v129
	goto L21
L33:
	;
	v138 = m.G1
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(368))), 0, 4)))
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = int32(126)
	goto L12
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v168 + v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v21 + int32(1004)
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = v174
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v176 - v168
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4)))
	v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1054, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4))) = v179 - (v180 + v181)
	v190 = F__ma_ck_real_write_btree(m, l0, v19+int32(12), v19+int32(32), int32(4))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L6
	} else {
		goto L39
	}
L36:
	;
	v168 = v156 + int32(1)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 2, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 1, 1))))
	v168 = v161 | v162<<(uint(int32(8))%32) + int32(3)
	goto L35
L39:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8)))
	F__ma_dpointer(m, v21, v192+int32(4), v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L6
	} else {
		goto L40
	}
L40:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v200 = v144 | v145<<(uint(int32(8))%32) | v149<<(uint(int32(16))%32) | v117 - int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 3, 1))) = uint8(v200)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v204 = int32(base.Ui32(v200) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 2, 1))) = uint8(v204)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v208 = int32(base.Ui32(v200) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1, 1))) = uint8(v208)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v212 = int32(base.Ui32(v200) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v212)
	if v190 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4)))
	v221 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v217<<(uint(int32(4))%32))), 12, 1))) = uint8(v221)
	v227 = F__ma_write_keypage(m, v19-int32(-64), int32(2), int32(3))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L6
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	if v63 == int32(0) {
		v448 = v190
		goto L11
	} else {
		goto L46
	}
L44:
	;
	if v227 != 0 {
		goto L12
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v458 = v190
	goto L1
L47:
	;
	v233 = l6
	goto L49
L48:
	;
	v233 = int32(0)
	goto L49
L49:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v237 = v235 - v234
	switch v234 - int32(1) {
	case 0:
		goto L53
	case 1:
		goto L54
	case 2:
		goto L55
	case 3:
		goto L56
	case 4:
		goto L57
	case 5:
		goto L58
	case 6:
		goto L59
	default:
		v372 = int64(-1)
		goto L52
	}
L50:
	;
	if v63 == int32(0) {
		v448 = v406
		goto L11
	} else {
		goto L69
	}
L51:
	;
	if v375 != int64(-1) {
		goto L60
	} else {
		goto L61
	}
L52:
	;
	v375 = v372
	goto L51
L53:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
	v372 = base.I64_extend_i32_u(v368 * v369)
	goto L52
L54:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 1, 1))))
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
	v375 = base.I64_extend_i32_u(v359 * (v360 | v361<<(uint(int32(8))%32)))
	goto L51
L55:
	;
	v347 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v348 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 2, 1))))
	v349 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 1, 1))))
	v353 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
	v375 = v347 * (v348 | v349<<(uint(int64(8))%64) | v353<<(uint(int64(16))%64))
	goto L51
L56:
	;
	v331 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v332 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 3, 1))))
	v333 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 2, 1))))
	v337 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 1, 1))))
	v341 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
	v375 = v331 * (v332 | v333<<(uint(int64(8))%64) | v337<<(uint(int64(16))%64) | v341<<(uint(int64(24))%64))
	goto L51
L57:
	;
	v310 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v311 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(1))), 0, 4)))
	v322 = int32(8)
	v375 = v310 * (v311<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v316^base.I32_rotr(v316, int32(16)))&int32(-16711936))>>(uint(v322)%32))^base.I32_rotr(v316, v322)))
	goto L51
L58:
	;
	v274 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v275 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4))))
	v285 = int64(8)
	v296 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(4))), 0, 2))))
	v375 = v274 * (v275<<(uint(int64(40))%64)&int64(280375465082880) | v275<<(uint(int64(24))%64)&int64(1095216660480) | (v275<<(uint(v285)%64)&int64(4278190080) | int64(base.Ui64(v275)>>(uint(v285)%64))&int64(16711680) | (v296<<(uint(v285)%64)&int64(65280) | int64(base.Ui64(v296<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L51
L59:
	;
	v242 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v243 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4))))
	v252 = int64(16)
	v260 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 2))))
	v266 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 6, 1))))
	v375 = v242 * (v243<<(uint(int64(48))%64)&int64(71776119061217280) | (v243<<(uint(int64(32))%64)&int64(280375465082880) | v243<<(uint(v252)%64)&int64(1095216660480)) | (v243&int64(4278190080) | v260<<(uint(v252)%64)&int64(16711680) | (v266 | v260&int64(65280))))
	goto L51
L60:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v381 = F_w_search_2(m, l0, v131, l2, v375, v19-int32(-64), v380, v233)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L6
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v389 = F__ma_insert(m, l0, l2, v19-int32(-64), v388, v76, l4, l5, v233)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L6
	} else {
		goto L65
	}
L63:
	;
	if v381 <= int32(0) {
		v406 = v381
		goto L50
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	if v389 < int32(0) {
		goto L12
	} else {
		goto L66
	}
L66:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4)))
	v398 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+v394<<(uint(int32(4))%32))), 12, 1))) = uint8(v398)
	v404 = F__ma_write_keypage(m, v19-int32(-64), int32(2), int32(3))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L6
	} else {
		goto L67
	}
L67:
	;
	if v404 != 0 {
		goto L12
	} else {
		goto L68
	}
L68:
	;
	v406 = v389
	goto L50
L69:
	;
	v458 = v406
	goto L1
L70:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 8))) = v97
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 8))) = v427
	v430 = m.G1
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430+int32(368))), 0, 4)))
	goto L74
L71:
	;
	v427 = int64(0)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 1372, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4)))
	v425 = F_transid_get_packed(m, v419, v420+(v421+v422))
	mBase = m.M
	v427 = v425
	goto L70
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4))) = int32(121)
	goto L12
L75:
	;
	v448 = v444
	goto L11
L76:
	;
	v458 = v448
	goto L1
}
func F_wmemcpy(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v7 int32
	_ = v7
	if l2 == int32(0) {
	} else {
		v7 = l2 << (uint(int32(2)) % 32)
		if v7 == int32(0) {
		} else {
			base.MemoryCopy(m, l0, l1, v7)
		}
	}
	return
}
func F_wolfSSLv23_client_method_ex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v14 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(14))), 0, 2))) = uint16(v14)
			v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v16)
			v20 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v20)
			v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v22)
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 3, 1))) = uint8(v24)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wolfTLS_client_method(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v12 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v12)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v12)
			v18 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v18)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
			v22 = int32(257)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v22)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_writev(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(-1)
	if l2 < int32(0) {
		v13 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(28)
		v23 = v10
	} else {
		v18 = F___wasi_fd_write(m, l0, l1, l2, v8+int32(12))
		mBase = m.M
		if v18 != 0 {
			v19 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v18
			v23 = v10
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v23 = v21
		}
	}
	m.G0 = v8 + int32(16)
	return v23
}
func F_ws_ctx_ssl_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v6
	v17 = int32(1025)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v17
	if l0 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(l4-int32(3)) < base.Ui32(int32(-2)) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v25 = v21
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l1 == int32(0) {
		v25 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
	v25 = v24
	goto L1
L6:
	;
	v32 = int32(-462)
	goto L8
L7:
	;
	v32 = int32(1)
	goto L8
L8:
	;
	if l2 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v34 = v32
	goto L11
L10:
	;
	v34 = int32(-173)
	goto L11
L11:
	;
	if l0|l1 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v37 = v34
	goto L14
L13:
	;
	v37 = int32(-173)
	goto L14
L14:
	;
	if l4 == int32(1) {
		v54 = v37
		goto L17
	} else {
		goto L18
	}
L15:
	;
	m.G0 = v13 + int32(16)
	return v188
L16:
	;
	v63 = F_wolfSSL_Malloc(m, int32(1025))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L20
	} else {
		goto L25
	}
L17:
	;
	if v54 == int32(1) {
		goto L16
	} else {
		goto L23
	}
L18:
	;
	if v37 != int32(1) {
		v54 = v37
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v46 = F_AllocDer(m, v13+int32(12), int32(0), int32(3), v25)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return int32(0)
L21:
	;
	if v46 != 0 {
		v54 = v46
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = l2
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = l3
	goto L16
L23:
	;
	F_FreeDer(m, v13+int32(12))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v188 = v54
	goto L15
L25:
	;
	v68 = F_wolfSSL_Malloc(m, int32(1025))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v72 = base.B2i32(v63 != int32(0)) & base.B2i32(v68 != int32(0))
	if l4 != int32(1) {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	if v68 != 0 {
		goto L62
	} else {
		goto L63
	}
L28:
	;
	F_wolfSSL_Free(m, v63)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L20
	} else {
		goto L61
	}
L29:
	;
	F_FreeDer(m, v13+int32(12))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L20
	} else {
		goto L60
	}
L30:
	;
	F_FreeDer(m, v13+int32(12))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L20
	} else {
		goto L58
	}
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
	v102 = v13 + int32(8)
	v104 = v13 + int32(4)
	v105 = int32(0)
	v107 = m.G0
	v109 = v107 - int32(128)
	m.G0 = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4))) = v105
	base.MemoryFill(m, v109+int32(16), v105, int32(112))
	v118 = int32(-173)
	if v99 == v105 {
		v145 = v118
		goto L41
	} else {
		goto L42
	}
L32:
	;
	if v72 == int32(0) {
		goto L30
	} else {
		goto L39
	}
L33:
	;
	if v72 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v80 = int32(0)
	v82 = F_PemToDer(m, l2, l3, int32(3), v13+int32(12), v25, v80, v80)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L20
	} else {
		goto L35
	}
L35:
	;
	if int32(0) <= v82 {
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v89 = int32(0)
	v91 = F_PemToDer(m, l2, l3, int32(26), v13+int32(12), v25, v89, v89)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L20
	} else {
		goto L37
	}
L37:
	;
	if int32(0) <= v91 {
		goto L31
	} else {
		goto L38
	}
L38:
	;
	v173 = v91
	goto L29
L39:
	;
	goto L31
L40:
	;
	if v145 < int32(0) {
		goto L47
	} else {
		goto L48
	}
L41:
	;
	m.G0 = v109 + int32(128)
	goto L40
L42:
	;
	if v63 == int32(0) {
		v145 = v118
		goto L41
	} else {
		goto L43
	}
L43:
	;
	if v102 == int32(0) {
		v145 = v118
		goto L41
	} else {
		goto L44
	}
L44:
	;
	if v68 == int32(0) {
		v145 = v118
		goto L41
	} else {
		goto L45
	}
L45:
	;
	if v104 == int32(0) {
		v145 = v118
		goto L41
	} else {
		goto L46
	}
L46:
	;
	v129 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 96, 1))) = uint8(v129)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 56, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 52, 4))) = v63
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 68, 1))) = uint8(v129)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 84, 4))) = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 80, 4))) = v68
	v144 = F_GetASN_Items(m, int32(15938576), v109+int32(16), int32(4), int32(1), v99, v109+int32(12), v100)
	mBase = m.M
	v145 = v144
	goto L41
L47:
	;
	v173 = int32(-462)
	goto L29
L48:
	;
	goto L49
L49:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	if l1 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	F_FreeDer(m, v13+int32(12))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L20
	} else {
		goto L56
	}
L51:
	;
	v154 = F_wolfssl_set_tmp_dh(m, l1, v63, v153, v68, v152)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L20
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v156 = F_wolfssl_ctx_set_tmp_dh(m, l0, v63, v153, v68, v152)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L20
	} else {
		goto L55
	}
L54:
	;
	v158 = v154
	goto L50
L55:
	;
	v158 = v156
	goto L50
L56:
	;
	if v158 != int32(1) {
		v179 = v158
		goto L28
	} else {
		goto L57
	}
L57:
	;
	v188 = int32(1)
	goto L15
L58:
	;
	v170 = int32(-125)
	if v63 == int32(0) {
		v183 = v170
		goto L27
	} else {
		goto L59
	}
L59:
	;
	v179 = v170
	goto L28
L60:
	;
	v179 = v173
	goto L28
L61:
	;
	v183 = v179
	goto L27
L62:
	;
	F_wolfSSL_Free(m, v68)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L20
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v188 = v183
	goto L15
L65:
	;
	goto L64
}
