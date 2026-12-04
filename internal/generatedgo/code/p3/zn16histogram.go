package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Histogram_binary14create_builderEP5Fieldjy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v5 = m.G0
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v11 = F_thd_alloc(m, v9, int32(80))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
			v26, v26__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v11, int32(32), v26, v26__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16838140)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v34
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = v36
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
			switch v39 {
			case 0:
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
				v44 = v40
			case 1:
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
				v44 = int32(base.Ui32(v41) >> (uint(int32(1)) % 32))
			default:
				v44 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v44
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8))) = base.F64_div(base.F64_convert_i64_u(l3), base.F64_convert_i32_u(v44+int32(1)))
		} else {
		}
		return v11
	}
}
func F__ZN16Histogram_binary17point_selectivityEP5FieldP12st_key_ranged(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) float64 {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 float64
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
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
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v392 int32
	_ = v392
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v470 float64
	_ = v470
	var v472 float64
	_ = v472
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 228, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return float64(0)
L2:
	;
	F__Z22store_key_image_to_recP5FieldPhj(m, l1, v14, v17)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 520, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) float64)(m, l1, v23, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v29 = int32(1)
	v30 = int32(0)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v39 == v29 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v294 = int32(1)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v295 == v294 {
		goto L92
	} else {
		goto L93
	}
L6:
	;
	v42 = int32(65535)
	goto L8
L7:
	;
	v42 = v29
	goto L8
L8:
	;
	if v39 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v44 = v42
	goto L11
L10:
	;
	v44 = int32(255)
	goto L11
L11:
	;
	v47 = base.I32_trunc_sat_f64_u(base.F64_mul(v27, base.F64_convert_i32_u(v44)))
	switch v39 {
	case 0:
		goto L15
	case 1:
		goto L14
	default:
		v118 = v30
		goto L12
	}
L12:
	;
	switch v39 {
	case 0:
		goto L36
	case 1:
		goto L35
	default:
		v133 = v30
		goto L34
	}
L13:
	;
	v54 = int32(base.Ui32(v52) >> (uint(int32(1)) % 32))
	if v54 == int32(0) {
		v118 = v30
		goto L12
	} else {
		goto L16
	}
L14:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v52 = int32(base.Ui32(v49) >> (uint(int32(1)) % 32))
	goto L13
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v52 = v48
	goto L13
L16:
	;
	v63 = v54
	v65 = int32(0)
	v68 = v52 - int32(1)
	goto L17
L17:
	;
	switch v39 {
	case 0:
		goto L21
	case 1:
		goto L20
	default:
		v79 = int32(0)
		goto L19
	}
L18:
	;
	v118 = v110
	goto L12
L19:
	;
	if v79 == v47 {
		v118 = v63
		goto L12
	} else {
		goto L22
	}
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v63<<(uint(int32(1))%32))), 0, 2))))
	v79 = v78
	goto L19
L21:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v63)), 0, 1))))
	v79 = v73
	goto L19
L22:
	;
	switch v39 {
	case 0:
		goto L27
	case 1:
		goto L26
	default:
		goto L24
	}
L23:
	;
	v107 = v106 - v104
	v108 = int32(2)
	v109 = base.I32_div_s(v107, v108)
	v110 = v109 + v104
	if base.Ui32(v108) < base.Ui32(v107+int32(1)) {
		v63 = v110
		v65 = v104
		v68 = v106
		goto L17
	} else {
		goto L33
	}
L24:
	;
	v92 = v63 + int32(1)
	switch v39 {
	case 0:
		goto L31
	case 1:
		goto L30
	default:
		v102 = int32(0)
		goto L29
	}
L25:
	;
	if base.Ui32(v89) <= base.Ui32(v47) {
		goto L24
	} else {
		goto L28
	}
L26:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v63<<(uint(int32(1))%32))), 0, 2))))
	v89 = v88
	goto L25
L27:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v63)), 0, 1))))
	v89 = v83
	goto L25
L28:
	;
	v104 = v65
	v106 = v63
	goto L23
L29:
	;
	if base.Ui32(v47) <= base.Ui32(v102) {
		v118 = v63
		goto L12
	} else {
		goto L32
	}
L30:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v92<<(uint(int32(1))%32))), 0, 2))))
	v102 = v101
	goto L29
L31:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v92)), 0, 1))))
	v102 = v96
	goto L29
L32:
	;
	v104 = v92
	v106 = v68
	goto L23
L33:
	;
	goto L18
L34:
	;
	if base.Ui32(v133) < base.Ui32(v47) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v118<<(uint(int32(1))%32))), 0, 2))))
	v133 = v132
	goto L34
L36:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v118)), 0, 1))))
	v133 = v127
	goto L34
L37:
	;
	switch v39 {
	case 0:
		goto L42
	case 1:
		goto L41
	default:
		v140 = int32(0)
		goto L40
	}
L38:
	;
	v145 = v118
	goto L39
L39:
	;
	switch v39 {
	case 0:
		goto L45
	case 1:
		goto L44
	default:
		v156 = int32(0)
		goto L43
	}
L40:
	;
	v145 = v118 + base.B2i32(base.Ui32(v118) < base.Ui32(v140-int32(1)))
	goto L39
L41:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v140 = int32(base.Ui32(v137) >> (uint(int32(1)) % 32))
	goto L40
L42:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v140 = v136
	goto L40
L43:
	;
	if v156 != v47 {
		v275 = v145
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+v145<<(uint(int32(1))%32))), 0, 2))))
	v156 = v155
	goto L43
L45:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v145)), 0, 1))))
	v156 = v150
	goto L43
L46:
	;
	v292 = v275
	goto L5
L47:
	;
	goto L49
L49:
	;
	goto L50
L50:
	;
	switch v39 {
	case 0:
		goto L75
	case 1:
		goto L76
	default:
		goto L73
	}
L73:
	;
	if v47 != 0 {
		goto L89
	} else {
		goto L90
	}
L74:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v256 = v145
	v257 = v247 + v145<<(uint(int32(1))%32) - int32(2)
	goto L85
L75:
	;
	if v145 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	if v145 != 0 {
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v292 = int32(0)
	goto L5
L78:
	;
	v292 = int32(0)
	goto L5
L79:
	;
	goto L80
L80:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v234 = v145
	goto L81
L81:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+(v228-int32(1)))), 0, 1))))
	if v47 != v242 {
		v275 = v234
		goto L46
	} else {
		goto L83
	}
L82:
	;
	v292 = int32(0)
	goto L5
L83:
	;
	v245 = v234 - int32(1)
	if v245 != 0 {
		v234 = v245
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	v263 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 2))))
	if v47 != v263 {
		v275 = v256
		goto L46
	} else {
		goto L87
	}
L86:
	;
	v292 = int32(0)
	goto L5
L87:
	;
	v268 = v256 - int32(1)
	if v268 != 0 {
		v256 = v268
		v257 = v257 - int32(2)
		goto L85
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	v271 = v145
	goto L91
L90:
	;
	v271 = int32(0)
	goto L91
L91:
	;
	v275 = v271
	goto L46
L92:
	;
	v298 = int32(65535)
	goto L94
L93:
	;
	v298 = v294
	goto L94
L94:
	;
	if v295 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v300 = v298
	goto L97
L96:
	;
	v300 = int32(255)
	goto L97
L97:
	;
	v303 = base.I32_trunc_sat_f64_u(base.F64_mul(v27, base.F64_convert_i32_u(v300)))
	if v295 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L98:
	;
	if base.Ui32(v292) < base.Ui32(v434) {
		goto L139
	} else {
		goto L140
	}
L99:
	;
	v403 = int32(0)
	switch v295 {
	case 0:
		goto L131
	case 1:
		goto L130
	default:
		v413 = v403
		goto L129
	}
L100:
	;
	v392 = v292 + int32(1)
	goto L99
L101:
	;
	if v380 == v292 {
		v392 = v377
		goto L99
	} else {
		goto L128
	}
L102:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v308 = v292 + int32(1)
	if base.Ui32(v308) < base.Ui32(v306) {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	goto L104
L104:
	;
	if v295 != int32(1) {
		goto L100
	} else {
		goto L116
	}
L105:
	;
	v310 = v306
	goto L107
L106:
	;
	v310 = v308
	goto L107
L107:
	;
	v312 = v310 - int32(1)
	if base.Ui32(v306) <= base.Ui32(v308) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v377 = v310
	v380 = v312
	goto L101
L109:
	;
	goto L110
L110:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v316 = v308
	goto L112
L111:
	;
	v377 = v316
	v380 = v316 - int32(1)
	goto L101
L112:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316+v314)), 0, 1))))
	if v328 != v303 {
		goto L111
	} else {
		goto L114
	}
L113:
	;
	v377 = v310
	v380 = v312
	goto L101
L114:
	;
	v331 = v316 + int32(1)
	if base.Ui32(v331) < base.Ui32(v306) {
		v316 = v331
		goto L112
	} else {
		goto L115
	}
L115:
	;
	goto L113
L116:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v338 = int32(1)
	v339 = int32(base.Ui32(v337) >> (uint(v338) % 32))
	v341 = v292 + v338
	if base.Ui32(v341) < base.Ui32(v339) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v343 = v339
	goto L119
L118:
	;
	v343 = v341
	goto L119
L119:
	;
	v345 = v343 - int32(1)
	if base.Ui32(v339) <= base.Ui32(v341) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v377 = v343
	v380 = v345
	goto L101
L121:
	;
	goto L122
L122:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v355 = v347 + v292<<(uint(int32(1))%32) + int32(2)
	v357 = v292
	goto L124
L123:
	;
	v377 = v357 + int32(1)
	v380 = v357
	goto L101
L124:
	;
	v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 2))))
	if v365 != v303 {
		goto L123
	} else {
		goto L126
	}
L125:
	;
	v377 = v343
	v380 = v345
	goto L101
L126:
	;
	v367 = int32(2)
	if base.Ui32(v357+v367) < base.Ui32(v339) {
		v355 = v355 + v367
		v357 = v357 + int32(1)
		goto L124
	} else {
		goto L127
	}
L127:
	;
	goto L125
L128:
	;
	v434 = v380
	goto L98
L129:
	;
	if v292 == int32(0) {
		v426 = v403
		goto L132
	} else {
		goto L133
	}
L130:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+v292<<(uint(int32(1))%32))), 0, 2))))
	v413 = v412
	goto L129
L131:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+v292)), 0, 1))))
	v413 = v407
	goto L129
L132:
	;
	if v426 == v413 {
		goto L136
	} else {
		goto L137
	}
L133:
	;
	v417 = v292 - int32(1)
	switch v295 {
	case 0:
		goto L135
	case 1:
		goto L134
	default:
		v426 = v403
		goto L132
	}
L134:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v425 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421+v417<<(uint(int32(1))%32))), 0, 2))))
	v426 = v425
	goto L132
L135:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418+v417)), 0, 1))))
	v426 = v420
	goto L132
L136:
	;
	v429 = v392
	goto L138
L137:
	;
	v429 = v292
	goto L138
L138:
	;
	v434 = v429
	goto L98
L139:
	;
	switch v295 {
	case 0:
		goto L144
	case 1:
		goto L143
	default:
		v448 = int32(0)
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	switch v295 {
	case 0:
		goto L147
	case 1:
		goto L146
	default:
		v465 = int32(0)
		goto L145
	}
L142:
	;
	v450 = int32(1)
	return base.F64_mul(base.F64_div(float64(1), base.F64_convert_i32_u(v448+v450)), base.F64_convert_i32_u(v434-v292+v450))
L143:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v448 = int32(base.Ui32(v445) >> (uint(int32(1)) % 32))
	goto L142
L144:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v448 = v444
	goto L142
L145:
	;
	v470 = base.F64_div(float64(1), base.F64_convert_i32_u(v465+int32(1)))
	if base.F64_gt(l3, v470) != 0 {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v465 = int32(base.Ui32(v462) >> (uint(int32(1)) % 32))
	goto L145
L147:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v465 = v461
	goto L145
L148:
	;
	v472 = v470
	goto L150
L149:
	;
	v472 = l3
	goto L150
L150:
	;
	return v472
}
