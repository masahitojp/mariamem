package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z21buf_read_ahead_linear9page_id_t(m *base.Module, l0 int64) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v93 int64
	_ = v93
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v192 int64
	_ = v192
	var v194 int32
	_ = v194
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v256 int32
	_ = v256
	var v268 int64
	_ = v268
	var v270 int32
	_ = v270
	var v272 int64
	_ = v272
	var v273 int64
	_ = v273
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v289 int64
	_ = v289
	var v290 int64
	_ = v290
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v308 int64
	_ = v308
	var v313 int64
	_ = v313
	var v314 int32
	_ = v314
	var v325 int32
	_ = v325
	var v333 int64
	_ = v333
	var v338 int64
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v350 int64
	_ = v350
	var v357 int64
	_ = v357
	var v362 int64
	_ = v362
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v411 int32
	_ = v411
	var v412 int64
	_ = v412
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v516 int32
	_ = v516
	var v540 int32
	_ = v540
	v2 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(16)
	m.G0 = v24
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621316, 0, 4)))
	if v27 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v24 + int32(16)
	return
L2:
	;
	if base.Ui64(int64(-8589934593)) < base.Ui64(l0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746556, 0, 1))))
	if v33&int32(1) != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 100, 4)))
	goto L5
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	if base.Ui32(int32(base.Ui32(v40)>>(uint(int32(1))%32))) < base.Ui32(v38) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v44 = base.I32_wrap_i64(l0)
	v46 = int32(0)
	v47 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742144), int32(0), 4)))))
	v48 = base.I32_rem_u_s(v44, v47)
	v50 = l0 - base.I64_extend_i32_u(v48)
	v53 = base.I64_extend_i32_u(v47 - int32(1))
	v54 = v50 + v53
	if base.B2i32(v48 == v46)&base.B2i32(l0 != v54) != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v62 = F__ZN11fil_space_t3getEj(m, base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(32))%64))))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return
L9:
	;
	if v62 == int32(0) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v68 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v62, int32(88), 4)))))
	if base.Ui32(v68-int32(1)) < base.Ui32(base.I32_wrap_i64(v54)) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v540 = base.AtomicRmwSub32(m, v62, int32(92), int32(1))
	goto L1
L12:
	;
	if l0 == int64(5) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621316, 0, 4)))
	v78 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742144), int32(0), 4)))))
	if base.Ui64(v54) < base.Ui64(v50) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v373 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v373
	goto L76
L15:
	;
	v357 = v50
	v362 = v54
	goto L14
L16:
	;
	goto L17
L17:
	;
	v81 = int32(64) - v75
	if base.Ui32(v78) < base.Ui32(v81) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v83 = v78
	goto L20
L19:
	;
	v83 = v81
	goto L20
L20:
	;
	v87 = l0 & int64(-4294967296)
	v93 = v50
	v97 = v50
	v98 = v54
	v99 = v2
	v103 = v83
	goto L21
L21:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	v119 = int32(0)
	v120 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742308), int32(0), 4)))))
	v121 = base.I32_rem_u_s(base.I32_wrap_i64(v97)+base.I32_wrap_i64(int64(base.Ui64(v97)>>(uint(int64(32))%64)))*int32(1048577), v120)
	v122 = int32(2)
	v126 = base.I32_div_u_s(v121, int32(15))
	v131 = v110 + v121<<(uint(v122)%32) + v126<<(uint(v122)%32) + int32(4)
	v133 = v131 & int32(-64)
	v136 = v119
	goto L23
L22:
	;
	v357 = v333
	v362 = v338
	goto L14
L23:
	;
	v158 = int32(0)
	v159 = base.AtomicRmwCmpxchg32(m, v133, v158, v136, v136+int32(1))
	v160 = base.B2i32(v159 == v136)
	if v160 == v158 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v160 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	if base.Ui32(v159) < base.Ui32(int32(1073741824)) {
		v136 = v159
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	goto L27
L29:
	;
	F__ZN15page_hash_latch14read_lock_waitEv(m, v133)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L8
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if v170 != 0 {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	goto L31
L33:
	;
	v350 = v97 + int64(1)
	if base.Ui64(v350) <= base.Ui64(v54) {
		v93 = v333
		v97 = v350
		v98 = v338
		v99 = v339
		v103 = v343
		goto L21
	} else {
		goto L74
	}
L34:
	;
	v325 = v103 - int32(1)
	if v325 == int32(0) {
		goto L11
	} else {
		goto L73
	}
L35:
	;
	v221 = base.AtomicLoad32_16u(m, v172, int32(30))
	if l0 == v97 {
		goto L45
	} else {
		goto L46
	}
L36:
	;
	v172 = v170
	goto L39
L37:
	;
	goto L38
L38:
	;
	v218 = base.AtomicRmwSub32(m, v133, int32(0), int32(1))
	if l0 == v97 {
		goto L11
	} else {
		goto L43
	}
L39:
	;
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 8)))
	if v192 == v97 {
		goto L35
	} else {
		goto L41
	}
L40:
	;
	goto L38
L41:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 4)))
	if v194 != 0 {
		v172 = v194
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v308 = v93
	v313 = v98
	v314 = v99
	goto L34
L44:
	;
	if v221 == int32(0) {
		v308 = v289
		v313 = v290
		v314 = v99
		goto L34
	} else {
		goto L65
	}
L45:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 168, 4)))
	if v223 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	v285 = base.AtomicRmwSub32(m, v133, int32(0), int32(1))
	v289 = v93
	v290 = v98
	goto L44
L48:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 172, 4)))
	v227 = v226
	goto L50
L49:
	;
	v227 = v223
	goto L50
L50:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 12, 4)))
	v232 = base.AtomicRmwSub32(m, v133, int32(0), int32(1))
	if v228 == int32(-1) {
		goto L11
	} else {
		goto L51
	}
L51:
	;
	if v229 == int32(-1) {
		goto L11
	} else {
		goto L52
	}
L52:
	;
	v237 = int32(16)
	v240 = int32(-16711936)
	v242 = int32(8)
	v246 = int32(base.Ui32((v229^base.I32_rotr(v229, v237))&v240)>>(uint(v242)%32)) ^ base.I32_rotr(v229, v242)
	v256 = int32(base.Ui32((v228^base.I32_rotr(v228, v237))&v240)>>(uint(v242)%32)) ^ base.I32_rotr(v228, v242)
	if v48 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v270 = base.I32_rem_u_s(base.I32_wrap_i64(v268), v47)
	v272 = v268 - base.I64_extend_i32_u(v270)
	v273 = v272 + v53
	if v273 != v268 {
		goto L60
	} else {
		goto L61
	}
L54:
	;
	if l0 == v54 {
		v268 = l0 + int64(1)
		goto L53
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if v256+int32(1) != v44 {
		goto L11
	} else {
		goto L59
	}
L57:
	;
	if v246-int32(1) != v44 {
		goto L11
	} else {
		goto L58
	}
L58:
	;
	v268 = v87 | base.I64_extend_i32_u(v256)
	goto L53
L59:
	;
	v268 = v87 | base.I64_extend_i32_u(v246)
	goto L53
L60:
	;
	v276 = v270
	goto L62
L61:
	;
	v276 = int32(0)
	goto L62
L62:
	;
	if v276 != 0 {
		goto L11
	} else {
		goto L63
	}
L63:
	;
	v279 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v62, int32(88), 4)))))
	if base.Ui32(v279-int32(1)) < base.Ui32(base.I32_wrap_i64(v273)) {
		goto L11
	} else {
		goto L64
	}
L64:
	;
	v289 = v272
	v290 = v273
	goto L44
L65:
	;
	if v99 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v295 = base.I32_extend16_s(v221 - v99)
	v296 = int32(0)
	if v48 != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	v333 = v289
	v338 = v290
	v339 = v221
	v343 = v103
	goto L33
L69:
	;
	v300 = base.B2i32(v295 < v296)
	goto L71
L70:
	;
	v300 = base.B2i32(v296 < v295)
	goto L71
L71:
	;
	if v300 != 0 {
		v308 = v289
		v313 = v290
		v314 = v221
		goto L34
	} else {
		goto L72
	}
L72:
	;
	goto L68
L73:
	;
	v333 = v308
	v338 = v313
	v339 = v314
	v343 = v325
	goto L33
L74:
	;
	goto L22
L75:
	;
	goto L11
L76:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 192, 4)))
	if v376&int32(16) != 0 {
		v395 = v373
		goto L80
	} else {
		goto L81
	}
L78:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L8
	} else {
		goto L101
	}
L79:
	;
	v411 = int32(0)
	v412 = v357
	goto L86
L80:
	;
	v397 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L78
	} else {
		goto L84
	}
L81:
	;
	v382 = int32(base.Ui32(v376)>>(uint(int32(1))%32)) & int32(7)
	if v382 == int32(0) {
		v395 = v373
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v386 = int32(512) << (uint(v382) % 32)
	v389 = base.AtomicLoad32_8u(m, int32(18739358), int32(0))
	if v389 != int32(1) {
		v403 = v386
		goto L79
	} else {
		goto L83
	}
L83:
	;
	v395 = v386 | int32(1)
	goto L80
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v397
	if v397 == int32(0) {
		goto L75
	} else {
		goto L85
	}
L85:
	;
	v403 = v395
	goto L79
L86:
	;
	if base.Ui64(v362) < base.Ui64(v412) {
		v483 = v411
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v486 = base.AtomicRmwSub32(m, v62, int32(92), int32(1))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	F__ZL22buf_read_release_countP11buf_block_tm(m, v487, v483)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L78
	} else {
		goto L100
	}
L88:
	;
	goto L87
L89:
	;
	v430 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v62, int32(92), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v430) {
		v483 = v411
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	v436 = int32(0)
	v437 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742308), int32(0), 4)))))
	v440 = base.AtomicRmwAdd32(m, v62, int32(92), int32(1))
	v449 = base.I32_rem_u_s(base.I32_wrap_i64(v412)+base.I32_wrap_i64(int64(base.Ui64(v412)>>(uint(int64(32))%64)))*int32(1048577), v437)
	v450 = int32(2)
	v454 = base.I32_div_u_s(v449, int32(15))
	v463 = F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m, v412, v403, v436, v434+v449<<(uint(v450)%32)+v454<<(uint(v450)%32)+int32(4), v62, v24+int32(12), v436)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L78
	} else {
		goto L92
	}
L91:
	;
	v411 = v478
	v412 = v412 + int64(1)
	goto L86
L92:
	;
	if v463 != int32(-1) {
		v478 = v411
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v468 = v411 + int32(1)
	if v403&int32(1) != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v470 = int32(0)
	goto L96
L95:
	;
	v470 = v403
	goto L96
L96:
	;
	if v470 != 0 {
		v478 = v468
		goto L91
	} else {
		goto L97
	}
L97:
	;
	v472 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L78
	} else {
		goto L98
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v472
	if v472 == int32(0) {
		v483 = v468
		goto L88
	} else {
		goto L99
	}
L99:
	;
	v478 = v468
	goto L91
L100:
	;
	goto L1
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z21finalize_schema_tablePv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v3 == int32(0) {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
		if v9 == int32(0) {
			F_my_free(m, v3)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		} else {
			v19 = m.T0[v9].(func(*base.Module, int32) int32)(m, int32(0))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				F_my_free(m, v3)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					return v19
				}
			}
		}
	}
}
func F__Z21mysql_ha_flush_tablesP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = l1
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v9 = F__ZL19mysql_ha_find_matchP3THDP10TABLE_LIST(m, l0, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	if v9 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v13 = v9
	goto L11
L9:
	;
	goto L10
L10:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if v23 != 0 {
		v6 = v23
		goto L4
	} else {
		goto L18
	}
L11:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 524, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v16 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	F__ZL20mysql_ha_close_tableP11SQL_HANDLER(m, v13)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L6
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if v15 != 0 {
		v13 = v15
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	goto L12
L18:
	;
	goto L5
}
func F__Z21mysqld_list_processesP3THDb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v553 int32
	_ = v553
	var v559 int32
	_ = v559
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v675 int32
	_ = v675
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v775 int64
	_ = v775
	var v776 int64
	_ = v776
	var v784 int64
	_ = v784
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v814 int64
	_ = v814
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v871 int64
	_ = v871
	var v877 int64
	_ = v877
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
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
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v915 float64
	_ = v915
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v942 int32
	_ = v942
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v963 int64
	_ = v963
	var v969 int64
	_ = v969
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1039 int32
	_ = v1039
	var v1042 int32
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1066 int32
	_ = v1066
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1091 int32
	_ = v1091
	var v1103 int32
	_ = v1103
	var v1110 int32
	_ = v1110
	var v1122 int32
	_ = v1122
	var v1127 int32
	_ = v1127
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1140 int32
	_ = v1140
	var v1144 int32
	_ = v1144
	var v1148 int32
	_ = v1148
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1170 int32
	_ = v1170
	var v1173 int32
	_ = v1173
	var v1176 int32
	_ = v1176
	var v1182 int32
	_ = v1182
	var v1194 int32
	_ = v1194
	var v1200 int32
	_ = v1200
	var v1207 int32
	_ = v1207
	var v1214 int32
	_ = v1214
	var v1228 int32
	_ = v1228
	var v1230 int32
	_ = v1230
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1246 int32
	_ = v1246
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1267 int32
	_ = v1267
	var v1273 int64
	_ = v1273
	var v1277 int32
	_ = v1277
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1284 float64
	_ = v1284
	var v1286 int64
	_ = v1286
	var v1292 float64
	_ = v1292
	var v1293 float64
	_ = v1293
	var v1296 float64
	_ = v1296
	var v1317 int32
	_ = v1317
	var v1320 int32
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1328 int32
	_ = v1328
	var v1346 int32
	_ = v1346
	var v1352 int32
	_ = v1352
	var v1354 int32
	_ = v1354
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1371 int32
	_ = v1371
	var v1383 int32
	_ = v1383
	var v1390 int32
	_ = v1390
	var v1402 int32
	_ = v1402
	var v1407 int32
	_ = v1407
	var v1413 int32
	_ = v1413
	var v1415 int32
	_ = v1415
	var v1420 int32
	_ = v1420
	var v1424 int32
	_ = v1424
	var v1428 int32
	_ = v1428
	var v1434 int32
	_ = v1434
	var v1437 int32
	_ = v1437
	var v1446 int32
	_ = v1446
	var v1447 int32
	_ = v1447
	var v1450 int32
	_ = v1450
	var v1453 int32
	_ = v1453
	var v1456 int32
	_ = v1456
	var v1462 int32
	_ = v1462
	var v1474 int32
	_ = v1474
	var v1480 int32
	_ = v1480
	var v1487 int32
	_ = v1487
	var v1492 int32
	_ = v1492
	var v1506 int32
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1511 int32
	_ = v1511
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1538 int32
	_ = v1538
	var v1552 int64
	_ = v1552
	var v1554 int64
	_ = v1554
	var v1556 int64
	_ = v1556
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1584 int32
	_ = v1584
	var v1585 int64
	_ = v1585
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1591 int32
	_ = v1591
	var v1610 int32
	_ = v1610
	var v1611 int32
	_ = v1611
	var v1613 int32
	_ = v1613
	v17 = m.G0
	v19 = v17 + int32(-64)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v17 + int32(-28)
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2136, 4)))
	v30 = v28
	goto L3
L2:
	;
	v30 = int32(100)
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = int32(16010256)
	v37 = v17 + int32(-48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v17 + int32(-52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = l0
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	goto L5
L4:
	;
	v1610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	if v1611 != 0 {
		goto L477
	} else {
		goto L478
	}
L5:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 1))))
	goto L8
L7:
	;
	v1584 = int32(m.ExcTag)
	v1585 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
	v1589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	if v1589 != 0 {
		goto L470
	} else {
		goto L471
	}
L8:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v48 = F_alloc_root(m, v46, int32(96))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v48 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L7
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L13:
	;
	v56 = F__ZN4ItemC2EP3THD(m, v48, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4))) = int32(18522012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 56, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 52, 4))) = int32(8695688)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 80, 4))) = int32(16267728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(16266852)
	goto L15
L14:
	;
	goto L15
L15:
	;
	goto L16
L16:
	;
	v75 = F_alloc_root(m, v46, int32(8))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v75 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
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
	goto L25
L22:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
	goto L21
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(18586424)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v75
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v96 + int32(1)
	goto L21
L25:
	;
	v101 = F_alloc_root(m, v46, int32(84))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v101 != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L7
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = int32(8530490)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8))) = int64(0)
	v123 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v101, l0, v17+int32(-16), v17+int32(-8), int32(18485088), int32(6))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L7
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L34
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4))) = v114 << (uint(int32(7)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = int32(16284036)
	goto L32
L34:
	;
	v135 = F_alloc_root(m, v46, int32(8))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v135 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L7
	} else {
		goto L38
	}
L37:
	;
	goto L35
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	goto L43
L40:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = int32(0)
	goto L39
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(18586424)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = v135
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v154
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v156 + int32(1)
	goto L39
L43:
	;
	v161 = F_alloc_root(m, v46, int32(84))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v161 != 0 {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L7
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = int32(8436260)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8))) = int64(0)
	v183 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v161, l0, v17+int32(-16), v17+int32(-8), int32(18485088), int32(6))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L7
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	goto L52
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4))) = v174 << (uint(int32(6)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = int32(16284036)
	goto L50
L52:
	;
	v195 = F_alloc_root(m, v46, int32(8))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	if v195 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L54:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L7
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	goto L61
L58:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = int32(0)
	goto L57
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4))) = v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(18586424)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = v195
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v214
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v216 + int32(1)
	goto L57
L61:
	;
	v221 = F_alloc_root(m, v46, int32(84))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v221 != 0 {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L7
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = int32(8708632)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8))) = int64(0)
	v243 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v221, l0, v17+int32(-16), v17+int32(-8), int32(18485088), int32(6))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L7
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	goto L70
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4))) = v234 << (uint(int32(6)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = int32(16284036)
	goto L68
L70:
	;
	v255 = F_alloc_root(m, v46, int32(8))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v255 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L72:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L7
	} else {
		goto L74
	}
L73:
	;
	goto L71
L74:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L75:
	;
	v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 68, 2))))
	v282 = v280 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 68, 2))) = uint16(v282)
	goto L79
L76:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4))) = int32(0)
	goto L75
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = v221
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = int32(18586424)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = v255
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v274
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v276 + int32(1)
	goto L75
L79:
	;
	v285 = F_alloc_root(m, v46, int32(84))
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v285 != 0 {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L7
	} else {
		goto L83
	}
L82:
	;
	goto L80
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = int32(8663871)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8))) = int64(0)
	v307 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v285, l0, v17+int32(-16), v17+int32(-8), int32(18485088), int32(6))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L7
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	goto L88
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 4, 4))) = v298 << (uint(int32(4)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(16284036)
	goto L86
L88:
	;
	v319 = F_alloc_root(m, v46, int32(8))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v319 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L90:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L7
	} else {
		goto L92
	}
L91:
	;
	goto L89
L92:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L93:
	;
	goto L97
L94:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4))) = int32(0)
	goto L93
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4))) = v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = int32(18586424)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v319
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v338
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v340 + int32(1)
	goto L93
L97:
	;
	v345 = F_alloc_root(m, v46, int32(104))
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	if v345 != 0 {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L7
	} else {
		goto L101
	}
L100:
	;
	goto L98
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L102:
	;
	v353 = F__ZN4ItemC2EP3THD(m, v345, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 88, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 56, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 52, 4))) = int32(8635974)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 4, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 96, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 80, 4))) = int32(16757204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4))) = int32(16756328)
	v372 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 10, 1))) = uint8(v372)
	goto L104
L103:
	;
	goto L104
L104:
	;
	goto L105
L105:
	;
	v376 = F_alloc_root(m, v46, int32(8))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if v376 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L107:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L7
	} else {
		goto L109
	}
L108:
	;
	goto L106
L109:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L110:
	;
	v401 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 10, 1))) = uint8(v401)
	goto L114
L111:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = int32(0)
	goto L110
L112:
	;
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 4, 4))) = v345
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4))) = int32(18586424)
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4))) = v376
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v395
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v397 + int32(1)
	goto L110
L114:
	;
	v404 = F_alloc_root(m, v46, int32(84))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v404 != 0 {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L7
	} else {
		goto L118
	}
L117:
	;
	goto L115
L118:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = int32(8621623)
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8))) = int64(0)
	v426 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v404, l0, v17+int32(-16), v17+int32(-8), int32(18485088), int32(6))
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L7
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	goto L123
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 4, 4))) = v417 * int32(30)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4))) = int32(16284036)
	goto L121
L123:
	;
	v438 = F_alloc_root(m, v46, int32(8))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	if v438 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L125:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L7
	} else {
		goto L127
	}
L126:
	;
	goto L124
L127:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L128:
	;
	v463 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 68, 2))))
	v465 = v463 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 68, 2))) = uint16(v465)
	goto L132
L129:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4))) = int32(0)
	goto L128
L130:
	;
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 4, 4))) = v404
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4))) = int32(18586424)
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4))) = v438
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v457
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v459 + int32(1)
	goto L128
L132:
	;
	v468 = F_alloc_root(m, v46, int32(84))
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	if v468 != 0 {
		goto L137
	} else {
		goto L138
	}
L134:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L7
	} else {
		goto L136
	}
L135:
	;
	goto L133
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L137:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = int32(8544395)
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8))) = int64(0)
	v491 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v468, l0, v17+int32(-16), v17+int32(-8), int32(18485088), int32(6))
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L7
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	goto L141
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 4, 4))) = v476 * v482
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4))) = int32(16284036)
	goto L139
L141:
	;
	v503 = F_alloc_root(m, v46, int32(8))
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	if v503 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L143:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L7
	} else {
		goto L145
	}
L144:
	;
	goto L142
L145:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L146:
	;
	v528 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 68, 2))))
	v530 = v528 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 68, 2))) = uint16(v530)
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 1))))
	if v532&int32(2) == int32(0) {
		goto L150
	} else {
		goto L151
	}
L147:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4))) = int32(0)
	goto L146
L148:
	;
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 4, 4))) = v468
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 4))) = int32(18586424)
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4))) = v503
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v522
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v524 + int32(1)
	goto L146
L150:
	;
	goto L153
L151:
	;
	goto L152
L152:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 36, 4)))
	v606 = m.T0[v605].(func(*base.Module, int32, int32, int32) int32)(m, v43, v17+int32(-28), int32(3))
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L7
	} else {
		goto L170
	}
L153:
	;
	v538 = F_alloc_root(m, v46, int32(96))
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	if v538 != 0 {
		goto L158
	} else {
		goto L159
	}
L155:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L7
	} else {
		goto L157
	}
L156:
	;
	goto L154
L157:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L158:
	;
	v546 = F__ZN4ItemC2EP3THD(m, v538, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 12, 4))) = int32(18522012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 88, 8))) = int64(0)
	v553 = int32(8465504)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 84, 4))) = v553
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 52, 4))) = v553
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 56, 4))) = int32(8)
	v559 = int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 8, 2))) = uint16(v559)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 4, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 80, 4))) = int32(16271500)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4))) = int32(16270624)
	goto L160
L159:
	;
	goto L160
L160:
	;
	goto L161
L161:
	;
	v569 = F_alloc_root(m, v46, int32(8))
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	if v569 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L163:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L7
	} else {
		goto L165
	}
L164:
	;
	goto L162
L165:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L166:
	;
	v594 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 68, 2))))
	v596 = v594 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 68, 2))) = uint16(v596)
	goto L152
L167:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 4))) = int32(0)
	goto L166
L168:
	;
	goto L169
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 4, 4))) = v538
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4))) = int32(18586424)
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 4))) = v569
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v588
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v590 + int32(1)
	goto L166
L170:
	;
	if v606 != 0 {
		goto L4
	} else {
		goto L171
	}
L171:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v608 != 0 {
		goto L4
	} else {
		goto L172
	}
L172:
	;
	v610 = int32(27402808)
	v613 = F___pthread_rwlock_tryrdlock(m, v610)
	mBase = m.M
	if v613 != int32(10) {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	v693 = int32(27402792)
	goto L198
L174:
	;
	goto L173
L175:
	;
	v618 = int32(-100)
	goto L176
L176:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v620 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	v633 = F___pthread_rwlock_tryrdlock(m, v610)
	mBase = m.M
	if v633 != int32(10) {
		goto L174
	} else {
		goto L184
	}
L178:
	;
	goto L177
L179:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	if v623 != 0 {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v624 = base.AtomicFence(m)
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v625 == int32(0) {
		goto L178
	} else {
		goto L181
	}
L181:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	if v628 != 0 {
		goto L178
	} else {
		goto L182
	}
L182:
	;
	v629 = base.AtomicFence(m)
	v631 = v618 + int32(2)
	if v631 != 0 {
		v618 = v631
		goto L176
	} else {
		goto L183
	}
L183:
	;
	goto L178
L184:
	;
	goto L185
L185:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	v640 = int32(2147483647)
	if v639&v640 != v640 {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	goto L174
L187:
	;
	v675 = F___pthread_rwlock_tryrdlock(m, v610)
	mBase = m.M
	if v675 == int32(10) {
		goto L185
	} else {
		goto L197
	}
L188:
	;
	goto L189
L189:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v651 = base.AtomicRmwCmpxchg32(m, v610, int32(4), v647, v647+int32(1))
	if v647 != v651 {
		goto L189
	} else {
		goto L191
	}
L190:
	;
	v653 = int32(-1)
	v655 = base.AtomicRmwCmpxchg32(m, v610, int32(0), v639, v653)
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 8, 4)))
	v658 = F___timedwait(m, v610, v653)
	mBase = m.M
	goto L192
L191:
	;
	goto L190
L192:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v666 = base.AtomicRmwCmpxchg32(m, v610, int32(4), v662, v662-int32(1))
	if v662 != v666 {
		goto L192
	} else {
		goto L194
	}
L193:
	;
	if v658 == int32(0) {
		goto L187
	} else {
		goto L195
	}
L194:
	;
	goto L193
L195:
	;
	if v658 != int32(27) {
		goto L174
	} else {
		goto L196
	}
L196:
	;
	goto L187
L197:
	;
	goto L186
L198:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 0, 4)))
	if v697 == int32(27402796) {
		goto L201
	} else {
		goto L202
	}
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 0, 4))) = int32(16837784)
	v963 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 4, 8))) = v963
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 72, 4))) = int32(18521900)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 64, 8))) = v963
	v969 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 16, 8))) = v969
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 10328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 24, 4))) = v971
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 4, 4)))
	if v973 == int32(0) {
		goto L292
	} else {
		goto L293
	}
L201:
	;
	v733 = int32(27402808)
	goto L219
L202:
	;
	if v697 == int32(0) {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v703 = v697 + int32(8)
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7160, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 7160, 4)))
	v707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 1697, 1))))
	if v707&int32(1) == int32(0) {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 10348, 4)))
	if v713&int32(16) != 0 {
		goto L207
	} else {
		goto L208
	}
L205:
	;
	v722 = v705
	goto L206
L206:
	;
	goto L213
L207:
	;
	v716 = int32(0)
	goto L209
L208:
	;
	v716 = v713
	goto L209
L209:
	;
	if v716 != 0 {
		v693 = v703
		goto L198
	} else {
		goto L210
	}
L210:
	;
	v717 = F__ZNK16Security_context17priv_user_matchesEPKS_(m, v704, v706)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L7
	} else {
		goto L211
	}
L211:
	;
	if v717 == int32(0) {
		v693 = v703
		goto L198
	} else {
		goto L212
	}
L212:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v722 = v721
	goto L206
L213:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 20, 4)))
	v725 = F_alloc_root(m, v723, int32(88))
	mBase = m.M
	v726 = m.ExcPending
	if v726 != 0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v732 = m.ExcPending
	if v732 != 0 {
		goto L7
	} else {
		goto L217
	}
L216:
	;
	goto L200
L217:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L218:
	;
	v769 = m.G0
	v770 = int32(16)
	v771 = v769 - v770
	m.G0 = v771
	v774 = F___clock_gettime(m, int32(1), v771)
	mBase = m.M
	v775 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 8)))
	v776 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 8, 4))))
	m.G0 = v771 + v770
	goto L231
L219:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	v745 = int32(1)
	v749 = v744 & int32(2147483647)
	if v749 != v745 {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	if v756 != 0 {
		goto L228
	} else {
		goto L229
	}
L221:
	;
	v752 = v744 - v745
	goto L223
L222:
	;
	v752 = int32(0)
	goto L223
L223:
	;
	if v749 != int32(2147483647) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v756 = v752
	goto L226
L225:
	;
	v756 = int32(0)
	goto L226
L226:
	;
	v758 = base.AtomicRmwCmpxchg32(m, v733, int32(0), v744, v756)
	if v758 != v744 {
		goto L219
	} else {
		goto L227
	}
L227:
	;
	goto L220
L228:
	;
	goto L218
L229:
	;
	v760 = int32(0)
	if base.B2i32(v743 == v760)&base.B2i32(v760 <= v744) != 0 {
		goto L228
	} else {
		goto L230
	}
L230:
	;
	F___wasilibc_futex_wake_wasix(m, v733, v749)
	mBase = m.M
	goto L228
L231:
	;
	v784 = base.I64_div_u_s(v776+v775*int64(1000000000), int64(1000))
	goto L232
L232:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v37 != v801 {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = int64(-1)
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 556, 4)))
	switch v933 - int32(4) {
	case 0:
		goto L281
	case 1, 2:
		goto L279
	default:
		goto L280
	}
L234:
	;
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 8, 4)))
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 4, 4)))
	if v804 != 0 {
		goto L237
	} else {
		goto L238
	}
L235:
	;
	goto L236
L236:
	;
	goto L233
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 0, 4))) = v803
	goto L239
L238:
	;
	goto L239
L239:
	;
	if v803 != 0 {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 4, 4))) = v806
	goto L242
L241:
	;
	goto L242
L242:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 4, 8))) = int64(0)
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 56, 4)))
	m.T0[v811].(func(*base.Module, int32))(m, v43)
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L7
	} else {
		goto L243
	}
L243:
	;
	v814 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 16, 8)))
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 76, 4)))
	v818 = m.T0[v817].(func(*base.Module, int32, int64, int32) int32)(m, v43, v814, int32(1))
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L7
	} else {
		goto L244
	}
L244:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 44, 4)))
	v821 = F_strlen(m, v820)
	mBase = m.M
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4)))
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 2488, 4)))
	goto L245
L245:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 84, 4)))
	v828 = m.T0[v827].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v43, v820, v821, v823, v825)
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		goto L7
	} else {
		goto L246
	}
L246:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 48, 4)))
	v831 = F_strlen(m, v830)
	mBase = m.M
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 2488, 4)))
	goto L247
L247:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 84, 4)))
	v838 = m.T0[v837].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v43, v830, v831, v833, v835)
	mBase = m.M
	v839 = m.ExcPending
	if v839 != 0 {
		goto L7
	} else {
		goto L248
	}
L248:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 52, 4)))
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	F__ZN8Protocol20store_string_or_nullEPKcPK15charset_info_st(m, v43, v840, v842)
	mBase = m.M
	v844 = m.ExcPending
	if v844 != 0 {
		goto L7
	} else {
		goto L249
	}
L249:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 56, 4)))
	if v845 != 0 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	v871 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 32, 8)))
	if v871 == int64(0) {
		goto L259
	} else {
		goto L260
	}
L251:
	;
	v846 = F_strlen(m, v845)
	mBase = m.M
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4)))
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 2488, 4)))
	goto L254
L252:
	;
	goto L253
L253:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 40, 4)))
	v857 = v855 << (uint(int32(3)) % 32)
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 16825584, 4)))
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857+int32(16825584))), 4, 4)))
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4)))
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 2488, 4)))
	goto L256
L254:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 84, 4)))
	v853 = m.T0[v852].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v43, v845, v846, v848, v850)
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L7
	} else {
		goto L255
	}
L255:
	;
	goto L250
L256:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 84, 4)))
	v868 = m.T0[v867].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v43, v858, v861, v863, v865)
	mBase = m.M
	v869 = m.ExcPending
	if v869 != 0 {
		goto L7
	} else {
		goto L257
	}
L257:
	;
	goto L250
L258:
	;
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 60, 4)))
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	F__ZN8Protocol20store_string_or_nullEPKcPK15charset_info_st(m, v43, v886, v888)
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L7
	} else {
		goto L264
	}
L259:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 60, 4)))
	v884 = m.T0[v883].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v885 = m.ExcPending
	if v885 != 0 {
		goto L7
	} else {
		goto L263
	}
L260:
	;
	if base.Ui64(v784) <= base.Ui64(v871) {
		goto L259
	} else {
		goto L261
	}
L261:
	;
	v877 = base.I64_div_u_s(v784-v871, int64(1000000))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 72, 4)))
	v880 = m.T0[v879].(func(*base.Module, int32, int64) int32)(m, v43, v877)
	mBase = m.M
	v881 = m.ExcPending
	if v881 != 0 {
		goto L7
	} else {
		goto L262
	}
L262:
	;
	goto L258
L263:
	;
	goto L258
L264:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 68, 4)))
	if v891 == int32(0) {
		goto L266
	} else {
		goto L267
	}
L265:
	;
	v910 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 1))))
	if v910&int32(2) == int32(0) {
		goto L272
	} else {
		goto L273
	}
L266:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 60, 4)))
	v907 = m.T0[v906].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v908 = m.ExcPending
	if v908 != 0 {
		goto L7
	} else {
		goto L271
	}
L267:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 64, 4)))
	if v894 == int32(0) {
		goto L266
	} else {
		goto L268
	}
L268:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 72, 4)))
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 2488, 4)))
	goto L269
L269:
	;
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 84, 4)))
	v902 = m.T0[v901].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v43, v894, v891, v897, v899)
	mBase = m.M
	v903 = m.ExcPending
	if v903 != 0 {
		goto L7
	} else {
		goto L270
	}
L270:
	;
	goto L265
L271:
	;
	goto L265
L272:
	;
	v915 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 80, 8)))
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 92, 4)))
	v919 = m.T0[v918].(func(*base.Module, int32, float64, int32) int32)(m, v43, v915, int32(3))
	mBase = m.M
	v920 = m.ExcPending
	if v920 != 0 {
		goto L7
	} else {
		goto L275
	}
L273:
	;
	goto L274
L274:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 40, 4)))
	v923 = m.T0[v922].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v924 = m.ExcPending
	if v924 != 0 {
		goto L7
	} else {
		goto L276
	}
L275:
	;
	goto L274
L276:
	;
	if v923 == int32(0) {
		goto L232
	} else {
		goto L277
	}
L277:
	;
	goto L236
L278:
	;
	goto L4
L279:
	;
	goto L278
L280:
	;
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4)))
	if v942 != 0 {
		goto L284
	} else {
		goto L285
	}
L281:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4)))
	if v936 != 0 {
		goto L279
	} else {
		goto L282
	}
L282:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 552, 4)))
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 688, 4)))
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 552, 4))) = v937 + v939
	goto L278
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 552, 4))) = v948
	v952 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 564, 1))))
	if v952 != 0 {
		goto L287
	} else {
		goto L288
	}
L284:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 536, 8))) = int64(0)
	v948 = int32(0)
	goto L283
L285:
	;
	goto L286
L286:
	;
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 688, 4)))
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 60, 4)))
	v948 = v947
	goto L283
L287:
	;
	v953 = int32(4)
	goto L289
L288:
	;
	v953 = int32(2)
	goto L289
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 556, 4))) = v953
	if v952 == int32(0) {
		goto L279
	} else {
		goto L290
	}
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 560, 4))) = int32(4)
	goto L279
L291:
	;
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 20, 4)))
	v989 = F_strdup_root(m, v988, v986)
	mBase = m.M
	v990 = m.ExcPending
	if v990 != 0 {
		goto L7
	} else {
		goto L299
	}
L292:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 10348, 4)))
	if v984 != 0 {
		goto L296
	} else {
		goto L297
	}
L293:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547048, 0, 4)))
	if v973 == v977 {
		goto L292
	} else {
		goto L294
	}
L294:
	;
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547052, 0, 4)))
	if v973 != v980 {
		v986 = v973
		goto L291
	} else {
		goto L295
	}
L295:
	;
	goto L292
L296:
	;
	v985 = int32(8530433)
	goto L298
L297:
	;
	v985 = int32(8530469)
	goto L298
L298:
	;
	v986 = v985
	goto L291
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 44, 4))) = v989
	v992 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7412, 2))))
	if v992 == int32(0) {
		goto L301
	} else {
		goto L302
	}
L300:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 40, 4))) = v1039
	v1042 = v697 + int32(5216)
	v1048 = int32(0)
	goto L320
L301:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 20, 4)))
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 1688, 4)))
	v1026 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 0, 1))))
	if v1026 != 0 {
		goto L311
	} else {
		goto L312
	}
L302:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 4)))
	if v995 == int32(0) {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 8, 4)))
	if v998 == int32(0) {
		goto L301
	} else {
		goto L306
	}
L304:
	;
	goto L305
L305:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 7160, 4)))
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 1688, 4)))
	v1004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 0, 1))))
	if v1004 == int32(0) {
		goto L301
	} else {
		goto L307
	}
L306:
	;
	goto L305
L307:
	;
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 20, 4)))
	v1009 = F_alloc_root(m, v1007, int32(65))
	mBase = m.M
	v1010 = m.ExcPending
	if v1010 != 0 {
		goto L7
	} else {
		goto L308
	}
L308:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 48, 4))) = v1009
	if v1009 == int32(0) {
		goto L300
	} else {
		goto L309
	}
L309:
	;
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 1688, 4)))
	v1015 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7412, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v1015
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v1014
	v1020 = F_my_snprintf(m, v1009, int32(64), int32(8429176), v19)
	mBase = m.M
	v1021 = m.ExcPending
	if v1021 != 0 {
		goto L7
	} else {
		goto L310
	}
L310:
	;
	goto L300
L311:
	;
	v1031 = v1025
	goto L313
L312:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 4)))
	if v1027 != 0 {
		goto L314
	} else {
		goto L315
	}
L313:
	;
	v1032 = F_strdup_root(m, v1024, v1031)
	mBase = m.M
	v1033 = m.ExcPending
	if v1033 != 0 {
		goto L7
	} else {
		goto L317
	}
L314:
	;
	v1029 = v1027
	goto L316
L315:
	;
	v1029 = int32(8953159)
	goto L316
L316:
	;
	v1031 = v1029
	goto L313
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 48, 4))) = v1032
	goto L300
L318:
	;
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7404, 4)))
	if v1317 == int32(0) {
		v1538 = int32(8953159)
		goto L400
	} else {
		goto L401
	}
L319:
	;
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 10404, 4)))
	v1240 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 52, 4))) = v1240
	if base.Ui32(int32(3)) < base.Ui32(v1239) {
		goto L374
	} else {
		goto L375
	}
L320:
	;
	v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 0, 1))))
	if v1066&int32(15) == int32(0) {
		goto L323
	} else {
		goto L324
	}
L321:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 80, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 56, 4))) = int32(8408980)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 52, 4))) = int32(8953159)
	goto L318
L322:
	;
	if v1207 == int32(0) {
		goto L319
	} else {
		goto L369
	}
L323:
	;
	v1072 = int32(10)
	v1074 = base.AtomicRmwCmpxchg32(m, v1042, int32(4), int32(0), v1072)
	v1207 = v1074 & v1072
	goto L322
L324:
	;
	goto L325
L325:
	;
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 0, 4)))
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 4, 4)))
	v1080 = v1078 & int32(1073741823)
	v1081 = m.G1
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081+int32(4))), 0, 4)))
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 20, 4)))
	if v1080 != v1085 {
		goto L330
	} else {
		goto L331
	}
L326:
	;
	v1207 = v1200
	goto L322
L327:
	;
	v1200 = v1194
	goto L326
L328:
	;
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 16, 4))) = v1170
	v1173 = v1084 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 12, 4))) = v1173
	v1176 = v697 + int32(5232)
	if v1170 != v1173 {
		goto L365
	} else {
		goto L366
	}
L329:
	;
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 8, 4)))
	if v1157 == int32(0) {
		v1167 = v1154
		goto L328
	} else {
		goto L361
	}
L330:
	;
	v1110 = int32(56)
	if v1080 == int32(1073741822) {
		v1194 = v1110
		goto L327
	} else {
		goto L337
	}
L331:
	;
	if v1077&int32(8) == int32(0) {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	if v1077&int32(3) != int32(1) {
		goto L330
	} else {
		goto L335
	}
L333:
	;
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 20, 4)))
	if int32(0) <= v1091 {
		goto L332
	} else {
		goto L334
	}
L334:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 20, 4))) = int32(0)
	v1154 = v1078 & int32(1073741824)
	goto L329
L335:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v1103) {
		v1194 = int32(6)
		goto L327
	} else {
		goto L336
	}
L336:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 20, 4))) = v1103 + int32(1)
	v1200 = int32(0)
	goto L326
L337:
	;
	if v1080 == int32(0) {
		goto L339
	} else {
		goto L340
	}
L338:
	;
	if v1077&int32(128) != 0 {
		goto L344
	} else {
		goto L345
	}
L339:
	;
	if v1078 == int32(0) {
		goto L338
	} else {
		goto L342
	}
L340:
	;
	goto L341
L341:
	;
	v1200 = int32(10)
	goto L326
L342:
	;
	if v1077&int32(4) != 0 {
		goto L338
	} else {
		goto L343
	}
L343:
	;
	goto L341
L344:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 76, 4)))
	if v1122 == int32(0) {
		goto L347
	} else {
		goto L348
	}
L345:
	;
	v1135 = v1085
	goto L346
L346:
	;
	v1140 = base.AtomicRmwCmpxchg32(m, v1042, int32(4), v1078, v1135|v1078&int32(1073741824))
	if v1078 != v1140 {
		goto L353
	} else {
		goto L354
	}
L347:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 76, 4))) = int32(-12)
	goto L349
L348:
	;
	goto L349
L349:
	;
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 80, 4))) = v697 + int32(5232)
	if v1127 != 0 {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v1133 = v1085 | int32(-2147483648)
	goto L352
L351:
	;
	v1133 = v1085
	goto L352
L352:
	;
	v1135 = v1133
	goto L346
L353:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 80, 4))) = int32(0)
	v1144 = int32(12)
	if v1077&v1144 == v1144 {
		goto L356
	} else {
		goto L357
	}
L354:
	;
	goto L355
L355:
	;
	if v1077&int32(8) == int32(0) {
		v1167 = v1078
		goto L328
	} else {
		goto L360
	}
L356:
	;
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 8, 4)))
	if v1148 != 0 {
		v1194 = v1110
		goto L327
	} else {
		goto L359
	}
L357:
	;
	goto L358
L358:
	;
	v1200 = int32(10)
	goto L326
L359:
	;
	goto L358
L360:
	;
	v1154 = v1078
	goto L329
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 80, 4))) = int32(0)
	if v1077&int32(4) != 0 {
		goto L362
	} else {
		goto L363
	}
L362:
	;
	v1166 = int32(56)
	goto L364
L363:
	;
	v1166 = int32(10)
	goto L364
L364:
	;
	v1200 = v1166
	goto L326
L365:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170-int32(4))), 0, 4))) = v1176
	goto L367
L366:
	;
	goto L367
L367:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 72, 4))) = v1176
	v1182 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 80, 4))) = v1182
	if v1167 == v1182 {
		v1194 = v1182
		goto L327
	} else {
		goto L368
	}
L368:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 20, 4))) = int32(0)
	v1194 = int32(62)
	goto L327
L369:
	;
	v1214 = int32(-200)
	goto L370
L370:
	;
	v1228 = v1214 + int32(10)
	if v1228 != 0 {
		v1214 = v1228
		goto L370
	} else {
		goto L372
	}
L371:
	;
	v1230 = v1048 + int32(1)
	if v1230 != int32(100) {
		v1048 = v1230
		goto L320
	} else {
		goto L373
	}
L372:
	;
	goto L371
L373:
	;
	goto L321
L374:
	;
	v1246 = int32(8682867)
	goto L376
L375:
	;
	v1246 = v1240
	goto L376
L376:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 56, 4))) = v1246
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 100, 4)))
	if v1248 != 0 {
		goto L377
	} else {
		goto L378
	}
L377:
	;
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 20, 4)))
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 104, 4)))
	v1252 = F_strmake_root(m, v1250, v1248, v1251)
	mBase = m.M
	v1253 = m.ExcPending
	if v1253 != 0 {
		goto L7
	} else {
		goto L380
	}
L378:
	;
	goto L379
L379:
	;
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 64, 4)))
	if v1255 != 0 {
		goto L381
	} else {
		goto L382
	}
L380:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 52, 4))) = v1252
	goto L379
L381:
	;
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 20, 4)))
	v1258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 68, 4)))
	if base.Ui32(v1258) < base.Ui32(v1259) {
		goto L384
	} else {
		goto L385
	}
L382:
	;
	goto L383
L383:
	;
	v1273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7504, 8)))
	if v1273 != int64(0) {
		goto L391
	} else {
		goto L392
	}
L384:
	;
	v1261 = v1258
	goto L386
L385:
	;
	v1261 = v1259
	goto L386
L386:
	;
	v1262 = F_strmake_root(m, v1257, v1255, v1261)
	mBase = m.M
	v1263 = m.ExcPending
	if v1263 != 0 {
		goto L7
	} else {
		goto L387
	}
L387:
	;
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 72, 4))) = v1264
	if v1262 != 0 {
		goto L388
	} else {
		goto L389
	}
L388:
	;
	v1267 = v1261
	goto L390
L389:
	;
	v1267 = int32(0)
	goto L390
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 68, 4))) = v1267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 64, 4))) = v1262
	goto L383
L391:
	;
	v1277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7484, 4)))
	v1279 = int32(1)
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7488, 4)))
	if base.Ui32(v1280) <= base.Ui32(v1279) {
		goto L394
	} else {
		goto L395
	}
L392:
	;
	goto L393
L393:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 80, 8))) = int64(0)
	goto L318
L394:
	;
	v1283 = v1279
	goto L396
L395:
	;
	v1283 = v1280
	goto L396
L396:
	;
	v1284 = base.F64_convert_i32_u(v1283)
	v1286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7496, 8)))
	v1292 = float64(100)
	v1293 = base.F64_mul(base.F64_add(base.F64_div(base.F64_convert_i32_u(v1277), v1284), base.F64_div(base.F64_div(base.F64_convert_i64_u(v1286), base.F64_convert_i64_u(v1273)), v1284)), v1292)
	if base.F64_gt(v1293, v1292) != 0 {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	v1296 = float64(100)
	goto L399
L398:
	;
	v1296 = v1293
	goto L399
L399:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 80, 8))) = v1296
	goto L318
L400:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 60, 4))) = v1538
	v1552 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7448, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 32, 8))) = v1552
	v1554 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7464, 8)))
	if base.Ui64(v1554) < base.Ui64(v1552) {
		goto L464
	} else {
		goto L465
	}
L401:
	;
	v1320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7164, 4)))
	if v1320 != 0 {
		v1538 = v1320
		goto L400
	} else {
		goto L402
	}
L402:
	;
	v1322 = v697 + int32(5244)
	v1328 = int32(0)
	goto L404
L403:
	;
	v1538 = int32(8953159)
	goto L400
L404:
	;
	v1346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 0, 1))))
	if v1346&int32(15) == int32(0) {
		goto L407
	} else {
		goto L408
	}
L405:
	;
	v1511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 7396, 4)))
	if v1511 == int32(0) {
		goto L460
	} else {
		goto L461
	}
L406:
	;
	if v1487 != 0 {
		goto L453
	} else {
		goto L454
	}
L407:
	;
	v1352 = int32(10)
	v1354 = base.AtomicRmwCmpxchg32(m, v1322, int32(4), int32(0), v1352)
	v1487 = v1354 & v1352
	goto L406
L408:
	;
	goto L409
L409:
	;
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 0, 4)))
	v1358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 4, 4)))
	v1360 = v1358 & int32(1073741823)
	v1361 = m.G1
	v1364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1361+int32(4))), 0, 4)))
	v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 20, 4)))
	if v1360 != v1365 {
		goto L414
	} else {
		goto L415
	}
L410:
	;
	v1487 = v1480
	goto L406
L411:
	;
	v1480 = v1474
	goto L410
L412:
	;
	v1450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 16, 4))) = v1450
	v1453 = v1364 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 12, 4))) = v1453
	v1456 = v697 + int32(5260)
	if v1450 != v1453 {
		goto L449
	} else {
		goto L450
	}
L413:
	;
	v1437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 8, 4)))
	if v1437 == int32(0) {
		v1447 = v1434
		goto L412
	} else {
		goto L445
	}
L414:
	;
	v1390 = int32(56)
	if v1360 == int32(1073741822) {
		v1474 = v1390
		goto L411
	} else {
		goto L421
	}
L415:
	;
	if v1357&int32(8) == int32(0) {
		goto L416
	} else {
		goto L417
	}
L416:
	;
	if v1357&int32(3) != int32(1) {
		goto L414
	} else {
		goto L419
	}
L417:
	;
	v1371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 20, 4)))
	if int32(0) <= v1371 {
		goto L416
	} else {
		goto L418
	}
L418:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 20, 4))) = int32(0)
	v1434 = v1358 & int32(1073741824)
	goto L413
L419:
	;
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v1383) {
		v1474 = int32(6)
		goto L411
	} else {
		goto L420
	}
L420:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 20, 4))) = v1383 + int32(1)
	v1480 = int32(0)
	goto L410
L421:
	;
	if v1360 == int32(0) {
		goto L423
	} else {
		goto L424
	}
L422:
	;
	if v1357&int32(128) != 0 {
		goto L428
	} else {
		goto L429
	}
L423:
	;
	if v1358 == int32(0) {
		goto L422
	} else {
		goto L426
	}
L424:
	;
	goto L425
L425:
	;
	v1480 = int32(10)
	goto L410
L426:
	;
	if v1357&int32(4) != 0 {
		goto L422
	} else {
		goto L427
	}
L427:
	;
	goto L425
L428:
	;
	v1402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 76, 4)))
	if v1402 == int32(0) {
		goto L431
	} else {
		goto L432
	}
L429:
	;
	v1415 = v1365
	goto L430
L430:
	;
	v1420 = base.AtomicRmwCmpxchg32(m, v1322, int32(4), v1358, v1415|v1358&int32(1073741824))
	if v1358 != v1420 {
		goto L437
	} else {
		goto L438
	}
L431:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 76, 4))) = int32(-12)
	goto L433
L432:
	;
	goto L433
L433:
	;
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 80, 4))) = v697 + int32(5260)
	if v1407 != 0 {
		goto L434
	} else {
		goto L435
	}
L434:
	;
	v1413 = v1365 | int32(-2147483648)
	goto L436
L435:
	;
	v1413 = v1365
	goto L436
L436:
	;
	v1415 = v1413
	goto L430
L437:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 80, 4))) = int32(0)
	v1424 = int32(12)
	if v1357&v1424 == v1424 {
		goto L440
	} else {
		goto L441
	}
L438:
	;
	goto L439
L439:
	;
	if v1357&int32(8) == int32(0) {
		v1447 = v1358
		goto L412
	} else {
		goto L444
	}
L440:
	;
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 8, 4)))
	if v1428 != 0 {
		v1474 = v1390
		goto L411
	} else {
		goto L443
	}
L441:
	;
	goto L442
L442:
	;
	v1480 = int32(10)
	goto L410
L443:
	;
	goto L442
L444:
	;
	v1434 = v1358
	goto L413
L445:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 80, 4))) = int32(0)
	if v1357&int32(4) != 0 {
		goto L446
	} else {
		goto L447
	}
L446:
	;
	v1446 = int32(56)
	goto L448
L447:
	;
	v1446 = int32(10)
	goto L448
L448:
	;
	v1480 = v1446
	goto L410
L449:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450-int32(4))), 0, 4))) = v1456
	goto L451
L450:
	;
	goto L451
L451:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 72, 4))) = v1456
	v1462 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 80, 4))) = v1462
	if v1447 == v1462 {
		v1474 = v1462
		goto L411
	} else {
		goto L452
	}
L452:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 20, 4))) = int32(0)
	v1474 = int32(62)
	goto L411
L453:
	;
	v1492 = int32(-200)
	goto L456
L454:
	;
	goto L455
L455:
	;
	goto L405
L456:
	;
	v1506 = v1492 + int32(10)
	if v1506 != 0 {
		v1492 = v1506
		goto L456
	} else {
		goto L458
	}
L457:
	;
	v1508 = v1328 + int32(1)
	if v1508 != int32(100) {
		v1328 = v1508
		goto L404
	} else {
		goto L459
	}
L458:
	;
	goto L457
L459:
	;
	goto L403
L460:
	;
	v1514 = F___pthread_mutex_unlock(m, v1322)
	mBase = m.M
	goto L403
L461:
	;
	goto L462
L462:
	;
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 96, 4)))
	v1516 = F___pthread_mutex_unlock(m, v1322)
	mBase = m.M
	if v1515 != 0 {
		v1538 = int32(8663315)
		goto L400
	} else {
		goto L463
	}
L463:
	;
	goto L403
L464:
	;
	v1556 = v1552
	goto L466
L465:
	;
	v1556 = v1554
	goto L466
L466:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 32, 8))) = v1556
	if v1207 == int32(0) {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	v1560 = F___pthread_mutex_unlock(m, v1042)
	mBase = m.M
	goto L469
L468:
	;
	goto L469
L469:
	;
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1561)), 4, 4))) = v725 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 8, 4))) = v1561
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v725
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 4, 4))) = v17 + int32(-52)
	v693 = v703
	goto L198
L470:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1589)), 0, 4))) = v1588
	goto L472
L471:
	;
	goto L472
L472:
	;
	if v1588 != 0 {
		goto L473
	} else {
		goto L474
	}
L473:
	;
	v1591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 4, 4))) = v1591
	goto L475
L474:
	;
	goto L475
L475:
	;
	{
		m.ExcTag = uint32(v1584)
		m.ExcVals[0] = uint64(v1585)
		m.ExcPending = 1
	}
	goto L476
L476:
	;
	return
L477:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 0, 4))) = v1610
	goto L479
L478:
	;
	goto L479
L479:
	;
	if v1610 != 0 {
		goto L480
	} else {
		goto L481
	}
L480:
	;
	v1613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1610)), 4, 4))) = v1613
	goto L482
L481:
	;
	goto L482
L482:
	;
	m.G0 = v19 - int32(-64)
	return
}
func F__Z21pars_update_statementP10upd_node_tP10sym_node_tPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v301 int32
	_ = v301
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v514 int32
	_ = v514
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	F__ZL23pars_retrieve_table_defP10sym_node_t(m, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(188978561024)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
	if l1 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v53 != 0 {
		goto L17
	} else {
		goto L18
	}
L4:
	;
	F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, int32(0), l1)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
	v37 = F__Z15sel_node_createP16mem_block_info_t(m, v36)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
	v50 = v31
	goto L3
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 40, 8))) = int64(0)
	v41 = int32(0)
	v44 = F__Z21pars_select_statementP10sel_node_tP10sym_node_tPvP15pars_res_word_tS5_P12order_node_t(m, v37, v14, l2, v41, int32(18639676), v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = l0
	v50 = v44
	goto L3
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760498), int32(8702836), int32(1204))
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L1
	} else {
		goto L135
	}
L11:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8774852), int32(8702836), int32(1224))
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L1
	} else {
		goto L134
	}
L12:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759973), int32(8702836), int32(1223))
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L1
	} else {
		goto L133
	}
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8774884), int32(8702836), int32(1222))
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L1
	} else {
		goto L132
	}
L14:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820443), int32(8702836), int32(1221))
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L1
	} else {
		goto L131
	}
L15:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8887042), int32(8702836), int32(1203))
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L1
	} else {
		goto L130
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v531
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v533 != 0 {
		goto L120
	} else {
		goto L121
	}
L17:
	;
	if v52 != 0 {
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if v52 == int32(0) {
		goto L10
	} else {
		goto L22
	}
L20:
	;
	if v53 == int32(1) {
		v531 = int32(0)
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L10
L22:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 92, 4)))
	v67 = int32(0)
	v69 = v52
	v70 = int32(32)
	goto L23
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4)))
	F__ZL24pars_resolve_exp_columnsP10sym_node_tPv(m, v61, v79)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	v103 = v95 - int32(4)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 52, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(24))), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4)))
	v114 = v113 + v95
	if base.Ui32(v110) < base.Ui32(v114) {
		goto L31
	} else {
		goto L32
	}
L25:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 4)))
	F__ZL24pars_resolve_exp_columnsP10sym_node_tPv(m, v61, v82)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 4)))
	F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, int32(0), v86)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 4)))
	F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv(m, int32(1), v63, l0+int32(80), int32(0), v91)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v95 = v70 + int32(32)
	v97 = v67 + int32(1)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(8))), 0, 4)))
	if v100 != 0 {
		v67 = v97
		v69 = v100
		v70 = v95
		goto L23
	} else {
		goto L29
	}
L29:
	;
	goto L24
L30:
	;
	if v103 != 0 {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	v116 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v106, v103)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L1
	} else {
		goto L34
	}
L32:
	;
	v124 = v107
	v125 = v114
	v126 = v113
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(36))), 0, 4))) = v125
	v132 = v124 + v126
	goto L30
L34:
	;
	if v116 == int32(0) {
		v132 = int32(0)
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+int32(36))), 0, 4)))
	v124 = v116
	v125 = v122 + v95
	v126 = v122
	goto L33
L36:
	;
	base.MemoryFill(m, v132, int32(0), v103)
	goto L38
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 4))) = v132 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v106
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v132
	if v97 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425+int32(12))), 0, 4)))
	if v438 != 0 {
		goto L107
	} else {
		goto L108
	}
L40:
	;
	v425 = v132
	v434 = int32(2)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v147 = v63 + int32(40)
	v151 = v97
	v156 = int32(0)
	v158 = v52
	v162 = int32(2)
	goto L43
L43:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 16, 4)))
	v165 = v164 + v156
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 36, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 84, 4)))
	goto L47
L44:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v425 = v421
	v434 = v413
	goto L39
L45:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 2))) = uint16(v314)
	v318 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(2))), 0, 2))) = uint16(v318)
	v321 = v165 + int32(24)
	v325 = v314 & int32(65535) * int32(12)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325+v326)), 0, 4)))
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 1))))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	v333 = v329 | v330&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v333
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(20))), 0, 4))) = v337
	v341 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 5, 2))))
	v344 = v333&int32(-16776961) | v341<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v344
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4)))
	v351 = v344&int32(-117440513) | v348&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v351
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v351&int32(-939524097) | v355&int32(939524096)
	v360 = int32(4)
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v360)), 0, 4))) = v362
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v325)), 0, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+v360)), 0, 4)))
	v371 = v369 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v371) {
		goto L96
	} else {
		goto L97
	}
L47:
	;
	goto L48
L48:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
	goto L51
L49:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 1))))
	if v185&int32(64) != 0 {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	goto L52
L52:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 52, 4)))
	v183 = v180 + v167*int32(20)
	goto L49
L53:
	;
	v314 = v301
	goto L45
L54:
	;
	v188 = int32(-1)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 28, 4)))
	v193 = int32(base.Ui32(v189)>>(uint(int32(20))%32)) & int32(1023)
	if v193 == int32(0) {
		v301 = v188
		goto L53
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(32))), 0, 4)))
	v221 = v219 & int32(1023)
	if v221 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L57:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 4)))
	v198 = int32(0)
	v201 = v196
	goto L58
L58:
	;
	v207 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(8))), 0, 2))))
	if v207&int32(4095) != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v301 = v188
	goto L53
L60:
	;
	v215 = v198 + int32(1)
	if v193 != v215 {
		v198 = v215
		v201 = v201 + int32(12)
		goto L58
	} else {
		goto L63
	}
L61:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	if v210 != v183 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v314 = v198
	goto L45
L63:
	;
	goto L59
L64:
	;
	v301 = int32(-1)
	goto L53
L65:
	;
	goto L67
L67:
	;
	goto L68
L68:
	;
	goto L77
L77:
	;
	goto L78
L78:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 4)))
	v272 = int32(0)
	v274 = v269
	goto L86
L86:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	if v278 == v183 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	goto L64
L88:
	;
	v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(8))), 0, 2))))
	if v282&int32(4095) == int32(0) {
		v301 = v272
		goto L53
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v290 = v272 + int32(1)
	if v221 != v290 {
		v272 = v290
		v274 = v274 + int32(12)
		goto L86
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	goto L87
L93:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(8))), 0, 4)))
	v420 = v151 - int32(1)
	if v420 != 0 {
		v151 = v420
		v156 = v156 + int32(32)
		v158 = v418
		v162 = v413
		goto L43
	} else {
		goto L105
	}
L94:
	;
	v413 = int32(0)
	goto L93
L95:
	;
	if v369&int32(16776960) != 0 {
		v413 = v162
		goto L93
	} else {
		goto L104
	}
L96:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574696), int32(222))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L1
	} else {
		goto L103
	}
L97:
	;
	v375 = int32(1) << (uint(v371) % 32)
	if v375&int32(1868) != 0 {
		goto L95
	} else {
		goto L98
	}
L98:
	;
	if v375&int32(22578) != 0 {
		goto L94
	} else {
		goto L99
	}
L99:
	;
	if v371 != int32(13) {
		goto L96
	} else {
		goto L100
	}
L100:
	;
	if v369&int32(16776960) == int32(0) {
		goto L94
	} else {
		goto L101
	}
L101:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 36, 4)))
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 1, 1))))
	v391 = int32(0)
	if v387&base.B2i32(v388&int32(4) == v391)&base.B2i32((int32(base.Ui32(v369)>>(uint(int32(24))%32))^int32(base.Ui32(v369)>>(uint(int32(27))%32)))&int32(7) != v391) != 0 {
		goto L94
	} else {
		goto L102
	}
L102:
	;
	v413 = v162
	goto L93
L103:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L104:
	;
	goto L94
L105:
	;
	goto L44
L106:
	;
	v531 = v434 | base.B2i32(v514 == int32(0))
	goto L16
L107:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 92, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 16, 4)))
	v443 = v438
	v444 = v440
	goto L110
L108:
	;
	goto L109
L109:
	;
	v514 = int32(0)
	goto L106
L110:
	;
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+int32(21))), 0, 1))))
	if v456&int32(32) != 0 {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	goto L109
L112:
	;
	v486 = v443 - int32(1)
	if v486 != 0 {
		v443 = v486
		v444 = v444 + int32(32)
		goto L110
	} else {
		goto L118
	}
L113:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 16, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 56, 4)))
	v461 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460+v461<<(uint(int32(5))%32))), 9, 1))))
	if v465&int32(4) == int32(0) {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 40, 4)))
	v472 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 2))))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+v472*int32(12))), 0, 4)))
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 9, 1))))
	if v477&int32(4) == int32(0) {
		goto L112
	} else {
		goto L117
	}
L116:
	;
	v514 = int32(1)
	goto L106
L117:
	;
	v514 = int32(1)
	goto L106
L118:
	;
	goto L111
L119:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 64, 4)))
	if v540 != int32(1) {
		goto L14
	} else {
		goto L123
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 56, 8))) = int64(12884901889)
	goto L119
L121:
	;
	goto L122
L122:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v538
	goto L119
L123:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 84, 4)))
	if v543 != 0 {
		goto L13
	} else {
		goto L124
	}
L124:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 88, 4)))
	if v544 != 0 {
		goto L12
	} else {
		goto L125
	}
L125:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 92, 4)))
	if v545 != 0 {
		goto L11
	} else {
		goto L126
	}
L126:
	;
	v546 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 100, 4))) = v546
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(2)
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 160, 4))) = v546
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 4, 4)))
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 24, 1))))
	if v554&int32(64) != 0 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v561 = int32(8)
	goto L129
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 212, 4))) = int32(1)
	v561 = int32(224)
	goto L129
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v561 + v550
	return l0
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L131:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L132:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L135:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z21rec_init_offsets_tempPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE17rec_comp_status_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v8 = base.B2i32(l5 == int32(4))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
	if v10&int32(1) != 0 {
		F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m, l0, l1, l2, l3, l4, v8)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			return
		}
	} else {
		F__ZL30rec_init_offsets_comp_ordinaryILb0ELb1EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m, l0, l1, l2, l3, l4, v8)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			return
		}
	}
}
func F__Z21row_merge_file_createP12merge_file_tPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v7 = F__ZL26row_merge_file_create_modePKci(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7
		return v7
	}
}
func F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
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
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	v6 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v16 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = int64(4294967299)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
		v22 = l1 & int32(-497)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v22
		v25 = F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m, l0, int32(1), v7, v22, l4)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v25 != 0 {
				v77 = v6
				return v77
			} else {
				v29 = F__ZL30btr_pcur_move_to_next_user_recP10btr_pcur_tP5mtr_t(m, l0, l4)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					if v29 == int32(0) {
						v77 = v6
						return v77
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4)))
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v35&int32(1)-int32(6))), 0, 1))))
						return int32(base.Ui32(v41&int32(16)) >> (uint(int32(4)) % 32))
					}
				}
			}
		}
	} else {
		v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
		if v47 != int32(base.Ui32(v48)>>(uint(int32(10))%32))&int32(1023) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8537520), int32(8701644), int32(1218))
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = int64(17179869187)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l1 & int32(-497)
			v62 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, l0, l3, int32(4), l1, l4)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				if v62 != 0 {
					v77 = v6
				} else {
					v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
					switch v64&(v66-int32(1)) - int32(99) {
					case 0, 2:
						v77 = v6
					default:
						v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(28))), 0, 2))))
						v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
						v77 = base.B2i32(v74 == v75)
					}
				}
				return v77
			}
		}
	}
}
func F__Z21save_agg_explain_dataP4JOINP14Explain_select(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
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
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v299 int32
	_ = v299
	v17 = m.G0
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v299
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4058, 4)))
	v24 = v22 & int32(8)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v272 = v18
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4))) = v272
	v299 = int32(0)
	goto L1
L5:
	;
	v29 = v26
	goto L7
L6:
	;
	v29 = int32(0)
	goto L7
L7:
	;
	v37 = v18
	v41 = v25 + v29*int32(824) + int32(784)
	v50 = int32(0)
	goto L8
L8:
	;
	goto L10
L9:
	;
	v272 = v263
	goto L4
L10:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v53 = F_alloc_root(m, v51, int32(8))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v63 = int32(1)
	if v53 == int32(0) {
		v299 = v63
		goto L1
	} else {
		goto L16
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	return int32(0)
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(16836288)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41-int32(36))), 0, 4)))
	if v71 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v220 != int32(1) {
		goto L54
	} else {
		goto L55
	}
L18:
	;
	v206 = v53
	goto L17
L19:
	;
	goto L20
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v77 = m.G0
	goto L22
L21:
	;
	if v200 == int32(0) {
		v299 = v63
		goto L1
	} else {
		goto L52
	}
L22:
	;
	v78 = m.G1
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(372))), 0, 4)))
	goto L25
L23:
	;
	v91 = int32(0)
	if v83 == v91 {
		v200 = v91
		goto L21
	} else {
		goto L28
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v77
	F__ZSt9terminatev(m)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L14
	} else {
		goto L27
	}
L25:
	;
	v83 = F_thd_alloc(m, v81, int32(20))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(17026600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = v83 + int32(8)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	if v104 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v112 = v104
	v118 = v103
	goto L32
L30:
	;
	goto L31
L31:
	;
	v200 = v83
	goto L21
L32:
	;
	goto L34
L33:
	;
	goto L31
L34:
	;
	v121 = m.G1
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(372))), 0, 4)))
	goto L37
L35:
	;
	v134 = int32(0)
	if v126 == v134 {
		v200 = v134
		goto L21
	} else {
		goto L40
	}
L36:
	;
	m.ExcPending = 0
	m.G0 = v77
	F__ZSt9terminatev(m)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L14
	} else {
		goto L39
	}
L37:
	;
	v126 = F_thd_alloc(m, v124, int32(128))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 4)))
	v138 = F__ZN21Explain_aggr_filesortC2EP11st_mem_rootbP8Filesort(m, v126, v74, base.B2i32(v24 != int32(0)), v137)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L14
	} else {
		goto L41
	}
L41:
	;
	goto L42
L42:
	;
	v141 = F_alloc_root(m, v74, int32(8))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v141 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L44:
	;
	m.ExcPending = 0
	m.G0 = v77
	F__ZSt9terminatev(m)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L14
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	if v167 != 0 {
		v112 = v167
		v118 = v166
		goto L32
	} else {
		goto L51
	}
L48:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = int32(0)
	goto L47
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = int32(18586424)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v141
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 4))) = v162 + int32(1)
	goto L47
L51:
	;
	goto L33
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4))) = v53
	v206 = v200
	goto L17
L53:
	;
	v240 = v41 - int32(44)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	if v241 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L54:
	;
	v238 = v206
	goto L53
L55:
	;
	goto L56
L56:
	;
	goto L57
L57:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v225 = F_alloc_root(m, v223, int32(8))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v225 == int32(0) {
		v299 = v63
		goto L1
	} else {
		goto L62
	}
L59:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L14
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(16836380)
	v238 = v225
	goto L53
L63:
	;
	v267 = v50 + int32(1)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v267) < base.Ui32(v268) {
		v37 = v263
		v41 = v41 + int32(824)
		v50 = v267
		goto L8
	} else {
		goto L74
	}
L64:
	;
	v263 = v238
	goto L63
L65:
	;
	goto L66
L66:
	;
	goto L67
L67:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v246 = F_alloc_root(m, v244, int32(128))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v246 == int32(0) {
		v299 = v63
		goto L1
	} else {
		goto L72
	}
L69:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L14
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
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	v260 = F__ZN21Explain_aggr_filesortC2EP11st_mem_rootbP8Filesort(m, v246, v256, base.B2i32(v24 != int32(0)), v259)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L14
	} else {
		goto L73
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4))) = v238
	v263 = v260
	goto L63
L74:
	;
	goto L9
}
func F__Z21setup_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTERS1_I4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 float64
	_ = v76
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
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 float64
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 float64
	_ = v222
	var v223 int32
	_ = v223
	var v226 float64
	_ = v226
	var v228 float64
	_ = v228
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 float64
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 float64
	_ = v255
	var v257 float64
	_ = v257
	var v258 float64
	_ = v258
	var v261 int64
	_ = v261
	var v265 float64
	_ = v265
	var v267 float64
	_ = v267
	var v269 float64
	_ = v269
	var v270 float64
	_ = v270
	var v272 float64
	_ = v272
	var v276 float64
	_ = v276
	var v277 int32
	_ = v277
	var v283 float64
	_ = v283
	var v284 float64
	_ = v284
	var v285 float64
	_ = v285
	var v286 float64
	_ = v286
	var v290 int32
	_ = v290
	var v291 float64
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 float64
	_ = v310
	var v318 float64
	_ = v318
	var v324 float64
	_ = v324
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v345 float64
	_ = v345
	var v351 int32
	_ = v351
	var v357 int64
	_ = v357
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int64
	_ = v375
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v399 int64
	_ = v399
	var v401 int64
	_ = v401
	var v412 int32
	_ = v412
	var v423 int64
	_ = v423
	var v425 int64
	_ = v425
	var v436 int64
	_ = v436
	var v441 int32
	_ = v441
	var v442 int64
	_ = v442
	var v444 int64
	_ = v444
	var v447 int64
	_ = v447
	var v450 int64
	_ = v450
	var v466 int64
	_ = v466
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v493 int32
	_ = v493
	var v504 float64
	_ = v504
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int64
	_ = v514
	var v518 int32
	_ = v518
	var v519 float64
	_ = v519
	var v523 float64
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v578 int32
	_ = v578
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v590 int32
	_ = v590
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v618 int32
	_ = v618
	var v648 float64
	_ = v648
	var v678 float64
	_ = v678
	var v702 float64
	_ = v702
	var v704 float64
	_ = v704
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v746 int32
	_ = v746
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v786 int32
	_ = v786
	var v787 int64
	_ = v787
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v797 int32
	_ = v797
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v909 int32
	_ = v909
	var v932 int32
	_ = v932
	var v944 int32
	_ = v944
	v4 = int32(0)
	v23 = m.G0
	v25 = v23 - int32(16)
	m.G0 = v25
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v29 == v4 {
		v932 = v25
		v944 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v932 + int32(16)
	return v944
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v33 = l0
	v35 = l2
	v40 = v29
	v43 = v25
	v50 = v28
	v51 = v32
	goto L4
L3:
	;
	v932 = v909
	v944 = int32(1)
	goto L1
L4:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4)))
	if v55 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v932 = v43
	v944 = int32(0)
	goto L1
L6:
	;
	v57 = v43 + int32(8)
	v58 = int64(0)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 100, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 48, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2320, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 136, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 144, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2320, 4))) = v66
	v68 = F__ZN4JOIN8optimizeEv(m, v65)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 600, 4)))
	if v893 != 0 {
		goto L183
	} else {
		goto L184
	}
L9:
	;
	if v68 != 0 {
		v909 = v43
		goto L3
	} else {
		goto L147
	}
L10:
	;
	return int32(0)
L11:
	;
	if v68 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 48, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4)))
	v74 = v72 - v73
	v76 = float64(0)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 48, 4)))
	if v88 == v89 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 100, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 2320, 4))) = v62
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 764, 4)))
	if v335 != 0 {
		goto L84
	} else {
		goto L85
	}
L14:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8))) = v324
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v318
	goto L13
L15:
	;
	v318 = float64(1)
	v324 = v76
	goto L14
L16:
	;
	goto L17
L17:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 60, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v96 = v93 + v88*int32(824)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 72, 4)))
	if v97 == int32(0) {
		v102 = v96
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 64, 4)))
	v214 = float64(1)
	v217 = int32(61)
	v218 = v191
	v222 = v214
	v223 = v88
	v226 = v214
	v228 = v76
	goto L40
L19:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v179 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L20:
	;
	if v74 == v88 {
		v150 = v102
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v100 != 0 {
		v102 = v100
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v169 = int32(0)
	goto L19
L23:
	;
	if v88 != v92 {
		v169 = v150
		goto L19
	} else {
		goto L35
	}
L24:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v113 = v74 - v88
	v116 = v102
	goto L25
L25:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 68, 1))))
	if v126 == int32(1) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v150 = v137
	goto L23
L27:
	;
	if v137 == int32(0) {
		v150 = v116
		goto L23
	} else {
		goto L33
	}
L28:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 64, 4)))
	v137 = v129
	goto L27
L29:
	;
	goto L30
L30:
	;
	v131 = v116 + int32(824)
	if v131 == v105+v92*int32(824) {
		v150 = v116
		goto L23
	} else {
		goto L31
	}
L31:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 896, 4)))
	if v133 == int32(0) {
		v137 = v131
		goto L27
	} else {
		goto L32
	}
L32:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v137 = v136
	goto L27
L33:
	;
	v142 = v113 - int32(1)
	if v142 != 0 {
		v113 = v142
		v116 = v137
		goto L25
	} else {
		goto L34
	}
L34:
	;
	goto L26
L35:
	;
	v191 = int32(0)
	v197 = v150
	goto L18
L36:
	;
	v191 = int32(0)
	v197 = v169
	goto L18
L37:
	;
	goto L38
L38:
	;
	v185 = v179 + v88*int32(824)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 72, 4)))
	if v186 == int32(0) {
		v191 = v185
		v197 = v169
		goto L18
	} else {
		goto L39
	}
L39:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v191 = v189
	v197 = v169
	goto L18
L40:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 788, 4)))
	if v234 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 792, 4)))
	v238 = v223 + v236
	v239 = float64(1)
	goto L44
L43:
	;
	v238 = v217
	v239 = v226
	goto L44
L44:
	;
	v241 = base.B2i32(v211 != int32(0)) & base.B2i32(v218 == v211)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	if v242 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v241 != 0 {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	v253 = v242 + int32(440)
	goto L45
L47:
	;
	goto L48
L48:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 72, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 144, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 604, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 600, 4)))
	v253 = v250 + int32(16)
	goto L45
L49:
	;
	v255 = float64(1)
	goto L51
L50:
	;
	v255 = v222
	goto L51
L51:
	;
	if v241 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v257 = float64(0)
	goto L54
L53:
	;
	v257 = v228
	goto L54
L54:
	;
	v258 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 272, 8)))
	if base.F64_eq(v258, float64(0)) != 0 {
		v284 = v255
		v285 = v239
		v286 = v257
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v290 = base.B2i32(v238 == v223)
	if v238 == v223 {
		goto L68
	} else {
		goto L69
	}
L56:
	;
	v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 8)))
	if v261 == int64(0) {
		v284 = v255
		v285 = v239
		v286 = v257
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v265 = float64(1.7976931348623153e+308)
	v267 = base.F64_div(v265, v258)
	if base.F64_gt(v267, v255) != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v269 = base.F64_mul(v255, v258)
	goto L60
L59:
	;
	v269 = v265
	goto L60
L60:
	;
	v270 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 256, 8)))
	v272 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v272, v270), v257) != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v276 = base.F64_add(v257, v270)
	goto L63
L62:
	;
	v276 = v272
	goto L63
L63:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 668, 4)))
	if v277 == int32(0) {
		v284 = v269
		v285 = v239
		v286 = v276
		goto L55
	} else {
		goto L64
	}
L64:
	;
	if base.F64_lt(v239, v267) != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v283 = base.F64_mul(v239, v258)
	goto L67
L66:
	;
	v283 = float64(1.7976931348623153e+308)
	goto L67
L67:
	;
	v284 = v269
	v285 = v283
	v286 = v276
	goto L55
L68:
	;
	v291 = base.F64_div(v284, v285)
	goto L70
L69:
	;
	v291 = v284
	goto L70
L70:
	;
	if v218 == v197 {
		v318 = v291
		v324 = v286
		goto L14
	} else {
		goto L71
	}
L71:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 68, 1))))
	if v293 == int32(1) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if v238 == v223 {
		goto L78
	} else {
		goto L79
	}
L73:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 64, 4)))
	v306 = v296
	goto L72
L74:
	;
	goto L75
L75:
	;
	v299 = v218 + int32(824)
	if v207+v92*int32(824) == v299 {
		v306 = int32(0)
		goto L72
	} else {
		goto L76
	}
L76:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 896, 4)))
	if v301 == int32(0) {
		v306 = v299
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	v306 = v304
	goto L72
L78:
	;
	v308 = int32(61)
	goto L80
L79:
	;
	v308 = v238
	goto L80
L80:
	;
	if v238 == v223 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v310 = float64(1)
	goto L83
L82:
	;
	v310 = v285
	goto L83
L83:
	;
	v217 = v308
	v218 = v306
	v222 = v291
	v223 = v223 + int32(1)
	v226 = v310
	v228 = v286
	goto L40
L84:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 404, 4)))
	if v342 == int32(0) {
		goto L9
	} else {
		goto L88
	}
L85:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 598, 1))))
	if v336 != 0 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 512, 4)))
	if v337 == int32(0) {
		goto L84
	} else {
		goto L87
	}
L87:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = int64(4607182418800017408)
	goto L84
L88:
	;
	v345 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
	v351 = v65 + int32(404)
	v357 = v58
	goto L91
L89:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v678
	goto L9
L90:
	;
	v678 = v648
	goto L89
L91:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	if v370 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 48, 4)))
	if v381 == int32(0) {
		v678 = float64(0)
		goto L89
	} else {
		goto L98
	}
L93:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 4, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 236, 4)))
	v375 = m.T0[v374].(func(*base.Module, int32) int64)(m, v372)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L10
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	goto L92
L96:
	;
	if int64(0) <= v375 {
		v351 = v370
		v357 = v375 | v357
		goto L91
	} else {
		goto L97
	}
L97:
	;
	v648 = v345
	goto L90
L98:
	;
	v399 = v58
	v401 = v357 & int64(2305843009213693951)
	goto L99
L99:
	;
	if v401 != int64(0) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4)))
	if v476 != 0 {
		goto L108
	} else {
		goto L109
	}
L101:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4)))
	v423 = v401
	v425 = int64(0)
	goto L104
L102:
	;
	v466 = v399
	goto L103
L103:
	;
	goto L100
L104:
	;
	v436 = base.I64_ctz(v423)
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412+base.I32_wrap_i64(v436)<<(uint(int32(2))%32))), 0, 4)))
	v442 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 608, 8)))
	v444 = v442&(v399^int64(-1)) | v425
	v447 = v423 & base.I64_rotl(int64(-2), v436)
	if v447 != int64(0) {
		v423 = v447
		v425 = v444
		goto L104
	} else {
		goto L106
	}
L105:
	;
	v450 = v399 | v401
	if v444 != int64(0) {
		v399 = v450
		v401 = v444
		goto L99
	} else {
		goto L107
	}
L106:
	;
	goto L105
L107:
	;
	v466 = v450
	goto L103
L108:
	;
	v482 = v476 + v477*int32(824)
	goto L110
L109:
	;
	v482 = int32(0)
	goto L110
L110:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 48, 4)))
	if v477 != v484 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v486 = v482
	goto L113
L112:
	;
	v486 = int32(0)
	goto L113
L113:
	;
	if v486 == int32(0) {
		v678 = float64(1)
		goto L89
	} else {
		goto L114
	}
L114:
	;
	v493 = v486
	v504 = float64(1)
	goto L115
L115:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 72, 4)))
	if v512 != 0 {
		v523 = v504
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v648 = v523
	goto L90
L117:
	;
	v525 = int32(0)
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 60, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 664, 4)))
	if v527 != 0 {
		goto L122
	} else {
		goto L123
	}
L118:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	v514 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 440, 8)))
	if v514&v466 == int64(0) {
		v523 = v504
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 668, 4)))
	if v518 != 0 {
		v523 = v504
		goto L117
	} else {
		goto L120
	}
L120:
	;
	v519 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 272, 8)))
	if base.F64_eq(v519, float64(0)) != 0 {
		v523 = v504
		goto L117
	} else {
		goto L121
	}
L121:
	;
	v523 = base.F64_mul(v504, v519)
	goto L117
L122:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 64, 4)))
	v530 = v528 + v526
	goto L124
L123:
	;
	v530 = v526
	goto L124
L124:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 64, 4)))
	if v532 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L125:
	;
	if v618 != 0 {
		v493 = v618
		v504 = v523
		goto L115
	} else {
		goto L146
	}
L126:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 64, 4)))
	if v610 != 0 {
		goto L143
	} else {
		goto L144
	}
L127:
	;
	v552 = v531 + v530*int32(824)
	if base.Ui32(v552) <= base.Ui32(v549) {
		v618 = v525
		goto L125
	} else {
		goto L135
	}
L128:
	;
	v535 = int32(824)
	v536 = v493 + v535
	if base.Ui32(v531+v530*v535) <= base.Ui32(v536) {
		v549 = v531
		goto L127
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 68, 1))))
	if v541 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v590 = v536
	goto L126
L132:
	;
	v590 = v493 + int32(824)
	goto L126
L133:
	;
	goto L134
L134:
	;
	v549 = v532 + int32(824)
	goto L127
L135:
	;
	v558 = v549
	goto L136
L136:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558+int32(72))), 0, 4)))
	if v578 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4)))
	if v584 == int32(0) {
		v618 = v525
		goto L125
	} else {
		goto L142
	}
L138:
	;
	v582 = v558 + int32(824)
	if base.Ui32(v582) < base.Ui32(v552) {
		v558 = v582
		goto L136
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	goto L137
L141:
	;
	v618 = v525
	goto L125
L142:
	;
	v590 = v584
	goto L126
L143:
	;
	v611 = int32(0)
	goto L145
L144:
	;
	v611 = v590
	goto L145
L145:
	;
	v618 = v611
	goto L125
L146:
	;
	goto L116
L147:
	;
	v702 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 280, 8))) = v702
	v704 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 288, 8))) = v704
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 136, 4)))
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 12, 4)))
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 144, 4)))
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 784, 4)))
	if v709 != 0 {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4)))
	v869 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 596, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 484, 4))) = v869
	goto L8
L149:
	;
	v714 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 296, 1))) = uint8(v714)
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 132, 4)))
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4))) = v717
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 144, 4))) = v40
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 100, 4)))
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 464, 4))) = v714
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 514, 1))) = uint8(v714)
	v728 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 481, 1))))
	if v728&int32(4) == v714 {
		goto L158
	} else {
		goto L159
	}
L150:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 48, 4)))
	if v710 != 0 {
		goto L149
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v711 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 952, 1))))
	if v711 != 0 {
		goto L148
	} else {
		goto L154
	}
L153:
	;
	goto L152
L154:
	;
	v712 = F__Z33execute_degenerate_jtbm_semi_joinP3THDP10TABLE_LISTP17Item_in_subselectR4ListI4ItemE(m, v51, v40, v55, v35)
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L10
	} else {
		goto L155
	}
L155:
	;
	if v712 != 0 {
		v909 = v43
		goto L3
	} else {
		goto L156
	}
L156:
	;
	goto L148
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 472, 4))) = int32(3)
	v751 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 506, 1))) = uint8(v751)
	v754 = v40
	goto L166
L158:
	;
	goto L157
L159:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 244, 4)))
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 180, 4)))
	if v733 != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v737 = v733 + int32(120)
	goto L162
L161:
	;
	v737 = v736
	goto L162
L162:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 12, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 280, 4)))
	v740 = v739
	goto L163
L163:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 4, 4)))
	if v742 == int32(0) {
		goto L158
	} else {
		goto L165
	}
L165:
	;
	F__ZN10TABLE_LIST17reset_const_tableEv(m, v742)
	mBase = m.M
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 0, 4)))
	v740 = v746
	goto L163
L166:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 484, 4))) = v775
	if v775 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 509, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 460, 4))) = v720
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 440, 8))) = int64(1) << (uint(base.I64_extend_i32_u(v720)) % 64)
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 4)))
	v787 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 392, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 56, 8))) = v787
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 40, 4)))
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 132, 4)))
	v797 = v790
	goto L171
L168:
	;
	goto L167
L169:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 604, 4)))
	if v777 != 0 {
		v754 = v777
		goto L166
	} else {
		goto L170
	}
L170:
	;
	goto L168
L171:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 4, 4)))
	if v813 == int32(0) {
		goto L148
	} else {
		goto L173
	}
L172:
	;
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 0, 4))) = int32(0)
	v909 = v43
	goto L3
L173:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 0, 4)))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 300, 4)))
	m.T0[v817].(func(*base.Module, int32))(m, v813)
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L10
	} else {
		goto L174
	}
L174:
	;
	goto L175
L175:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
	v822 = F_alloc_root(m, v820, int32(8))
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v822 != 0 {
		goto L180
	} else {
		goto L181
	}
L177:
	;
	m.ExcPending = 0
	m.G0 = v43
	F__ZSt9terminatev(m)
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		goto L10
	} else {
		goto L179
	}
L178:
	;
	goto L176
L179:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 4, 4))) = v813
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 4))) = int32(18586424)
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 0, 4))) = v822
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v836
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v838 + int32(1)
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 4)))
	v797 = v842
	goto L171
L181:
	;
	goto L182
L182:
	;
	goto L172
L183:
	;
	v894 = F__Z21setup_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTERS1_I4ItemE(m, v33, v893, v35)
	mBase = m.M
	v895 = m.ExcPending
	if v895 != 0 {
		goto L10
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 4, 4)))
	if v897 != 0 {
		v40 = v897
		v50 = v896
		goto L4
	} else {
		goto L188
	}
L186:
	;
	if v894 != 0 {
		v909 = v43
		goto L3
	} else {
		goto L187
	}
L187:
	;
	goto L185
L188:
	;
	goto L5
}
func F__Z21sql_print_informationPKcz(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l1
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397815, 0, 1))))
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return
L2:
	;
	v13 = m.G1
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
	goto L3
L3:
	;
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v17 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10465, 1))) = uint8(v17)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466628, 0, 4)))
	if v20 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v26 = v20
	v27 = int32(27466632)
	goto L8
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32, int32, int32) int32)(m, v26, int32(2), l0, l1)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L1
L10:
	;
	return
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v34 != 0 {
		v26 = v34
		v27 = v27 + int32(4)
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
}
