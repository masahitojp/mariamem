package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN26Item_field_packable_scalar4packEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
	if v5 != 0 {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 102, 1))))
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))))
		v11 = v6 & v7
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 506, 1))))
		v11 = v10
	}
	if v11&int32(255) != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
		v16 = F__ZN13Binary_string11realloc_rawEm(m, v14, int32(2))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 != 0 {
				return int32(1)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				v23 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))) = uint8(v23)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
				v29 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v27)), 0, 1))) = uint8(v29)
				return v23
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 416, 4)))
		v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v4)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
			v40 = F__ZN13Binary_string11realloc_rawEm(m, v37, v35+int32(2))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				if v40 != 0 {
					return int32(1)
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
					v46 = int32(1)
					v48 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v35+v46)), 0, 1))) = uint8(v48)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v52)), 0, 1))) = uint8(v48)
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 408, 4)))
					v66 = m.T0[v65].(func(*base.Module, int32, int32, int32) int32)(m, v56, v58+v59+v46, v63)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZN26Item_func_natural_sort_key7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v279 int32
	_ = v279
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v395 int32
	_ = v395
	var v396 int64
	_ = v396
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	v3 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(48)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 148, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, v26, v26+int32(28))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v23 + int32(48)
	return v474
L2:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
	goto L9
L3:
	;
	return int32(0)
L4:
	;
	if v31 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v35 = int32(1)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))))
	if v38&v35 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v44 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v44)
	v474 = int32(0)
	goto L1
L8:
	;
	goto L7
L9:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = int32(18519724)
	v55, v55__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(16), v55, v55__h)
	v58 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 2))) = uint16(v58)
	goto L12
L10:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v441)
	v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 1))))
	if v459 != int32(1) {
		v474 = v439
		goto L1
	} else {
		goto L94
	}
L11:
	;
	v439 = int32(0)
	v441 = int32(1)
	goto L10
L12:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 4)))
	if v60 != int32(1) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if v373 == int32(0) {
		v439 = l1
		v441 = v358
		goto L10
	} else {
		goto L93
	}
L14:
	;
	v395 = int32(m.ExcTag)
	v396 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 1))))
	if v399 == int32(1) {
		goto L85
	} else {
		goto L86
	}
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v71 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v23+int32(12), v65, v66, v67, int32(18484592), v23+int32(36))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	v76 = v35
	v77 = v31
	goto L17
L17:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v81
	v84 = l1 + int32(4)
	v85 = base.I32_div_u_s(v52, v76)
	v86 = int32(1)
	v92 = v78 + int32(base.Ui32(v78+v86)>>(uint(v86)%32)) + int32(22)
	if base.Ui32(v85) < base.Ui32(v92) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	if v71 != 0 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 4)))
	v76 = v75
	v77 = v23 + int32(12)
	goto L17
L20:
	;
	v94 = v85
	goto L22
L21:
	;
	v94 = v92
	goto L22
L22:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v95 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v98 = base.B2i32(base.Ui32(v94) <= base.Ui32(v95))
	goto L25
L24:
	;
	v98 = int32(0)
	goto L25
L25:
	;
	if v98 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v101 = F__ZN13Binary_string10real_allocEm(m, v84, v94)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L14
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v110 = int32(0)
	v112 = v3
	v113 = v3
	v117 = v3
	goto L32
L29:
	;
	if v101 != 0 {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v358 = int32(0)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 4)))
	if v359 == int32(1) {
		v439 = l1
		v441 = v358
		goto L10
	} else {
		goto L81
	}
L32:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	if base.Ui32(v112) < base.Ui32(v127) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v334 = m.G1
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(372))), 0, 4)))
	goto L77
L34:
	;
	goto L33
L35:
	;
	if v131 != int32(48) {
		goto L71
	} else {
		goto L72
	}
L36:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v112)), 0, 1))))
	if base.Ui32((v131-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	v138 = int32(0)
	goto L38
L38:
	;
	if v110|v113 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v138 = v131
	goto L38
L40:
	;
	if v113 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v279 = v117
	v288 = v127
	goto L42
L42:
	;
	if v288 == v112 {
		goto L31
	} else {
		goto L68
	}
L43:
	;
	v141 = v113
	goto L45
L44:
	;
	v141 = int32(1)
	goto L45
L45:
	;
	v143 = v141 - int32(1)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v141) <= base.Ui32(int32(27)) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v113 != 0 {
		goto L64
	} else {
		goto L65
	}
L47:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v152 = base.I32_div_u_s(v143&int32(255), int32(9))
	if base.Ui32(v148) < base.Ui32(v152+v141+v145+int32(1)) {
		goto L34
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v175) < base.Ui32(v141+v145+int32(26)) {
		goto L34
	} else {
		goto L56
	}
L50:
	;
	if base.Ui32(int32(9)) <= base.Ui32(v143) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v162 = F__ZN13Binary_string4fillEmc(m, v84, v152+v145, int32(57))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L14
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v168 = v143 - v152*int32(9) | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 1))) = uint8(v168)
	v173 = F__ZN6String6appendEPKcm(m, l1, v23+int32(40), int32(1))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L14
	} else {
		goto L55
	}
L54:
	;
	goto L53
L55:
	;
	goto L46
L56:
	;
	v184 = v143
	v185 = int32(0)
	goto L57
L57:
	;
	v202 = v185 + int32(1)
	v206 = base.I32_div_u_s(v184, int32(10))
	if base.B2i32(base.Ui32(v184) < base.Ui32(int32(100))) == int32(0) {
		v184 = v206
		v185 = v202
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v212 = F__ZN13Binary_string4fillEmc(m, v84, v145+int32(3), int32(57))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L14
	} else {
		goto L60
	}
L59:
	;
	goto L58
L60:
	;
	v215 = base.I32_div_u_s(v202, int32(10))
	v217 = v215 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 1))) = uint8(v217)
	v222 = F__ZN6String6appendEPKcm(m, l1, v23+int32(40), int32(1))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L14
	} else {
		goto L61
	}
L61:
	;
	v225 = base.I32_div_u_s(v202, int32(10))
	v230 = v225*int32(-10) + v202 | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 1))) = uint8(v230)
	v235 = F__ZN6String6appendEPKcm(m, l1, v23+int32(40), int32(1))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L14
	} else {
		goto L62
	}
L62:
	;
	v238 = F__ZN13Binary_string16append_ulonglongEy(m, v84, base.I64_extend_i32_u(v143))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L14
	} else {
		goto L63
	}
L63:
	;
	goto L46
L64:
	;
	v262 = v117
	goto L66
L65:
	;
	v262 = v112 - int32(1)
	goto L66
L66:
	;
	v264 = F__ZN6String6appendEPKcm(m, l1, v144+v262, v141)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L14
	} else {
		goto L67
	}
L67:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	v279 = int32(-1)
	v288 = v267
	goto L42
L68:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v290 == v85 {
		goto L34
	} else {
		goto L69
	}
L69:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 1))) = uint8(v138)
	v296 = F__ZN6String6appendEPKcm(m, l1, v23+int32(40), int32(1))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L14
	} else {
		goto L70
	}
L70:
	;
	v298 = int32(0)
	v110 = v298
	v112 = v112 + int32(1)
	v113 = v298
	v117 = v279
	goto L32
L71:
	;
	if v113 != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	if v113 != 0 {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v304 = int32(1)
	v110 = v110 + v304
	v112 = v112 + v304
	v113 = int32(0)
	goto L32
L74:
	;
	v309 = v117
	goto L76
L75:
	;
	v309 = v112
	goto L76
L76:
	;
	v310 = int32(1)
	v112 = v112 + v310
	v113 = v113 + v310
	v117 = v309
	goto L32
L77:
	;
	v338 = m.G1
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+int32(372))), 0, 4)))
	goto L78
L78:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 2516, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 1204, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 860, 4)))
	m.T0[v348].(func(*base.Module, int32, int32))(m, v23+int32(40), l0)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L14
	} else {
		goto L79
	}
L79:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v351
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v337, int32(1), int32(1301), v344, v23)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L14
	} else {
		goto L80
	}
L80:
	;
	goto L11
L81:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v369 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v23+int32(12), v364, v365, v366, v47, v23+int32(36))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L14
	} else {
		goto L82
	}
L82:
	;
	if v369 != 0 {
		goto L11
	} else {
		goto L83
	}
L83:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v371
	v373 = F__ZN13Binary_string4copyERKS_(m, v84, v23+int32(16))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L14
	} else {
		goto L84
	}
L84:
	;
	goto L13
L85:
	;
	v402 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 1))) = uint8(v402)
	goto L88
L86:
	;
	goto L87
L87:
	;
	{
		m.ExcTag = uint32(v395)
		m.ExcVals[0] = uint64(v396)
		m.ExcPending = 1
	}
	goto L3
L88:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	F_my_free(m, v404)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L87
L90:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L3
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
	goto L11
L94:
	;
	v462 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 1))) = uint8(v462)
	goto L95
L95:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	F_my_free(m, v464)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v474 = v439
	goto L1
L97:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L3
	} else {
		goto L99
	}
L98:
	;
	goto L96
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN26Item_func_pointfromgeohashD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16476992)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN26Item_user_var_as_out_param18load_data_set_nullEP3THDPK15Load_data_param(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(18767948)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4)))
	if v7 == int32(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 8))) = int64(0)
		return int32(0)
	} else {
		if v7 == v4+int32(40) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 8))) = int64(0)
			return int32(0)
		} else {
			F_my_free(m, v7)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 8))) = int64(0)
				return int32(0)
			}
		}
	}
}
func F__ZN26Item_user_var_as_out_paramC2EP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	v5 = m.G0
	v6 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16418156)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4))) = int32(16419044)
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))))
	v13 = v11 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))) = uint16(v13)
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 8))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v6, l1, v17, v18, v20)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		v23 = int32(m.ExcTag)
		v24 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		v27 = F__ZN16Item_basic_valueD2Ev(m, v6)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
		} else {
			{
				m.ExcTag = uint32(v23)
				m.ExcVals[0] = uint64(v24)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		return v6
	}
}
