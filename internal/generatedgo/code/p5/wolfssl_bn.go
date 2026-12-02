package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BN_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v9 = base.B2i32(v5 == int32(0))
	goto L3
L2:
	;
	v9 = int32(1)
	goto L3
L3:
	;
	if l0 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v9 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v10 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	return v9 - int32(1)
L8:
	;
	goto L7
L9:
	;
	v113 = int32(1)
	goto L11
L10:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v10 == v18 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	return v113
L12:
	;
	if v106 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L13:
	;
	v106 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v26 = int32(-1)
	if v10 == int32(0) {
		v95 = v26
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v106 = v95
	goto L12
L17:
	;
	if v18 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v106 = int32(1)
	goto L12
L19:
	;
	goto L20
L20:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))))
	if base.Ui32(v33) < base.Ui32(v32) {
		v95 = v26
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v35 = int32(1)
	if base.Ui32(v32) < base.Ui32(v33) {
		v95 = v35
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))))
	if base.Ui32(v38) < base.Ui32(v37) {
		v83 = v35
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if v32 == int32(1) {
		goto L35
	} else {
		goto L36
	}
L24:
	;
	if base.Ui32(v37) < base.Ui32(v38) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v83 = int32(-1)
	goto L23
L26:
	;
	v41 = int32(0)
	if v37 == v41 {
		v83 = v41
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v49 = v37<<(uint(int32(2))%32) + int32(4)
	v52 = v10 + v49
	v53 = v18 + v49
	v58 = v37 + int32(1)
	goto L28
L28:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if base.Ui32(v60) < base.Ui32(v59) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v83 = v41
	goto L23
L30:
	;
	v83 = int32(1)
	goto L23
L31:
	;
	goto L32
L32:
	;
	if base.Ui32(v59) < base.Ui32(v60) {
		goto L25
	} else {
		goto L33
	}
L33:
	;
	v64 = int32(4)
	v69 = v58 - int32(1)
	if int32(2) <= v69 {
		v52 = v52 - v64
		v53 = v53 - v64
		v58 = v69
		goto L28
	} else {
		goto L34
	}
L34:
	;
	goto L29
L35:
	;
	v91 = int32(0) - v83
	goto L37
L36:
	;
	v91 = v83
	goto L37
L37:
	;
	v95 = v91
	goto L16
L38:
	;
	v109 = int32(1)
	goto L40
L39:
	;
	v109 = int32(-1)
	goto L40
L40:
	;
	if v106 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v111 = v109
	goto L43
L42:
	;
	v111 = int32(0)
	goto L43
L43:
	;
	v113 = v111
	goto L11
}
func F_wolfSSL_BN_is_negative(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v2 = int32(0)
	if l0 == v2 {
		v12 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v5 == int32(0) {
			v12 = v2
		} else {
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 1))))
			v12 = base.B2i32(v8 == int32(1))
		}
	}
	return v12
}
func F_wolfSSL_BN_is_word(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v8 == int32(0) {
			return int32(0)
		} else {
			v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
			if l1 == int32(0) {
				if v13 == int32(0) {
					v29 = int32(1)
					return v29
				} else {
					if v13 != int32(1) {
						return int32(0)
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						if v24 != l1 {
							v29 = int32(0)
						} else {
							v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))))
							v29 = base.B2i32(v26 == int32(0))
						}
						return v29
					}
				}
			} else {
				if v13 != int32(1) {
					return int32(0)
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					if v24 != l1 {
						v29 = int32(0)
					} else {
						v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))))
						v29 = base.B2i32(v26 == int32(0))
					}
					return v29
				}
			}
		}
	}
}
func F_wolfSSL_BN_print_fp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v196 int64
	_ = v196
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v241 int32
	_ = v241
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v3 {
		v360 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v360
L2:
	;
	if l1 == int32(0) {
		v360 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v14 == int32(0) {
		v360 = v3
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v17 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v17
	v21 = v8 + int32(12)
	v30 = m.G0
	v31 = int32(-98)
	if v14 == v17 {
		v305 = v31
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v324 != 0 {
		v360 = v3
		goto L1
	} else {
		goto L63
	}
L6:
	;
	v324 = v305
	goto L5
L7:
	;
	if v21 == int32(0) {
		v305 = v31
		goto L6
	} else {
		goto L8
	}
L8:
	;
	switch int32(6) {
	case 0:
		goto L9
	default:
		v305 = v31
		goto L6
	case 6:
		goto L10
	}
L9:
	;
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
	switch v126 {
	case 0:
		goto L29
	case 1:
		v132 = int32(3)
		goto L27
	default:
		goto L28
	}
L10:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
	if v38 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(3)
	v324 = int32(0)
	goto L5
L12:
	;
	goto L13
L13:
	;
	v54 = v38 << (uint(int32(5)) % 32)
	v56 = v38<<(uint(int32(2))%32) + v14 + int32(4)
	v57 = v38 + int32(1)
	goto L16
L14:
	;
	v109 = v98 + int32(3)
	v110 = int32(2)
	v114 = int32(1)
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v109>>(uint(v110)%32) + int32(base.Ui32(v109)>>(uint(v110)%32))&v114 + base.B2i32(v117 == v114) + v114
	v324 = int32(0)
	goto L5
L15:
	;
	if base.Ui32(v64) <= base.Ui32(int32(65535)) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if v64 != 0 {
		goto L15
	} else {
		goto L18
	}
L17:
	;
	v98 = int32(0)
	goto L14
L18:
	;
	v70 = v57 - int32(1)
	if int32(2) <= v70 {
		v54 = v54 - int32(32)
		v56 = v56 - int32(4)
		v57 = v70
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v98 = v54 - base.I32_clz(v64)
	goto L14
L21:
	;
	goto L22
L22:
	;
	if v64 < int32(0) {
		v98 = v54
		goto L14
	} else {
		goto L23
	}
L23:
	;
	v81 = v54
	v85 = v64
	goto L24
L24:
	;
	v91 = int32(1)
	v92 = v81 - v91
	v94 = v85 << (uint(v91) % 32)
	if int32(0) <= v94 {
		v81 = v92
		v85 = v94
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v98 = v92
	goto L14
L26:
	;
	goto L25
L27:
	;
	v139 = v30 - (v132<<(uint(int32(2))%32)+int32(15))&int32(1048560)
	v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
	if base.Ui32(v140) <= base.Ui32(int32(513)) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v132 = v126 + int32(2)
	goto L27
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
	v324 = int32(0)
	goto L5
L30:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 2, 2))) = uint16(v140)
	if v140 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	if base.Ui32(v140) < base.Ui32(int32(514)) {
		goto L60
	} else {
		goto L61
	}
L33:
	;
	v282 = int32(1)
	if v278 == v282 {
		goto L57
	} else {
		goto L58
	}
L34:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))))
	v277 = v17
	v278 = v148
	goto L33
L35:
	;
	goto L36
L36:
	;
	v152 = v140 << (uint(int32(2)) % 32) & int32(65532)
	if v152 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v153 = int32(8)
	base.MemoryCopy(m, v139+v153, v14+v153, v152)
	goto L39
L38:
	;
	goto L39
L39:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v140)
	v160 = v139 + int32(4)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v161)
	v166 = v140
	v170 = v17
	goto L40
L40:
	;
	v175 = v166 & int32(65535)
	v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 2, 2))))
	if base.Ui32(v175) <= base.Ui32(v176) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v277 = v267
	v278 = v161
	goto L33
L42:
	;
	v185 = v175 + int32(1)
	v187 = v160 + v175<<(uint(int32(2))%32)
	v188 = int32(0)
	goto L45
L43:
	;
	v258 = v166
	goto L44
L44:
	;
	v267 = v170 + int32(1)
	if v258&int32(65535) != 0 {
		v166 = v258
		v170 = v267
		goto L40
	} else {
		goto L56
	}
L45:
	;
	v196 = int64(32)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v205 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v188)<<(uint(v196)%64)|base.I64_extend_i32_u(v198))*int64(429496729)) >> (uint(v196) % 64)))
	v208 = v205*int32(-10) + v198
	v209 = int32(10)
	v210 = base.I32_div_u_s(v208, v209)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v210 + v205
	v218 = int32(1)
	v219 = v185 - v218
	if base.Ui32(v218) < base.Ui32(v219) {
		v185 = v219
		v187 = v187 - int32(4)
		v188 = v208 - v210*v209
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))))
	if v222 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L46
L48:
	;
	v277 = v170 + int32(1)
	v278 = v161
	goto L33
L49:
	;
	goto L50
L50:
	;
	v231 = v160 + v222<<(uint(int32(2))%32)
	v233 = v222
	goto L52
L51:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v252)
	v258 = v252
	goto L44
L52:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	if v241 != 0 {
		v252 = v233
		goto L51
	} else {
		goto L54
	}
L53:
	;
	v252 = int32(0)
	goto L51
L54:
	;
	if base.B2i32(v233 < int32(2)) == int32(0) {
		v231 = v231 - int32(4)
		v233 = v233 - int32(1)
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	goto L41
L57:
	;
	v285 = int32(2)
	goto L59
L58:
	;
	v285 = v282
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v285 + v277
	goto L32
L60:
	;
	v301 = int32(0)
	goto L62
L61:
	;
	v301 = int32(-98)
	goto L62
L62:
	;
	v305 = v301
	goto L6
L63:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v326 = F_wolfSSL_Malloc(m, v325)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	return int32(0)
L65:
	;
	if v326 == int32(0) {
		v360 = v3
		goto L1
	} else {
		goto L66
	}
L66:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v335 = int32(-98)
	if v332 == int32(0) {
		v344 = v335
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v346 != 0 {
		goto L73
	} else {
		goto L74
	}
L68:
	;
	v346 = v344
	goto L67
L69:
	;
	if v326 == int32(0) {
		v344 = v335
		goto L68
	} else {
		goto L70
	}
L70:
	;
	switch int32(6) {
	case 0:
		goto L71
	default:
		v344 = v335
		goto L68
	case 6:
		goto L72
	}
L71:
	;
	v343 = F_sp_todecimal(m, v332, v326)
	mBase = m.M
	v344 = v343
	goto L68
L72:
	;
	v342 = F_sp_tohex(m, v332, v326)
	mBase = m.M
	v346 = v342
	goto L67
L73:
	;
	F_wolfSSL_Free(m, v326)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L64
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v326
	v351 = F_fprintf(m, l0, int32(8519065), v8)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L64
	} else {
		goto L77
	}
L76:
	;
	v360 = v3
	goto L1
L77:
	;
	F_wolfSSL_Free(m, v326)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L64
	} else {
		goto L78
	}
L78:
	;
	v360 = int32(base.Ui32(v351^int32(-1)) >> (uint(int32(31)) % 32))
	goto L1
}
func F_wolfSSL_BN_set_word(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	v3 = int32(0)
	if l0 == v3 {
		v23 = v3
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v6 == int32(0) {
			v23 = v3
		} else {
			if v6 == int32(0) {
				v19 = int32(-98)
			} else {
				v12 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v12)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l1
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(base.B2i32(l1 != v12))
				v19 = v12
			}
			v23 = base.B2i32(v19 == int32(0))
		}
	}
	return v23
}
