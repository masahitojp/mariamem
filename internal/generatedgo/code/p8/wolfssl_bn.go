package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BN_CTX_get(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	v2 = int32(0)
	if l0 == v2 {
		v48 = v2
		return v48
	} else {
		v8 = F_wolfSSL_Malloc(m, int32(8))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				v48 = v2
				return v48
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(0)
				v17 = F_wolfSSL_Malloc(m, int32(2068))
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					if v17 != 0 {
						v19 = int32(0)
						base.MemoryFill(m, v17, v19, int32(2068))
						v23 = v17 + int32(8)
						if v23 == v19 {
						} else {
							v27 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))) = uint16(v27)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v27
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 1))) = uint8(v27)
							v33 = int32(513)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 2))) = uint16(v33)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v23
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v17
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v8
						return v17
					} else {
						v43 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v43
						F_wolfSSL_Free(m, v8)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							v48 = v43
							return v48
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_BN_bn2bin(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v172 int32
	_ = v172
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v306 int32
	_ = v306
	var v317 int32
	_ = v317
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	v5 = int32(-1)
	if l0 == int32(0) {
		v341 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v341
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v8 == int32(0) {
		v341 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = int32(0)
	if v8 == v11 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if l1 == int32(0) {
		v341 = v71
		goto L1
	} else {
		goto L24
	}
L5:
	;
	v71 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	if v17 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v71 = (v61 + int32(7)) >> (uint(int32(3)) % 32)
	goto L4
L9:
	;
	v61 = v11
	goto L8
L10:
	;
	goto L11
L11:
	;
	v29 = v17<<(uint(int32(2))%32) + v8 + int32(4)
	v31 = v17 << (uint(int32(5)) % 32)
	v32 = v17 + int32(1)
	goto L13
L12:
	;
	if base.Ui32(v33) <= base.Ui32(int32(65535)) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v33 != 0 {
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v61 = int32(0)
	goto L8
L15:
	;
	v39 = v32 - int32(1)
	if int32(2) <= v39 {
		v29 = v29 - int32(4)
		v31 = v31 - int32(32)
		v32 = v39
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v61 = v31 - base.I32_clz(v33)
	goto L8
L18:
	;
	goto L19
L19:
	;
	if v33 < int32(0) {
		v61 = v31
		goto L8
	} else {
		goto L20
	}
L20:
	;
	v50 = v33
	v51 = v31
	goto L21
L21:
	;
	v53 = int32(1)
	v54 = v51 - v53
	v56 = v50 << (uint(v53) % 32)
	if int32(0) <= v56 {
		v50 = v56
		v51 = v54
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v61 = v54
	goto L8
L23:
	;
	goto L22
L24:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v76 = int32(0)
	v88 = int32(-98)
	if v75 == v76 {
		v317 = v88
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v339 != 0 {
		goto L73
	} else {
		goto L74
	}
L26:
	;
	v339 = v317
	goto L25
L27:
	;
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	if v91 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if l1 == int32(0) {
		v317 = v88
		goto L26
	} else {
		goto L44
	}
L29:
	;
	v155 = v76
	goto L28
L30:
	;
	goto L31
L31:
	;
	v105 = v91 << (uint(int32(5)) % 32)
	v106 = v91 + int32(1)
	v107 = v91<<(uint(int32(2))%32) + v75 + int32(4)
	goto L33
L32:
	;
	if base.Ui32(v117) <= base.Ui32(int32(65535)) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v117 != 0 {
		goto L32
	} else {
		goto L35
	}
L34:
	;
	v155 = int32(0)
	goto L28
L35:
	;
	v123 = v106 - int32(1)
	if int32(2) <= v123 {
		v105 = v105 - int32(32)
		v106 = v123
		v107 = v107 - int32(4)
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v155 = v105 - base.I32_clz(v117)
	goto L28
L38:
	;
	goto L39
L39:
	;
	if v117 < int32(0) {
		v155 = v105
		goto L28
	} else {
		goto L40
	}
L40:
	;
	v135 = v105
	v138 = v117
	goto L41
L41:
	;
	v147 = int32(1)
	v148 = v135 - v147
	v150 = v138 << (uint(v147) % 32)
	if int32(0) <= v150 {
		v135 = v148
		v138 = v150
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v155 = v148
	goto L28
L43:
	;
	goto L42
L44:
	;
	v172 = (v155 + int32(7)) >> (uint(int32(3)) % 32)
	if v172 < int32(0) {
		v317 = v88
		goto L26
	} else {
		goto L45
	}
L45:
	;
	if v172 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v306 = int32(0)
	if v295 == v306 {
		v317 = v306
		goto L26
	} else {
		goto L72
	}
L47:
	;
	if v172 != 0 {
		v295 = v172
		goto L46
	} else {
		goto L71
	}
L48:
	;
	if v91 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v172-int32(1))), 0, 1))) = uint8(v183)
	v186 = int32(base.Ui32(v183) >> (uint(int32(8)) % 32))
	v187 = int32(2)
	v190 = int32(base.Ui32(v172+v187) >> (uint(v187) % 32))
	if v190 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v282 = int32(-98)
	if v272 != 0 {
		goto L65
	} else {
		goto L66
	}
L51:
	;
	v199 = int32(0)
	v203 = v199
	v205 = v186
	v206 = v183
	v207 = v199
	v209 = int32(-1)
	v210 = l1 - int32(5)
	goto L54
L52:
	;
	v258 = v186
	goto L53
L53:
	;
	v272 = v258
	v274 = v190
	goto L50
L54:
	;
	v215 = v172 + v210
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+int32(3))), 0, 1))) = uint8(v205)
	v220 = int32(base.Ui32(v206) >> (uint(int32(16)) % 32))
	if v203 == v172-int32(2) {
		v272 = v220
		v274 = v207
		goto L50
	} else {
		goto L56
	}
L55:
	;
	v258 = v252
	goto L53
L56:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+int32(2))), 0, 1))) = uint8(v220)
	v226 = int32(base.Ui32(v206) >> (uint(int32(24)) % 32))
	if base.Ui32(v172+v209) < base.Ui32(int32(3)) {
		v272 = v226
		v274 = v207
		goto L50
	} else {
		goto L57
	}
L57:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+int32(1))), 0, 1))) = uint8(v226)
	if v203 == v172-int32(4) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v272 = int32(0)
	v274 = v207
	goto L50
L59:
	;
	goto L60
L60:
	;
	v236 = v207 + int32(1)
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	if base.Ui32(v237) <= base.Ui32(v236) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v295 = v172 - v203 - int32(4)
	goto L46
L62:
	;
	goto L63
L63:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+(v75+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))) = uint8(v243)
	v245 = int32(4)
	v252 = int32(base.Ui32(v243) >> (uint(int32(8)) % 32))
	if v236 != v190 {
		v203 = v203 + v245
		v205 = v252
		v206 = v243
		v207 = v236
		v209 = v209 - v245
		v210 = v210 - v245
		goto L54
	} else {
		goto L64
	}
L64:
	;
	goto L55
L65:
	;
	v285 = v282
	goto L67
L66:
	;
	v285 = int32(0)
	goto L67
L67:
	;
	v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	if base.Ui32(v274) < base.Ui32(v286-int32(1)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v290 = v282
	goto L70
L69:
	;
	v290 = v285
	goto L70
L70:
	;
	v339 = v290
	goto L25
L71:
	;
	v339 = int32(0)
	goto L25
L72:
	;
	base.MemoryFill(m, l1, int32(0), v295)
	v317 = v306
	goto L26
L73:
	;
	v340 = int32(-1)
	goto L75
L74:
	;
	v340 = v71
	goto L75
L75:
	;
	v341 = v340
	goto L1
}
func F_wolfSSL_BN_bn2dec(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v193 int64
	_ = v193
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v264 int32
	_ = v264
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v2
	if l0 == v2 {
		v349 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v349
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v13 == int32(0) {
		v349 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = v7 + int32(12)
	v19 = int32(0)
	v27 = m.G0
	v28 = int32(-98)
	if v13 == v19 {
		v302 = v28
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v321 != 0 {
		v349 = v2
		goto L1
	} else {
		goto L62
	}
L5:
	;
	v321 = v302
	goto L4
L6:
	;
	if v18 == int32(0) {
		v302 = v28
		goto L5
	} else {
		goto L7
	}
L7:
	;
	switch int32(0) {
	case 0:
		goto L8
	default:
		v302 = v28
		goto L5
	case 6:
		goto L9
	}
L8:
	;
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	switch v123 {
	case 0:
		goto L28
	case 1:
		v129 = int32(3)
		goto L26
	default:
		goto L27
	}
L9:
	;
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if v35 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(3)
	v321 = int32(0)
	goto L4
L11:
	;
	goto L12
L12:
	;
	v51 = v35 << (uint(int32(5)) % 32)
	v53 = v35<<(uint(int32(2))%32) + v13 + int32(4)
	v54 = v35 + int32(1)
	goto L15
L13:
	;
	v106 = v95 + int32(3)
	v107 = int32(2)
	v111 = int32(1)
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v106>>(uint(v107)%32) + int32(base.Ui32(v106)>>(uint(v107)%32))&v111 + base.B2i32(v114 == v111) + v111
	v321 = int32(0)
	goto L4
L14:
	;
	if base.Ui32(v61) <= base.Ui32(int32(65535)) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v61 != 0 {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v95 = int32(0)
	goto L13
L17:
	;
	v67 = v54 - int32(1)
	if int32(2) <= v67 {
		v51 = v51 - int32(32)
		v53 = v53 - int32(4)
		v54 = v67
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v95 = v51 - base.I32_clz(v61)
	goto L13
L20:
	;
	goto L21
L21:
	;
	if v61 < int32(0) {
		v95 = v51
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v78 = v51
	v82 = v61
	goto L23
L23:
	;
	v88 = int32(1)
	v89 = v78 - v88
	v91 = v82 << (uint(v88) % 32)
	if int32(0) <= v91 {
		v78 = v89
		v82 = v91
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v95 = v89
	goto L13
L25:
	;
	goto L24
L26:
	;
	v136 = v27 - (v129<<(uint(int32(2))%32)+int32(15))&int32(1048560)
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if base.Ui32(v137) <= base.Ui32(int32(513)) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v129 = v123 + int32(2)
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(2)
	v321 = int32(0)
	goto L4
L29:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2, 2))) = uint16(v137)
	if v137 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(v137) < base.Ui32(int32(514)) {
		goto L59
	} else {
		goto L60
	}
L32:
	;
	v279 = int32(1)
	if v275 == v279 {
		goto L56
	} else {
		goto L57
	}
L33:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
	v274 = v19
	v275 = v145
	goto L32
L34:
	;
	goto L35
L35:
	;
	v149 = v137 << (uint(int32(2)) % 32) & int32(65532)
	if v149 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v150 = int32(8)
	base.MemoryCopy(m, v136+v150, v13+v150, v149)
	goto L38
L37:
	;
	goto L38
L38:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))) = uint16(v137)
	v157 = v136 + int32(4)
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v158)
	v163 = v137
	v167 = v19
	goto L39
L39:
	;
	v172 = v163 & int32(65535)
	v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2, 2))))
	if base.Ui32(v172) <= base.Ui32(v173) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v274 = v264
	v275 = v158
	goto L32
L41:
	;
	v182 = v172 + int32(1)
	v184 = v157 + v172<<(uint(int32(2))%32)
	v185 = int32(0)
	goto L44
L42:
	;
	v255 = v163
	goto L43
L43:
	;
	v264 = v167 + int32(1)
	if v255&int32(65535) != 0 {
		v163 = v255
		v167 = v264
		goto L39
	} else {
		goto L55
	}
L44:
	;
	v193 = int64(32)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v202 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v185)<<(uint(v193)%64)|base.I64_extend_i32_u(v195))*int64(429496729)) >> (uint(v193) % 64)))
	v205 = v202*int32(-10) + v195
	v206 = int32(10)
	v207 = base.I32_div_u_s(v205, v206)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4))) = v207 + v202
	v215 = int32(1)
	v216 = v182 - v215
	if base.Ui32(v215) < base.Ui32(v216) {
		v182 = v216
		v184 = v184 - int32(4)
		v185 = v205 - v207*v206
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))))
	if v219 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L45
L47:
	;
	v274 = v167 + int32(1)
	v275 = v158
	goto L32
L48:
	;
	goto L49
L49:
	;
	v228 = v157 + v219<<(uint(int32(2))%32)
	v230 = v219
	goto L51
L50:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))) = uint16(v249)
	v255 = v249
	goto L43
L51:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	if v238 != 0 {
		v249 = v230
		goto L50
	} else {
		goto L53
	}
L52:
	;
	v249 = int32(0)
	goto L50
L53:
	;
	if base.B2i32(v230 < int32(2)) == int32(0) {
		v228 = v228 - int32(4)
		v230 = v230 - int32(1)
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	goto L40
L56:
	;
	v282 = int32(2)
	goto L58
L57:
	;
	v282 = v279
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v282 + v274
	goto L31
L59:
	;
	v298 = int32(0)
	goto L61
L60:
	;
	v298 = int32(-98)
	goto L61
L61:
	;
	v302 = v298
	goto L5
L62:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v323 = F_wolfSSL_Malloc(m, v322)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	return int32(0)
L64:
	;
	if v323 == int32(0) {
		v349 = v2
		goto L1
	} else {
		goto L65
	}
L65:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v332 = int32(-98)
	if v329 == int32(0) {
		v341 = v332
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v343 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	v343 = v341
	goto L66
L68:
	;
	if v323 == int32(0) {
		v341 = v332
		goto L67
	} else {
		goto L69
	}
L69:
	;
	switch int32(0) {
	case 0:
		goto L70
	default:
		v341 = v332
		goto L67
	case 6:
		goto L71
	}
L70:
	;
	v340 = F_sp_todecimal(m, v329, v323)
	mBase = m.M
	v341 = v340
	goto L67
L71:
	;
	v339 = F_sp_tohex(m, v329, v323)
	mBase = m.M
	v343 = v339
	goto L66
L72:
	;
	v349 = v323
	goto L1
L73:
	;
	goto L74
L74:
	;
	F_wolfSSL_Free(m, v323)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L63
	} else {
		goto L75
	}
L75:
	;
	v349 = v2
	goto L1
}
func F_wolfSSL_BN_clear_bit(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(2064)
	m.G0 = v8
	if l0 == v3 {
		v148 = v3
	} else {
		if l1 < int32(0) {
			v148 = v3
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v14 == int32(0) {
				v148 = v3
			} else {
				v17 = int32(0)
				if v14 == v17 {
					v32 = v17
				} else {
					v22 = int32(base.Ui32(l1) >> (uint(int32(5)) % 32))
					v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
					if base.Ui32(v23) <= base.Ui32(v22) {
						v32 = v17
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v22<<(uint(int32(2))%32))), 8, 4)))
						v32 = int32(base.Ui32(v28)>>(uint(l1)%32)) & int32(1)
					}
				}
				if v32 == int32(0) {
					v148 = int32(1)
				} else {
					v37 = int32(0)
					base.MemoryFill(m, v8, v37, int32(2060))
					if v8 == v37 {
						v52 = int32(-98)
					} else {
						v43 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v43)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v43
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v43)
						v49 = int32(513)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v49)
						v52 = v43
					}
					if v52 != 0 {
						v126 = v3
					} else {
						v58 = int32(-98)
						if v8 == int32(0) {
							v109 = v58
							v120 = v109
						} else {
							if l1 < int32(0) {
								v109 = v58
								v120 = v109
							} else {
								v64 = int32(base.Ui32(l1) >> (uint(int32(5)) % 32))
								v66 = v64 & int32(65535)
								v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))))
								if base.Ui32(v67) <= base.Ui32(v66) {
									v109 = v58
									v120 = v109
								} else {
									v70 = l1 & int32(31)
									v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
									if base.Ui32(v66) < base.Ui32(v71) {
										v75 = v8 + v66<<(uint(int32(2))%32)
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4))) = v76 | int32(1)<<(uint(v70)%32)
										v120 = int32(0)
									} else {
										v87 = (v66-v71)<<(uint(int32(2))%32) + int32(4)
										if v87 != 0 {
											base.MemoryFill(m, v8+v71<<(uint(int32(2))%32)+int32(8), int32(0), v87)
										} else {
										}
										v95 = int32(1)
										v96 = v64 + v95
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v96)
										v100 = v8 + v66<<(uint(int32(2))%32)
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4))) = v101 | v95<<(uint(v70)%32)
										v109 = int32(0)
										v120 = v109
									}
								}
							}
						}
						if v120 != 0 {
							v126 = v3
						} else {
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v122 = F_sp_sub(m, v121, v8, v121)
							mBase = m.M
							v126 = base.B2i32(v122 == int32(0))
						}
					}
					if v8 != 0 {
						v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
						if v128 == int32(0) {
						} else {
							v132 = v128 << (uint(int32(2)) % 32)
							if v132 == int32(0) {
							} else {
								base.MemoryFill(m, v8+int32(8), int32(0), v132)
							}
						}
						v140 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v140)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v140
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v140)
					} else {
					}
					v148 = v126
				}
			}
		}
	}
	m.G0 = v8 + int32(2064)
	return v148
}
func F_wolfSSL_BN_hex2bn(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfssl_bn_radix2bn(m, l0, l1, int32(16))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
