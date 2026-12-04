package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ft_add_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v13&int32(1) == int32(0) {
		v26 = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v26
		v29 = int32(0)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 284, 4)))
		v34 = F_tree_insert(m, v12, v9+int32(8), v29, v33)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v34 == int32(0) {
				v39 = F_delete_tree(m, v12, int32(0))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					v42 = int32(1)
					m.G0 = v9 + int32(32)
					return v42
				}
			} else {
				v42 = v29
				m.G0 = v9 + int32(32)
				return v42
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
		v19 = F_alloc_root(m, v18, l2)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if l2 == int32(0) {
				v26 = v19
			} else {
				base.MemoryCopy(m, v19, l1, l2)
				v26 = v19
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v26
			v29 = int32(0)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 284, 4)))
			v34 = F_tree_insert(m, v12, v9+int32(8), v29, v33)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				if v34 == int32(0) {
					v39 = F_delete_tree(m, v12, int32(0))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v42 = int32(1)
						m.G0 = v9 + int32(32)
						return v42
					}
				} else {
					v42 = v29
					m.G0 = v9 + int32(32)
					return v42
				}
			}
		}
	}
}
func F_ft_boolean_find_relevance(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	mBase := m.M
	_ = mBase
	var v9 float32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v350 int32
	_ = v350
	var v351 int64
	_ = v351
	var v353 float32
	_ = v353
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v374 float32
	_ = v374
	v9 = float32(0)
	v11 = m.G0
	v13 = v11 - int32(48)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 8)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v17 == int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v27 = int32(18544272)
	goto L3
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 420, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v17*int32(68))), 40, 4)))
	v27 = v26
	goto L3
L3:
	;
	if v16 == int64(-1) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v13 + int32(48)
	return v374
L5:
	;
	v374 = float32(-2)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v31 == int32(0) {
		v374 = v9
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v35 = F_ftparser_call_initializer(m, v15, v17, int32(0))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return float32(0)
L10:
	;
	if v35 == int32(0) {
		v374 = v9
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
	if v41 == int32(2) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = v16
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v108 == int32(-1) {
		goto L26
	} else {
		goto L27
	}
L13:
	;
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8)))
	if base.Ui64(v44) < base.Ui64(v16) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v46 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v55 = int32(0)
	goto L16
L16:
	;
	v60 = v55 << (uint(int32(2)) % 32)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v61)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 8))) = int64(-1)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v60)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v69 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L12
L18:
	;
	v73 = v69
	goto L21
L19:
	;
	goto L20
L20:
	;
	v94 = v55 + int32(1)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if base.Ui32(v94) < base.Ui32(v95) {
		v55 = v94
		goto L16
	} else {
		goto L24
	}
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 8))) = int64(-1)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v82 != 0 {
		v73 = v82
		goto L21
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	goto L22
L24:
	;
	goto L17
L25:
	;
	v142 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4))) = v142
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v144
	v146 = int32(28)
	v148 = int32(8)
	base.Simd_p_fx641(m, v13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v13 + v148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = int32(823)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(824)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v13
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v159
	v164 = v13 + v146
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	if v168 == v142 {
		goto L31
	} else {
		goto L32
	}
L26:
	;
	v112 = v13 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = l2
	goto L29
L27:
	;
	goto L28
L28:
	;
	v120 = v13 + int32(28)
	v122 = v108 * int32(68)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 420, 4)))
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v125)), 4, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 420, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+v122)), 32, 4)))
	v133 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4))) = v133
	goto L25
L29:
	;
	goto L25
L30:
	;
	if v242 != 0 {
		goto L50
	} else {
		goto L51
	}
L31:
	;
	v242 = int32(0)
	goto L30
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v168 - int32(1)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4)))
	if v175 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4))) = v175 - int32(24)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4)))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(3))), 0, 1))))
	if v182 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v242 = int32(1)
	goto L30
L37:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(20))), 0, 4)))
	v199 = v179 + v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4))) = v199
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(10))), 0, 2))))
	if v203&int32(8) != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(16))), 0, 4)))
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v187)), 0, 1))))
	if v189&v182 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4))) = int32(0)
	v242 = int32(1)
	goto L30
L40:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(2))), 0, 1))))
	if v208 == int32(1) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L42
L42:
	;
	if v203&int32(32) != 0 {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4))) = v208 + v199
	v242 = int32(1)
	goto L30
L44:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	v213 = v211
	goto L43
L45:
	;
	goto L46
L46:
	;
	v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 2))))
	v213 = v212
	goto L43
L47:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(2))), 0, 1))))
	v223 = F__mi_calc_blob_length(m, v222, v199)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4))) = v223
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4)))
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 22, 1))))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+v227)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4))) = v229
	v242 = int32(1)
	goto L30
L48:
	;
	goto L49
L49:
	;
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175-int32(8))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4))) = v234
	goto L36
L50:
	;
	goto L53
L51:
	;
	goto L52
L52:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 16, 8)))
	if v351 != v16 {
		goto L81
	} else {
		goto L82
	}
L53:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
	if v253 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = v253
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v255
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v258 = m.T0[v257].(func(*base.Module, int32) int32)(m, v35)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L9
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v261 = v13 + int32(28)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	if v265 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	if v258 != 0 {
		v374 = v9
		goto L4
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	if v339 != 0 {
		goto L53
	} else {
		goto L80
	}
L61:
	;
	v339 = int32(0)
	goto L60
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = v265 - int32(1)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 8, 4)))
	if v272 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 8, 4))) = v272 - int32(24)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 12, 4)))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272-int32(3))), 0, 1))))
	if v279 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L66
L66:
	;
	v339 = int32(1)
	goto L60
L67:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272-int32(20))), 0, 4)))
	v296 = v276 + v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 4))) = v296
	v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272-int32(10))), 0, 2))))
	if v300&int32(8) != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272-int32(16))), 0, 4)))
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+v284)), 0, 1))))
	if v286&v279 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 4))) = int32(0)
	v339 = int32(1)
	goto L60
L70:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272-int32(2))), 0, 1))))
	if v305 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	goto L72
L72:
	;
	if v300&int32(32) != 0 {
		goto L77
	} else {
		goto L78
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 4))) = v305 + v296
	v339 = int32(1)
	goto L60
L74:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	v310 = v308
	goto L73
L75:
	;
	goto L76
L76:
	;
	v309 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 2))))
	v310 = v309
	goto L73
L77:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272-int32(2))), 0, 1))))
	v320 = F__mi_calc_blob_length(m, v319, v296)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4))) = v320
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 8, 4)))
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 22, 1))))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+v324)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 4))) = v326
	v339 = int32(1)
	goto L60
L78:
	;
	goto L79
L79:
	;
	v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272-int32(8))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4))) = v331
	goto L66
L80:
	;
	goto L54
L81:
	;
	v374 = float32(0)
	goto L4
L82:
	;
	v353 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 36, 4)))
	if base.F32_gt(v353, float32(0)) == int32(0) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 48, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 56, 4)))
	if base.Ui32(v358) < base.Ui32(v359) {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 52, 4)))
	if v361 == int32(0) {
		v374 = v353
		goto L4
	} else {
		goto L85
	}
L85:
	;
	goto L81
}
func F_ft_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v300 int32
	_ = v300
	var v308 int32
	_ = v308
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542084, 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v19 != int32(32) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	v25 = base.B2i32(v22 != int32(0))
	goto L3
L2:
	;
	v25 = int32(1)
	goto L3
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v27 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(v27)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v27
	v40 = v26
	goto L6
L4:
	;
	m.G0 = v14 + int32(16)
	return v308 & int32(255)
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v300
	v308 = v300
	goto L4
L6:
	;
	if base.Ui32(v40) < base.Ui32(l2) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v240
	v300 = int32(4)
	goto L5
L8:
	;
	if v241 == int32(0) {
		v40 = v240
		goto L6
	} else {
		goto L96
	}
L9:
	;
	v300 = int32(3)
	goto L5
L10:
	;
	v52 = v40
	goto L13
L11:
	;
	goto L12
L12:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	if v268 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L13:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v14+int32(12), v52, l2)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v160
	if base.Ui32(l2) <= base.Ui32(v160) {
		goto L66
	} else {
		goto L67
	}
L15:
	;
	goto L14
L16:
	;
	return int32(0)
L17:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v65&int32(7) != 0 {
		v160 = v52
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v68 == int32(95) {
		v160 = v52
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542084, 0, 4)))
	v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 11, 1))))
	if v74 == v68 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	if v61 != 0 {
		goto L56
	} else {
		goto L57
	}
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 14, 1))) = uint8(v68)
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v139 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(v139)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = base.B2i32(v138 == int32(32)) | base.B2i32(v71 != v139)
	goto L20
L22:
	;
	v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 5, 1))))
	if v68 == v81 {
		goto L29
	} else {
		goto L30
	}
L23:
	;
	if v71 == int32(0) {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if v71 != 0 {
		goto L21
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v52 + int32(1)
	goto L9
L27:
	;
	goto L22
L28:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 14, 1))))
	if v104 != int32(32) {
		goto L21
	} else {
		goto L39
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v52 + int32(1)
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542084, 0, 4)))
	v93 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10, 1))))
	if v90 == v93 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 6, 1))))
	if v68 == v83 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10, 1))))
	if v68 != v85 {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	goto L29
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(1)
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v98 = v97
	goto L35
L34:
	;
	v98 = v90
	goto L35
L35:
	;
	v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 6, 1))))
	if v98 == v101 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v103 = int32(3)
	goto L38
L37:
	;
	v103 = int32(2)
	goto L38
L38:
	;
	v300 = v103
	goto L5
L39:
	;
	v107 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	if v107 == v68 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(1)
	goto L20
L41:
	;
	goto L42
L42:
	;
	v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1, 1))))
	if v111 == v68 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	goto L20
L44:
	;
	goto L45
L45:
	;
	v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2, 1))))
	if v115 == v68 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(-1)
	goto L20
L47:
	;
	goto L48
L48:
	;
	v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 3, 1))))
	if v119 == v68 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v121 + int32(1)
	goto L20
L50:
	;
	goto L51
L51:
	;
	v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 1))))
	if v125 == v68 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v127 - int32(1)
	goto L20
L53:
	;
	goto L54
L54:
	;
	v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7, 1))))
	if v68 != v131 {
		goto L21
	} else {
		goto L55
	}
L55:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(base.B2i32(v133 == int32(0)))
	goto L20
L56:
	;
	v153 = int32(0) - v61
	goto L58
L57:
	;
	v153 = int32(1)
	goto L58
L58:
	;
	if int32(0) < v61 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v156 = v61
	goto L61
L60:
	;
	v156 = v153
	goto L61
L61:
	;
	v157 = v52 + v156
	if base.Ui32(v157) < base.Ui32(l2) {
		v52 = v157
		goto L13
	} else {
		goto L62
	}
L62:
	;
	v160 = v157
	goto L15
L63:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542072, 0, 4)))
	if base.Ui32(v246) <= base.Ui32(v241) {
		goto L85
	} else {
		goto L86
	}
L64:
	;
	v222 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 14, 1))) = uint8(v222)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v174 - v224
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542084, 0, 4)))
	v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 1))))
	v231 = base.B2i32(v227 == v230)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 13, 1))) = uint8(v231)
	v240 = v174 + v231
	v241 = v175
	v242 = v231
	goto L63
L65:
	;
	v215 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 14, 1))) = uint8(v215)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v210 - v217
	v220 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 13, 1))) = uint8(v220)
	v240 = v210
	v241 = v211
	v242 = int32(0)
	goto L63
L66:
	;
	v210 = v160
	v211 = int32(0)
	goto L65
L67:
	;
	goto L68
L68:
	;
	v174 = v160
	v175 = int32(0)
	goto L69
L69:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 28, 4)))
	v183 = m.T0[v182].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v14+int32(12), v174, l2)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L16
	} else {
		goto L71
	}
L70:
	;
	v210 = v202
	v211 = v194
	goto L65
L71:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v185&int32(7) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	if v190 != int32(95) {
		goto L64
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v193 = int32(1)
	v194 = v175 + v193
	if v183 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	goto L74
L76:
	;
	v198 = int32(0) - v183
	goto L78
L77:
	;
	v198 = v193
	goto L78
L78:
	;
	if int32(0) < v183 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v201 = v183
	goto L81
L80:
	;
	v201 = v198
	goto L81
L81:
	;
	v202 = v174 + v201
	if base.Ui32(v202) < base.Ui32(l2) {
		v174 = v202
		v175 = v194
		goto L69
	} else {
		goto L82
	}
L82:
	;
	goto L70
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v240
	v300 = int32(1)
	goto L5
L84:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542076, 0, 4)))
	if base.Ui32(v264) <= base.Ui32(v241) {
		goto L8
	} else {
		goto L92
	}
L85:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v250 = F_is_stopword(m, v248, v249)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L16
	} else {
		goto L88
	}
L86:
	;
	v255 = v242
	goto L87
L87:
	;
	if v255&int32(255) == int32(0) {
		goto L8
	} else {
		goto L90
	}
L88:
	;
	if v250 == int32(0) {
		goto L84
	} else {
		goto L89
	}
L89:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 13, 1))))
	v255 = v254
	goto L87
L90:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542076, 0, 4)))
	if base.Ui32(v241) < base.Ui32(v261) {
		goto L83
	} else {
		goto L91
	}
L91:
	;
	goto L8
L92:
	;
	goto L83
L93:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v308 = v271
	goto L4
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v40
	goto L9
L96:
	;
	goto L7
}
func F_ft_nlq_find_relevance(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 float32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v55 float64
	_ = v55
	var v58 float32
	_ = v58
	v4 = int32(0)
	v7 = float32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 224, 8)))
	if v10 == int64(-1) {
		return float32(-5)
	} else {
		v16 = l0 + int32(16)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if int32(2) <= v17 {
			v20 = v17
			v21 = v17
			v23 = v4
			for {
				v29 = int32(base.Ui32(v21) >> (uint(int32(1)) % 32))
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v29<<(uint(int32(4))%32))), 0, 8)))
				v34 = base.B2i32(base.Ui64(v10) < base.Ui64(v33))
				if base.Ui64(v10) < base.Ui64(v33) {
					v35 = v23
				} else {
					v35 = v29
				}
				if base.Ui64(v10) < base.Ui64(v33) {
					v36 = v29
				} else {
					v36 = v20
				}
				if int32(1) < v36-v35 {
					v20 = v36
					v21 = v35 + v36
					v23 = v35
					continue
				} else {
					break
				}
				break
			}
			v44 = v35
		} else {
			v44 = v4
		}
		if v17 <= v44 {
			v58 = v7
		} else {
			v52 = v16 + v44<<(uint(int32(4))%32)
			v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
			if v53 != v10 {
				v58 = v7
			} else {
				v55 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 8)))
				v58 = base.F32_demote_f64(v55)
			}
		}
		return v58
	}
}
func F_sort_ft_key_read(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	if v12 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v112
L2:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 576, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8)))
	v89 = F__ft_make_key(m, v11, v87, l1, v78, v88)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L8
	} else {
		goto L25
	}
L3:
	;
	v16 = l0 + int32(572)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v78 = v75
	goto L2
L6:
	;
	F_free_root(m, v16, int32(2))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = v60
	v78 = v60
	goto L2
L8:
	;
	return int32(0)
L9:
	;
	v31 = F_sort_get_next_record_1(m, l0)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	if v31 != 0 {
		v112 = v31
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v35 = int32(0)
	v36 = m.G0
	v38 = v36 - int32(352)
	m.G0 = v38
	v41 = F_ftparser_call_initializer(m, v11, v33, v35)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L8
	} else {
		goto L13
	}
L12:
	;
	m.G0 = v38 + int32(352)
	if v60 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	if v41 == int32(0) {
		v60 = v35
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v46 = v38 + int32(12)
	v47 = int32(0)
	base.MemoryFill(m, v46, v47, int32(340))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4))) = v47
	v54 = F__mi_ft_parse(m, v46, v11, v33, v34, v41, v16)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	if v54 != 0 {
		v60 = v35
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v58 = F_ft_linearize(m, v38+int32(12), v16)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v60 = v58
	goto L12
L18:
	;
	return int32(1)
L19:
	;
	goto L20
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v68 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v71 = F_sort_write_record(m, l0)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L8
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L7
L24:
	;
	goto L6
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 4))) = v86 + v89
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 24, 4)))
	if v93 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	F_free_root(m, l0+int32(572), int32(2))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L8
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v78 + int32(24)
	v112 = int32(0)
	goto L1
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = int32(0)
	v103 = F_sort_write_record(m, l0)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	return v103
}
