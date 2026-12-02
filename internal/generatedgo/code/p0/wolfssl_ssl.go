package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SSL_CTX_remove_session(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int64
	_ = v209
	var v210 int64
	_ = v210
	var v214 int64
	_ = v214
	var v215 int64
	_ = v215
	var v218 int64
	_ = v218
	var v219 int64
	_ = v219
	var v223 int64
	_ = v223
	var v224 int64
	_ = v224
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v287 int32
	_ = v287
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329, v329__h uint64
	_, _ = v329, v329__h
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347, v347__h uint64
	_, _ = v347, v347__h
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v365, v365__h uint64
	_, _ = v365, v365__h
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	v3 = int32(0)
	v6, v6__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-173)
	v18 = m.G0
	v20 = v18 + int32(-64)
	m.G0 = v20
	if l1 == v3 {
		v84 = v3
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l0 == int32(0) {
		v388 = v13
		goto L21
	} else {
		goto L22
	}
L2:
	;
	m.G0 = v20 - int32(-64)
	goto L1
L3:
	;
	if base.Ui32(l1) < base.Ui32(int32(18978080)) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v84 = l1
	goto L2
L5:
	;
	goto L6
L6:
	;
	if base.Ui32(int32(18995680)) <= base.Ui32(l1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v84 = l1
	goto L2
L8:
	;
	goto L9
L9:
	;
	v29 = F_wc_LockMutex(m, int32(18978048))
	mBase = m.M
	if v29 != 0 {
		v84 = v3
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v30) {
		v78 = v3
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v82 = F_wc_UnLockMutex(m, int32(18978048))
	mBase = m.M
	v84 = v78
	goto L2
L12:
	;
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v33) {
		v78 = v3
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v36 = base.AtomicFence(m)
	v38 = F_wc_LockMutex(m, int32(18970800))
	mBase = m.M
	if v38 != 0 {
		v78 = v3
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v40 = base.AtomicFence(m)
	v47 = v30*int32(656) + int32(18970832) + v39*int32(216)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 108, 1))))
	if v48 == int32(0) {
		v73 = v3
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v76 = F_wc_UnLockMutex(m, int32(18970800))
	mBase = m.M
	v78 = v73
	goto L11
L16:
	;
	v56 = F_wc_Md5Hash(m, v47+int32(76), int32(32), v20)
	mBase = m.M
	if v56 != 0 {
		v73 = v3
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v65 = int32(8)
	if v58 == int32(base.Ui32((v59^base.I32_rotr(v59, int32(16)))&int32(-16711936))>>(uint(v65)%32))^base.I32_rotr(v59, v65) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v71 = v47 + int32(8)
	goto L20
L19:
	;
	v71 = int32(0)
	goto L20
L20:
	;
	v73 = v71
	goto L15
L21:
	;
	m.G0 = v11 + int32(16)
	return v388
L22:
	;
	if v84 == int32(0) {
		v388 = v13
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v94 = int32(0)
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 1))))
	if v95&int32(64) != 0 {
		v375 = v94
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if v375 != 0 {
		goto L79
	} else {
		goto L80
	}
L25:
	;
	v98 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v98
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 44, 1))))
	if v104&int32(1) != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v107 = int32(12)
	goto L28
L27:
	;
	v107 = int32(68)
	goto L28
L28:
	;
	v108 = v84 + v107
	v110 = v11 + int32(12)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 2, 1))))
	v123 = m.G0
	v125 = v123 + int32(-64)
	m.G0 = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(0)
	v130 = F_wc_Md5Hash(m, v108, int32(32), v125)
	mBase = m.M
	if v130 != 0 {
		v287 = v130
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v287 != 0 {
		v375 = v94
		goto L24
	} else {
		goto L59
	}
L30:
	;
	m.G0 = v125 - int32(-64)
	goto L29
L31:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v137 = int32(8)
	v143 = base.I32_rem_u_s(int32(base.Ui32((v131^base.I32_rotr(v131, int32(16)))&int32(-16711936))>>(uint(v137)%32))^base.I32_rotr(v131, v137), int32(11))
	goto L34
L32:
	;
	if v147 != 0 {
		v287 = int32(-313)
		goto L30
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v147 = F_wc_LockMutex(m, int32(18970800))
	mBase = m.M
	goto L32
L36:
	;
	v155 = v143 * int32(656)
	v156 = int32(18970832) + v155
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v157) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v160 = int32(-1)
	goto L39
L38:
	;
	v160 = int32(0)
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v169 = v162&int32(3) | v157&(v165^int32(-1))
	if int32(0) < v169 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v287 = int32(0)
	goto L30
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4))) = v143
	goto L40
L42:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if base.Ui32(v173-int32(4)) < base.Ui32(int32(-3)) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	if v253 != 0 {
		goto L41
	} else {
		goto L58
	}
L45:
	;
	v180 = int32(2)
	goto L47
L46:
	;
	v180 = v173 - int32(1)
	goto L47
L47:
	;
	v194 = v180
	v196 = v169 + int32(1)
	goto L48
L48:
	;
	v203 = v155 + int32(18970840) + v194*int32(216)
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 100, 1))))
	if v204 != int32(32) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L44
L50:
	;
	if v194 <= int32(0) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 56, 1))))
	if v207 != v115 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 68, 8)))
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(84))), 0, 8)))
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 8)))
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 76, 8)))
	v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 8)))
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(92))), 0, 8)))
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(24))), 0, 8)))
	if v209^v210|(v214^v215)|(v218^v219|(v223^v224)) != int64(0) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v203
	goto L41
L54:
	;
	v236 = int32(2)
	goto L56
L55:
	;
	v236 = v194 - int32(1)
	goto L56
L56:
	;
	v237 = int32(1)
	v238 = v196 - v237
	if v237 < v238 {
		v194 = v236
		v196 = v238
		goto L48
	} else {
		goto L57
	}
L57:
	;
	goto L49
L58:
	;
	v255 = F_wc_UnLockMutex(m, int32(18970800))
	mBase = m.M
	goto L40
L59:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v297 == int32(0) {
		v375 = v94
		goto L24
	} else {
		goto L60
	}
L60:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 48, 4)))
	if v300 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	m.T0[v300].(func(*base.Module, int32, int32))(m, int32(0), v297)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v308 = int32(3)
	v309 = base.AtomicFence(m)
	v311 = v297 + int32(101)
	if v311&v308 != 0 {
		goto L69
	} else {
		goto L70
	}
L64:
	;
	return int32(0)
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 48, 4))) = int32(0)
	goto L63
L66:
	;
	v360 = int32(0)
	v362 = base.AtomicFence(m)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 100, 1))) = uint8(v360)
	v365, v365__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v297, int32(84), v365, v365__h)
	base.Simd_p_v128_store(m, v297, int32(68), v6, v6__h)
	v373 = F___pthread_mutex_unlock(m, int32(18970800))
	mBase = m.M
	goto L76
L67:
	;
	v343 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 40, 4))) = v343
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 32, 8))) = int64(0)
	v347, v347__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v341, int32(16), v347, v347__h)
	base.Simd_p_v128_store(m, v341, v343, v6, v6__h)
	if v342 == v343 {
		goto L66
	} else {
		goto L74
	}
L68:
	;
	v336 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 103, 1))) = uint8(v336)
	v341 = v297 + int32(104)
	v342 = int32(1)
	goto L67
L69:
	;
	v314 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 101, 1))) = uint8(v314)
	v317 = v297 + int32(102)
	if v317&int32(3) == v314 {
		v341 = v317
		v342 = v308
		goto L67
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v329, v329__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v311, int32(32), v329, v329__h)
	base.Simd_p_v128_store(m, v311, int32(16), v6, v6__h)
	base.Simd_p_v128_store(m, v311, int32(0), v6, v6__h)
	goto L66
L72:
	;
	v322 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 102, 1))) = uint8(v322)
	v325 = v297 + int32(103)
	if v325&int32(3) != 0 {
		goto L68
	} else {
		goto L73
	}
L73:
	;
	v341 = v325
	v342 = int32(2)
	goto L67
L74:
	;
	base.MemoryFill(m, v341+int32(44), int32(0), v342)
	goto L66
L75:
	;
	v375 = base.B2i32(v300 != v360)
	goto L24
L76:
	;
	goto L78
L78:
	;
	goto L75
L79:
	;
	v385 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 64, 4))) = v385
	v388 = v385
	goto L21
L80:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	if v379 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	m.T0[v379].(func(*base.Module, int32, int32))(m, l0, v84)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L64
	} else {
		goto L82
	}
L82:
	;
	goto L79
}
