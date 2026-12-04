package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5mtr_t15finisher_updateEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618984, 0, 4))) = int32(12524)
	return
}
func F__ZN5mtr_t8do_writeEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v107 int64
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v236 int32
	_ = v236
	var v237 int64
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int64
	_ = v246
	var v249 int64
	_ = v249
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int64
	_ = v325
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	v11 = m.G0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 696, 8))) = int64(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746404, 0, 4)))
	if v15 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v25&int32(16) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v18 = F__ZN5mtr_t7encryptEv(m, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v22 = F__ZN5mtr_t6crc32cEv(m, l1)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return
L6:
	;
	v24 = v18 + int32(8)
	goto L1
L7:
	;
	v24 = v22
	goto L1
L8:
	;
	goto L11
L9:
	;
	goto L10
L10:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v104 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L11:
	;
	v30 = int32(27746216)
	v33 = F___pthread_rwlock_tryrdlock(m, v30)
	mBase = m.M
	if v33 != int32(10) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L10
L14:
	;
	goto L12
L15:
	;
	goto L14
L16:
	;
	v38 = int32(-100)
	goto L17
L17:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v40 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v53 = F___pthread_rwlock_tryrdlock(m, v30)
	mBase = m.M
	if v53 != int32(10) {
		goto L15
	} else {
		goto L25
	}
L19:
	;
	goto L18
L20:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v43 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v44 = base.AtomicFence(m)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v45 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v48 != 0 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v49 = base.AtomicFence(m)
	v51 = v38 + int32(2)
	if v51 != 0 {
		v38 = v51
		goto L17
	} else {
		goto L24
	}
L24:
	;
	goto L19
L25:
	;
	goto L26
L26:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v60 = int32(2147483647)
	if v59&v60 != v60 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L15
L28:
	;
	v95 = F___pthread_rwlock_tryrdlock(m, v30)
	mBase = m.M
	if v95 == int32(10) {
		goto L26
	} else {
		goto L38
	}
L29:
	;
	goto L30
L30:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v71 = base.AtomicRmwCmpxchg32(m, v30, int32(4), v67, v67+int32(1))
	if v67 != v71 {
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v73 = int32(-1)
	v75 = base.AtomicRmwCmpxchg32(m, v30, int32(0), v59, v73)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v78 = F___timedwait(m, v30, v73)
	mBase = m.M
	goto L33
L32:
	;
	goto L31
L33:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v86 = base.AtomicRmwCmpxchg32(m, v30, int32(4), v82, v82-int32(1))
	if v82 != v86 {
		goto L33
	} else {
		goto L35
	}
L34:
	;
	if v78 == int32(0) {
		goto L28
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	if v78 != int32(27) {
		goto L15
	} else {
		goto L37
	}
L37:
	;
	goto L28
L38:
	;
	goto L27
L39:
	;
	goto L103
L40:
	;
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 40, 8)))
	if v107 != int64(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 32, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	if base.Ui32(v112-int32(1)) < base.Ui32(v110) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	if base.Ui32(v110) < base.Ui32(v117+v112) {
		goto L39
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v120&int32(16) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L44
L46:
	;
	v126 = v120 | int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v126)
	goto L49
L47:
	;
	goto L48
L48:
	;
	v240 = m.G0
	v242 = v240 - int32(720)
	m.G0 = v242
	v245 = int32(0)
	v246 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v249 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 40, 8))) = v246 + v249&int64(8589934591)
	v255 = int32(18741668)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741668, 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v259 = v257 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741668, 0, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 24, 4))) = int32(18741664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 28, 4))) = v256
	goto L94
L49:
	;
	v128 = int32(27746216)
	goto L53
L50:
	;
	goto L65
L52:
	;
	goto L50
L53:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v140 = int32(1)
	v144 = v139 & int32(2147483647)
	if v144 != v140 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v151 != 0 {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	v147 = v139 - v140
	goto L57
L56:
	;
	v147 = int32(0)
	goto L57
L57:
	;
	if v144 != int32(2147483647) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v151 = v147
	goto L60
L59:
	;
	v151 = int32(0)
	goto L60
L60:
	;
	v153 = base.AtomicRmwCmpxchg32(m, v128, int32(0), v139, v151)
	if v153 != v139 {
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
	v155 = int32(0)
	if base.B2i32(v138 == v155)&base.B2i32(v155 <= v139) != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	F___wasilibc_futex_wake_wasix(m, v128, v144)
	mBase = m.M
	goto L62
L65:
	;
	v164 = int32(27746216)
	v167 = F___pthread_rwlock_trywrlock(m, v164)
	mBase = m.M
	if v167 != int32(10) {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 40, 8)))
	if v237 != int64(0) {
		goto L39
	} else {
		goto L93
	}
L68:
	;
	goto L66
L69:
	;
	goto L68
L70:
	;
	v172 = int32(-100)
	goto L71
L71:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v174 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v187 = F___pthread_rwlock_trywrlock(m, v164)
	mBase = m.M
	if v187 != int32(10) {
		goto L69
	} else {
		goto L79
	}
L73:
	;
	goto L72
L74:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v177 != 0 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v178 = base.AtomicFence(m)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v179 == int32(0) {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v182 != 0 {
		goto L73
	} else {
		goto L77
	}
L77:
	;
	v183 = base.AtomicFence(m)
	v185 = v172 + int32(2)
	if v185 != 0 {
		v172 = v185
		goto L71
	} else {
		goto L78
	}
L78:
	;
	goto L73
L79:
	;
	goto L80
L80:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v193 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L69
L82:
	;
	v227 = F___pthread_rwlock_trywrlock(m, v164)
	mBase = m.M
	if v227 == int32(10) {
		goto L80
	} else {
		goto L92
	}
L83:
	;
	goto L84
L84:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v203 = base.AtomicRmwCmpxchg32(m, v164, int32(4), v199, v199+int32(1))
	if v199 != v203 {
		goto L84
	} else {
		goto L86
	}
L85:
	;
	v206 = v193 | int32(-2147483648)
	v208 = base.AtomicRmwCmpxchg32(m, v164, int32(0), v193, v206)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v210 = F___timedwait(m, v164, v206)
	mBase = m.M
	goto L87
L86:
	;
	goto L85
L87:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v218 = base.AtomicRmwCmpxchg32(m, v164, int32(4), v214, v214-int32(1))
	if v214 != v218 {
		goto L87
	} else {
		goto L89
	}
L88:
	;
	if v210 == int32(0) {
		goto L82
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	if v210 != int32(27) {
		goto L69
	} else {
		goto L91
	}
L91:
	;
	goto L82
L92:
	;
	goto L81
L93:
	;
	goto L48
L94:
	;
	v266 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 688, 4))) = v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 160, 4))) = v266
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 12, 4))) = v266
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4))) = v242 + int32(32)
	v281 = v242 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 176, 4))) = v281
	v284 = v242 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 168, 4))) = v284
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 164, 4))) = v284
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 172, 4))) = v281
	goto L97
L95:
	;
	F__ZN5mtr_tD2Ev(m, v242)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L5
	} else {
		goto L102
	}
L96:
	;
	m.ExcPending = 0
	m.G0 = v242
	F__ZSt9terminatev(m)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L5
	} else {
		goto L101
	}
L97:
	;
	v288 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 688, 4))) = v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 160, 4))) = v288
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 2))) = uint16(v288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v288
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 16, 4))) = v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 712, 4))) = v288
	v305 = v242 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 176, 4))) = v305
	v308 = v242 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 168, 4))) = v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 164, 4))) = v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 172, 4))) = v305
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 6, 1))))
	v314 = v312 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 6, 1))) = uint8(v314)
	goto L98
L98:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 32, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 52, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4)))
	v322 = F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_(m, v242, int32(176), v318, v320, int32(0))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L96
	} else {
		goto L99
	}
L99:
	;
	v325 = F__ZN5mtr_t12commit_filesEy(m, v242, int64(0))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L96
	} else {
		goto L100
	}
L100:
	;
	goto L95
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L102:
	;
	m.G0 = v242 + int32(720)
	goto L39
L103:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618984, 0, 4)))
	m.T0[v345].(func(*base.Module, int32, int32, int32))(m, l0, l1, v24)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	return
L105:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L5
	} else {
		goto L107
	}
L106:
	;
	goto L104
L107:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
