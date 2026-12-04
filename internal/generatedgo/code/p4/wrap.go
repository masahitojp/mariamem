package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F___wrap_mmap(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v216 int32
	_ = v216
	var v243 int32
	_ = v243
	var v252 int32
	_ = v252
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v353 int64
	_ = v353
	var v391 int32
	_ = v391
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v443 int64
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v455 int32
	_ = v455
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int64
	_ = v468
	var v469 int32
	_ = v469
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v521 int32
	_ = v521
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v562 int64
	_ = v562
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v595 int32
	_ = v595
	var v603 int64
	_ = v603
	v5 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	if l2&int32(1310976) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v22 + int32(16)
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v595 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L2:
	;
	if l1&int32(4) != 0 {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	v37 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(28)
	v573 = int32(-1)
	goto L1
L4:
	;
	v26 = int32(3)
	v27 = l2 & v26
	if v27 == v26 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	if v27 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if l2&int32(16) == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	goto L3
L8:
	;
	v44 = int32(0)
	goto L10
L9:
	;
	v44 = l1
	goto L10
L10:
	;
	if v44 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v47 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(28)
	v573 = int32(-1)
	goto L1
L12:
	;
	goto L13
L13:
	;
	if l0 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v53 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(28)
	v573 = int32(-1)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(int32(2147483647)) <= base.Ui32(l0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v59 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(48)
	v573 = int32(-1)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v64 = l2 & int32(32)
	if v64 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if l3 < int32(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v77 = (l0 + int32(65535)) & int32(-65536)
	if base.Ui32(v77) < base.Ui32(l0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v70 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(8)
	v573 = int32(-1)
	goto L1
L24:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	v79 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = int32(48)
	v573 = int32(-1)
	goto L1
L27:
	;
	goto L28
L28:
	;
	v84 = F___pthread_mutex_lock(m, int32(18919080))
	mBase = m.M
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4)))
	v88 = v86 + int32(2)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919112, 0, 4)))
	if base.Ui32(v90) < base.Ui32(v88) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v421*int32(48))), 0, 4)))
	if v64 != 0 {
		goto L86
	} else {
		goto L87
	}
L30:
	;
	v414 = F___pthread_mutex_unlock(m, int32(18919080))
	mBase = m.M
	v415 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4))) = int32(48)
	v573 = int32(-1)
	goto L1
L31:
	;
	if v90 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	if v64 != 0 {
		goto L44
	} else {
		goto L45
	}
L34:
	;
	v95 = v90 << (uint(int32(1)) % 32)
	goto L36
L35:
	;
	v95 = int32(16)
	goto L36
L36:
	;
	v100 = v95
	goto L37
L37:
	;
	if base.Ui32(v100) < base.Ui32(v88) {
		v100 = v100 << (uint(int32(1)) % 32)
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v122 = F___wrap_realloc(m, v119, v100*int32(48))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L38
L40:
	;
	return int32(0)
L41:
	;
	if v122 == int32(0) {
		goto L30
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919112, 0, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4))) = v122
	goto L33
L43:
	;
	if v391 == int32(0) {
		goto L29
	} else {
		goto L84
	}
L44:
	;
	v153 = int32(1)
	goto L46
L45:
	;
	v153 = int32(2)
	goto L46
L46:
	;
	v155 = v22 + int32(12)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4)))
	if v158 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v162 = int32(0)
	v167 = v5
	goto L50
L48:
	;
	goto L49
L49:
	;
	v273 = F_sbrk(m, v77)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L40
	} else {
		goto L65
	}
L50:
	;
	v180 = v167 + v160
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(8))), 0, 4)))
	if v183 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L49
L52:
	;
	v252 = v162 + int32(1)
	if v158 != v252 {
		v162 = v252
		v167 = v167 + int32(48)
		goto L50
	} else {
		goto L64
	}
L53:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(4))), 0, 4)))
	if base.Ui32(v186) < base.Ui32(v77) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v189 = v180 + int32(12)
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	if base.Ui32(v77) < base.Ui32(v186) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v193 = v180 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = v186 - v77
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = v196 + v77
	v201 = v158*int32(48) - v167
	if v201 != 0 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L57
L57:
	;
	v216 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(40))), 0, 4))) = v216
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(32))), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(24))), 0, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(20))), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(16))), 0, 4))) = l1
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))) = uint8(v216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(8))), 0, 4))) = v153
	if v190&int32(1) == v216 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	base.MemoryCopy(m, v180+int32(48), v180, v201)
	goto L60
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4))) = v158 + int32(1)
	goto L57
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v162
	v391 = int32(0)
	goto L43
L62:
	;
	if v77 == int32(0) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	base.MemoryFill(m, v243, int32(0), v77)
	goto L61
L64:
	;
	goto L51
L65:
	;
	if v273 == int32(-1) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v277 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4))) = int32(48)
	v391 = int32(-1)
	goto L43
L67:
	;
	goto L68
L68:
	;
	v281 = int32(0)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4)))
	if v285 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v287 = v285
	v292 = v281
	goto L72
L70:
	;
	v327 = v281
	goto L71
L71:
	;
	v340 = int32(48)
	v342 = v283 + v327*v340
	v345 = (v285 - v327) * v340
	if v345 != 0 {
		goto L81
	} else {
		goto L82
	}
L72:
	;
	v306 = int32(1)
	v308 = int32(base.Ui32(v287-v292)>>(uint(v306)%32)) + v292
	v313 = v283 + v308*int32(48)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 4, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	v317 = base.B2i32(base.Ui32(v273) < base.Ui32(v314+v315))
	if base.Ui32(v273) < base.Ui32(v314+v315) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v327 = v318
	goto L71
L74:
	;
	v318 = v292
	goto L76
L75:
	;
	v318 = v308 + v306
	goto L76
L76:
	;
	if base.Ui32(v273) < base.Ui32(v314+v315) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v319 = v308
	goto L79
L78:
	;
	v319 = v287
	goto L79
L79:
	;
	if base.Ui32(v318) < base.Ui32(v319) {
		v287 = v319
		v292 = v318
		goto L72
	} else {
		goto L80
	}
L80:
	;
	goto L73
L81:
	;
	base.MemoryCopy(m, v342+int32(48), v342, v345)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v349 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 12, 4))) = v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 4, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = v273
	v353 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 24, 8))) = v353
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(32))), 0, 8))) = v353
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(40))), 0, 8))) = v353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919108, 0, 4))) = v285 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 8, 4))) = v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 20, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 16, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v327
	v391 = v349
	goto L43
L84:
	;
	goto L30
L85:
	;
	v550 = m.G1
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4)))
	if v492 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L86:
	;
	v546 = F___pthread_mutex_unlock(m, int32(18919080))
	mBase = m.M
	v573 = v425
	goto L1
L87:
	;
	v426 = m.G1
	v430 = v425
	v432 = v77
	v443 = int64(0)
	v444 = v5
	goto L88
L88:
	;
	v446 = F___wrap_pread(m, l3, v430, v432, v443)
	mBase = m.M
	if v446 < int32(0) {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	v479 = v476 + v421*int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 40, 4))) = v474
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 32, 8))) = int64(0)
	if l1&int32(2) == int32(0) {
		goto L86
	} else {
		goto L98
	}
L90:
	;
	goto L89
L91:
	;
	if v467 != 0 {
		v430 = v465
		v432 = v467
		v443 = v468
		v444 = v469
		goto L88
	} else {
		goto L97
	}
L92:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	if v449 == int32(27) {
		v465 = v430
		v467 = v432
		v468 = v443
		v469 = v444
		goto L91
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	if v446 == int32(0) {
		v474 = v444
		goto L90
	} else {
		goto L96
	}
L95:
	;
	F_unmap_range(m, v425, v425+v77)
	mBase = m.M
	v455 = F___pthread_mutex_unlock(m, int32(18919080))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4))) = v449
	v573 = int32(-1)
	goto L1
L96:
	;
	v465 = v430 + v446
	v467 = v432 - v446
	v468 = v443 + base.I64_extend_i32_u(v446)
	v469 = v446 + v444
	goto L91
L97:
	;
	v474 = v469
	goto L90
L98:
	;
	if l2&int32(1) == int32(0) {
		goto L86
	} else {
		goto L99
	}
L99:
	;
	v492 = F___wrap_malloc(m, int32(8))
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L40
	} else {
		goto L100
	}
L100:
	;
	if v492 == int32(0) {
		goto L85
	} else {
		goto L101
	}
L101:
	;
	v496 = m.G0
	v498 = v496 - int32(16)
	m.G0 = v498
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 12, 4))) = int32(0)
	v504 = m.Wasix_32v1.Fd_dup(m, l3, v498+int32(12))
	mBase = m.M
	v506 = v504 & int32(65535)
	if v506 != 0 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	m.G0 = v498 + int32(16)
	if v511 < int32(0) {
		goto L85
	} else {
		goto L106
	}
L103:
	;
	v507 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4))) = v506
	v511 = int32(-1)
	goto L102
L104:
	;
	goto L105
L105:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 12, 4)))
	v511 = v510
	goto L102
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 4, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 4))) = v511
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521+v421*int32(48))), 24, 4))) = v492
	goto L86
L107:
	;
	F_unmap_range(m, v425, v425+v77)
	mBase = m.M
	v567 = F___pthread_mutex_unlock(m, int32(18919080))
	mBase = m.M
	if v492 != 0 {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	F_dlfree(m, v492)
	mBase = m.M
	goto L107
L109:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v555 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v559 = F_malloc_usable_size(m, v492)
	mBase = m.M
	v562 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v559))
	goto L108
L111:
	;
	v569 = v551
	goto L113
L112:
	;
	v569 = int32(48)
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4))) = v569
	v573 = int32(-1)
	goto L1
L114:
	;
	return v573
L115:
	;
	if v573 == int32(-1) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v603 = base.AtomicRmwAdd64(m, int32(0), int32(18831512), base.I64_extend_i32_u(l0))
	goto L114
}
func F___wrap_realloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int64
	_ = v15
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var __phi224 int32
	_ = __phi224
	var v225 int32
	_ = v225
	var __phi225 int32
	_ = __phi225
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var __phi384 int32
	_ = __phi384
	var v385 int32
	_ = v385
	var __phi385 int32
	_ = __phi385
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v409 int32
	_ = v409
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v466 int32
	_ = v466
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v539 int32
	_ = v539
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v600 int32
	_ = v600
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v694 int32
	_ = v694
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v736 int32
	_ = v736
	var __phi736 int32
	_ = __phi736
	var v740 int32
	_ = v740
	var __phi740 int32
	_ = __phi740
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v791 int32
	_ = v791
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v824 int32
	_ = v824
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v841 int32
	_ = v841
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v890 int32
	_ = v890
	var v893 int32
	_ = v893
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v903 int32
	_ = v903
	var __phi903 int32
	_ = __phi903
	var v904 int32
	_ = v904
	var __phi904 int32
	_ = __phi904
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v936 int32
	_ = v936
	var v945 int32
	_ = v945
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v960 int32
	_ = v960
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v984 int32
	_ = v984
	var v990 int32
	_ = v990
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1003 int32
	_ = v1003
	var v1006 int32
	_ = v1006
	var v1012 int32
	_ = v1012
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1050 int32
	_ = v1050
	var v1053 int32
	_ = v1053
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1063 int32
	_ = v1063
	var __phi1063 int32
	_ = __phi1063
	var v1064 int32
	_ = v1064
	var __phi1064 int32
	_ = __phi1064
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1088 int32
	_ = v1088
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1105 int32
	_ = v1105
	var v1107 int32
	_ = v1107
	var v1112 int32
	_ = v1112
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1145 int32
	_ = v1145
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1164 int32
	_ = v1164
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1187 int32
	_ = v1187
	var v1188 int32
	_ = v1188
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1201 int32
	_ = v1201
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1218 int32
	_ = v1218
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1254 int32
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1261 int32
	_ = v1261
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1279 int32
	_ = v1279
	var v1320 int32
	_ = v1320
	var v1337 int32
	_ = v1337
	var v1341 int32
	_ = v1341
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1353 int32
	_ = v1353
	var v1356 int32
	_ = v1356
	var v1359 int32
	_ = v1359
	var v1361 int32
	_ = v1361
	var v1380 int32
	_ = v1380
	var v1382 int32
	_ = v1382
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1393 int32
	_ = v1393
	var v1395 int32
	_ = v1395
	var v1398 int32
	_ = v1398
	var v1402 int32
	_ = v1402
	var v1409 int32
	_ = v1409
	var v1413 int64
	_ = v1413
	var v1417 int64
	_ = v1417
	var v1421 int64
	_ = v1421
	v15 = int64(0)
	if l0 == int32(0) {
		v46 = v15
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l0 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v20 == int32(0) {
		v46 = v15
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l0 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v46 = base.I64_extend_i32_u(v44)
	goto L1
L5:
	;
	v44 = int32(0)
	goto L4
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 4)))
	v30 = v28 & int32(3)
	if v30 == int32(1) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v33 = int32(-8)
	if v30 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v37 = int32(-4)
	goto L10
L9:
	;
	v37 = v33
	goto L10
L10:
	;
	v44 = v28&v33 + v37
	goto L4
L11:
	;
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1382 == int32(0) {
		goto L336
	} else {
		goto L337
	}
L12:
	;
	v49 = F_dlmalloc(m, l1)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if base.Ui32(int32(-64)) <= base.Ui32(l1) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	return int32(0)
L16:
	;
	v1380 = v49
	goto L11
L17:
	;
	v55 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(48)
	v1380 = int32(0)
	goto L11
L18:
	;
	goto L19
L19:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18774024, 0, 1))))
	if v66&int32(2) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v128 = l0 - int32(8)
	if base.Ui32(l1) < base.Ui32(int32(11)) {
		goto L32
	} else {
		goto L33
	}
L21:
	;
	v71 = int32(0)
	v74 = base.AtomicRmwXchg32(m, v71, int32(18774028), int32(1))
	if v74 == v71 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v80 = int32(1)
	goto L23
L23:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774028, 0, 4)))
	if v95 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v98 = int32(0)
	v101 = base.AtomicRmwXchg32(m, v98, int32(18774028), int32(1))
	if v101 == v98 {
		goto L20
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if v80&int32(63) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L27
L29:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L31
L30:
	;
	goto L31
L31:
	;
	v80 = v80 + int32(1)
	goto L23
L32:
	;
	v130 = int32(16)
	goto L34
L33:
	;
	v130 = (l1 + int32(19)) & int32(-16)
	goto L34
L34:
	;
	v132 = l0 - int32(4)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v135 = v133 & int32(-8)
	if v133&int32(3) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v1337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18774024, 0, 1))))
	if v1337&int32(2) != 0 {
		goto L321
	} else {
		goto L322
	}
L36:
	;
	if base.Ui32(v130) < base.Ui32(int32(256)) {
		v1320 = int32(0)
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v152 = v135 + v128
	if base.Ui32(v130) <= base.Ui32(v135) {
		goto L45
	} else {
		goto L46
	}
L39:
	;
	if base.Ui32(v130) < base.Ui32(v135) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773564, 0, 4)))
	if base.Ui32(v135-v130) <= base.Ui32(v146<<(uint(int32(1))%32)) {
		v1320 = v128
		goto L35
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v1320 = int32(0)
	goto L35
L43:
	;
	goto L42
L44:
	;
	v1320 = v128
	goto L35
L45:
	;
	v154 = v135 - v130
	if base.Ui32(v154) < base.Ui32(int32(16)) {
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v625 = int32(0)
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773604, 0, 4)))
	if v627 == v152 {
		goto L159
	} else {
		goto L160
	}
L48:
	;
	v157 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v130 | v133&v157 | int32(2)
	v163 = v130 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4))) = v154 | int32(3)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4))) = v167 | v157
	v178 = v163 + v154
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	if v179&v157 != 0 {
		v296 = v163
		v297 = v154
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L44
L50:
	;
	goto L49
L51:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	if v305&int32(2) == int32(0) {
		goto L95
	} else {
		goto L96
	}
L52:
	;
	if v179&int32(2) == int32(0) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v187 = v186 + v154
	v188 = v163 - v186
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4)))
	if v188 != v190 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	if v206 == int32(0) {
		v296 = v188
		v297 = v187
		goto L51
	} else {
		goto L76
	}
L55:
	;
	v257 = int32(0)
	goto L54
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 12, 4))) = v192
	v296 = v188
	v297 = v187
	goto L51
L57:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 12, 4)))
	if base.Ui32(v186) <= base.Ui32(int32(255)) {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	v239 = int32(3)
	if v238&v239 != v239 {
		v296 = v188
		v297 = v187
		goto L51
	} else {
		goto L75
	}
L60:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4)))
	if v192 != v195 {
		goto L56
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 24, 4)))
	if v188 != v192 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v197 = int32(18773580)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4))) = v199 & base.I32_rotl(int32(-2), int32(base.Ui32(v186)>>(uint(int32(3))%32)))
	v296 = v188
	v297 = v187
	goto L51
L64:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 12, 4))) = v192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4))) = v208
	v257 = v192
	goto L54
L65:
	;
	goto L66
L66:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 20, 4)))
	if v211 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v219 = v211
	v220 = v188 + int32(20)
	goto L69
L68:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 4)))
	if v214 == int32(0) {
		goto L55
	} else {
		goto L70
	}
L69:
	;
	__phi224 = v219
	__phi225 = v220
	v224 = __phi224
	v225 = __phi225
	goto L71
L70:
	;
	v219 = v214
	v220 = v188 + int32(16)
	goto L69
L71:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 20, 4)))
	if v232 != 0 {
		__phi224 = v232
		__phi225 = v224 + int32(20)
		v224 = __phi224
		v225 = __phi225
		goto L71
	} else {
		goto L73
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(0)
	v257 = v224
	goto L54
L73:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 16, 4)))
	if v235 != 0 {
		__phi224 = v235
		__phi225 = v224 + int32(16)
		v224 = __phi224
		v225 = __phi225
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v238 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4))) = v187 | int32(1)
	goto L49
L76:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 28, 4)))
	v268 = v266 << (uint(int32(2)) % 32)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 18773884, 4)))
	if v269 == v188 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 24, 4))) = v206
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 4)))
	if v288 != 0 {
		goto L87
	} else {
		goto L88
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(18773884))), 0, 4))) = v257
	if v257 != 0 {
		goto L77
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 16, 4)))
	if v188 == v281 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	v274 = int32(18773584)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4))) = v276 & base.I32_rotl(int32(-2), v266)
	v296 = v188
	v297 = v187
	goto L51
L82:
	;
	if v257 == int32(0) {
		v296 = v188
		v297 = v187
		goto L51
	} else {
		goto L86
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 16, 4))) = v257
	goto L82
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 20, 4))) = v257
	goto L82
L86:
	;
	goto L77
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 16, 4))) = v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 24, 4))) = v257
	goto L89
L88:
	;
	goto L89
L89:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 20, 4)))
	if v291 == int32(0) {
		v296 = v188
		v297 = v187
		goto L51
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 20, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 24, 4))) = v257
	v296 = v188
	v297 = v187
	goto L51
L91:
	;
	if base.Ui32(v466) <= base.Ui32(int32(255)) {
		goto L138
	} else {
		goto L139
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v349)), 0, 4))) = v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4))) = v349 | int32(1)
	if v296 != v333 {
		v466 = v349
		goto L91
	} else {
		goto L137
	}
L93:
	;
	if v366 == int32(0) {
		goto L92
	} else {
		goto L122
	}
L94:
	;
	v409 = int32(0)
	goto L93
L95:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773604, 0, 4)))
	if v311 == v178 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v305 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v297)), 0, 4))) = v297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4))) = v297 | int32(1)
	v466 = v297
	goto L91
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773604, 0, 4))) = v296
	v315 = int32(18773592)
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773592, 0, 4)))
	v318 = v317 + v297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773592, 0, 4))) = v318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4))) = v318 | int32(1)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4)))
	if v296 != v324 {
		goto L50
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4)))
	if v333 == v178 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v327 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v327
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4))) = v327
	goto L49
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4))) = v296
	v337 = int32(18773588)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4)))
	v340 = v339 + v297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v340
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4))) = v340 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v340)), 0, 4))) = v340
	goto L49
L103:
	;
	goto L104
L104:
	;
	v349 = v305&int32(-8) + v297
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 12, 4)))
	if base.Ui32(v305) <= base.Ui32(int32(255)) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
	if v353 == v350 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	goto L107
L107:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 24, 4)))
	if v350 != v178 {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	v355 = int32(18773580)
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4))) = v357 & base.I32_rotl(int32(-2), int32(base.Ui32(v305)>>(uint(int32(3))%32)))
	goto L92
L109:
	;
	goto L110
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 8, 4))) = v353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4))) = v350
	goto L92
L111:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 12, 4))) = v350
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 8, 4))) = v368
	v409 = v350
	goto L93
L112:
	;
	goto L113
L113:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 20, 4)))
	if v371 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v379 = v371
	v380 = v178 + int32(20)
	goto L116
L115:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 16, 4)))
	if v374 == int32(0) {
		goto L94
	} else {
		goto L117
	}
L116:
	;
	__phi384 = v379
	__phi385 = v380
	v384 = __phi384
	v385 = __phi385
	goto L118
L117:
	;
	v379 = v374
	v380 = v178 + int32(16)
	goto L116
L118:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 20, 4)))
	if v392 != 0 {
		__phi384 = v392
		__phi385 = v384 + int32(20)
		v384 = __phi384
		v385 = __phi385
		goto L118
	} else {
		goto L120
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4))) = int32(0)
	v409 = v384
	goto L93
L120:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 16, 4)))
	if v395 != 0 {
		__phi384 = v395
		__phi385 = v384 + int32(16)
		v384 = __phi384
		v385 = __phi385
		goto L118
	} else {
		goto L121
	}
L121:
	;
	goto L119
L122:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 28, 4)))
	v420 = v418 << (uint(int32(2)) % 32)
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 18773884, 4)))
	if v421 == v178 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 24, 4))) = v366
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 16, 4)))
	if v440 != 0 {
		goto L133
	} else {
		goto L134
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+int32(18773884))), 0, 4))) = v409
	if v409 != 0 {
		goto L123
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 16, 4)))
	if v178 == v433 {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	v426 = int32(18773584)
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4))) = v428 & base.I32_rotl(int32(-2), v418)
	goto L92
L128:
	;
	if v409 == int32(0) {
		goto L92
	} else {
		goto L132
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 16, 4))) = v409
	goto L128
L130:
	;
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 20, 4))) = v409
	goto L128
L132:
	;
	goto L123
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 16, 4))) = v440
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 24, 4))) = v409
	goto L135
L134:
	;
	goto L135
L135:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 20, 4)))
	if v443 == int32(0) {
		goto L92
	} else {
		goto L136
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 20, 4))) = v443
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 24, 4))) = v409
	goto L92
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v349
	goto L49
L138:
	;
	v479 = v466&int32(-8) + int32(18773620)
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4)))
	v485 = int32(1) << (uint(int32(base.Ui32(v466)>>(uint(int32(3))%32))) % 32)
	if v481&v485 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L139:
	;
	goto L140
L140:
	;
	if base.Ui32(v466) <= base.Ui32(int32(16777215)) {
		goto L145
	} else {
		goto L146
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 12, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 8, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 12, 4))) = v479
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 8, 4))) = v493
	goto L49
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4))) = v485 | v481
	v493 = v479
	goto L141
L143:
	;
	goto L144
L144:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 8, 4)))
	v493 = v492
	goto L141
L145:
	;
	v501 = int32(8)
	v502 = int32(base.Ui32(v466) >> (uint(v501) % 32))
	v505 = int32(16)
	v508 = int32(base.Ui32(v502+int32(1048320))>>(uint(v505)%32)) & v501
	v509 = v502 << (uint(v508) % 32)
	v515 = int32(base.Ui32(v509+int32(520192))>>(uint(v505)%32)) & int32(4)
	v516 = v509 << (uint(v515) % 32)
	v522 = int32(base.Ui32(v516+int32(245760))>>(uint(v505)%32)) & int32(2)
	v528 = int32(base.Ui32(v516<<(uint(v522)%32))>>(uint(int32(15))%32)) - (v508 | v515 | v522)
	v529 = int32(1)
	v539 = v528<<(uint(v529)%32) | int32(base.Ui32(v466)>>(uint(v528+int32(21))%32))&v529 + int32(28)
	goto L147
L146:
	;
	v539 = int32(31)
	goto L147
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 28, 4))) = v539
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 16, 8))) = int64(0)
	v548 = v539<<(uint(int32(2))%32) + int32(18773884)
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4)))
	v552 = int32(1) << (uint(v539) % 32)
	if v550&v552 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4))) = v550 | v552
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 24, 4))) = v548
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 8, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 12, 4))) = v296
	goto L49
L149:
	;
	goto L150
L150:
	;
	if v539 != int32(31) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v570 = int32(25) - int32(base.Ui32(v539)>>(uint(int32(1))%32))
	goto L153
L152:
	;
	v570 = int32(0)
	goto L153
L153:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4)))
	v575 = v466 << (uint(v570) % 32)
	v577 = v572
	goto L155
L154:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 12, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 8, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 12, 4))) = v577
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 8, 4))) = v600
	goto L50
L155:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 4, 4)))
	if v582&int32(-8) == v466 {
		goto L154
	} else {
		goto L157
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592+int32(16))), 0, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 24, 4))) = v577
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 12, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 8, 4))) = v296
	goto L49
L157:
	;
	v592 = v577 + int32(base.Ui32(v575)>>(uint(int32(29))%32))&int32(4)
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 16, 4)))
	if v593 != 0 {
		v575 = v575 << (uint(int32(1)) % 32)
		v577 = v593
		goto L155
	} else {
		goto L158
	}
L158:
	;
	goto L156
L159:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773592, 0, 4)))
	v631 = v630 + v135
	if base.Ui32(v631) <= base.Ui32(v130) {
		v1320 = v625
		goto L35
	} else {
		goto L162
	}
L160:
	;
	goto L161
L161:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4)))
	if v649 == v152 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v633 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v130 | v133&v633 | int32(2)
	v640 = v130 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773604, 0, 4))) = v640
	v643 = v631 - v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773592, 0, 4))) = v643
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 4, 4))) = v643 | v633
	goto L44
L163:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4)))
	v653 = v652 + v135
	if base.Ui32(v653) < base.Ui32(v130) {
		v1320 = v625
		goto L35
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	if v694&int32(2) != 0 {
		v1320 = v625
		goto L35
	} else {
		goto L171
	}
L166:
	;
	v655 = v653 - v130
	if base.Ui32(int32(16)) <= base.Ui32(v655) {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4))) = v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v687
	goto L44
L168:
	;
	v658 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v130 | v133&v658 | int32(2)
	v664 = v130 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 4, 4))) = v655 | v658
	v668 = v653 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 0, 4))) = v655
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 4, 4))) = v670 & int32(-2)
	v687 = v655
	v688 = v664
	goto L167
L169:
	;
	goto L170
L170:
	;
	v674 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133&v674 | v653 | int32(2)
	v680 = v653 + v128
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 4, 4))) = v681 | v674
	v685 = int32(0)
	v687 = v685
	v688 = v685
	goto L167
L171:
	;
	v699 = v694&int32(-8) + v135
	if base.Ui32(v699) < base.Ui32(v130) {
		v1320 = v625
		goto L35
	} else {
		goto L172
	}
L172:
	;
	v701 = v699 - v130
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4)))
	if base.Ui32(v694) <= base.Ui32(int32(255)) {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	if base.Ui32(v701) <= base.Ui32(int32(15)) {
		goto L208
	} else {
		goto L209
	}
L174:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4)))
	if v705 == v702 {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	goto L176
L176:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 24, 4)))
	if v702 != v152 {
		goto L181
	} else {
		goto L182
	}
L177:
	;
	v707 = int32(18773580)
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4))) = v709 & base.I32_rotl(int32(-2), int32(base.Ui32(v694)>>(uint(int32(3))%32)))
	goto L173
L178:
	;
	goto L179
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 8, 4))) = v705
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 12, 4))) = v702
	goto L173
L180:
	;
	if v718 == int32(0) {
		goto L173
	} else {
		goto L193
	}
L181:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 12, 4))) = v702
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 8, 4))) = v720
	v758 = v702
	goto L180
L182:
	;
	goto L183
L183:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 20, 4)))
	if v723 != 0 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v758 = int32(0)
	goto L180
L185:
	;
	v731 = v723
	v732 = v152 + int32(20)
	goto L187
L186:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 16, 4)))
	if v726 == int32(0) {
		goto L184
	} else {
		goto L188
	}
L187:
	;
	__phi736 = v731
	__phi740 = v732
	v736 = __phi736
	v740 = __phi740
	goto L189
L188:
	;
	v731 = v726
	v732 = v152 + int32(16)
	goto L187
L189:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 20, 4)))
	if v751 != 0 {
		__phi736 = v751
		__phi740 = v736 + int32(20)
		v736 = __phi736
		v740 = __phi740
		goto L189
	} else {
		goto L191
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 0, 4))) = int32(0)
	v758 = v736
	goto L180
L191:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 16, 4)))
	if v754 != 0 {
		__phi736 = v754
		__phi740 = v736 + int32(16)
		v736 = __phi736
		v740 = __phi740
		goto L189
	} else {
		goto L192
	}
L192:
	;
	goto L190
L193:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 28, 4)))
	v778 = v776 << (uint(int32(2)) % 32)
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 18773884, 4)))
	if v779 == v152 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 24, 4))) = v718
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 16, 4)))
	if v798 != 0 {
		goto L204
	} else {
		goto L205
	}
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778+int32(18773884))), 0, 4))) = v758
	if v758 != 0 {
		goto L194
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 16, 4)))
	if v152 == v791 {
		goto L200
	} else {
		goto L201
	}
L198:
	;
	v784 = int32(18773584)
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4))) = v786 & base.I32_rotl(int32(-2), v776)
	goto L173
L199:
	;
	if v758 == int32(0) {
		goto L173
	} else {
		goto L203
	}
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 16, 4))) = v758
	goto L199
L201:
	;
	goto L202
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 20, 4))) = v758
	goto L199
L203:
	;
	goto L194
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 16, 4))) = v798
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 24, 4))) = v758
	goto L206
L205:
	;
	goto L206
L206:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 20, 4)))
	if v801 == int32(0) {
		goto L173
	} else {
		goto L207
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 20, 4))) = v801
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 24, 4))) = v758
	goto L173
L208:
	;
	v824 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133&v824 | v699 | int32(2)
	v830 = v128 + v699
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 4, 4))) = v831 | v824
	goto L44
L209:
	;
	goto L210
L210:
	;
	v835 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v130 | v133&v835 | int32(2)
	v841 = v130 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 4, 4))) = v701 | int32(3)
	v845 = v128 + v699
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 4, 4))) = v846 | v835
	v857 = v841 + v701
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 4, 4)))
	if v858&v835 != 0 {
		v975 = v841
		v976 = v701
		goto L213
	} else {
		goto L214
	}
L211:
	;
	goto L44
L212:
	;
	goto L211
L213:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 4, 4)))
	if v984&int32(2) == int32(0) {
		goto L257
	} else {
		goto L258
	}
L214:
	;
	if v858&int32(2) == int32(0) {
		goto L212
	} else {
		goto L215
	}
L215:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 4)))
	v866 = v865 + v701
	v867 = v841 - v865
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4)))
	if v867 != v869 {
		goto L219
	} else {
		goto L220
	}
L216:
	;
	if v885 == int32(0) {
		v975 = v867
		v976 = v866
		goto L213
	} else {
		goto L238
	}
L217:
	;
	v936 = int32(0)
	goto L216
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 8, 4))) = v874
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 12, 4))) = v871
	v975 = v867
	v976 = v866
	goto L213
L219:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 12, 4)))
	if base.Ui32(v865) <= base.Ui32(int32(255)) {
		goto L222
	} else {
		goto L223
	}
L220:
	;
	goto L221
L221:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 4, 4)))
	v918 = int32(3)
	if v917&v918 != v918 {
		v975 = v867
		v976 = v866
		goto L213
	} else {
		goto L237
	}
L222:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 8, 4)))
	if v871 != v874 {
		goto L218
	} else {
		goto L225
	}
L223:
	;
	goto L224
L224:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 24, 4)))
	if v867 != v871 {
		goto L226
	} else {
		goto L227
	}
L225:
	;
	v876 = int32(18773580)
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4))) = v878 & base.I32_rotl(int32(-2), int32(base.Ui32(v865)>>(uint(int32(3))%32)))
	v975 = v867
	v976 = v866
	goto L213
L226:
	;
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4))) = v871
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 8, 4))) = v887
	v936 = v871
	goto L216
L227:
	;
	goto L228
L228:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 20, 4)))
	if v890 != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v898 = v890
	v899 = v867 + int32(20)
	goto L231
L230:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 16, 4)))
	if v893 == int32(0) {
		goto L217
	} else {
		goto L232
	}
L231:
	;
	__phi903 = v898
	__phi904 = v899
	v903 = __phi903
	v904 = __phi904
	goto L233
L232:
	;
	v898 = v893
	v899 = v867 + int32(16)
	goto L231
L233:
	;
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 20, 4)))
	if v911 != 0 {
		__phi903 = v911
		__phi904 = v903 + int32(20)
		v903 = __phi903
		v904 = __phi904
		goto L233
	} else {
		goto L235
	}
L234:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 0, 4))) = int32(0)
	v936 = v903
	goto L216
L235:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 16, 4)))
	if v914 != 0 {
		__phi903 = v914
		__phi904 = v903 + int32(16)
		v903 = __phi903
		v904 = __phi904
		goto L233
	} else {
		goto L236
	}
L236:
	;
	goto L234
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 4, 4))) = v917 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v866
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4))) = v866
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 4, 4))) = v866 | int32(1)
	goto L211
L238:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 28, 4)))
	v947 = v945 << (uint(int32(2)) % 32)
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 18773884, 4)))
	if v948 == v867 {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 24, 4))) = v885
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 16, 4)))
	if v967 != 0 {
		goto L249
	} else {
		goto L250
	}
L240:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947+int32(18773884))), 0, 4))) = v936
	if v936 != 0 {
		goto L239
	} else {
		goto L243
	}
L241:
	;
	goto L242
L242:
	;
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 16, 4)))
	if v867 == v960 {
		goto L245
	} else {
		goto L246
	}
L243:
	;
	v953 = int32(18773584)
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4))) = v955 & base.I32_rotl(int32(-2), v945)
	v975 = v867
	v976 = v866
	goto L213
L244:
	;
	if v936 == int32(0) {
		v975 = v867
		v976 = v866
		goto L213
	} else {
		goto L248
	}
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 16, 4))) = v936
	goto L244
L246:
	;
	goto L247
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 20, 4))) = v936
	goto L244
L248:
	;
	goto L239
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 16, 4))) = v967
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 24, 4))) = v936
	goto L251
L250:
	;
	goto L251
L251:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 20, 4)))
	if v970 == int32(0) {
		v975 = v867
		v976 = v866
		goto L213
	} else {
		goto L252
	}
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 20, 4))) = v970
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 24, 4))) = v936
	v975 = v867
	v976 = v866
	goto L213
L253:
	;
	if base.Ui32(v1145) <= base.Ui32(int32(255)) {
		goto L300
	} else {
		goto L301
	}
L254:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975+v1028)), 0, 4))) = v1028
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 4, 4))) = v1028 | int32(1)
	if v975 != v1012 {
		v1145 = v1028
		goto L253
	} else {
		goto L299
	}
L255:
	;
	if v1045 == int32(0) {
		goto L254
	} else {
		goto L284
	}
L256:
	;
	v1088 = int32(0)
	goto L255
L257:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773604, 0, 4)))
	if v990 == v857 {
		goto L260
	} else {
		goto L261
	}
L258:
	;
	goto L259
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 4, 4))) = v984 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975+v976)), 0, 4))) = v976
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 4, 4))) = v976 | int32(1)
	v1145 = v976
	goto L253
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773604, 0, 4))) = v975
	v994 = int32(18773592)
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773592, 0, 4)))
	v997 = v996 + v976
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773592, 0, 4))) = v997
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 4, 4))) = v997 | int32(1)
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4)))
	if v975 != v1003 {
		goto L212
	} else {
		goto L263
	}
L261:
	;
	goto L262
L262:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4)))
	if v1012 == v857 {
		goto L264
	} else {
		goto L265
	}
L263:
	;
	v1006 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v1006
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4))) = v1006
	goto L211
L264:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4))) = v975
	v1016 = int32(18773588)
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4)))
	v1019 = v1018 + v976
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v1019
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 4, 4))) = v1019 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975+v1019)), 0, 4))) = v1019
	goto L211
L265:
	;
	goto L266
L266:
	;
	v1028 = v984&int32(-8) + v976
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 12, 4)))
	if base.Ui32(v984) <= base.Ui32(int32(255)) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 8, 4)))
	if v1032 == v1029 {
		goto L270
	} else {
		goto L271
	}
L268:
	;
	goto L269
L269:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 24, 4)))
	if v1029 != v857 {
		goto L273
	} else {
		goto L274
	}
L270:
	;
	v1034 = int32(18773580)
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4))) = v1036 & base.I32_rotl(int32(-2), int32(base.Ui32(v984)>>(uint(int32(3))%32)))
	goto L254
L271:
	;
	goto L272
L272:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 8, 4))) = v1032
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1032)), 12, 4))) = v1029
	goto L254
L273:
	;
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 12, 4))) = v1029
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 8, 4))) = v1047
	v1088 = v1029
	goto L255
L274:
	;
	goto L275
L275:
	;
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 20, 4)))
	if v1050 != 0 {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	v1058 = v1050
	v1059 = v857 + int32(20)
	goto L278
L277:
	;
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 16, 4)))
	if v1053 == int32(0) {
		goto L256
	} else {
		goto L279
	}
L278:
	;
	__phi1063 = v1058
	__phi1064 = v1059
	v1063 = __phi1063
	v1064 = __phi1064
	goto L280
L279:
	;
	v1058 = v1053
	v1059 = v857 + int32(16)
	goto L278
L280:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 20, 4)))
	if v1071 != 0 {
		__phi1063 = v1071
		__phi1064 = v1063 + int32(20)
		v1063 = __phi1063
		v1064 = __phi1064
		goto L280
	} else {
		goto L282
	}
L281:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 4))) = int32(0)
	v1088 = v1063
	goto L255
L282:
	;
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 16, 4)))
	if v1074 != 0 {
		__phi1063 = v1074
		__phi1064 = v1063 + int32(16)
		v1063 = __phi1063
		v1064 = __phi1064
		goto L280
	} else {
		goto L283
	}
L283:
	;
	goto L281
L284:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 28, 4)))
	v1099 = v1097 << (uint(int32(2)) % 32)
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099)), 18773884, 4)))
	if v1100 == v857 {
		goto L286
	} else {
		goto L287
	}
L285:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 24, 4))) = v1045
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 16, 4)))
	if v1119 != 0 {
		goto L295
	} else {
		goto L296
	}
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099+int32(18773884))), 0, 4))) = v1088
	if v1088 != 0 {
		goto L285
	} else {
		goto L289
	}
L287:
	;
	goto L288
L288:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 16, 4)))
	if v857 == v1112 {
		goto L291
	} else {
		goto L292
	}
L289:
	;
	v1105 = int32(18773584)
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4))) = v1107 & base.I32_rotl(int32(-2), v1097)
	goto L254
L290:
	;
	if v1088 == int32(0) {
		goto L254
	} else {
		goto L294
	}
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 16, 4))) = v1088
	goto L290
L292:
	;
	goto L293
L293:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 20, 4))) = v1088
	goto L290
L294:
	;
	goto L285
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 16, 4))) = v1119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 24, 4))) = v1088
	goto L297
L296:
	;
	goto L297
L297:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 20, 4)))
	if v1122 == int32(0) {
		goto L254
	} else {
		goto L298
	}
L298:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 20, 4))) = v1122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 24, 4))) = v1088
	goto L254
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v1028
	goto L211
L300:
	;
	v1158 = v1145&int32(-8) + int32(18773620)
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4)))
	v1164 = int32(1) << (uint(int32(base.Ui32(v1145)>>(uint(int32(3))%32))) % 32)
	if v1160&v1164 == int32(0) {
		goto L304
	} else {
		goto L305
	}
L301:
	;
	goto L302
L302:
	;
	if base.Ui32(v1145) <= base.Ui32(int32(16777215)) {
		goto L307
	} else {
		goto L308
	}
L303:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 12, 4))) = v975
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1158)), 8, 4))) = v975
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 12, 4))) = v1158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 8, 4))) = v1172
	goto L211
L304:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4))) = v1164 | v1160
	v1172 = v1158
	goto L303
L305:
	;
	goto L306
L306:
	;
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1158)), 8, 4)))
	v1172 = v1171
	goto L303
L307:
	;
	v1180 = int32(8)
	v1181 = int32(base.Ui32(v1145) >> (uint(v1180) % 32))
	v1184 = int32(16)
	v1187 = int32(base.Ui32(v1181+int32(1048320))>>(uint(v1184)%32)) & v1180
	v1188 = v1181 << (uint(v1187) % 32)
	v1194 = int32(base.Ui32(v1188+int32(520192))>>(uint(v1184)%32)) & int32(4)
	v1195 = v1188 << (uint(v1194) % 32)
	v1201 = int32(base.Ui32(v1195+int32(245760))>>(uint(v1184)%32)) & int32(2)
	v1207 = int32(base.Ui32(v1195<<(uint(v1201)%32))>>(uint(int32(15))%32)) - (v1187 | v1194 | v1201)
	v1208 = int32(1)
	v1218 = v1207<<(uint(v1208)%32) | int32(base.Ui32(v1145)>>(uint(v1207+int32(21))%32))&v1208 + int32(28)
	goto L309
L308:
	;
	v1218 = int32(31)
	goto L309
L309:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 28, 4))) = v1218
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 16, 8))) = int64(0)
	v1227 = v1218<<(uint(int32(2))%32) + int32(18773884)
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4)))
	v1231 = int32(1) << (uint(v1218) % 32)
	if v1229&v1231 == int32(0) {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1227)), 0, 4))) = v975
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4))) = v1229 | v1231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 24, 4))) = v1227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 8, 4))) = v975
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 12, 4))) = v975
	goto L211
L311:
	;
	goto L312
L312:
	;
	if v1218 != int32(31) {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	v1249 = int32(25) - int32(base.Ui32(v1218)>>(uint(int32(1))%32))
	goto L315
L314:
	;
	v1249 = int32(0)
	goto L315
L315:
	;
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1227)), 0, 4)))
	v1254 = v1145 << (uint(v1249) % 32)
	v1256 = v1251
	goto L317
L316:
	;
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279)), 12, 4))) = v975
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 8, 4))) = v975
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 12, 4))) = v1256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 8, 4))) = v1279
	goto L212
L317:
	;
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 4, 4)))
	if v1261&int32(-8) == v1145 {
		goto L316
	} else {
		goto L319
	}
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271+int32(16))), 0, 4))) = v975
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 24, 4))) = v1256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 12, 4))) = v975
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 8, 4))) = v975
	goto L211
L319:
	;
	v1271 = v1256 + int32(base.Ui32(v1254)>>(uint(int32(29))%32))&int32(4)
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 16, 4)))
	if v1272 != 0 {
		v1254 = v1254 << (uint(int32(1)) % 32)
		v1256 = v1272
		goto L317
	} else {
		goto L320
	}
L320:
	;
	goto L318
L321:
	;
	v1341 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18774028), int32(0), 4))), uint32(v1341))
	goto L323
L322:
	;
	goto L323
L323:
	;
	if v1320 != 0 {
		v1380 = v1320 + int32(8)
		goto L11
	} else {
		goto L324
	}
L324:
	;
	v1347 = F_dlmalloc(m, l1)
	mBase = m.M
	v1348 = m.ExcPending
	if v1348 != 0 {
		goto L15
	} else {
		goto L325
	}
L325:
	;
	if v1347 == int32(0) {
		v1380 = int32(0)
		goto L11
	} else {
		goto L326
	}
L326:
	;
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	if v1353&int32(3) != 0 {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	v1356 = int32(-4)
	goto L329
L328:
	;
	v1356 = int32(-8)
	goto L329
L329:
	;
	v1359 = v1356 + v1353&int32(-8)
	if base.Ui32(v1359) < base.Ui32(l1) {
		goto L330
	} else {
		goto L331
	}
L330:
	;
	v1361 = v1359
	goto L332
L331:
	;
	v1361 = l1
	goto L332
L332:
	;
	if v1361 != 0 {
		goto L333
	} else {
		goto L334
	}
L333:
	;
	base.MemoryCopy(m, v1347, l0, v1361)
	goto L335
L334:
	;
	goto L335
L335:
	;
	F_dlfree(m, l0)
	mBase = m.M
	v1380 = v1347
	goto L11
L336:
	;
	return v1380
L337:
	;
	if v1380 != 0 {
		goto L338
	} else {
		goto L339
	}
L338:
	;
	v1386 = int32(0)
	goto L340
L339:
	;
	v1386 = l1
	goto L340
L340:
	;
	if v1386 != 0 {
		goto L336
	} else {
		goto L341
	}
L341:
	;
	if v1380 != 0 {
		goto L342
	} else {
		goto L343
	}
L342:
	;
	v1387 = int32(0)
	if v1380 == v1387 {
		goto L346
	} else {
		goto L347
	}
L343:
	;
	goto L344
L344:
	;
	v1421 = base.AtomicRmwSub64(m, int32(0), int32(18831504), v46)
	goto L336
L345:
	;
	v1413 = base.AtomicRmwAdd64(m, v1387, int32(18831504), base.I64_extend_i32_u(v1409)-v46)
	v1417 = base.AtomicRmwAdd64(m, int32(0), int32(18831520), base.I64_extend_i32_u(l1))
	return v1380
L346:
	;
	v1409 = int32(0)
	goto L345
L347:
	;
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380-int32(4))), 0, 4)))
	v1395 = v1393 & int32(3)
	if v1395 == int32(1) {
		goto L346
	} else {
		goto L348
	}
L348:
	;
	v1398 = int32(-8)
	if v1395 != 0 {
		goto L349
	} else {
		goto L350
	}
L349:
	;
	v1402 = int32(-4)
	goto L351
L350:
	;
	v1402 = v1398
	goto L351
L351:
	;
	v1409 = v1393&v1398 + v1402
	goto L345
}
