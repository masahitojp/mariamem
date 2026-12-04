package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_translog_buffer_next(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v65 int32
	_ = v65
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v94 int64
	_ = v94
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int64
	_ = v108
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v116 int64
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int64
	_ = v256
	var v258 int64
	_ = v258
	var v263 int64
	_ = v263
	var v264 int64
	_ = v264
	var v266 int64
	_ = v266
	var v277 int32
	_ = v277
	var v299 int64
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int64
	_ = v304
	var v306 int64
	_ = v306
	var v310 int32
	_ = v310
	var v312 int64
	_ = v312
	var v314 int64
	_ = v314
	var v317 int64
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v344 int64
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v365 int32
	_ = v365
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 30, 1))))
	F_translog_finish_page(m, l0, l1)
	mBase = m.M
	v18 = (v13 + int32(1)) & int32(7)
	v20 = v18 * int32(1048800)
	v22 = v20 + int32(19004704)
	if v12 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v365
L2:
	;
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13*int32(1048800))), 20053304, 8))) = v299
	v301 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))) = uint8(v301)
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v306 = int64(base.Ui64(v304) >> (uint(int64(13)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 2))) = uint16(v306)
	v310 = int32(base.Ui32(base.I32_wrap_i64(v304)) >> (uint(int32(29)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 2, 1))) = uint8(v310)
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v314 = int64(base.Ui64(v312) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 5, 1))) = uint8(v314)
	v317 = int64(base.Ui64(v312) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 3, 2))) = uint16(v317)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v320 = int32(19004084)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004084, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 6, 1))) = uint8(v321)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004084, 0, 4)))
	if v326&int32(1) != 0 {
		goto L72
	} else {
		goto L73
	}
L3:
	;
	v26 = v20 + int32(20053408)
	v27 = F___pthread_mutex_lock(m, v26)
	mBase = m.M
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048733, 1))))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048632, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048688, 4)))
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	goto L5
L5:
	;
	if l2 != 0 {
		goto L69
	} else {
		goto L70
	}
L6:
	;
	if l2 != 0 {
		goto L22
	} else {
		goto L23
	}
L7:
	;
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048592, 8)))
	goto L10
L8:
	;
	goto L9
L9:
	;
	if v29 == int32(0) {
		goto L6
	} else {
		goto L16
	}
L10:
	;
	v46 = F___pthread_cond_timedwait(m, v20+int32(20053340), v26, int32(0))
	mBase = m.M
	goto L12
L11:
	;
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048592, 8)))
	if v31 != v48 {
		goto L6
	} else {
		goto L14
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048688, 4)))
	if v47 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048632, 4)))
	if v29 != v50 {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	goto L9
L16:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048733, 1))))
	if v28 != v65 {
		goto L6
	} else {
		goto L17
	}
L17:
	;
	goto L18
L18:
	;
	v81 = F___pthread_cond_timedwait(m, v20+int32(20053340), v26, int32(0))
	mBase = m.M
	goto L20
L19:
	;
	goto L6
L20:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048632, 4)))
	if v82 != 0 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = (v94+int64(4294967296))&int64(72057589742960640) | int64(8192)
	v103 = F_translog_create_new_file(m)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v108 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048616, 8))) = v108
	v110, v110__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v22, int32(1048576), v110, v110__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048600, 8))) = v108
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048592, 8))) = v116
	v118 = int32(19004664)
	v121 = F___pthread_rwlock_tryrdlock(m, v118)
	mBase = m.M
	if v121 != int32(10) {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	return int32(0)
L26:
	;
	if v103 != 0 {
		v365 = int32(1)
		goto L1
	} else {
		goto L27
	}
L27:
	;
	goto L24
L28:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	v192 = int32(19004664)
	goto L54
L29:
	;
	goto L28
L30:
	;
	v126 = int32(-100)
	goto L31
L31:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v128 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v141 = F___pthread_rwlock_tryrdlock(m, v118)
	mBase = m.M
	if v141 != int32(10) {
		goto L29
	} else {
		goto L39
	}
L33:
	;
	goto L32
L34:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v131 != 0 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v132 = base.AtomicFence(m)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v133 == int32(0) {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v136 != 0 {
		goto L33
	} else {
		goto L37
	}
L37:
	;
	v137 = base.AtomicFence(m)
	v139 = v126 + int32(2)
	if v139 != 0 {
		v126 = v139
		goto L31
	} else {
		goto L38
	}
L38:
	;
	goto L33
L39:
	;
	goto L40
L40:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v148 = int32(2147483647)
	if v147&v148 != v148 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L29
L42:
	;
	v183 = F___pthread_rwlock_tryrdlock(m, v118)
	mBase = m.M
	if v183 == int32(10) {
		goto L40
	} else {
		goto L52
	}
L43:
	;
	goto L44
L44:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v159 = base.AtomicRmwCmpxchg32(m, v118, int32(4), v155, v155+int32(1))
	if v155 != v159 {
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v161 = int32(-1)
	v163 = base.AtomicRmwCmpxchg32(m, v118, int32(0), v147, v161)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 8, 4)))
	v166 = F___timedwait(m, v118, v161)
	mBase = m.M
	goto L47
L46:
	;
	goto L45
L47:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v174 = base.AtomicRmwCmpxchg32(m, v118, int32(4), v170, v170-int32(1))
	if v170 != v174 {
		goto L47
	} else {
		goto L49
	}
L48:
	;
	if v166 == int32(0) {
		goto L42
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	if v166 != int32(27) {
		goto L29
	} else {
		goto L51
	}
L51:
	;
	goto L42
L52:
	;
	goto L41
L53:
	;
	v225 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048696, 1))) = uint8(v225)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048632, 4))) = v191
	v228 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048624, 8))) = v228
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 30, 1))) = uint8(v18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v22
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))) = uint8(base.B2i32(l1 != int32(27395144)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v225)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))) = uint8(v225)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 26, 4))) = v225
	v242 = int32(27395108)
	v243 = F___pthread_mutex_lock(m, v242)
	mBase = m.M
	v244 = int32(27395104)
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395104, 0, 1))))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048700, 4)))
	v250 = v246 | int32(1)<<(uint(v248)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395104, 0, 1))) = uint8(v250)
	v253 = F___pthread_mutex_unlock(m, v242)
	mBase = m.M
	v255 = v13 * int32(1048800)
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 20053296, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048608, 8))) = v256
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 20053280, 8)))
	if v258 == v228 {
		goto L66
	} else {
		goto L67
	}
L54:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v204 = int32(1)
	v208 = v203 & int32(2147483647)
	if v208 != v204 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v215 != 0 {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v211 = v203 - v204
	goto L58
L57:
	;
	v211 = int32(0)
	goto L58
L58:
	;
	if v208 != int32(2147483647) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v215 = v211
	goto L61
L60:
	;
	v215 = int32(0)
	goto L61
L61:
	;
	v217 = base.AtomicRmwCmpxchg32(m, v192, int32(0), v203, v215)
	if v217 != v203 {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	goto L55
L63:
	;
	goto L53
L64:
	;
	v219 = int32(0)
	if base.B2i32(v202 == v219)&base.B2i32(v219 <= v203) != 0 {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	F___wasilibc_futex_wake_wasix(m, v192, v208)
	mBase = m.M
	goto L63
L66:
	;
	v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(19004704))), 1048584, 8)))
	v264 = v263
	goto L68
L67:
	;
	v264 = v258
	goto L68
L68:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048584, 8))) = v264
	goto L2
L69:
	;
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = (v266+int64(4294967296))&int64(72057589742960640) | int64(8192)
	goto L71
L70:
	;
	goto L71
L71:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 30, 1))) = uint8(v18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v22
	v277 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v277)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))) = uint8(v277)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 26, 4))) = v277
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))) = uint8(base.B2i32(l1 != int32(27395144)))
	goto L2
L72:
	;
	v329 = int32(11)
	goto L74
L73:
	;
	v329 = int32(7)
	goto L74
L74:
	;
	v330 = v303 + v329
	if v326&int32(2) != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v333 = int32(27395617)
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395617, 0, 1))))
	v337 = v335 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395617, 0, 1))) = uint8(v337)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))) = uint8(v335)
	v342 = v330 + int32(16)
	goto L77
L76:
	;
	v342 = v330
	goto L77
L77:
	;
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v346 = v342 - v345
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v344 + base.I64_extend_i32_u(v346)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v346)
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
	if v351 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 1048624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 1048624, 4))) = v355 + v346
	goto L80
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v342
	v365 = int32(0)
	goto L1
}
func F_translog_filename_by_fileno(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v6
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v20 = l1
	v21 = int32(19004116)
	v22 = v19
	for {
		v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v25)
		if v25 != 0 {
			v27 = int32(1)
			v20 = v20 + v27
			v21 = v21 + v27
			continue
		} else {
		}
		v32 = v22 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v32
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		if v34 != 0 {
			v21 = v34
			v22 = v32
			continue
		} else {
			break
		}
		break
	}
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v40)
	v43 = v6 + int32(21)
	v47 = m.G0
	v49 = v47 - int32(80)
	if l0&int32(10) < int32(0) {
		v53 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v53)
		v59 = int32(0) - l0
		v60 = v6 + int32(22)
	} else {
		v59 = l0
		v60 = v43
	}
	v61 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 1))) = uint8(v61)
	v63 = int32(10)
	v64 = base.I32_div_u_s(v59, v63)
	v69 = v64*int32(246) + v59 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 63, 1))) = uint8(v69)
	v72 = v49 + int32(63)
	if base.Ui32(v63) <= base.Ui32(v59) {
		v77 = v64
		v78 = v72
		for {
			v81 = v78 - int32(1)
			v83 = base.I32_div_u_s(v77, int32(10))
			v88 = v83*int32(246) + v77 + int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v88)
			if base.Ui32(int32(9)) < base.Ui32(v77) {
				v77 = v83
				v78 = v81
				continue
			} else {
				break
			}
			break
		}
		v95 = v81
	} else {
		v95 = v72
	}
	v101 = v60 - int32(1)
	v102 = v95
	for {
		v104 = int32(1)
		v105 = v101 + v104
		v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v106)
		if v106 != 0 {
			v101 = v105
			v102 = v102 + v104
			continue
		} else {
			break
		}
		break
	}
	v116 = F___stpcpy(m, v20+(v6-v105)+int32(22), v6+int32(21))
	mBase = m.M
	m.G0 = v6 + int32(32)
	return l1
}
func F_translog_flush(m *base.Module, l0 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int64
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v113 int32
	_ = v113
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int64
	_ = v145
	var v157 int32
	_ = v157
	var v159 int64
	_ = v159
	var v169 int32
	_ = v169
	var v181 int32
	_ = v181
	var v184 int64
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int64
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v241 int32
	_ = v241
	var v254 int32
	_ = v254
	var v256 int64
	_ = v256
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int64
	_ = v275
	var v276 int64
	_ = v276
	var v284 int64
	_ = v284
	var v286 int64
	_ = v286
	var v287 int64
	_ = v287
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int64
	_ = v301
	var v302 int64
	_ = v302
	var v309 int64
	_ = v309
	var v313 int64
	_ = v313
	var v314 int64
	_ = v314
	var v315 int64
	_ = v315
	var v319 int64
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int64
	_ = v331
	var v338 int64
	_ = v338
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v411 int32
	_ = v411
	var v417 int64
	_ = v417
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v430 int64
	_ = v430
	var v432 int64
	_ = v432
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int64
	_ = v451
	var v453 int64
	_ = v453
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v503 int32
	_ = v503
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
	v16 = F___pthread_mutex_lock(m, int32(27395260))
	mBase = m.M
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395192, 0, 8)))
	if l0 <= v18 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(48)
	return v503
L2:
	;
	v21 = F___pthread_mutex_unlock(m, int32(27395260))
	mBase = m.M
	v503 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395521, 0, 1))))
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v24 = int32(27395174)
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v29 = v25*int32(1048800) + int32(20053408)
	v30 = F___pthread_mutex_lock(m, v29)
	mBase = m.M
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v32 != v25 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v181 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395521, 0, 1))) = uint8(v181)
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395216, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v184
	v187 = F___pthread_mutex_unlock(m, int32(27395260))
	mBase = m.M
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395597, 0, 1))))
	v191 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27395600, 0, 4))))
	v192 = int32(27395174)
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v197 = v193*int32(1048800) + int32(20053408)
	v198 = F___pthread_mutex_lock(m, v197)
	mBase = m.M
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v200 != v193 {
		goto L52
	} else {
		goto L53
	}
L8:
	;
	v35 = v29
	goto L11
L9:
	;
	goto L10
L10:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1048576, 8)))
	if v61 < l0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v41 = F___pthread_mutex_unlock(m, v35)
	mBase = m.M
	v42 = int32(27395174)
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v47 = v43*int32(1048800) + int32(20053408)
	v48 = F___pthread_mutex_lock(m, v47)
	mBase = m.M
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v43 != v50 {
		v35 = v47
		goto L11
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	goto L12
L14:
	;
	if v61 == int64(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v68 = l0
	goto L16
L16:
	;
	v72 = F___pthread_mutex_unlock(m, v60+int32(1048704))
	mBase = m.M
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395524, 0, 4)))
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395528, 0, 8)))
	if v76 < v68 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1048584, 8)))
	v66 = v65
	goto L19
L18:
	;
	v66 = v61
	goto L19
L19:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v66
	v68 = v66
	goto L16
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395528, 0, 8))) = v68
	v81 = m.G1
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(4))), 0, 4)))
	goto L23
L21:
	;
	goto L22
L22:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395524, 0, 4)))
	if v113 == v74 {
		goto L34
	} else {
		goto L35
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395536, 0, 4))) = v84
	v86 = int32(27395340)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395340, 0, 4)))
	if v88 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L22
L25:
	;
	v92 = F___private_cond_signal(m, v86, int32(-1))
	mBase = m.M
	goto L24
L26:
	;
	goto L27
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395340, 12, 4)))
	if v93 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v95 = int32(27395348)
	goto L31
L29:
	;
	goto L30
L30:
	;
	goto L24
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395348, 0, 4)))
	v102 = base.AtomicRmwCmpxchg32(m, v95, int32(0), v98, v98+int32(1))
	if v98 != v102 {
		goto L31
	} else {
		goto L33
	}
L32:
	;
	F___wasilibc_futex_wake_wasix(m, v95, int32(2147483647))
	mBase = m.M
	goto L30
L33:
	;
	goto L32
L34:
	;
	goto L37
L35:
	;
	goto L36
L36:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395536, 0, 4)))
	v138 = m.G1
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(4))), 0, 4)))
	goto L41
L37:
	;
	v125 = F___pthread_cond_timedwait(m, int32(27395288), int32(27395260), int32(0))
	mBase = m.M
	goto L39
L38:
	;
	goto L36
L39:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395524, 0, 4)))
	if v74 == v127 {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	if v137 != v141 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395192, 0, 8)))
	if v145 < v68 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395528, 0, 8))) = int64(0)
	goto L7
L45:
	;
	goto L48
L46:
	;
	goto L47
L47:
	;
	v169 = F___pthread_mutex_unlock(m, int32(27395260))
	mBase = m.M
	v503 = int32(0)
	goto L1
L48:
	;
	v157 = F___pthread_cond_timedwait(m, int32(27395288), int32(27395260), int32(0))
	mBase = m.M
	goto L50
L49:
	;
	goto L47
L50:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395192, 0, 8)))
	if v159 < v68 {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v203 = v197
	goto L55
L53:
	;
	goto L54
L54:
	;
	v227 = int32(0)
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 0, 1))))
	if v229 == v227 {
		goto L60
	} else {
		goto L61
	}
L55:
	;
	v209 = F___pthread_mutex_unlock(m, v203)
	mBase = m.M
	v210 = int32(27395174)
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v215 = v211*int32(1048800) + int32(20053408)
	v216 = F___pthread_mutex_lock(m, v215)
	mBase = m.M
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v211 != v218 {
		v203 = v215
		goto L55
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	goto L56
L58:
	;
	v465 = int32(27395524)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395524, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395524, 0, 4))) = v467 + int32(1)
	v472 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395521, 0, 1))) = uint8(v472)
	v475 = F___pthread_mutex_unlock(m, int32(27395260))
	mBase = m.M
	v476 = int32(27395288)
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395288, 0, 4)))
	if v478 == v472 {
		goto L98
	} else {
		goto L99
	}
L59:
	;
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395604, 0, 1))))
	if v189 != 0 {
		goto L89
	} else {
		goto L90
	}
L60:
	;
	F_translog_flush_buffers(m, v10+int32(40), v10+int32(16), v10+int32(8))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v400 = F___pthread_mutex_unlock(m, v397+int32(1048704))
	mBase = m.M
	v402 = F___pthread_mutex_lock(m, int32(27395260))
	mBase = m.M
	v459 = v227
	goto L58
L63:
	;
	return int32(0)
L64:
	;
	if v189 == int32(0) {
		goto L59
	} else {
		goto L65
	}
L65:
	;
	if v191 == int64(0) {
		goto L59
	} else {
		goto L66
	}
L66:
	;
	goto L67
L67:
	;
	v254 = F___pthread_mutex_lock(m, int32(27395260))
	mBase = m.M
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395528, 0, 8)))
	if v256 == int64(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	goto L72
L70:
	;
	v338 = v256
	goto L71
L71:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395528, 0, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v338
	v346 = m.G1
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(4))), 0, 4)))
	goto L80
L72:
	;
	v269 = m.G0
	v270 = int32(16)
	v271 = v269 - v270
	m.G0 = v271
	v274 = F___clock_gettime(m, int32(1), v271)
	mBase = m.M
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
	v276 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4))))
	m.G0 = v271 + v270
	goto L74
L73:
	;
	v338 = v331
	goto L71
L74:
	;
	v284 = base.I64_div_u_s(v276+v275*int64(1000000000), int64(1000))
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395584, 0, 8)))
	v287 = v284 - v286
	if base.Ui64(v191) <= base.Ui64(v287) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v290 = F___pthread_mutex_unlock(m, int32(27395260))
	mBase = m.M
	goto L59
L76:
	;
	goto L77
L77:
	;
	v295 = m.G0
	v296 = int32(16)
	v297 = v295 - v296
	m.G0 = v297
	v300 = F___clock_gettime(m, int32(0), v297)
	mBase = m.M
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8)))
	v302 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4))))
	m.G0 = v297 + v296
	v309 = base.I64_div_u_s(v302, int64(1000))
	goto L78
L78:
	;
	v313 = v191 - v287 + (v301*int64(1000000)+v309)*int64(1000)
	v314 = int64(1000000000)
	v315 = base.I64_div_u_s(v313, v314)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = v315
	v319 = v313 - v315*v314
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = uint32(v319)
	v322 = int32(27395260)
	v325 = F___pthread_cond_timedwait(m, int32(27395340), v322, v10+int32(24))
	mBase = m.M
	v327 = F___pthread_mutex_unlock(m, v322)
	mBase = m.M
	v329 = F___pthread_mutex_lock(m, v322)
	mBase = m.M
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395528, 0, 8)))
	if v331 == int64(0) {
		goto L72
	} else {
		goto L79
	}
L79:
	;
	goto L73
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395536, 0, 4))) = v349
	v352 = F___pthread_mutex_unlock(m, int32(27395260))
	mBase = m.M
	v353 = int32(27395174)
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v358 = v354*int32(1048800) + int32(20053408)
	v359 = F___pthread_mutex_lock(m, v358)
	mBase = m.M
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v361 != v354 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v364 = v358
	goto L84
L82:
	;
	goto L83
L83:
	;
	F_translog_flush_buffers(m, v10+int32(40), v10+int32(16), v10+int32(8))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L63
	} else {
		goto L87
	}
L84:
	;
	v370 = F___pthread_mutex_unlock(m, v364)
	mBase = m.M
	v371 = int32(27395174)
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v376 = v372*int32(1048800) + int32(20053408)
	v377 = F___pthread_mutex_lock(m, v376)
	mBase = m.M
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v372 != v379 {
		v364 = v376
		goto L84
	} else {
		goto L86
	}
L85:
	;
	goto L83
L86:
	;
	goto L85
L87:
	;
	goto L67
L88:
	;
	v448 = F___pthread_mutex_lock(m, int32(27395260))
	mBase = m.M
	v449 = int32(0)
	v451 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395216, 0, 8))) = v451
	v453 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
	if v453 == int64(0) {
		v459 = v449
		goto L58
	} else {
		goto L96
	}
L89:
	;
	v422 = int32(1)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395196, 0, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545204, 0, 4)))
	v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
	v432 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395216, 0, 8)))
	v437 = F_translog_sync_files(m, v424, v425, base.B2i32(base.Ui32(v422) < base.Ui32(v427))&base.B2i32(base.Ui64(int64(8191)) < base.Ui64(v430^v432)))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L63
	} else {
		goto L92
	}
L90:
	;
	if v411&int32(255) == int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v417 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27395612, 0, 4))) = uint32(v417)
	v420 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395616, 0, 1))) = uint8(v420)
	goto L88
L92:
	;
	if v437 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v440 = F___pthread_mutex_lock(m, int32(27395260))
	mBase = m.M
	v459 = v422
	goto L58
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395612, 0, 4))) = v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395608, 0, 4))) = v425
	goto L88
L96:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395192, 0, 8))) = v453
	v459 = v449
	goto L58
L97:
	;
	v503 = v459
	goto L1
L98:
	;
	v482 = F___private_cond_signal(m, v476, int32(-1))
	mBase = m.M
	goto L97
L99:
	;
	goto L100
L100:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395288, 12, 4)))
	if v483 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v485 = int32(27395296)
	goto L104
L102:
	;
	goto L103
L103:
	;
	goto L97
L104:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395296, 0, 4)))
	v492 = base.AtomicRmwCmpxchg32(m, v485, int32(0), v488, v488+int32(1))
	if v488 != v492 {
		goto L104
	} else {
		goto L106
	}
L105:
	;
	F___wasilibc_futex_wake_wasix(m, v485, int32(2147483647))
	mBase = m.M
	goto L103
L106:
	;
	goto L105
}
func F_translog_read_record(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int64
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int64
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v234 int64
	_ = v234
	var v238 int64
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v257 int32
	_ = v257
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v401 int64
	_ = v401
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v418 int32
	_ = v418
	v14 = m.G0
	v16 = v14 - int32(9328)
	m.G0 = v16
	v18 = l1 + l2
	if l0 != int64(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v16 + int32(9328)
	return v418
L2:
	;
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9312, 2))))
	if base.Ui32(v65) <= base.Ui32(l1) {
		goto L14
	} else {
		goto L15
	}
L3:
	;
	v27 = int32(0)
	v28 = int32(1)
	v30 = v16 + int32(1072)
	v32 = F_translog_scanner_init(m, l0, v28, v30, v28)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9308, 4)))
	if base.Ui32(v21) <= base.Ui32(l1) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9312, 2))))
	if base.Ui32(v23) <= base.Ui32(l1) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if base.Ui32(v18) < base.Ui32(v23) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	goto L3
L8:
	;
	return int32(0)
L9:
	;
	if v32 != 0 {
		v418 = v27
		goto L1
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1044, 4))) = int32(0)
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9264, 8)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9296, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v38 + base.I64_extend_i32_u(v39)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9288, 4)))
	v46 = F_translog_read_record_header_from_buffer(m, v43, v39&int32(65535), v16, v30)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	if v46 == int32(-1) {
		v418 = v27
		goto L1
	} else {
		goto L12
	}
L12:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9312, 2))) = uint16(v46)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9316, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9308, 4))) = v46 & int32(65535)
	v56 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9324, 1))) = uint8(v56)
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1066, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9304, 4))) = v58
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1068, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9314, 2))) = uint16(v60)
	goto L2
L13:
	;
	v103 = v16 + int32(1072)
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9314, 2))))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9308, 4)))
	v107 = v98
	v109 = v99
	v111 = v104
	v112 = v105
	v114 = v101
	goto L34
L14:
	;
	v98 = l1
	v99 = l3
	v101 = l2
	goto L13
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v18) < base.Ui32(v65) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v68 = v18
	goto L19
L18:
	;
	v68 = v65
	goto L19
L19:
	;
	v71 = (v68 - l1) & int32(65535)
	if v71 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	base.MemoryCopy(m, l3, l1+v16+int32(20), v71)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v76 = l2 - v71
	if v76 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9292, 4)))
	if v79 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v98 = l1 + v71
	v99 = l3 + v71
	v101 = v76
	goto L13
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v84 = int64(0)
	F_pagecache_unlock_by_link(m, v81, v79, int32(5), int32(3), v84, v84, int32(0))
	mBase = m.M
	goto L28
L27:
	;
	goto L28
L28:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1044, 4)))
	if v88 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v418 = l2
	goto L1
L30:
	;
	goto L31
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	F_my_free(m, v91)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L8
	} else {
		goto L32
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1044, 4))) = int32(0)
	v418 = l2
	goto L1
L33:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9292, 4)))
	if v396 != 0 {
		goto L123
	} else {
		goto L124
	}
L34:
	;
	v121 = v112 + v111&int32(65535)
	if base.Ui32(v121) <= base.Ui32(v107) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v389 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9324, 1))) = uint8(v389)
	goto L33
L36:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9324, 1))))
	if v162 != 0 {
		goto L33
	} else {
		goto L56
	}
L37:
	;
	v157 = v107
	v158 = v109
	v160 = v114
	v161 = v121
	goto L36
L38:
	;
	goto L39
L39:
	;
	v123 = v121 - v107
	if base.Ui32(v123) < base.Ui32(v114) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v125 = v123
	goto L42
L41:
	;
	v125 = v114
	goto L42
L42:
	;
	if v125 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9288, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9304, 4)))
	base.MemoryCopy(m, v109, v126+v127+(v107-v112), v125)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v132 = v114 - v125
	if v132 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9292, 4)))
	if v135 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9308, 4)))
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9314, 2))))
	v157 = v107 + v125
	v158 = v109 + v125
	v160 = v132
	v161 = v154 + v155
	goto L36
L49:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v140 = int64(0)
	F_pagecache_unlock_by_link(m, v137, v135, int32(5), int32(3), v140, v140, int32(0))
	mBase = m.M
	goto L51
L50:
	;
	goto L51
L51:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1044, 4)))
	if v144 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v418 = l2
	goto L1
L53:
	;
	goto L54
L54:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	F_my_free(m, v147)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L8
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1044, 4))) = int32(0)
	v418 = l2
	goto L1
L56:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1044, 4)))
	if v163 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9296, 4)))
	v220 = v216 + v219
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	v223 = v221 & int32(192)
	if v223 != 0 {
		goto L73
	} else {
		goto L74
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9320, 4))) = v205 + int32(1)
	v211 = F_translog_get_next_chunk(m, v103)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L8
	} else {
		goto L68
	}
L59:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9320, 4)))
	v205 = v166
	goto L58
L60:
	;
	goto L61
L61:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9320, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9316, 4)))
	if v163-int32(1) == v170 {
		v205 = v167
		goto L58
	} else {
		goto L62
	}
L62:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v170<<(uint(int32(4))%32))), 8, 1))))
	if v167 != v176 {
		v205 = v167
		goto L58
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9320, 4))) = int32(0)
	v181 = v170 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9316, 4))) = v181
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9292, 4)))
	if v183 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v188 = int64(0)
	F_pagecache_unlock_by_link(m, v185, v183, int32(5), int32(3), v188, v188, int32(0))
	mBase = m.M
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9316, 4)))
	v194 = v192
	v195 = v193
	goto L66
L65:
	;
	v194 = v172
	v195 = v181
	goto L66
L66:
	;
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195<<(uint(int32(4))%32)+v194)), 0, 8)))
	v200 = int32(1)
	v202 = F_translog_scanner_init(m, v199, v200, v103, v200)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L8
	} else {
		goto L67
	}
L67:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9288, 4)))
	v216 = v204
	goto L57
L68:
	;
	if v211 != 0 {
		goto L33
	} else {
		goto L69
	}
L69:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9288, 4)))
	if v213 == int32(27395596) {
		goto L33
	} else {
		goto L70
	}
L70:
	;
	v216 = v213
	goto L57
L71:
	;
	goto L35
L72:
	;
	switch int32(base.Ui32(v221)>>(uint(int32(6))%32)) - int32(1) {
	case 0, 2:
		v276 = int32(3)
		goto L82
	case 1:
		goto L83
	default:
		goto L84
	}
L73:
	;
	if v223 != int32(64) {
		goto L72
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1044, 4)))
	if v226 == int32(0) {
		goto L71
	} else {
		goto L77
	}
L76:
	;
	goto L71
L77:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9292, 4)))
	if v229 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v234 = int64(0)
	F_pagecache_unlock_by_link(m, v231, v229, int32(5), int32(3), v234, v234, int32(0))
	mBase = m.M
	goto L80
L79:
	;
	goto L80
L80:
	;
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1056, 8)))
	v239 = int32(1)
	v241 = F_translog_scanner_init(m, v238, v239, v103, v239)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L8
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9308, 4))) = v161
	v244 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9324, 1))) = uint8(v244)
	v246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1070, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9314, 2))) = uint16(v246)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9304, 4))) = v248
	v107 = v157
	v109 = v158
	v111 = v246
	v112 = v161
	v114 = v160
	goto L34
L82:
	;
	v278 = v219 & int32(65535)
	v282 = v216 + v278
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	switch int32(base.Ui32(v283)>>(uint(int32(6))%32)) - int32(1) {
	case 0:
		goto L97
	case 1:
		goto L96
	case 2:
		goto L95
	default:
		goto L98
	}
L83:
	;
	v276 = int32(1)
	goto L82
L84:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 3, 1))))
	switch v257 - int32(251) {
	case 0:
		goto L89
	case 1:
		goto L88
	case 2:
		goto L87
	case 3, 4:
		v268 = v220 + int32(3)
		goto L85
	default:
		goto L86
	}
L85:
	;
	v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 2))))
	if v273 != 0 {
		goto L90
	} else {
		goto L91
	}
L86:
	;
	v268 = v220 + int32(4)
	goto L85
L87:
	;
	v268 = v220 + int32(8)
	goto L85
L88:
	;
	v268 = v220 + int32(7)
	goto L85
L89:
	;
	v268 = v220 + int32(6)
	goto L85
L90:
	;
	v274 = int32(0)
	goto L92
L91:
	;
	v274 = v268 - v220 + int32(2)
	goto L92
L92:
	;
	v276 = v274
	goto L82
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9304, 4))) = v219 + v276&int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9308, 4))) = v161
	v387 = v377&int32(65535) - v276
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9314, 2))) = uint16(v387)
	v107 = v157
	v109 = v158
	v111 = v387
	v112 = v161
	v114 = v160
	goto L34
L94:
	;
	goto L93
L95:
	;
	v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 1, 2))))
	v377 = v372 + int32(3)
	goto L94
L96:
	;
	v377 = int32(8192) - v278
	goto L94
L97:
	;
	v329 = v283 & int32(63) * int32(40)
	v330 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 19001524, 2))))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 19001520, 4)))
	if v331 == int32(3) {
		goto L110
	} else {
		goto L111
	}
L98:
	;
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 3, 1))))
	switch v290 - int32(251) {
	case 0:
		goto L103
	case 1:
		goto L102
	case 2:
		goto L101
	case 3, 4:
		v310 = v282 + int32(3)
		v311 = int32(0)
		goto L99
	default:
		goto L100
	}
L99:
	;
	v314 = v310 - v282 + int32(2)
	v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 2))))
	if v315 != 0 {
		goto L104
	} else {
		goto L105
	}
L100:
	;
	v310 = v282 + int32(4)
	v311 = v290
	goto L99
L101:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v310 = v282 + int32(8)
	v311 = v307
	goto L99
L102:
	;
	v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 2))))
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(6))), 0, 1))))
	v310 = v282 + int32(7)
	v311 = v298 | v301<<(uint(int32(16))%32)
	goto L99
L103:
	;
	v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 2))))
	v310 = v282 + int32(6)
	v311 = v295
	goto L99
L104:
	;
	v377 = v314 + v315
	goto L94
L105:
	;
	goto L106
L106:
	;
	v317 = int32(65535)
	v319 = v311 + v314&v317
	v323 = (int32(8192) - v278) & v317
	if base.Ui32(v319) < base.Ui32(v323) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v325 = v319
	goto L109
L108:
	;
	v325 = v323
	goto L109
L109:
	;
	v377 = v325
	goto L94
L110:
	;
	v377 = v330 + int32(3)
	goto L94
L111:
	;
	goto L112
L112:
	;
	v337 = v330 + int32(3)
	v340 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+int32(19001520))), 20, 2))))
	if v340 <= int32(0) {
		v377 = v337
		goto L94
	} else {
		goto L113
	}
L113:
	;
	v346 = v282 + int32(3)
	v347 = v337
	v348 = v340
	goto L114
L114:
	;
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	v352 = int32(base.Ui32(v350) >> (uint(int32(6)) % 32))
	v354 = v352 + int32(2)
	if v350 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v377 = v367
	goto L94
L116:
	;
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 1, 1))))
	if v359 == int32(1) {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	v363 = v354
	goto L118
L118:
	;
	v367 = v363 + v347 - int32(7)
	v369 = v348 - int32(1)
	if v369 != 0 {
		v346 = v363 + v346
		v347 = v367
		v348 = v369
		goto L114
	} else {
		goto L122
	}
L119:
	;
	v362 = v352 + int32(9)
	goto L121
L120:
	;
	v362 = v354
	goto L121
L121:
	;
	v363 = v362
	goto L118
L122:
	;
	goto L115
L123:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v401 = int64(0)
	F_pagecache_unlock_by_link(m, v398, v396, int32(5), int32(3), v401, v401, int32(0))
	mBase = m.M
	goto L125
L124:
	;
	goto L125
L125:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1044, 4)))
	if v405 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	F_my_free(m, v406)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L8
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v418 = l2 - v160
	goto L1
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1044, 4))) = int32(0)
	goto L128
}
func F_translog_scanner_init(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	v2 = l1
	v4 = l3
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8229, 1))) = uint8(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8228, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8220, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8224, 4))) = base.I32_wrap_i64(l0) & int32(8191)
	v19 = int32(27395174)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v24 = v20*int32(1048800) + int32(20053408)
	v25 = F___pthread_mutex_lock(m, v24)
	mBase = m.M
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v27 != v20 {
		v32 = v24
		for {
			v35 = F___pthread_mutex_unlock(m, v32)
			mBase = m.M
			v36 = int32(27395174)
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
			v41 = v37*int32(1048800) + int32(20053408)
			v42 = F___pthread_mutex_lock(m, v41)
			mBase = m.M
			v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
			if v37 != v44 {
				v32 = v41
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v58 = F___pthread_mutex_unlock(m, v55+int32(1048704))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8200, 8))) = v53
	v60 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8224, 4))))
	v61 = l0 - v60
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8192, 8))) = v61
	if base.Ui64(v61^v53) <= base.Ui64(int64(4294967295)) {
		v68 = base.I32_wrap_i64(v53) & int32(8191)
		if v68 != 0 {
			v70 = v68
		} else {
			v70 = int32(8192)
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8208, 8))) = v53 - base.I64_extend_i32_u(v70)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = l2 - int32(-8192)
		v88 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v88)
		v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8229, 1))))
		if v95 != 0 {
			v96 = l2 + int32(8220)
		} else {
			v96 = v88
		}
		v97 = F_translog_get_page(m, v9+int32(8), l2, v96)
		mBase = m.M
		v98 = m.ExcPending
		if v98 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8216, 4))) = v97
			v102 = base.B2i32(v97 == int32(0))
			m.G0 = v9 + int32(16)
			return v102
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8208, 8))) = v61
		v80 = F_translog_get_last_page_addr(m, l2+int32(8208), v9+int32(7))
		mBase = m.M
		v83 = m.ExcPending
		if v83 != 0 {
			return int32(0)
		} else {
			if v80 != 0 {
				v102 = int32(1)
				m.G0 = v9 + int32(16)
				return v102
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = l2 - int32(-8192)
				v88 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v88)
				v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8229, 1))))
				if v95 != 0 {
					v96 = l2 + int32(8220)
				} else {
					v96 = v88
				}
				v97 = F_translog_get_page(m, v9+int32(8), l2, v96)
				mBase = m.M
				v98 = m.ExcPending
				if v98 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8216, 4))) = v97
					v102 = base.B2i32(v97 == int32(0))
					m.G0 = v9 + int32(16)
					return v102
				}
			}
		}
	}
}
func F_translog_soft_sync_end(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	var v23 int32
	_ = v23
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545225, 0, 1))))
	if v2 != 0 {
		v3 = int32(18545220)
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 8, 4)))
		v5 = F___pthread_mutex_lock(m, v4)
		mBase = m.M
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 4, 1))))
		if v6 == int32(0) {
			v9 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 4, 1))) = uint8(v9)
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 12, 4)))
			v12 = F_pthread_cond_broadcast(m, v11)
			mBase = m.M
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 8, 4)))
			v14 = F___pthread_mutex_unlock(m, v13)
			mBase = m.M
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 0, 4)))
			v16 = F___pthread_join(m, v15)
			mBase = m.M
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 8, 4)))
			v18 = F___pthread_mutex_unlock(m, v17)
			mBase = m.M
		}
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 8, 4)))
		v20 = F_pthread_mutex_destroy(m, v19)
		mBase = m.M
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 12, 4)))
		v22 = F_pthread_cond_destroy(m, v21)
		mBase = m.M
		v23 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545220, 5, 1))) = uint8(v23)
	} else {
	}
	return
}
