package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509_CRL_get_REVOKED(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v289 int64
	_ = v289
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int64
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v435 int32
	_ = v435
	var v449 int32
	_ = v449
	v2 = int32(0)
	v9, v9__h = 0x0, 0x0
	if l0 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v15 != 0 {
		v449 = v15
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v449
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v16 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	goto L8
L8:
	;
	v23 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v23 == int32(0) {
		v449 = int32(0)
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v29, v29__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(0), v29, v29__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = int64(85899345920)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 248, 4)))
	if v35 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v38 = v35
	v45 = v2
	goto L15
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v23
	return v23
L15:
	;
	v47 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L9
	} else {
		goto L21
	}
L16:
	;
	goto L14
L17:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
	if v435 != 0 {
		v38 = v435
		v45 = v45 + int32(1)
		goto L15
	} else {
		goto L130
	}
L18:
	;
	v412 = v23
	goto L126
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v54
	v129 = F_wolfSSL_Malloc(m, int32(40))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L9
	} else {
		goto L48
	}
L20:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	if v116 != 0 {
		goto L44
	} else {
		goto L45
	}
L21:
	;
	if v47 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v47, int32(0), v9, v9__h)
	v54 = F_wolfSSL_Malloc(m, int32(44))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L9
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v82) {
		goto L18
	} else {
		goto L34
	}
L25:
	;
	if v54 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	base.Simd_p_v128_store(m, v54, int32(16), v9, v9__h)
	v58 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 40, 4))) = v58
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v54, v58, v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 28, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4))) = v54
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	if base.Ui32(int32(31)) < base.Ui32(v67-int32(1)) {
		goto L19
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	F_wolfSSL_Free(m, v47)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L9
	} else {
		goto L33
	}
L29:
	;
	v72 = F_wolfSSL_Malloc(m, v67)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L9
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4))) = v72
	if v72 != 0 {
		goto L20
	} else {
		goto L31
	}
L31:
	;
	F_wolfSSL_Free(m, v54)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L9
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	goto L24
L34:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v82)%32))&int32(1) == int32(0) {
		goto L18
	} else {
		goto L35
	}
L35:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v99 = v23
	goto L36
L36:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4)))
	if v107 != int32(5) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v449 = int32(0)
	goto L4
L38:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	m.T0[v95].(func(*base.Module, int32))(m, v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L9
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	F_wolfSSL_Free(m, v99)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L9
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	if v106 != 0 {
		v99 = v106
		goto L36
	} else {
		goto L43
	}
L43:
	;
	goto L37
L44:
	;
	base.MemoryCopy(m, v72, v38, v116)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 28, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 36, 4))) = v118
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 1))))
	v123 = v121 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 1))) = uint8(v123)
	goto L19
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v129
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = v280
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v283 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L48:
	;
	if v129 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v129, int32(16), v9, v9__h)
	base.Simd_p_v128_store(m, v129, int32(0), v9, v9__h)
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 1))))
	if base.Ui32(int32(1)) < base.Ui32((v139-int32(23))&int32(255)) {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 1))))
	if v146 == int32(0) {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 41, 1))))
	if v150 == int32(0) {
		v271 = int32(1)
		goto L52
	} else {
		goto L53
	}
L52:
	;
	if v271 != 0 {
		goto L84
	} else {
		goto L85
	}
L53:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 42, 1))))
	if v154 == int32(0) {
		v271 = int32(2)
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 43, 1))))
	if v158 == int32(0) {
		v271 = int32(3)
		goto L52
	} else {
		goto L55
	}
L55:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 1))))
	if v162 == int32(0) {
		v271 = int32(4)
		goto L52
	} else {
		goto L56
	}
L56:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 45, 1))))
	if v166 == int32(0) {
		v271 = int32(5)
		goto L52
	} else {
		goto L57
	}
L57:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 46, 1))))
	if v170 == int32(0) {
		v271 = int32(6)
		goto L52
	} else {
		goto L58
	}
L58:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 47, 1))))
	if v174 == int32(0) {
		v271 = int32(7)
		goto L52
	} else {
		goto L59
	}
L59:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 1))))
	if v178 == int32(0) {
		v271 = int32(8)
		goto L52
	} else {
		goto L60
	}
L60:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 49, 1))))
	if v182 == int32(0) {
		v271 = int32(9)
		goto L52
	} else {
		goto L61
	}
L61:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 50, 1))))
	if v186 == int32(0) {
		v271 = int32(10)
		goto L52
	} else {
		goto L62
	}
L62:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 51, 1))))
	if v190 == int32(0) {
		v271 = int32(11)
		goto L52
	} else {
		goto L63
	}
L63:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 1))))
	if v194 == int32(0) {
		v271 = int32(12)
		goto L52
	} else {
		goto L64
	}
L64:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 53, 1))))
	if v198 == int32(0) {
		v271 = int32(13)
		goto L52
	} else {
		goto L65
	}
L65:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 54, 1))))
	if v202 == int32(0) {
		v271 = int32(14)
		goto L52
	} else {
		goto L66
	}
L66:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 55, 1))))
	if v206 == int32(0) {
		v271 = int32(15)
		goto L52
	} else {
		goto L67
	}
L67:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 1))))
	if v210 == int32(0) {
		v271 = int32(16)
		goto L52
	} else {
		goto L68
	}
L68:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 57, 1))))
	if v214 == int32(0) {
		v271 = int32(17)
		goto L52
	} else {
		goto L69
	}
L69:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 58, 1))))
	if v218 == int32(0) {
		v271 = int32(18)
		goto L52
	} else {
		goto L70
	}
L70:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 59, 1))))
	if v222 == int32(0) {
		v271 = int32(19)
		goto L52
	} else {
		goto L71
	}
L71:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 1))))
	if v226 == int32(0) {
		v271 = int32(20)
		goto L52
	} else {
		goto L72
	}
L72:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 61, 1))))
	if v230 == int32(0) {
		v271 = int32(21)
		goto L52
	} else {
		goto L73
	}
L73:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 62, 1))))
	if v234 == int32(0) {
		v271 = int32(22)
		goto L52
	} else {
		goto L74
	}
L74:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 63, 1))))
	if v238 == int32(0) {
		v271 = int32(23)
		goto L52
	} else {
		goto L75
	}
L75:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 1))))
	if v242 == int32(0) {
		v271 = int32(24)
		goto L52
	} else {
		goto L76
	}
L76:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 65, 1))))
	if v246 == int32(0) {
		v271 = int32(25)
		goto L52
	} else {
		goto L77
	}
L77:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 66, 1))))
	if v250 == int32(0) {
		v271 = int32(26)
		goto L52
	} else {
		goto L78
	}
L78:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 67, 1))))
	if v254 == int32(0) {
		v271 = int32(27)
		goto L52
	} else {
		goto L79
	}
L79:
	;
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 1))))
	if v258 == int32(0) {
		v271 = int32(28)
		goto L52
	} else {
		goto L80
	}
L80:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 69, 1))))
	if v262 == int32(0) {
		v271 = int32(29)
		goto L52
	} else {
		goto L81
	}
L81:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 1))))
	if v266 == int32(0) {
		v271 = int32(30)
		goto L52
	} else {
		goto L82
	}
L82:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 71, 1))))
	if v269 != 0 {
		goto L47
	} else {
		goto L83
	}
L83:
	;
	v271 = int32(31)
	goto L52
L84:
	;
	base.MemoryCopy(m, v129, v38+int32(40), v271)
	goto L86
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4))) = v271
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 36, 4))) = v276
	goto L47
L87:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if v286 == int32(5) {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	goto L89
L89:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v296 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L9
	} else {
		goto L94
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
	goto L17
L91:
	;
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 8))) = v289
	goto L90
L92:
	;
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v47
	goto L90
L94:
	;
	if v296 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	base.Simd_p_v128_store(m, v296, int32(0), v9, v9__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 12, 4))) = v294
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 20, 4))) = v304
	if v304 == int32(5) {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L97
L97:
	;
	F_wolfSSL_X509_REVOKED_free(m, v47)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L9
	} else {
		goto L110
	}
L98:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v311 + int32(1)
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	if v315 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L99:
	;
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 8))) = v308
	goto L98
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4))) = v47
	goto L98
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v333
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 16, 4))) = v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 16, 4))) = v296
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if int32(0) < v346 {
		goto L17
	} else {
		goto L109
	}
L103:
	;
	v333 = v303
	v336 = v23
	goto L102
L104:
	;
	goto L105
L105:
	;
	v319 = v303
	v325 = v315
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = v319
	v330 = v319 - int32(1)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 16, 4)))
	if v331 != 0 {
		v319 = v330
		v325 = v331
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v333 = v330
	v336 = v325
	goto L102
L108:
	;
	goto L107
L109:
	;
	goto L97
L110:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v361) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v398 = v23
	goto L122
L112:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v361)%32))&int32(1) == int32(0) {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v378 = v23
	goto L114
L114:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 16, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 20, 4)))
	if v386 != int32(5) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v449 = int32(0)
	goto L4
L116:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 4)))
	m.T0[v374].(func(*base.Module, int32))(m, v389)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L9
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	F_wolfSSL_Free(m, v378)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L9
	} else {
		goto L120
	}
L119:
	;
	goto L118
L120:
	;
	if v385 != 0 {
		v378 = v385
		goto L114
	} else {
		goto L121
	}
L121:
	;
	goto L115
L122:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 16, 4)))
	F_wolfSSL_Free(m, v398)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L9
	} else {
		goto L124
	}
L123:
	;
	v449 = int32(0)
	goto L4
L124:
	;
	if v405 != 0 {
		v398 = v405
		goto L122
	} else {
		goto L125
	}
L125:
	;
	goto L123
L126:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 16, 4)))
	F_wolfSSL_Free(m, v412)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L9
	} else {
		goto L128
	}
L127:
	;
	v449 = int32(0)
	goto L4
L128:
	;
	if v419 != 0 {
		v412 = v419
		goto L126
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	goto L16
}
func F_wolfSSL_X509_CRL_set_lastUpdate(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v23 int32
	_ = v23
	v3 = int32(0)
	if l0 == v3 {
		v23 = v3
	} else {
		if l1 == int32(0) {
			v23 = v3
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v8 == int32(0) {
				v23 = v3
			} else {
				v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 200, 8))) = v11
				base.Simd_p_fx375(m, l1, v8)
				v23 = int32(1)
			}
		}
	}
	return v23
}
func F_wolfSSL_X509_CRL_set_nextUpdate(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v23 int32
	_ = v23
	v3 = int32(0)
	if l0 == v3 {
		v23 = v3
	} else {
		if l1 == int32(0) {
			v23 = v3
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v8 == int32(0) {
				v23 = v3
			} else {
				v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 240, 8))) = v11
				base.Simd_p_fx376(m, l1, v8)
				v23 = int32(1)
			}
		}
	}
	return v23
}
func F_wolfSSL_X509_EXTENSION_create_by_OBJ(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	if l1 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v110
L2:
	;
	v110 = int32(0)
	goto L1
L3:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if l0 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	if l0 == v98 {
		goto L2
	} else {
		goto L43
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = l2
	v88 = F_wolfSSL_ASN1_OBJECT_dup(m, l1)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L10
	} else {
		goto L39
	}
L7:
	;
	v15 = F_wolfSSL_Malloc(m, int32(132))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v25 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	return int32(0)
L11:
	;
	if v15 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v98 = int32(0)
	goto L5
L13:
	;
	goto L14
L14:
	;
	base.MemoryFill(m, v15, int32(0), int32(132))
	v84 = v15
	goto L6
L15:
	;
	v63 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v63
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v67 <= v63 {
		goto L34
	} else {
		goto L35
	}
L16:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 72, 1))))
	if v28&int32(2) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v31 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 4)))
	if v37 != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	F_wolfSSL_Free(m, v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L10
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = int32(0)
	goto L19
L23:
	;
	goto L22
L24:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 1))))
	if v38&int32(1) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 72, 1))))
	if v54&int32(1) == int32(0) {
		goto L15
	} else {
		goto L32
	}
L27:
	;
	F_wolfSSL_Free(m, v37)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L10
	} else {
		goto L31
	}
L28:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	if v43 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	F_wolfSSL_Free(m, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L10
	} else {
		goto L30
	}
L30:
	;
	goto L27
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 4))) = int32(0)
	goto L26
L32:
	;
	F_wolfSSL_Free(m, v25)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L10
	} else {
		goto L33
	}
L33:
	;
	goto L15
L34:
	;
	base.MemoryFill(m, l0+int32(8), int32(0), int32(88))
	v84 = l0
	goto L6
L35:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v70&int32(1) == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v75 == int32(0) {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	F_wolfSSL_Free(m, v75)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L10
	} else {
		goto L38
	}
L38:
	;
	goto L34
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = v88
	if v88 == int32(0) {
		v98 = v84
		goto L5
	} else {
		goto L40
	}
L40:
	;
	v95 = F_wolfSSL_ASN1_STRING_copy(m, v84+int32(8), l3)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L10
	} else {
		goto L41
	}
L41:
	;
	if v95 != 0 {
		v110 = v84
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v98 = v84
	goto L5
L43:
	;
	F_wolfSSL_X509_EXTENSION_free(m, v98)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L10
	} else {
		goto L44
	}
L44:
	;
	goto L2
}
func F_wolfSSL_X509_EXTENSION_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v45 <= int32(0) {
		goto L24
	} else {
		goto L25
	}
L5:
	;
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 1))))
	if v8&int32(2) != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v11 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4)))
	if v17 != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	F_wolfSSL_Free(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = int32(0)
	goto L8
L12:
	;
	return
L13:
	;
	goto L11
L14:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))))
	if v18&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 1))))
	if v34&int32(1) == int32(0) {
		goto L4
	} else {
		goto L22
	}
L17:
	;
	F_wolfSSL_Free(m, v17)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L12
	} else {
		goto L21
	}
L18:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	if v23 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	F_wolfSSL_Free(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4))) = int32(0)
	goto L16
L22:
	;
	F_wolfSSL_Free(m, v5)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	goto L4
L24:
	;
	v59 = int32(0)
	base.MemoryFill(m, l0+int32(8), v59, int32(88))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v62 == v59 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v48&int32(1) == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v53 == int32(0) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	F_wolfSSL_Free(m, v53)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L12
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L12
	} else {
		goto L46
	}
L30:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v65) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v93 = v62
	goto L42
L32:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v65)%32))&int32(1) == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v80 = v62
	goto L34
L34:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
	if v84 != int32(5) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L29
L36:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	m.T0[v78].(func(*base.Module, int32))(m, v87)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L12
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	F_wolfSSL_Free(m, v80)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L12
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	if v83 != 0 {
		v80 = v83
		goto L34
	} else {
		goto L41
	}
L41:
	;
	goto L35
L42:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
	F_wolfSSL_Free(m, v93)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L12
	} else {
		goto L44
	}
L43:
	;
	goto L29
L44:
	;
	if v96 != 0 {
		v93 = v96
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	goto L3
}
func F_wolfSSL_X509_EXTENSION_get_data(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	if l0 != 0 {
		v5 = l0 + int32(8)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wolfSSL_X509_LOOKUP_load_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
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
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v349 int32
	_ = v349
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v396 int32
	_ = v396
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v432 int32
	_ = v432
	var v439 int32
	_ = v439
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v474 int32
	_ = v474
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v495 int32
	_ = v495
	var v502 int32
	_ = v502
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v550 int32
	_ = v550
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v592 int32
	_ = v592
	var v599 int32
	_ = v599
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v620 int32
	_ = v620
	var v627 int32
	_ = v627
	var v634 int32
	_ = v634
	var v641 int32
	_ = v641
	var v648 int32
	_ = v648
	var v655 int32
	_ = v655
	var v662 int32
	_ = v662
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v710 int32
	_ = v710
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v756 int32
	_ = v756
	var v765 int32
	_ = v765
	var v770 int32
	_ = v770
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v785 int32
	_ = v785
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v4
	v17 = int32(-173)
	if l2 != int32(1) {
		v785 = v17
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v785
L2:
	;
	v21 = F_fopen(m, l1, int32(8707663))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v21 == int32(0) {
		v785 = v17
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v29 = F_fseek(m, v21, int32(0), int32(2))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v31 = F_fclose(m, v21)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v34 = F_ftell(m, v21)
	mBase = m.M
	v35 = int32(0)
	v37 = F_fseek(m, v21, v35, v35)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L3
	} else {
		goto L11
	}
L10:
	;
	v785 = int32(-463)
	goto L1
L11:
	;
	if v37 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v39 = F_fclose(m, v21)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L3
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	if base.Ui32(v34-int32(4194305)) < base.Ui32(int32(-4194304)) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v785 = int32(-463)
	goto L1
L16:
	;
	v779 = F_fclose(m, v21)
	mBase = m.M
	v780 = m.ExcPending
	if v780 != 0 {
		goto L3
	} else {
		goto L418
	}
L17:
	;
	v775 = int32(0)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v47 = F_wolfSSL_Malloc(m, v34)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	if v47 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v775 = int32(-303)
	goto L16
L22:
	;
	goto L23
L23:
	;
	v52 = int32(0)
	v54 = F_fread(m, v47, v34, int32(1), v21)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L3
	} else {
		goto L25
	}
L24:
	;
	F_wolfSSL_Free(m, v47)
	mBase = m.M
	v770 = m.ExcPending
	if v770 != 0 {
		goto L3
	} else {
		goto L417
	}
L25:
	;
	if v54 != int32(1) {
		v765 = v52
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v60 = v11 + int32(12)
	v62 = v11 + int32(8)
	switch int32(5) {
	case 0, 6, 17, 42:
		goto L45
	case 1, 13:
		goto L39
	default:
		v160 = int32(-173)
		goto L30
	case 3:
		goto L43
	case 5:
		goto L44
	case 7, 12:
		goto L41
	case 14, 16:
		goto L37
	case 15:
		goto L36
	case 18, 19:
		goto L38
	case 22, 25:
		goto L35
	case 23:
		goto L34
	case 26:
		goto L42
	case 41:
		goto L40
	case 44:
		goto L33
	}
L27:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v368 = F_strlen(m, v365)
	mBase = m.M
	if v368 == int32(0) {
		v396 = v47
		goto L207
	} else {
		goto L208
	}
L28:
	;
	v217 = v11 + int32(12)
	v219 = v11 + int32(8)
	switch int32(0) {
	case 0, 6, 17, 42:
		goto L136
	case 1, 13:
		goto L130
	default:
		v317 = int32(-173)
		goto L121
	case 3:
		goto L134
	case 5:
		goto L135
	case 7, 12:
		goto L132
	case 14, 16:
		goto L128
	case 15:
		goto L127
	case 18, 19:
		goto L129
	case 22, 25:
		goto L126
	case 23:
		goto L125
	case 26:
		goto L133
	case 41:
		goto L131
	case 44:
		goto L124
	}
L29:
	;
	if v160 != 0 {
		goto L28
	} else {
		goto L98
	}
L30:
	;
	goto L29
L31:
	;
	v160 = v159
	goto L30
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v157
	v159 = v156
	goto L31
L33:
	;
	if v60 != 0 {
		goto L94
	} else {
		goto L95
	}
L34:
	;
	if v60 != 0 {
		goto L90
	} else {
		goto L91
	}
L35:
	;
	if v60 != 0 {
		goto L86
	} else {
		goto L87
	}
L36:
	;
	if v60 != 0 {
		goto L82
	} else {
		goto L83
	}
L37:
	;
	if v60 != 0 {
		goto L78
	} else {
		goto L79
	}
L38:
	;
	if v60 != 0 {
		goto L74
	} else {
		goto L75
	}
L39:
	;
	if v60 != 0 {
		goto L70
	} else {
		goto L71
	}
L40:
	;
	if v60 != 0 {
		goto L66
	} else {
		goto L67
	}
L41:
	;
	if v60 != 0 {
		goto L62
	} else {
		goto L63
	}
L42:
	;
	if v60 != 0 {
		goto L58
	} else {
		goto L59
	}
L43:
	;
	if v60 != 0 {
		goto L54
	} else {
		goto L55
	}
L44:
	;
	if v60 != 0 {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	if v60 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15940864)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v67 = int32(0)
	if v62 == v67 {
		v159 = v67
		goto L31
	} else {
		goto L49
	}
L49:
	;
	v156 = v67
	v157 = int32(15940896)
	goto L32
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15940928)
	goto L52
L51:
	;
	goto L52
L52:
	;
	v74 = int32(0)
	if v62 == v74 {
		v159 = v74
		goto L31
	} else {
		goto L53
	}
L53:
	;
	v156 = v74
	v157 = int32(15940960)
	goto L32
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15940992)
	goto L56
L55:
	;
	goto L56
L56:
	;
	v81 = int32(0)
	if v62 == v81 {
		v159 = v81
		goto L31
	} else {
		goto L57
	}
L57:
	;
	v156 = v81
	v157 = int32(15941024)
	goto L32
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15941056)
	goto L60
L59:
	;
	goto L60
L60:
	;
	v88 = int32(0)
	if v62 == v88 {
		v159 = v88
		goto L31
	} else {
		goto L61
	}
L61:
	;
	v156 = v88
	v157 = int32(15941104)
	goto L32
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15941152)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v95 = int32(0)
	if v62 == v95 {
		v159 = v95
		goto L31
	} else {
		goto L65
	}
L65:
	;
	v156 = v95
	v157 = int32(15941184)
	goto L32
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15941216)
	goto L68
L67:
	;
	goto L68
L68:
	;
	v102 = int32(0)
	if v62 == v102 {
		v159 = v102
		goto L31
	} else {
		goto L69
	}
L69:
	;
	v156 = v102
	v157 = int32(15941248)
	goto L32
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15941280)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v109 = int32(0)
	if v62 == v109 {
		v159 = v109
		goto L31
	} else {
		goto L73
	}
L73:
	;
	v156 = v109
	v157 = int32(15941312)
	goto L32
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15941344)
	goto L76
L75:
	;
	goto L76
L76:
	;
	v116 = int32(0)
	if v62 == v116 {
		v159 = v116
		goto L31
	} else {
		goto L77
	}
L77:
	;
	v156 = v116
	v157 = int32(15941392)
	goto L32
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15941424)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v123 = int32(0)
	if v62 == v123 {
		v159 = v123
		goto L31
	} else {
		goto L81
	}
L81:
	;
	v156 = v123
	v157 = int32(15941456)
	goto L32
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15941488)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v130 = int32(0)
	if v62 == v130 {
		v159 = v130
		goto L31
	} else {
		goto L85
	}
L85:
	;
	v156 = v130
	v157 = int32(15941520)
	goto L32
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15941552)
	goto L88
L87:
	;
	goto L88
L88:
	;
	v137 = int32(0)
	if v62 == v137 {
		v159 = v137
		goto L31
	} else {
		goto L89
	}
L89:
	;
	v156 = v137
	v157 = int32(15941584)
	goto L32
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15941616)
	goto L92
L91:
	;
	goto L92
L92:
	;
	v144 = int32(0)
	if v62 == v144 {
		v159 = v144
		goto L31
	} else {
		goto L93
	}
L93:
	;
	v156 = v144
	v157 = int32(15941664)
	goto L32
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(15941712)
	goto L96
L95:
	;
	goto L96
L96:
	;
	v151 = int32(0)
	if v62 == v151 {
		v159 = v151
		goto L31
	} else {
		goto L97
	}
L97:
	;
	v156 = v151
	v157 = int32(15941760)
	goto L32
L98:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v164 = F_strlen(m, v161)
	mBase = m.M
	if v164 == int32(0) {
		v192 = v47
		goto L100
	} else {
		goto L101
	}
L99:
	;
	if v192 == int32(0) {
		goto L28
	} else {
		goto L112
	}
L100:
	;
	goto L99
L101:
	;
	if base.Ui32(v34) < base.Ui32(v164) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v192 = int32(0)
	goto L100
L103:
	;
	v168 = v47
	v170 = v34
	goto L104
L104:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if v173 == int32(0) {
		goto L102
	} else {
		goto L106
	}
L105:
	;
	goto L102
L106:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	if v176 == v173 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v178 = F_memcmp(m, v168, v161, v164)
	mBase = m.M
	if v178 == int32(0) {
		v192 = v168
		goto L100
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v181 = int32(1)
	v184 = v170 - v181
	if base.Ui32(v164) <= base.Ui32(v184) {
		v168 = v168 + v181
		v170 = v184
		goto L104
	} else {
		goto L111
	}
L110:
	;
	goto L109
L111:
	;
	goto L105
L112:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 4, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 48, 4)))
	if v201 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v208 = v201
	goto L115
L114:
	;
	v203 = F_wolfSSL_CertManagerEnableCRL(m, v200, int32(2))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L3
	} else {
		goto L116
	}
L115:
	;
	v211 = F_BufferLoadCRL(m, v208, v47, v34, int32(1), int32(0))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L3
	} else {
		goto L118
	}
L116:
	;
	if v203 != int32(1) {
		v765 = v52
		goto L24
	} else {
		goto L117
	}
L117:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 48, 4)))
	v208 = v207
	goto L115
L118:
	;
	if v211 == int32(1) {
		goto L27
	} else {
		goto L119
	}
L119:
	;
	v765 = v211
	goto L24
L120:
	;
	if v317 != 0 {
		v765 = v52
		goto L24
	} else {
		goto L189
	}
L121:
	;
	goto L120
L122:
	;
	v317 = v316
	goto L121
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v314
	v316 = v313
	goto L122
L124:
	;
	if v217 != 0 {
		goto L185
	} else {
		goto L186
	}
L125:
	;
	if v217 != 0 {
		goto L181
	} else {
		goto L182
	}
L126:
	;
	if v217 != 0 {
		goto L177
	} else {
		goto L178
	}
L127:
	;
	if v217 != 0 {
		goto L173
	} else {
		goto L174
	}
L128:
	;
	if v217 != 0 {
		goto L169
	} else {
		goto L170
	}
L129:
	;
	if v217 != 0 {
		goto L165
	} else {
		goto L166
	}
L130:
	;
	if v217 != 0 {
		goto L161
	} else {
		goto L162
	}
L131:
	;
	if v217 != 0 {
		goto L157
	} else {
		goto L158
	}
L132:
	;
	if v217 != 0 {
		goto L153
	} else {
		goto L154
	}
L133:
	;
	if v217 != 0 {
		goto L149
	} else {
		goto L150
	}
L134:
	;
	if v217 != 0 {
		goto L145
	} else {
		goto L146
	}
L135:
	;
	if v217 != 0 {
		goto L141
	} else {
		goto L142
	}
L136:
	;
	if v217 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15940864)
	goto L139
L138:
	;
	goto L139
L139:
	;
	v224 = int32(0)
	if v219 == v224 {
		v316 = v224
		goto L122
	} else {
		goto L140
	}
L140:
	;
	v313 = v224
	v314 = int32(15940896)
	goto L123
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15940928)
	goto L143
L142:
	;
	goto L143
L143:
	;
	v231 = int32(0)
	if v219 == v231 {
		v316 = v231
		goto L122
	} else {
		goto L144
	}
L144:
	;
	v313 = v231
	v314 = int32(15940960)
	goto L123
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15940992)
	goto L147
L146:
	;
	goto L147
L147:
	;
	v238 = int32(0)
	if v219 == v238 {
		v316 = v238
		goto L122
	} else {
		goto L148
	}
L148:
	;
	v313 = v238
	v314 = int32(15941024)
	goto L123
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15941056)
	goto L151
L150:
	;
	goto L151
L151:
	;
	v245 = int32(0)
	if v219 == v245 {
		v316 = v245
		goto L122
	} else {
		goto L152
	}
L152:
	;
	v313 = v245
	v314 = int32(15941104)
	goto L123
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15941152)
	goto L155
L154:
	;
	goto L155
L155:
	;
	v252 = int32(0)
	if v219 == v252 {
		v316 = v252
		goto L122
	} else {
		goto L156
	}
L156:
	;
	v313 = v252
	v314 = int32(15941184)
	goto L123
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15941216)
	goto L159
L158:
	;
	goto L159
L159:
	;
	v259 = int32(0)
	if v219 == v259 {
		v316 = v259
		goto L122
	} else {
		goto L160
	}
L160:
	;
	v313 = v259
	v314 = int32(15941248)
	goto L123
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15941280)
	goto L163
L162:
	;
	goto L163
L163:
	;
	v266 = int32(0)
	if v219 == v266 {
		v316 = v266
		goto L122
	} else {
		goto L164
	}
L164:
	;
	v313 = v266
	v314 = int32(15941312)
	goto L123
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15941344)
	goto L167
L166:
	;
	goto L167
L167:
	;
	v273 = int32(0)
	if v219 == v273 {
		v316 = v273
		goto L122
	} else {
		goto L168
	}
L168:
	;
	v313 = v273
	v314 = int32(15941392)
	goto L123
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15941424)
	goto L171
L170:
	;
	goto L171
L171:
	;
	v280 = int32(0)
	if v219 == v280 {
		v316 = v280
		goto L122
	} else {
		goto L172
	}
L172:
	;
	v313 = v280
	v314 = int32(15941456)
	goto L123
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15941488)
	goto L175
L174:
	;
	goto L175
L175:
	;
	v287 = int32(0)
	if v219 == v287 {
		v316 = v287
		goto L122
	} else {
		goto L176
	}
L176:
	;
	v313 = v287
	v314 = int32(15941520)
	goto L123
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15941552)
	goto L179
L178:
	;
	goto L179
L179:
	;
	v294 = int32(0)
	if v219 == v294 {
		v316 = v294
		goto L122
	} else {
		goto L180
	}
L180:
	;
	v313 = v294
	v314 = int32(15941584)
	goto L123
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15941616)
	goto L183
L182:
	;
	goto L183
L183:
	;
	v301 = int32(0)
	if v219 == v301 {
		v316 = v301
		goto L122
	} else {
		goto L184
	}
L184:
	;
	v313 = v301
	v314 = int32(15941664)
	goto L123
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(15941712)
	goto L187
L186:
	;
	goto L187
L187:
	;
	v308 = int32(0)
	if v219 == v308 {
		v316 = v308
		goto L122
	} else {
		goto L188
	}
L188:
	;
	v313 = v308
	v314 = int32(15941760)
	goto L123
L189:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v321 = F_strlen(m, v318)
	mBase = m.M
	if v321 == int32(0) {
		v349 = v47
		goto L191
	} else {
		goto L192
	}
L190:
	;
	if v349 == int32(0) {
		v765 = v52
		goto L24
	} else {
		goto L203
	}
L191:
	;
	goto L190
L192:
	;
	if base.Ui32(v34) < base.Ui32(v321) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v349 = int32(0)
	goto L191
L194:
	;
	v325 = v47
	v327 = v34
	goto L195
L195:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 1))))
	if v330 == int32(0) {
		goto L193
	} else {
		goto L197
	}
L196:
	;
	goto L193
L197:
	;
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))))
	if v333 == v330 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v335 = F_memcmp(m, v325, v318, v321)
	mBase = m.M
	if v335 == int32(0) {
		v349 = v325
		goto L191
	} else {
		goto L201
	}
L199:
	;
	goto L200
L200:
	;
	v338 = int32(1)
	v341 = v327 - v338
	if base.Ui32(v321) <= base.Ui32(v341) {
		v325 = v325 + v338
		v327 = v341
		goto L195
	} else {
		goto L202
	}
L201:
	;
	goto L200
L202:
	;
	goto L196
L203:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v358 = F_X509StoreLoadCertBuffer(m, v356, v47, v34, int32(1))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L3
	} else {
		goto L204
	}
L204:
	;
	if v358 == int32(0) {
		v765 = v52
		goto L24
	} else {
		goto L205
	}
L205:
	;
	goto L27
L206:
	;
	if v396 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L207:
	;
	goto L206
L208:
	;
	if base.Ui32(v34) < base.Ui32(v368) {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v396 = int32(0)
	goto L207
L210:
	;
	v372 = v47
	v374 = v34
	goto L211
L211:
	;
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	if v377 == int32(0) {
		goto L209
	} else {
		goto L213
	}
L212:
	;
	goto L209
L213:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 1))))
	if v380 == v377 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v382 = F_memcmp(m, v372, v365, v368)
	mBase = m.M
	if v382 == int32(0) {
		v396 = v372
		goto L207
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	v385 = int32(1)
	v388 = v374 - v385
	if base.Ui32(v368) <= base.Ui32(v388) {
		v372 = v372 + v385
		v374 = v388
		goto L211
	} else {
		goto L218
	}
L217:
	;
	goto L216
L218:
	;
	goto L212
L219:
	;
	v765 = int32(1)
	goto L24
L220:
	;
	goto L221
L221:
	;
	v405 = v34
	v409 = v396
	v411 = v47
	goto L222
L222:
	;
	v414 = v409 + int32(1)
	v415 = v405 + v411 - v414
	v418 = v11 + int32(12)
	v420 = v11 + int32(8)
	switch int32(5) {
	case 0, 6, 17, 42:
		goto L242
	case 1, 13:
		goto L236
	default:
		v518 = int32(-173)
		goto L227
	case 3:
		goto L240
	case 5:
		goto L241
	case 7, 12:
		goto L238
	case 14, 16:
		goto L234
	case 15:
		goto L233
	case 18, 19:
		goto L235
	case 22, 25:
		goto L232
	case 23:
		goto L231
	case 26:
		goto L239
	case 41:
		goto L237
	case 44:
		goto L230
	}
L223:
	;
	v765 = int32(1)
	goto L24
L224:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v728 = F_strlen(m, v725)
	mBase = m.M
	if v728 == int32(0) {
		v756 = v414
		goto L404
	} else {
		goto L405
	}
L225:
	;
	v575 = int32(1)
	v578 = v11 + int32(12)
	v580 = v11 + int32(8)
	switch int32(0) {
	case 0, 6, 17, 42:
		goto L333
	case 1, 13:
		goto L327
	default:
		v678 = int32(-173)
		goto L318
	case 3:
		goto L331
	case 5:
		goto L332
	case 7, 12:
		goto L329
	case 14, 16:
		goto L325
	case 15:
		goto L324
	case 18, 19:
		goto L326
	case 22, 25:
		goto L323
	case 23:
		goto L322
	case 26:
		goto L330
	case 41:
		goto L328
	case 44:
		goto L321
	}
L226:
	;
	if v518 != 0 {
		goto L225
	} else {
		goto L295
	}
L227:
	;
	goto L226
L228:
	;
	v518 = v517
	goto L227
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 4))) = v515
	v517 = v514
	goto L228
L230:
	;
	if v418 != 0 {
		goto L291
	} else {
		goto L292
	}
L231:
	;
	if v418 != 0 {
		goto L287
	} else {
		goto L288
	}
L232:
	;
	if v418 != 0 {
		goto L283
	} else {
		goto L284
	}
L233:
	;
	if v418 != 0 {
		goto L279
	} else {
		goto L280
	}
L234:
	;
	if v418 != 0 {
		goto L275
	} else {
		goto L276
	}
L235:
	;
	if v418 != 0 {
		goto L271
	} else {
		goto L272
	}
L236:
	;
	if v418 != 0 {
		goto L267
	} else {
		goto L268
	}
L237:
	;
	if v418 != 0 {
		goto L263
	} else {
		goto L264
	}
L238:
	;
	if v418 != 0 {
		goto L259
	} else {
		goto L260
	}
L239:
	;
	if v418 != 0 {
		goto L255
	} else {
		goto L256
	}
L240:
	;
	if v418 != 0 {
		goto L251
	} else {
		goto L252
	}
L241:
	;
	if v418 != 0 {
		goto L247
	} else {
		goto L248
	}
L242:
	;
	if v418 != 0 {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15940864)
	goto L245
L244:
	;
	goto L245
L245:
	;
	v425 = int32(0)
	if v420 == v425 {
		v517 = v425
		goto L228
	} else {
		goto L246
	}
L246:
	;
	v514 = v425
	v515 = int32(15940896)
	goto L229
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15940928)
	goto L249
L248:
	;
	goto L249
L249:
	;
	v432 = int32(0)
	if v420 == v432 {
		v517 = v432
		goto L228
	} else {
		goto L250
	}
L250:
	;
	v514 = v432
	v515 = int32(15940960)
	goto L229
L251:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15940992)
	goto L253
L252:
	;
	goto L253
L253:
	;
	v439 = int32(0)
	if v420 == v439 {
		v517 = v439
		goto L228
	} else {
		goto L254
	}
L254:
	;
	v514 = v439
	v515 = int32(15941024)
	goto L229
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15941056)
	goto L257
L256:
	;
	goto L257
L257:
	;
	v446 = int32(0)
	if v420 == v446 {
		v517 = v446
		goto L228
	} else {
		goto L258
	}
L258:
	;
	v514 = v446
	v515 = int32(15941104)
	goto L229
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15941152)
	goto L261
L260:
	;
	goto L261
L261:
	;
	v453 = int32(0)
	if v420 == v453 {
		v517 = v453
		goto L228
	} else {
		goto L262
	}
L262:
	;
	v514 = v453
	v515 = int32(15941184)
	goto L229
L263:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15941216)
	goto L265
L264:
	;
	goto L265
L265:
	;
	v460 = int32(0)
	if v420 == v460 {
		v517 = v460
		goto L228
	} else {
		goto L266
	}
L266:
	;
	v514 = v460
	v515 = int32(15941248)
	goto L229
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15941280)
	goto L269
L268:
	;
	goto L269
L269:
	;
	v467 = int32(0)
	if v420 == v467 {
		v517 = v467
		goto L228
	} else {
		goto L270
	}
L270:
	;
	v514 = v467
	v515 = int32(15941312)
	goto L229
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15941344)
	goto L273
L272:
	;
	goto L273
L273:
	;
	v474 = int32(0)
	if v420 == v474 {
		v517 = v474
		goto L228
	} else {
		goto L274
	}
L274:
	;
	v514 = v474
	v515 = int32(15941392)
	goto L229
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15941424)
	goto L277
L276:
	;
	goto L277
L277:
	;
	v481 = int32(0)
	if v420 == v481 {
		v517 = v481
		goto L228
	} else {
		goto L278
	}
L278:
	;
	v514 = v481
	v515 = int32(15941456)
	goto L229
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15941488)
	goto L281
L280:
	;
	goto L281
L281:
	;
	v488 = int32(0)
	if v420 == v488 {
		v517 = v488
		goto L228
	} else {
		goto L282
	}
L282:
	;
	v514 = v488
	v515 = int32(15941520)
	goto L229
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15941552)
	goto L285
L284:
	;
	goto L285
L285:
	;
	v495 = int32(0)
	if v420 == v495 {
		v517 = v495
		goto L228
	} else {
		goto L286
	}
L286:
	;
	v514 = v495
	v515 = int32(15941584)
	goto L229
L287:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15941616)
	goto L289
L288:
	;
	goto L289
L289:
	;
	v502 = int32(0)
	if v420 == v502 {
		v517 = v502
		goto L228
	} else {
		goto L290
	}
L290:
	;
	v514 = v502
	v515 = int32(15941664)
	goto L229
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = int32(15941712)
	goto L293
L292:
	;
	goto L293
L293:
	;
	v509 = int32(0)
	if v420 == v509 {
		v517 = v509
		goto L228
	} else {
		goto L294
	}
L294:
	;
	v514 = v509
	v515 = int32(15941760)
	goto L229
L295:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v522 = F_strlen(m, v519)
	mBase = m.M
	if v522 == int32(0) {
		v550 = v414
		goto L297
	} else {
		goto L298
	}
L296:
	;
	if v550 == int32(0) {
		goto L225
	} else {
		goto L309
	}
L297:
	;
	goto L296
L298:
	;
	if base.Ui32(v415) < base.Ui32(v522) {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	v550 = int32(0)
	goto L297
L300:
	;
	v526 = v414
	v528 = v415
	goto L301
L301:
	;
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	if v531 == int32(0) {
		goto L299
	} else {
		goto L303
	}
L302:
	;
	goto L299
L303:
	;
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))))
	if v534 == v531 {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v536 = F_memcmp(m, v526, v519, v522)
	mBase = m.M
	if v536 == int32(0) {
		v550 = v526
		goto L297
	} else {
		goto L307
	}
L305:
	;
	goto L306
L306:
	;
	v539 = int32(1)
	v542 = v528 - v539
	if base.Ui32(v522) <= base.Ui32(v542) {
		v526 = v526 + v539
		v528 = v542
		goto L301
	} else {
		goto L308
	}
L307:
	;
	goto L306
L308:
	;
	goto L302
L309:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 4, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 48, 4)))
	if v559 != 0 {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	v568 = v559
	goto L312
L311:
	;
	v562 = F_wolfSSL_CertManagerEnableCRL(m, v558, int32(2))
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L3
	} else {
		goto L313
	}
L312:
	;
	v571 = F_BufferLoadCRL(m, v568, v414, v415, int32(1), int32(0))
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L3
	} else {
		goto L315
	}
L313:
	;
	if v562 != int32(1) {
		v765 = int32(1)
		goto L24
	} else {
		goto L314
	}
L314:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 48, 4)))
	v568 = v566
	goto L312
L315:
	;
	if v571 != int32(1) {
		v765 = v571
		goto L24
	} else {
		goto L316
	}
L316:
	;
	goto L224
L317:
	;
	if v678 != 0 {
		v765 = v575
		goto L24
	} else {
		goto L386
	}
L318:
	;
	goto L317
L319:
	;
	v678 = v677
	goto L318
L320:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 4))) = v675
	v677 = v674
	goto L319
L321:
	;
	if v578 != 0 {
		goto L382
	} else {
		goto L383
	}
L322:
	;
	if v578 != 0 {
		goto L378
	} else {
		goto L379
	}
L323:
	;
	if v578 != 0 {
		goto L374
	} else {
		goto L375
	}
L324:
	;
	if v578 != 0 {
		goto L370
	} else {
		goto L371
	}
L325:
	;
	if v578 != 0 {
		goto L366
	} else {
		goto L367
	}
L326:
	;
	if v578 != 0 {
		goto L362
	} else {
		goto L363
	}
L327:
	;
	if v578 != 0 {
		goto L358
	} else {
		goto L359
	}
L328:
	;
	if v578 != 0 {
		goto L354
	} else {
		goto L355
	}
L329:
	;
	if v578 != 0 {
		goto L350
	} else {
		goto L351
	}
L330:
	;
	if v578 != 0 {
		goto L346
	} else {
		goto L347
	}
L331:
	;
	if v578 != 0 {
		goto L342
	} else {
		goto L343
	}
L332:
	;
	if v578 != 0 {
		goto L338
	} else {
		goto L339
	}
L333:
	;
	if v578 != 0 {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15940864)
	goto L336
L335:
	;
	goto L336
L336:
	;
	v585 = int32(0)
	if v580 == v585 {
		v677 = v585
		goto L319
	} else {
		goto L337
	}
L337:
	;
	v674 = v585
	v675 = int32(15940896)
	goto L320
L338:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15940928)
	goto L340
L339:
	;
	goto L340
L340:
	;
	v592 = int32(0)
	if v580 == v592 {
		v677 = v592
		goto L319
	} else {
		goto L341
	}
L341:
	;
	v674 = v592
	v675 = int32(15940960)
	goto L320
L342:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15940992)
	goto L344
L343:
	;
	goto L344
L344:
	;
	v599 = int32(0)
	if v580 == v599 {
		v677 = v599
		goto L319
	} else {
		goto L345
	}
L345:
	;
	v674 = v599
	v675 = int32(15941024)
	goto L320
L346:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15941056)
	goto L348
L347:
	;
	goto L348
L348:
	;
	v606 = int32(0)
	if v580 == v606 {
		v677 = v606
		goto L319
	} else {
		goto L349
	}
L349:
	;
	v674 = v606
	v675 = int32(15941104)
	goto L320
L350:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15941152)
	goto L352
L351:
	;
	goto L352
L352:
	;
	v613 = int32(0)
	if v580 == v613 {
		v677 = v613
		goto L319
	} else {
		goto L353
	}
L353:
	;
	v674 = v613
	v675 = int32(15941184)
	goto L320
L354:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15941216)
	goto L356
L355:
	;
	goto L356
L356:
	;
	v620 = int32(0)
	if v580 == v620 {
		v677 = v620
		goto L319
	} else {
		goto L357
	}
L357:
	;
	v674 = v620
	v675 = int32(15941248)
	goto L320
L358:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15941280)
	goto L360
L359:
	;
	goto L360
L360:
	;
	v627 = int32(0)
	if v580 == v627 {
		v677 = v627
		goto L319
	} else {
		goto L361
	}
L361:
	;
	v674 = v627
	v675 = int32(15941312)
	goto L320
L362:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15941344)
	goto L364
L363:
	;
	goto L364
L364:
	;
	v634 = int32(0)
	if v580 == v634 {
		v677 = v634
		goto L319
	} else {
		goto L365
	}
L365:
	;
	v674 = v634
	v675 = int32(15941392)
	goto L320
L366:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15941424)
	goto L368
L367:
	;
	goto L368
L368:
	;
	v641 = int32(0)
	if v580 == v641 {
		v677 = v641
		goto L319
	} else {
		goto L369
	}
L369:
	;
	v674 = v641
	v675 = int32(15941456)
	goto L320
L370:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15941488)
	goto L372
L371:
	;
	goto L372
L372:
	;
	v648 = int32(0)
	if v580 == v648 {
		v677 = v648
		goto L319
	} else {
		goto L373
	}
L373:
	;
	v674 = v648
	v675 = int32(15941520)
	goto L320
L374:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15941552)
	goto L376
L375:
	;
	goto L376
L376:
	;
	v655 = int32(0)
	if v580 == v655 {
		v677 = v655
		goto L319
	} else {
		goto L377
	}
L377:
	;
	v674 = v655
	v675 = int32(15941584)
	goto L320
L378:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15941616)
	goto L380
L379:
	;
	goto L380
L380:
	;
	v662 = int32(0)
	if v580 == v662 {
		v677 = v662
		goto L319
	} else {
		goto L381
	}
L381:
	;
	v674 = v662
	v675 = int32(15941664)
	goto L320
L382:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4))) = int32(15941712)
	goto L384
L383:
	;
	goto L384
L384:
	;
	v669 = int32(0)
	if v580 == v669 {
		v677 = v669
		goto L319
	} else {
		goto L385
	}
L385:
	;
	v674 = v669
	v675 = int32(15941760)
	goto L320
L386:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v682 = F_strlen(m, v679)
	mBase = m.M
	if v682 == int32(0) {
		v710 = v414
		goto L388
	} else {
		goto L389
	}
L387:
	;
	if v710 == int32(0) {
		v765 = v575
		goto L24
	} else {
		goto L400
	}
L388:
	;
	goto L387
L389:
	;
	if base.Ui32(v415) < base.Ui32(v682) {
		goto L390
	} else {
		goto L391
	}
L390:
	;
	v710 = int32(0)
	goto L388
L391:
	;
	v686 = v414
	v688 = v415
	goto L392
L392:
	;
	v691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 1))))
	if v691 == int32(0) {
		goto L390
	} else {
		goto L394
	}
L393:
	;
	goto L390
L394:
	;
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))))
	if v694 == v691 {
		goto L395
	} else {
		goto L396
	}
L395:
	;
	v696 = F_memcmp(m, v686, v679, v682)
	mBase = m.M
	if v696 == int32(0) {
		v710 = v686
		goto L388
	} else {
		goto L398
	}
L396:
	;
	goto L397
L397:
	;
	v699 = int32(1)
	v702 = v688 - v699
	if base.Ui32(v682) <= base.Ui32(v702) {
		v686 = v686 + v699
		v688 = v702
		goto L392
	} else {
		goto L399
	}
L398:
	;
	goto L397
L399:
	;
	goto L393
L400:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v719 = F_X509StoreLoadCertBuffer(m, v717, v414, v415, int32(1))
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L3
	} else {
		goto L401
	}
L401:
	;
	if v719 != 0 {
		goto L224
	} else {
		goto L402
	}
L402:
	;
	v765 = int32(0)
	goto L24
L403:
	;
	if v756 != 0 {
		v405 = v415
		v409 = v756
		v411 = v414
		goto L222
	} else {
		goto L416
	}
L404:
	;
	goto L403
L405:
	;
	if base.Ui32(v415) < base.Ui32(v728) {
		goto L406
	} else {
		goto L407
	}
L406:
	;
	v756 = int32(0)
	goto L404
L407:
	;
	v732 = v414
	v734 = v415
	goto L408
L408:
	;
	v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 0, 1))))
	if v737 == int32(0) {
		goto L406
	} else {
		goto L410
	}
L409:
	;
	goto L406
L410:
	;
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 0, 1))))
	if v740 == v737 {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v742 = F_memcmp(m, v732, v725, v728)
	mBase = m.M
	if v742 == int32(0) {
		v756 = v732
		goto L404
	} else {
		goto L414
	}
L412:
	;
	goto L413
L413:
	;
	v745 = int32(1)
	v748 = v734 - v745
	if base.Ui32(v728) <= base.Ui32(v748) {
		v732 = v732 + v745
		v734 = v748
		goto L408
	} else {
		goto L415
	}
L414:
	;
	goto L413
L415:
	;
	goto L409
L416:
	;
	goto L223
L417:
	;
	v775 = v765
	goto L16
L418:
	;
	v785 = v775
	goto L1
}
func F_wolfSSL_X509_NAME_ENTRY_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9, v9__h uint64
	_, _ = v9, v9__h
	v3 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			v7 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 4))) = v7
			v9, v9__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v3, v7, v9, v9__h)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_X509_NAME_delete_entry(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	v3 = int32(0)
	if l0 == v3 {
		v21 = v3
	} else {
		if base.Ui32(int32(15)) < base.Ui32(l1) {
			v21 = v3
		} else {
			v10 = l0 + l1*int32(20)
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 608, 4)))
			if v11 == int32(0) {
				v21 = v3
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(608))), 0, 4))) = int32(0)
				v21 = v10 + int32(596)
			}
		}
	}
	return v21
}
func F_wolfSSL_X509_NAME_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
		v8 = F_wolfSSL_Malloc(m, int32(1292))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				return int32(0)
			} else {
				if v8 != 0 {
					v17 = int32(0)
					base.MemoryFill(m, v8+int32(8), v17, int32(1280))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1288, 4))) = v6
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 + int32(12)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v17
				} else {
				}
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
				if v8 != 0 {
					v30 = int32(0)
					base.MemoryFill(m, v8+int32(8), v30, int32(1280))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1288, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 + int32(12)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v30
				} else {
				}
				v39 = F_wolfSSL_X509_NAME_copy(m, l0, v8)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					if v39 == int32(1) {
						return v8
					} else {
						F_FreeX509Name(m, v8)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							F_wolfSSL_Free(m, v8)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_NAME_new_ex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	v4 = F_wolfSSL_Malloc(m, int32(1292))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			if v4 != 0 {
				v11 = int32(0)
				base.MemoryFill(m, v4+int32(8), v11, int32(1280))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1288, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = v4 + int32(12)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v11
			} else {
			}
		} else {
		}
		return v4
	}
}
func F_wolfSSL_X509_PUBKEY_get(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v2 = int32(0)
	if l0 == v2 {
		v16 = v2
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v6 == int32(0) {
			v16 = v2
		} else {
			v13 = base.AtomicRmwAdd32(m, v6+int32(16), int32(0), int32(1))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v16 = v14
		}
	}
	return v16
}
func F_wolfSSL_X509_STORE_CTX_cleanup(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v6 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	F_wolfSSL_Free(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v9 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v9
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v15 == v9 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	return
L7:
	;
	goto L5
L8:
	;
	v41 = F_wolfSSL_Malloc(m, int32(336))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L6
	} else {
		goto L17
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	v20, v20__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v20, v20__h)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v24 = v15
	goto L12
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	F_wolfSSL_Free(m, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L6
	} else {
		goto L14
	}
L13:
	;
	v29 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v29
	v33, v33__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v33, v33__h)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v36 != 0 {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	if v26 != 0 {
		v24 = v26
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	goto L8
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v41
	if v41 == int32(0) {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	base.MemoryFill(m, v41, int32(0), int32(336))
	goto L1
}
func F_wolfSSL_X509_VERIFY_PARAM_get_flags(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		return v6
	}
}
func F_wolfSSL_X509_VERIFY_PARAM_set1_host(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	if l0 == int32(0) {
		return int32(0)
	} else {
		if l1 == int32(0) {
			base.MemoryFill(m, l0+int32(24), int32(0), int32(256))
			return int32(1)
		} else {
			if l2 != 0 {
				v20 = l2
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v20-int32(1))), 0, 1))))
				if v24 != 0 {
					v25 = int32(255)
					if base.Ui32(v25) <= base.Ui32(v20) {
						v28 = v25
					} else {
						v28 = v20
					}
					v37 = v28
					v40 = l0 + int32(24)
					if v37 != 0 {
						base.MemoryCopy(m, v40, l1, v37)
					} else {
					}
					v43 = int32(256) - v37
					if v43 == int32(0) {
						v50 = v37
					} else {
						base.MemoryFill(m, v37+v40, int32(0), v43)
						v50 = v37
					}
				} else {
					v29 = int32(255)
					v31 = v20 - int32(1)
					if base.Ui32(v29) <= base.Ui32(v31) {
						v34 = v29
					} else {
						v34 = v31
					}
					if v31 == int32(0) {
						v50 = v34
					} else {
						v37 = v34
						v40 = l0 + int32(24)
						if v37 != 0 {
							base.MemoryCopy(m, v40, l1, v37)
						} else {
						}
						v43 = int32(256) - v37
						if v43 == int32(0) {
							v50 = v37
						} else {
							base.MemoryFill(m, v37+v40, int32(0), v43)
							v50 = v37
						}
					}
				}
			} else {
				v18 = F_strlen(m, l1)
				mBase = m.M
				if v18 != 0 {
					v20 = v18
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v20-int32(1))), 0, 1))))
					if v24 != 0 {
						v25 = int32(255)
						if base.Ui32(v25) <= base.Ui32(v20) {
							v28 = v25
						} else {
							v28 = v20
						}
						v37 = v28
						v40 = l0 + int32(24)
						if v37 != 0 {
							base.MemoryCopy(m, v40, l1, v37)
						} else {
						}
						v43 = int32(256) - v37
						if v43 == int32(0) {
							v50 = v37
						} else {
							base.MemoryFill(m, v37+v40, int32(0), v43)
							v50 = v37
						}
					} else {
						v29 = int32(255)
						v31 = v20 - int32(1)
						if base.Ui32(v29) <= base.Ui32(v31) {
							v34 = v29
						} else {
							v34 = v31
						}
						if v31 == int32(0) {
							v50 = v34
						} else {
							v37 = v34
							v40 = l0 + int32(24)
							if v37 != 0 {
								base.MemoryCopy(m, v40, l1, v37)
							} else {
							}
							v43 = int32(256) - v37
							if v43 == int32(0) {
								v50 = v37
							} else {
								base.MemoryFill(m, v37+v40, int32(0), v43)
								v50 = v37
							}
						}
					}
				} else {
					v50 = int32(0)
				}
			}
			v53 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v50)), 24, 1))) = uint8(v53)
			return int32(1)
		}
	}
}
func F_wolfSSL_X509_add_altname(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v52 int32
	_ = v52
	v8 = int32(1)
	if l1 == int32(0) {
		v52 = v8
		return v52
	} else {
		v11 = F_strlen(m, l1)
		mBase = m.M
		if v11 == int32(0) {
			v52 = v8
			return v52
		} else {
			v14 = int32(0)
			if l0 == v14 {
				v52 = v14
				return v52
			} else {
				if l2 == int32(7) {
					v52 = v14
					return v52
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					v20 = F_AltNameNew(m, v19)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v20 == int32(0) {
							v52 = v14
							return v52
						} else {
							v28 = F_wolfSSL_Malloc(m, v11+int32(1))
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return int32(0)
							} else {
								if v28 == int32(0) {
									F_wolfSSL_Free(m, v20)
									mBase = m.M
									v33 = m.ExcPending
									if v33 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								} else {
									if v11 != 0 {
										base.MemoryCopy(m, v28, l1, v11)
									} else {
									}
									v38 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v28)), 0, 1))) = uint8(v38)
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
									v41 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v41
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v28
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v11
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l2
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v40
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v20
									v52 = v41
									return v52
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_add_altname_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	if l0 == int32(0) {
		return int32(0)
	} else {
		if l1 == int32(0) {
			return int32(1)
		} else {
			if l2 == int32(0) {
				return int32(1)
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				v18 = F_AltNameNew(m, v17)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v18 == int32(0) {
						return int32(0)
					} else {
						v28 = F_wolfSSL_Malloc(m, l2+int32(1))
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							if v28 == int32(0) {
								F_wolfSSL_Free(m, v18)
								mBase = m.M
								v33 = m.ExcPending
								if v33 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								if l2 != 0 {
									base.MemoryCopy(m, v28, l1, l2)
								} else {
								}
								v38 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v28)), 0, 1))) = uint8(v38)
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v28
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v40
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v18
								return int32(1)
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_chain_up_ref(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = F_wolfSSL_sk_dup(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		return v2
	}
}
func F_wolfSSL_X509_get0_extensions(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	v2 = int32(0)
	if l0 == v2 {
		v81 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v81
L2:
	;
	v7 = F_wolfSSL_X509_get_ext_count(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v11 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v56 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v56
	v59 = F_wolfSSL_X509_get_ext_count(m, l0)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L3
	} else {
		goto L28
	}
L6:
	;
	if v7 != 0 {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v14 == v7 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v81 = v2
	goto L1
L10:
	;
	return v11
L11:
	;
	goto L12
L12:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v17) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v45 = v11
	goto L24
L14:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v17)%32))&int32(1) == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v32 = v11
	goto L16
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
	if v36 != int32(5) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	m.T0[v30].(func(*base.Module, int32))(m, v39)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L3
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	F_wolfSSL_Free(m, v32)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L3
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	if v35 != 0 {
		v32 = v35
		goto L16
	} else {
		goto L23
	}
L23:
	;
	goto L17
L24:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	F_wolfSSL_Free(m, v45)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L26
	}
L25:
	;
	goto L5
L26:
	;
	if v48 != 0 {
		v45 = v48
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	if int32(0) < v59 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v64 = v56
	goto L32
L30:
	;
	goto L31
L31:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v55
	v81 = v76
	goto L1
L32:
	;
	v67 = F_wolfSSL_X509_set_ext(m, l0, v64)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L3
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	v70 = v64 + int32(1)
	if v59 != v70 {
		v64 = v70
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
}
func F_wolfSSL_X509_get_serial_number(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	v6 = int32(-173)
	if l0 == int32(0) {
		v27 = v6
	} else {
		if l2 == int32(0) {
			v27 = v6
		} else {
			if l1 == int32(0) {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v24
				v27 = int32(1)
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v15 < v14 {
					v27 = int32(-132)
				} else {
					if v14 == int32(0) {
					} else {
						base.MemoryCopy(m, l1, l0+int32(356), v14)
					}
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v24
					v27 = int32(1)
				}
			}
		}
	}
	return v27
}
func F_wolfssl_x509_name_entry_set(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	v6, v6__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = F_wolfSSL_OBJ_nid2obj_ex(m, l1, v8)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v12 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v16 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v27 = v12
	goto L5
L5:
	;
	if l4 != 0 {
		goto L12
	} else {
		goto L13
	}
L6:
	;
	if v16 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	return
L8:
	;
	goto L9
L9:
	;
	base.MemoryFill(m, v16, int32(0), int32(88))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16
	v27 = v16
	goto L5
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	return
L11:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 4)))
	if v89 <= int32(0) {
		goto L41
	} else {
		goto L42
	}
L12:
	;
	v29 = l3
	goto L14
L13:
	;
	v29 = int32(1)
	goto L14
L14:
	;
	if v29 == int32(0) {
		v86 = v27
		goto L11
	} else {
		goto L15
	}
L15:
	;
	if l4 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v34 = F_strlen(m, l3)
	mBase = m.M
	if v34 < int32(0) {
		v86 = v27
		goto L11
	} else {
		goto L19
	}
L17:
	;
	v37 = l4
	goto L18
L18:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 1))))
	if v38&int32(1) != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v37 = v34
	goto L18
L20:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
	if v41 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(int32(64)) <= base.Ui32(v37) {
		goto L29
	} else {
		goto L30
	}
L23:
	;
	F_wolfSSL_Free(m, v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L1
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = int32(0)
	goto L22
L26:
	;
	goto L25
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v83 == int32(0) {
		goto L10
	} else {
		goto L40
	}
L28:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 1))) = uint8(v73)
	if l3 != 0 {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	v51 = F_wolfSSL_Malloc(m, v37+int32(1))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L1
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v59, v59__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v27, int32(48), v59, v59__h)
	base.Simd_p_v128_store(m, v27, int32(32), v6, v6__h)
	base.Simd_p_v128_store(m, v27, int32(16), v6, v6__h)
	base.Simd_p_v128_store(m, v27, int32(0), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = v27
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 1))))
	v72 = v27
	v73 = v69 & int32(-2)
	goto L28
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = v51
	if v51 == int32(0) {
		goto L27
	} else {
		goto L33
	}
L33:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 1))))
	v72 = v51
	v73 = v56 | int32(1)
	goto L28
L34:
	;
	if v37 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1)
	return
L37:
	;
	base.MemoryCopy(m, v72, l3, v37)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
	v78 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v37)), 0, 1))) = uint8(v78)
	goto L36
L40:
	;
	v86 = v83
	goto L11
L41:
	;
	F_wolfSSL_Free(m, v86)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L1
	} else {
		goto L46
	}
L42:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 1))))
	if v92&int32(1) == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 76, 4)))
	if v97 == int32(0) {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	F_wolfSSL_Free(m, v97)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	goto L41
L46:
	;
	goto L10
}
