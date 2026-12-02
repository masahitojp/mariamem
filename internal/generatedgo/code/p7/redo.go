package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_REDO_LOGREC_LONG_TRANSACTION_ID(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v30 int32
	_ = v30
	var v34 int64
	_ = v34
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v61 int32
	_ = v61
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int64
	_ = v80
	var v86 int32
	_ = v86
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(80)
	m.G0 = v11
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
	v15 = v13 << (uint(int32(5)) % 32)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394304, 0, 4)))
	v18 = v15 + v17
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8)))
	if v19 == int64(0) {
		v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
		v53 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 2))))
		v56 = v50 | v53<<(uint(int64(32))%64)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = v56
		v61 = F_longlong10_to_str(m, v56, v11+int32(48), int32(-10))
		mBase = m.M
		v62, v62__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v11, int32(8), v62, v62__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v11 + int32(48)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
		F_tprint(m, v70, int32(8949015), v11)
		mBase = m.M
		v73 = m.ExcPending
		if v73 != 0 {
			return int32(0)
		} else {
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394304, 0, 4)))
			base.Simd_p_v128_store(m, v75+v15, int32(8), v8, v8__h)
			v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394288, 0, 8)))
			if base.Ui64(v80) < base.Ui64(v56) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394288, 0, 8))) = v56
			} else {
			}
			v86 = int32(0)
			m.G0 = v11 + int32(80)
			return v86
		}
	} else {
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
		if v22 == int64(0) {
			v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
			v53 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 2))))
			v56 = v50 | v53<<(uint(int64(32))%64)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = v56
			v61 = F_longlong10_to_str(m, v56, v11+int32(48), int32(-10))
			mBase = m.M
			v62, v62__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v11, int32(8), v62, v62__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v11 + int32(48)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
			F_tprint(m, v70, int32(8949015), v11)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394304, 0, 4)))
				base.Simd_p_v128_store(m, v75+v15, int32(8), v8, v8__h)
				v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394288, 0, 8)))
				if base.Ui64(v80) < base.Ui64(v56) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394288, 0, 8))) = v56
				} else {
				}
				v86 = int32(0)
				m.G0 = v11 + int32(80)
				return v86
			}
		} else {
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			if v25 <= v22 {
				v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
				v53 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 2))))
				v56 = v50 | v53<<(uint(int64(32))%64)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = v56
				v61 = F_longlong10_to_str(m, v56, v11+int32(48), int32(-10))
				mBase = m.M
				v62, v62__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v11, int32(8), v62, v62__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v11 + int32(48)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
				F_tprint(m, v70, int32(8949015), v11)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394304, 0, 4)))
					base.Simd_p_v128_store(m, v75+v15, int32(8), v8, v8__h)
					v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394288, 0, 8)))
					if base.Ui64(v80) < base.Ui64(v56) {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394288, 0, 8))) = v56
					} else {
					}
					v86 = int32(0)
					m.G0 = v11 + int32(80)
					return v86
				}
			} else {
				v30 = F_longlong10_to_str(m, v19, v11+int32(48), int32(-10))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v13
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = uint32(v22)
				v34 = int64(base.Ui64(v22) >> (uint(int64(32)) % 64))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = uint32(v34)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v11 + int32(48)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
				F_eprint(m, v40, int32(8890868), v11+int32(32))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					v86 = int32(1)
					m.G0 = v11 + int32(80)
					return v86
				}
			}
		}
	}
}
func F_exec_REDO_LOGREC_REDO_RENAME_TABLE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v101 int64
	_ = v101
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v231 int64
	_ = v231
	var v235 int64
	_ = v235
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int64
	_ = v320
	var v321 int64
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	v2 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(96)
	m.G0 = v18
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394324, 0, 1))))
	if v21 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v18 + int32(96)
	return v388
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v23, int32(8932852), int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4)))
	if base.Ui32(v34) < base.Ui32(v32) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	return int32(0)
L6:
	;
	v388 = v2
	goto L1
L7:
	;
	if v47 != 0 {
		goto L16
	} else {
		goto L17
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4))) = v32
	v38 = int32(27394352)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v42 = F_my_realloc(m, v40, v32, int32(80))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v47 = v46
	goto L7
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4))) = v42
	v47 = v42
	goto L7
L12:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v379, int32(8951472), int32(0))
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L5
	} else {
		goto L115
	}
L13:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v358, int32(8644356), int32(0))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L5
	} else {
		goto L114
	}
L14:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v352, int32(8951472), int32(0))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L5
	} else {
		goto L113
	}
L15:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v68 = F_strlen(m, v67)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v67
	v72 = v68 + v67 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v72
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v75, int32(8923337), v18+int32(80))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L5
	} else {
		goto L22
	}
L16:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v52 = l0 + int32(16)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = F_translog_read_record(m, v49, int32(0), v53, v47)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v60, int32(8661284), int32(0))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L5
	} else {
		goto L21
	}
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v54 == v56 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v337 = int32(1)
	goto L14
L22:
	;
	v83 = F_maria_open(m, v67, int32(67108864), int32(32))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L5
	} else {
		goto L23
	}
L23:
	;
	if v83 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 992, 1))))
	if v86 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v329 = int32(0)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v331, int32(8436319), v329)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L5
	} else {
		goto L112
	}
L27:
	;
	v89 = int32(0)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v91, int32(8604308), v89)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L5
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 344, 8)))
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v97 <= v96 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v364 = v89
	v367 = v83
	goto L12
L31:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4))) = uint32(v96)
	v101 = int64(base.Ui64(v96) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4))) = uint32(v101)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v105, int32(8604348), v18-int32(-64))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L5
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 336, 4)))
	v113 = v111 & int32(2)
	if v113 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v364 = int32(0)
	v367 = v83
	goto L12
L35:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v115, int32(8923282), int32(0))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L5
	} else {
		goto L38
	}
L36:
	;
	v122 = v85
	v123 = v97
	goto L37
L37:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1180, 4)))
	v131 = int32(0)
	v136 = v2
	goto L39
L38:
	;
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v122 = v121
	v123 = v120
	goto L37
L39:
	;
	v143 = v125 + v131
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	if v144 == int32(0) {
		v187 = v136
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v192 = int32(1)
	if v187&int32(255) != 0 {
		v364 = v192
		v367 = v83
		goto L12
	} else {
		goto L58
	}
L41:
	;
	if base.Ui32(v131) < base.Ui32(int32(262140)) {
		v131 = v131 + int32(4)
		v136 = v187
		goto L39
	} else {
		goto L57
	}
L42:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1180, 4)))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v152 == int32(0) {
		v175 = v151
		v176 = v152
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v176-v175 != 0 {
		v187 = v136
		goto L41
	} else {
		goto L51
	}
L44:
	;
	goto L43
L45:
	;
	if v151 != v152 {
		v175 = v151
		v176 = v152
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v156 = int32(1)
	v160 = v148 + v156
	v161 = v126 + v156
	goto L47
L47:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	if v165 == int32(0) {
		v175 = v164
		v176 = v165
		goto L44
	} else {
		goto L49
	}
L48:
	;
	v175 = v164
	v176 = v165
	goto L44
L49:
	;
	v168 = int32(1)
	if v164 == v165 {
		v160 = v160 + v168
		v161 = v161 + v168
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	F_prepare_table_for_close(m, v144, v123)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L5
	} else {
		goto L52
	}
L52:
	;
	v180 = F_maria_close(m, v144)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L5
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(0)
	if v180 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v185 = int32(1)
	goto L56
L55:
	;
	v185 = v136
	goto L56
L56:
	;
	v187 = v185
	goto L41
L57:
	;
	goto L40
L58:
	;
	v195 = F_maria_close(m, v83)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L5
	} else {
		goto L59
	}
L59:
	;
	if v195 != 0 {
		v364 = v192
		v367 = v83
		goto L12
	} else {
		goto L60
	}
L60:
	;
	if v113 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v200, int32(8923246), int32(0))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L5
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v207 = F_maria_open(m, v72, int32(67108864), int32(32))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L5
	} else {
		goto L65
	}
L64:
	;
	goto L63
L65:
	;
	if v207 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 1444, 4)))
	if v210 != int32(1) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v280, int32(8436321), int32(0))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L5
	} else {
		goto L92
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v210
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v215, int32(8866935), v18+int32(48))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L5
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 992, 1))))
	if v221 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v364 = v192
	v367 = v207
	goto L12
L73:
	;
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 336, 1))))
	if v256&int32(2) != 0 {
		goto L84
	} else {
		goto L85
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v67
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v247, int32(8905791), v18+int32(16))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L5
	} else {
		goto L81
	}
L75:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v225, int32(8604308), int32(0))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L5
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 344, 8)))
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v230 < v231 {
		goto L73
	} else {
		goto L79
	}
L78:
	;
	goto L74
L79:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = uint32(v230)
	v235 = int64(base.Ui64(v230) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = uint32(v235)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v238, int32(8604348), v18+int32(32))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L5
	} else {
		goto L80
	}
L80:
	;
	goto L74
L81:
	;
	v253 = F_maria_delete_table(m, v67)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L5
	} else {
		goto L82
	}
L82:
	;
	if v253 != 0 {
		goto L13
	} else {
		goto L83
	}
L83:
	;
	v364 = int32(0)
	v367 = v207
	goto L12
L84:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v260, int32(8452524), int32(0))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L5
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v265 = F_maria_close(m, v207)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L5
	} else {
		goto L88
	}
L87:
	;
	v364 = v192
	v367 = v207
	goto L12
L88:
	;
	if v265 != 0 {
		v364 = v192
		v367 = v207
		goto L12
	} else {
		goto L89
	}
L89:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v268, int32(8452475), int32(0))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L5
	} else {
		goto L90
	}
L90:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v274, int32(8951472), int32(0))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L5
	} else {
		goto L91
	}
L91:
	;
	v388 = v192
	goto L1
L92:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	if v113 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	F_eprint(m, v286, int32(8689809), int32(0))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L5
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v67
	F_tprint(m, v286, int32(8905828), v18)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L5
	} else {
		goto L97
	}
L96:
	;
	v337 = int32(1)
	goto L14
L97:
	;
	v296 = F_maria_rename(m, v67, v72)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L5
	} else {
		goto L98
	}
L98:
	;
	if v296 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v299, int32(8645529), int32(0))
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L5
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v307 = F_maria_open(m, v72, int32(67108864), int32(0))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L5
	} else {
		goto L103
	}
L102:
	;
	v337 = int32(1)
	goto L14
L103:
	;
	if v307 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v312, int32(8646488), int32(0))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L5
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v318 = int32(1)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 224, 8)))
	v324 = F__ma_update_state_lsns(m, v319, v320, v321, v318, v318)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L5
	} else {
		goto L108
	}
L107:
	;
	v337 = int32(1)
	goto L14
L108:
	;
	if v324 != 0 {
		v364 = v318
		v367 = v307
		goto L12
	} else {
		goto L109
	}
L109:
	;
	v326 = F_maria_close(m, v307)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L5
	} else {
		goto L110
	}
L110:
	;
	if v326 != 0 {
		v364 = v318
		v367 = v307
		goto L12
	} else {
		goto L111
	}
L111:
	;
	v337 = int32(0)
	goto L14
L112:
	;
	v337 = v329
	goto L14
L113:
	;
	v388 = v337
	goto L1
L114:
	;
	v364 = v192
	v367 = v207
	goto L12
L115:
	;
	v384 = F_maria_close(m, v367)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L5
	} else {
		goto L116
	}
L116:
	;
	v388 = v384 | v364
	goto L1
}
