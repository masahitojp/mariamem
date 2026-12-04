package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9ha_myisam10index_lastEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v5 = F_mi_rlast(m, v3, l1, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN9ha_myisam12delete_tableEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v4 = m.G0
	v6 = v4 - int32(512)
	m.G0 = v6
	v11 = F_fn_format(m, v6, l1, int32(8953159), int32(8764617), int32(260))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v16 = F_my_handler_delete_with_symlink(m, v11, int32(16))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v16 != 0 {
				v18 = m.G1
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(368))), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v24 = v22
			} else {
				v24 = int32(0)
			}
			v28 = F_fn_format(m, v6, l1, int32(8953159), int32(8785391), int32(260))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v31 = F_my_handler_delete_with_symlink(m, v28, int32(16))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						v33 = m.G1
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(368))), 0, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v38 = v37
					} else {
						v38 = v24
					}
					v42 = F_fn_format(m, v6, l1, int32(8953159), int32(8786846), int32(260))
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v45 = F_my_handler_delete_with_symlink(m, v42, int32(0))
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							v50 = F_fn_format(m, v6, l1, int32(8953159), int32(8786818), int32(260))
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								v53 = F_my_handler_delete_with_symlink(m, v50, int32(0))
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									m.G0 = v6 + int32(512)
									return v38
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN9ha_myisam12preload_keysEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v141 int64
	_ = v141
	var v145 int64
	_ = v145
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v156 int64
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v191 int32
	_ = v191
	var v198 int64
	_ = v198
	var v202 int64
	_ = v202
	var v210 int32
	_ = v210
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v241 int32
	_ = v241
	var v277 int32
	_ = v277
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v316 int32
	_ = v316
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v356 int64
	_ = v356
	var v360 int32
	_ = v360
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v404 int32
	_ = v404
	v17 = m.G0
	v19 = v17 - int32(544)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4)))
	v23 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 579, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 8))) = int64(0)
	v26 = int32(-2)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v28 = F__ZN10TABLE_LIST19process_index_hintsEP5TABLE(m, v22, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v19 + int32(544)
	return v404
L2:
	;
	return int32(0)
L3:
	;
	if v28 != 0 {
		v404 = v26
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 8)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v38 = F_mi_extra(m, v34, int32(29), l1+int32(2244))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v33 == int64(0) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	if v316 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L7:
	;
	F_my_free(m, v277)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L2
	} else {
		goto L69
	}
L8:
	;
	v277 = v117
	goto L7
L9:
	;
	v316 = int32(0)
	goto L6
L10:
	;
	v44 = int64(-1)
	goto L12
L11:
	;
	v44 = v33
	goto L12
L12:
	;
	if v44 == int64(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 18, 1))))
	if v48 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 8)))
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 216, 8)))
	if v51 == v52 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	if v23 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999728, 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 536, 4)))
	v112 = base.I32_rem_u_s(v111, v99)
	v113 = v111 - v112
	if base.Ui32(v99) < base.Ui32(v113) {
		goto L28
	} else {
		goto L29
	}
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 420, 4)))
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10, 2))))
	if base.Ui32(v48) < base.Ui32(int32(2)) {
		v99 = v55
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 472, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 24, 4)))
	v99 = v92
	goto L16
L20:
	;
	v64 = v48 - int32(1)
	v65 = v54 + int32(78)
	goto L21
L21:
	;
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
	if v55 == v78 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v84 = m.G1
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(368))), 0, 4)))
	goto L27
L23:
	;
	v83 = v64 - int32(1)
	if v83 != 0 {
		v64 = v83
		v65 = v65 + int32(68)
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	v99 = v55
	goto L16
L27:
	;
	v88 = int32(154)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v88
	v316 = v88
	goto L6
L28:
	;
	v115 = v113
	goto L30
L29:
	;
	v115 = v99
	goto L30
L30:
	;
	v117 = F_my_malloc(m, v115, int32(16))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L2
	} else {
		goto L31
	}
L31:
	;
	if v117 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v121 = m.G1
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(368))), 0, 4)))
	goto L35
L33:
	;
	goto L34
L34:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 472, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 592, 4)))
	v133 = F_flush_key_blocks(m, v128, v129, v47+int32(480), int32(1))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L2
	} else {
		goto L36
	}
L35:
	;
	v125 = int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v125
	v316 = v125
	goto L6
L36:
	;
	if v133 != 0 {
		goto L8
	} else {
		goto L37
	}
L37:
	;
	v135 = base.I64_extend_i32_u(v115)
	if v23 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	F_my_free(m, v117)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L2
	} else {
		goto L68
	}
L39:
	;
	v141 = v52
	v145 = v135
	goto L42
L40:
	;
	goto L41
L41:
	;
	v198 = v52
	v202 = v135
	goto L58
L42:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 592, 4)))
	v154 = v51 - v141
	if base.Ui64(v154) < base.Ui64(v145) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L38
L44:
	;
	v156 = v154
	goto L46
L45:
	;
	v156 = v145
	goto L46
L46:
	;
	v157 = base.I32_wrap_i64(v156)
	v159 = F_my_pread(m, v153, v117, v157, v141, int32(10))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L2
	} else {
		goto L47
	}
L47:
	;
	if v159 != 0 {
		goto L8
	} else {
		goto L48
	}
L48:
	;
	v165 = int32(0)
	v166 = v141
	goto L49
L49:
	;
	v178 = v165 + v117
	v179 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	if int32(0) <= v179 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v190 != v51 {
		v141 = v190
		v145 = v156
		goto L42
	} else {
		goto L57
	}
L51:
	;
	v190 = v166 + base.I64_extend_i32_u(v99)
	v191 = v165 + v99
	if v157 != v191 {
		v165 = v191
		v166 = v190
		goto L49
	} else {
		goto L56
	}
L52:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 300, 4)))
	if v183 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 472, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 592, 4)))
	v188 = F_key_cache_insert(m, v186, v187, v166, v178, v99)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L2
	} else {
		goto L54
	}
L54:
	;
	if v188 != 0 {
		v277 = v178
		goto L7
	} else {
		goto L55
	}
L55:
	;
	goto L51
L56:
	;
	goto L50
L57:
	;
	goto L43
L58:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 592, 4)))
	v211 = v51 - v198
	if base.Ui64(v211) < base.Ui64(v202) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L38
L60:
	;
	v213 = v211
	goto L62
L61:
	;
	v213 = v202
	goto L62
L62:
	;
	v214 = base.I32_wrap_i64(v213)
	v216 = F_my_pread(m, v210, v117, v214, v198, int32(10))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L2
	} else {
		goto L63
	}
L63:
	;
	if v216 != 0 {
		goto L8
	} else {
		goto L64
	}
L64:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 472, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 592, 4)))
	v220 = F_key_cache_insert(m, v218, v219, v198, v117, v214)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L2
	} else {
		goto L65
	}
L65:
	;
	if v220 != 0 {
		goto L8
	} else {
		goto L66
	}
L66:
	;
	v222 = v198 + v213
	if v222 != v51 {
		v198 = v222
		v202 = v213
		goto L58
	} else {
		goto L67
	}
L67:
	;
	goto L59
L68:
	;
	goto L9
L69:
	;
	v293 = m.G1
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v295 = m.G1
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(368))), 0, 4)))
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v294
	v316 = v294
	goto L6
L71:
	;
	v404 = v316
	goto L1
L72:
	;
	goto L73
L73:
	;
	if v316 == int32(154) {
		v341 = int32(8481950)
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v344 = F_alloc_root(m, v342, int32(101632))
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L2
	} else {
		goto L79
	}
L75:
	;
	if v316 == int32(128) {
		v341 = int32(8534171)
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v325 = m.G1
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325+int32(368))), 0, 4)))
	goto L77
L77:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v329
	v337 = F_my_snprintf(m, v19+int32(32), int32(512), int32(8883932), v19+int32(16))
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L2
	} else {
		goto L78
	}
L78:
	;
	v341 = v19 + int32(32)
	goto L74
L79:
	;
	if v344 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v404 = int32(-4)
	goto L1
L81:
	;
	goto L82
L82:
	;
	v349 = int32(0)
	base.MemoryFill(m, v344, v349, int32(101632))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 2864, 8))) = int64(1121501860592640)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 2856, 8))) = int64(1044480)
	v356 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 592, 8))) = v356
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 40, 8))) = v356
	v360 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 100863, 1))) = uint8(v360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 100852, 4))) = int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 100844, 4))) = int32(335593472)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 2872, 4))) = int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 2840, 8))) = int64(134216704)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 101624, 1))) = uint8(v349)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 100832, 4))) = int32(1024)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 48, 8))) = int64(9223372036854775807)
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 20, 4))) = int32(8457541)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 8, 4))) = l1
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 12, 4))) = v381
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 352, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 2808, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 16, 4))) = v385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v341
	F_mi_check_print_error(m, v344, int32(8519084), v19)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L2
	} else {
		goto L84
	}
L84:
	;
	v404 = v26
	goto L1
}
func F__ZN9ha_myisam15delete_all_rowsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = F_mi_delete_all_rows(m, v2)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZN9ha_myisam20indexes_are_disabledEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v19 int64
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 304, 4)))
	if v7 == v2 {
		v26 = v2
	} else {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 8)))
		v11 = int64(-1)
		if base.Ui32(int32(64)) <= base.Ui32(v7) {
			v19 = v11
		} else {
			v19 = v11<<(uint(base.I64_extend_i32_u(v7))%64) ^ v11
		}
		if v10 == v19 {
			v26 = v2
		} else {
			if v10 == int64(0) {
				v25 = int32(2)
			} else {
				v25 = int32(1)
			}
			v26 = v25
		}
	}
	return v26
}
func F__ZN9ha_myisam21multi_range_read_infoEjjjjPjS0_P13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1272, 4))) = l0
	v14 = F__ZN10DsMrr_impl10dsmrr_infoEjjjjPjS0_P13Cost_estimate(m, l0+int32(1268), l1, l2, l3, l5, l6, l7)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int64(0)
	} else {
		return v14
	}
}
func F__ZN9ha_myisam21multi_range_read_initEP15st_range_seq_ifPvjjP17st_handler_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v9 = F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer(m, l0+int32(1268), l0, l1, l2, l3, l4, l5)
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZN9ha_myisam26check_if_incompatible_dataEP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 672, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 1))))
	if v13&v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v223
L2:
	;
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
	if v16 != v17 {
		v223 = v9
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4)))
	if v19|v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L4
L6:
	;
	if v19 == int32(0) {
		v223 = v9
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1260, 4)))
	if v114|v115 != 0 {
		goto L44
	} else {
		goto L45
	}
L9:
	;
	if v20 == int32(0) {
		v223 = v9
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v32 = v19
	v33 = v19 - int32(1)
	goto L12
L11:
	;
	v50 = v20
	v51 = v20 - int32(1)
	goto L20
L12:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v35 != int32(47) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v32 = v32 + int32(1)
	v33 = v41
	goto L12
L15:
	;
	if v35 != 0 {
		v41 = v33
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v41 = v32
	goto L14
L18:
	;
	v40 = v33 - v19 + int32(1)
	goto L11
L19:
	;
	if v40 != v51-v20+int32(1) {
		v223 = v9
		goto L1
	} else {
		goto L27
	}
L20:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v53 != int32(47) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v50 = v50 + int32(1)
	v51 = v59
	goto L20
L23:
	;
	if v53 != 0 {
		v59 = v51
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v59 = v50
	goto L22
L26:
	;
	goto L19
L27:
	;
	if v40 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v111 != 0 {
		v223 = v9
		goto L1
	} else {
		goto L43
	}
L29:
	;
	v111 = int32(0)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v68 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	v111 = v102 - v104
	goto L28
L33:
	;
	v100 = v20
	v102 = int32(0)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v72 = int32(1)
	v76 = v19 + v72
	v77 = v20
	v78 = v40 - v72
	v79 = v68
	goto L37
L36:
	;
	v100 = v96
	v102 = v98
	goto L32
L37:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v79 != v81 {
		v96 = v77
		v98 = v79
		goto L36
	} else {
		goto L39
	}
L38:
	;
	v96 = v90
	v98 = int32(0)
	goto L36
L39:
	;
	if v81 == int32(0) {
		v96 = v77
		v98 = v79
		goto L36
	} else {
		goto L40
	}
L40:
	;
	if v78 == int32(0) {
		v96 = v77
		v98 = v79
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v87 = int32(1)
	v90 = v77 + v87
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if v91 != 0 {
		v76 = v76 + v87
		v77 = v90
		v78 = v78 - v87
		v79 = v91
		goto L37
	} else {
		goto L42
	}
L42:
	;
	goto L38
L43:
	;
	goto L8
L44:
	;
	if v114 == int32(0) {
		v223 = v9
		goto L1
	} else {
		goto L47
	}
L45:
	;
	v209 = int32(0)
	goto L46
L46:
	;
	if l2&int32(2) != 0 {
		v223 = v9
		goto L1
	} else {
		goto L81
	}
L47:
	;
	if v115 == int32(0) {
		v223 = v9
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v127 = v114
	v128 = v114 - int32(1)
	goto L50
L49:
	;
	v145 = v115
	v146 = v115 - int32(1)
	goto L58
L50:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	if v130 != int32(47) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v127 = v127 + int32(1)
	v128 = v136
	goto L50
L53:
	;
	if v130 != 0 {
		v136 = v128
		goto L52
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v136 = v127
	goto L52
L56:
	;
	v135 = v128 - v114 + int32(1)
	goto L49
L57:
	;
	if v135 != v146-v115+int32(1) {
		v223 = v9
		goto L1
	} else {
		goto L65
	}
L58:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
	if v148 != int32(47) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v145 = v145 + int32(1)
	v146 = v154
	goto L58
L61:
	;
	if v148 != 0 {
		v154 = v146
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v154 = v145
	goto L60
L64:
	;
	goto L57
L65:
	;
	if v135 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v209 = base.B2i32(v206 != int32(0))
	goto L46
L67:
	;
	v206 = int32(0)
	goto L66
L68:
	;
	goto L69
L69:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	if v163 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
	v206 = v197 - v199
	goto L66
L71:
	;
	v195 = v115
	v197 = int32(0)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v167 = int32(1)
	v171 = v114 + v167
	v172 = v115
	v173 = v135 - v167
	v174 = v163
	goto L75
L74:
	;
	v195 = v191
	v197 = v193
	goto L70
L75:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	if v174 != v176 {
		v191 = v172
		v193 = v174
		goto L74
	} else {
		goto L77
	}
L76:
	;
	v191 = v185
	v193 = int32(0)
	goto L74
L77:
	;
	if v176 == int32(0) {
		v191 = v172
		v193 = v174
		goto L74
	} else {
		goto L78
	}
L78:
	;
	if v173 == int32(0) {
		v191 = v172
		v193 = v174
		goto L74
	} else {
		goto L79
	}
L79:
	;
	v182 = int32(1)
	v185 = v172 + v182
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	if v186 != 0 {
		v171 = v171 + v182
		v172 = v185
		v173 = v173 - v182
		v174 = v186
		goto L75
	} else {
		goto L80
	}
L80:
	;
	goto L76
L81:
	;
	if l2 == int32(0) {
		v223 = v9
		goto L1
	} else {
		goto L82
	}
L82:
	;
	if v209 != 0 {
		v223 = v9
		goto L1
	} else {
		goto L83
	}
L83:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v223 = base.B2i32((v214^v12)&int32(33) != int32(0))
	goto L1
}
func F__ZN9ha_myisam4infoEj(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int64
	_ = v88
	var v98 int64
	_ = v98
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v106 int32
	_ = v106
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v201 int32
	_ = v201
	var v216 int32
	_ = v216
	var v220 int64
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v316 int32
	_ = v316
	var v320 int64
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v344 int64
	_ = v344
	var v346 int32
	_ = v346
	var v351 int64
	_ = v351
	var v356 int32
	_ = v356
	v10 = m.G0
	v12 = v10 - int32(176)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v14 == int32(0) {
		v356 = int32(1)
		m.G0 = v12 + int32(176)
		return v356
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		F_mi_status(m, v18, v12, l1)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if l1&int32(16) != 0 {
				base.Simd_p_fx399(m, v12, l0)
				v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v29
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v31
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v33
				v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v35
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v37
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v41
			} else {
			}
			if l1&int32(8) == int32(0) {
			} else {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
				v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v49
				v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = v51
				v53 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v53
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 160, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v55
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v55 + int32(8)
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 672, 4))) = v60
				v62 = int32(4096)
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544308, 0, 4)))
				if base.Ui32(v64) <= base.Ui32(v62) {
					v67 = v62
				} else {
					v67 = v64
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v67
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 552, 4)))
				if v70 == int32(0) {
					v75 = F___pthread_mutex_lock(m, v69+int32(176))
					mBase = m.M
				} else {
				}
				v77 = v48 + int32(376)
				v78 = int32(64)
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 644, 4)))
				if base.Ui32(v78) <= base.Ui32(v79) {
					v82 = v78
				} else {
					v82 = v79
				}
				v84 = int32(base.Ui32(v82) >> (uint(int32(6)) % 32))
				if v84 == int32(0) {
					if v79 != 0 {
						v98 = int64(-1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v84<<(uint(int32(3))%32))), 0, 8))) = v98<<(uint(base.I64_extend_i32_u(v82))%64) ^ v98
						v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8)))
						v105 = v104
					} else {
						v105 = int64(0)
					}
				} else {
					v88 = int64(-1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8))) = v88
					if v82&int32(63) == int32(0) {
						v105 = v88
					} else {
						v98 = int64(-1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v84<<(uint(int32(3))%32))), 0, 8))) = v98<<(uint(base.I64_extend_i32_u(v82))%64) ^ v98
						v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8)))
						v105 = v104
					}
				}
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 676, 4))) = v106
				v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 8)))
				v109 = v105 & v108
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 376, 8))) = v109
				v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 392, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 392, 8))) = v111 & v109
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 652, 4)))
				if v114 == int32(0) {
				} else {
					if v79 == int32(0) {
					} else {
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 112, 4)))
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4)))
						v128 = v120
						v129 = v124
						for {
							v135 = v128 + int32(16)
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
							v138 = v136 << (uint(int32(2)) % 32)
							if v138 != 0 {
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(80))), 0, 4)))
								base.MemoryCopy(m, v141, v129, v138)
							} else {
							}
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
							v148 = v128 + int32(120)
							if base.Ui32(v148) < base.Ui32(v120+v79*int32(120)) {
								v128 = v148
								v129 = v129 + v143<<(uint(int32(2))%32)
								continue
							} else {
								break
							}
							break
						}
					}
				}
				v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 552, 4)))
				if v160 != 0 {
				} else {
					v163 = F___pthread_mutex_unlock(m, v159+int32(176))
					mBase = m.M
				}
			}
			if l1&int32(32) != 0 {
				v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = v175
				v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
				v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
				v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
				switch v178 - int32(1) {
				case 0:
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v179)
				case 1:
					v331 = base.I32_wrap_i64(v179)
					v332 = int32(8)
					v338 = v331<<(uint(v332)%32) | int32(base.Ui32(v331&int32(65280))>>(uint(v332)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 2))) = uint16(v338)
				case 2:
					v320 = int64(base.Ui64(v179) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v320)
					v322 = base.I32_wrap_i64(v179)
					v323 = int32(8)
					v329 = v322<<(uint(v323)%32) | int32(base.Ui32(v322&int32(65280))>>(uint(v323)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 1, 2))) = uint16(v329)
				case 3:
					v302 = base.I32_wrap_i64(v179)
					v316 = int32(0)
					__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v302) >> (uint(int32(24)) % 32)))
					__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v302)>>(uint(int32(16))%32)))
					__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v302)>>(uint(int32(8))%32)))
					__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v302)
					base.Simd_p_v128_store32_lane(m, v177, v316, v316, __sv1, __sv1__h)
				case 4:
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 1))) = uint8(v179)
					v286 = base.I32_wrap_i64(v179)
					v299 = int32(0)
					__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v179) >> (uint(int64(32)) % 64))))
					__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v286)>>(uint(int32(24))%32)))
					__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v286)>>(uint(int32(16))%32)))
					__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v286)>>(uint(int32(8))%32)))
					base.Simd_p_v128_store32_lane(m, v177, v299, v299, __sv5, __sv5__h)
				case 5:
					v252 = base.I32_wrap_i64(v179)
					v253 = int32(8)
					v259 = v252<<(uint(v253)%32) | int32(base.Ui32(v252&int32(65280))>>(uint(v253)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 2))) = uint16(v259)
					v278 = int32(0)
					__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v179) >> (uint(int64(40)) % 64))))
					__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v179)>>(uint(int64(32))%64))))
					__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v252)>>(uint(int32(24))%32)))
					__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v252)>>(uint(int32(16))%32)))
					base.Simd_p_v128_store32_lane(m, v177, v278, v278, __sv9, __sv9__h)
				case 6:
					v220 = int64(base.Ui64(v179) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 1))) = uint8(v220)
					v222 = base.I32_wrap_i64(v179)
					v223 = int32(8)
					v229 = v222<<(uint(v223)%32) | int32(base.Ui32(v222&int32(65280))>>(uint(v223)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 5, 2))) = uint16(v229)
					v249 = int32(0)
					__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v179) >> (uint(int64(48)) % 64))))
					__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v179)>>(uint(int64(40))%64))))
					__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v179)>>(uint(int64(32))%64))))
					__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v222)>>(uint(int32(24))%32)))
					base.Simd_p_v128_store32_lane(m, v177, v249, v249, __sv13, __sv13__h)
				case 7:
					v201 = base.I32_wrap_i64(v179)
					v216 = int32(0)
					__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v179) >> (uint(int64(56)) % 64))))
					__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v179)>>(uint(int64(48))%64))))
					__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v179)>>(uint(int64(40))%64))))
					__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v179)>>(uint(int64(32))%64))))
					__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v201)>>(uint(int32(24))%32)))
					__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v201)>>(uint(int32(16))%32)))
					__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v201)>>(uint(int32(8))%32)))
					__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v201)
					base.Simd_p_v128_store64_lane(m, v177, v216, v216, __sv17, __sv17__h)
				default:
				}
			} else {
			}
			if l1&int32(4) != 0 {
				v344 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v344
			} else {
			}
			v346 = int32(0)
			if l1&int32(64) == v346 {
				v356 = v346
			} else {
				v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v351
				v356 = v346
			}
			m.G0 = v12 + int32(176)
			return v356
		}
	}
}
func F__ZN9ha_myisam5closeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v3 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = int32(0)
		v10 = F_mi_close(m, v3)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v10
		}
	}
}
func F__ZN9ha_myisam7analyzeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int64
	_ = v28
	var v32 int32
	_ = v32
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(101632))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			return int32(-4)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v21 = int32(0)
			base.MemoryFill(m, v11, v21, int32(101632))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2864, 8))) = int64(1121501860592640)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2856, 8))) = int64(1044480)
			v28 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 592, 8))) = v28
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8))) = v28
			v32 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100863, 1))) = uint8(v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100852, 4))) = int32(52)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100844, 4))) = int32(335593472)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2872, 4))) = int32(16)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2840, 8))) = int64(134216704)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101624, 1))) = uint8(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100832, 4))) = int32(1024)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = int64(9223372036854775807)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(8610328)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = l1
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 344, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v53
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 168, 4)))
			if v56 == int32(0) {
				v82 = int32(8953159)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v82
				v86 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v86)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544568, 0, 4)))
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544576, 0, 4)))
				v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, l1, v92)
				mBase = m.M
				v96 = m.ExcPending
				if v96 != 0 {
					return int32(0)
				} else {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v97
					v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 200, 1))))
					if v99&int32(8) == int32(0) {
						v139 = v86
						return v139
					} else {
						v104 = F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param(m, l0, v11)
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							return int32(0)
						} else {
							if v104 != 0 {
								v139 = v104
								return v139
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v107 = F_chk_key(m, v11, v106)
								mBase = m.M
								v108 = m.ExcPending
								if v108 != 0 {
									return int32(0)
								} else {
									if v107 == int32(0) {
										v112 = v20 + int32(764)
										v113 = F___pthread_mutex_lock(m, v112)
										mBase = m.M
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v116 = F_update_state_info(m, v11, v114, int32(2))
										mBase = m.M
										v117 = m.ExcPending
										if v117 != 0 {
											return int32(0)
										} else {
											v118 = F___pthread_mutex_unlock(m, v112)
											mBase = m.M
											if v116 != 0 {
												v121 = int32(-3)
											} else {
												v121 = int32(0)
											}
											return v121
										}
									} else {
										v123 = int32(-3)
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
										v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))))
										if v126&int32(2) != 0 {
											v139 = v123
											return v139
										} else {
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
											if v129 != 0 {
												v139 = v123
												return v139
											} else {
												v131 = v126 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))) = uint8(v131)
												v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												F__mi_report_crashed(m, v133, int32(8704042), int32(1145))
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													v139 = v123
													return v139
												}
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 172, 4)))
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 184, 1))))
				if v61 == int32(0) {
					v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v60)), 0, 1))))
					if v65 == int32(0) {
						v82 = v56
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v82
						v86 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v86)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544568, 0, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544576, 0, 4)))
						v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, l1, v92)
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return int32(0)
						} else {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v97
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 200, 1))))
							if v99&int32(8) == int32(0) {
								v139 = v86
								return v139
							} else {
								v104 = F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param(m, l0, v11)
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									return int32(0)
								} else {
									if v104 != 0 {
										v139 = v104
										return v139
									} else {
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v107 = F_chk_key(m, v11, v106)
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											return int32(0)
										} else {
											if v107 == int32(0) {
												v112 = v20 + int32(764)
												v113 = F___pthread_mutex_lock(m, v112)
												mBase = m.M
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v116 = F_update_state_info(m, v11, v114, int32(2))
												mBase = m.M
												v117 = m.ExcPending
												if v117 != 0 {
													return int32(0)
												} else {
													v118 = F___pthread_mutex_unlock(m, v112)
													mBase = m.M
													if v116 != 0 {
														v121 = int32(-3)
													} else {
														v121 = int32(0)
													}
													return v121
												}
											} else {
												v123 = int32(-3)
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
												v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))))
												if v126&int32(2) != 0 {
													v139 = v123
													return v139
												} else {
													v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
													if v129 != 0 {
														v139 = v123
														return v139
													} else {
														v131 = v126 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))) = uint8(v131)
														v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
														F__mi_report_crashed(m, v133, int32(8704042), int32(1145))
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															v139 = v123
															return v139
														}
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v69 = v55 + int32(168)
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 176, 4)))
						if base.Ui32(v70) <= base.Ui32(v60) {
							v74 = F__ZN13Binary_string11realloc_rawEm(m, v69, v60+int32(1))
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return int32(0)
							} else {
								if v74 != 0 {
								} else {
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
									v77 = v76
									v79 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v60)), 0, 1))) = uint8(v79)
								}
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
								v82 = v81
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v82
								v86 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v86)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544568, 0, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544576, 0, 4)))
								v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, l1, v92)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v97
									v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 200, 1))))
									if v99&int32(8) == int32(0) {
										v139 = v86
										return v139
									} else {
										v104 = F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param(m, l0, v11)
										mBase = m.M
										v105 = m.ExcPending
										if v105 != 0 {
											return int32(0)
										} else {
											if v104 != 0 {
												v139 = v104
												return v139
											} else {
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v107 = F_chk_key(m, v11, v106)
												mBase = m.M
												v108 = m.ExcPending
												if v108 != 0 {
													return int32(0)
												} else {
													if v107 == int32(0) {
														v112 = v20 + int32(764)
														v113 = F___pthread_mutex_lock(m, v112)
														mBase = m.M
														v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
														v116 = F_update_state_info(m, v11, v114, int32(2))
														mBase = m.M
														v117 = m.ExcPending
														if v117 != 0 {
															return int32(0)
														} else {
															v118 = F___pthread_mutex_unlock(m, v112)
															mBase = m.M
															if v116 != 0 {
																v121 = int32(-3)
															} else {
																v121 = int32(0)
															}
															return v121
														}
													} else {
														v123 = int32(-3)
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
														v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
														v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))))
														if v126&int32(2) != 0 {
															v139 = v123
															return v139
														} else {
															v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
															if v129 != 0 {
																v139 = v123
																return v139
															} else {
																v131 = v126 | int32(2)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))) = uint8(v131)
																v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
																F__mi_report_crashed(m, v133, int32(8704042), int32(1145))
																mBase = m.M
																v137 = m.ExcPending
																if v137 != 0 {
																	return int32(0)
																} else {
																	v139 = v123
																	return v139
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v77 = v56
							v79 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v60)), 0, 1))) = uint8(v79)
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							v82 = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v82
							v86 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v86)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544568, 0, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544576, 0, 4)))
							v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, l1, v92)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v97
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 200, 1))))
								if v99&int32(8) == int32(0) {
									v139 = v86
									return v139
								} else {
									v104 = F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param(m, l0, v11)
									mBase = m.M
									v105 = m.ExcPending
									if v105 != 0 {
										return int32(0)
									} else {
										if v104 != 0 {
											v139 = v104
											return v139
										} else {
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v107 = F_chk_key(m, v11, v106)
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												return int32(0)
											} else {
												if v107 == int32(0) {
													v112 = v20 + int32(764)
													v113 = F___pthread_mutex_lock(m, v112)
													mBase = m.M
													v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
													v116 = F_update_state_info(m, v11, v114, int32(2))
													mBase = m.M
													v117 = m.ExcPending
													if v117 != 0 {
														return int32(0)
													} else {
														v118 = F___pthread_mutex_unlock(m, v112)
														mBase = m.M
														if v116 != 0 {
															v121 = int32(-3)
														} else {
															v121 = int32(0)
														}
														return v121
													}
												} else {
													v123 = int32(-3)
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
													v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
													v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))))
													if v126&int32(2) != 0 {
														v139 = v123
														return v139
													} else {
														v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
														if v129 != 0 {
															v139 = v123
															return v139
														} else {
															v131 = v126 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))) = uint8(v131)
															v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
															F__mi_report_crashed(m, v133, int32(8704042), int32(1145))
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																return int32(0)
															} else {
																v139 = v123
																return v139
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v69 = v55 + int32(168)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 176, 4)))
					if base.Ui32(v70) <= base.Ui32(v60) {
						v74 = F__ZN13Binary_string11realloc_rawEm(m, v69, v60+int32(1))
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							if v74 != 0 {
							} else {
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
								v77 = v76
								v79 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v60)), 0, 1))) = uint8(v79)
							}
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							v82 = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v82
							v86 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v86)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544568, 0, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544576, 0, 4)))
							v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, l1, v92)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v97
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 200, 1))))
								if v99&int32(8) == int32(0) {
									v139 = v86
									return v139
								} else {
									v104 = F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param(m, l0, v11)
									mBase = m.M
									v105 = m.ExcPending
									if v105 != 0 {
										return int32(0)
									} else {
										if v104 != 0 {
											v139 = v104
											return v139
										} else {
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
											v107 = F_chk_key(m, v11, v106)
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												return int32(0)
											} else {
												if v107 == int32(0) {
													v112 = v20 + int32(764)
													v113 = F___pthread_mutex_lock(m, v112)
													mBase = m.M
													v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
													v116 = F_update_state_info(m, v11, v114, int32(2))
													mBase = m.M
													v117 = m.ExcPending
													if v117 != 0 {
														return int32(0)
													} else {
														v118 = F___pthread_mutex_unlock(m, v112)
														mBase = m.M
														if v116 != 0 {
															v121 = int32(-3)
														} else {
															v121 = int32(0)
														}
														return v121
													}
												} else {
													v123 = int32(-3)
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
													v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
													v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))))
													if v126&int32(2) != 0 {
														v139 = v123
														return v139
													} else {
														v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
														if v129 != 0 {
															v139 = v123
															return v139
														} else {
															v131 = v126 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))) = uint8(v131)
															v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
															F__mi_report_crashed(m, v133, int32(8704042), int32(1145))
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																return int32(0)
															} else {
																v139 = v123
																return v139
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v77 = v56
						v79 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v60)), 0, 1))) = uint8(v79)
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
						v82 = v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v82
						v86 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100861, 1))) = uint8(v86)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2808, 8))) = int64(37750032)
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544568, 0, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544576, 0, 4)))
						v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, l1, v92)
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return int32(0)
						} else {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 101548, 4))) = v97
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 200, 1))))
							if v99&int32(8) == int32(0) {
								v139 = v86
								return v139
							} else {
								v104 = F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param(m, l0, v11)
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									return int32(0)
								} else {
									if v104 != 0 {
										v139 = v104
										return v139
									} else {
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v107 = F_chk_key(m, v11, v106)
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											return int32(0)
										} else {
											if v107 == int32(0) {
												v112 = v20 + int32(764)
												v113 = F___pthread_mutex_lock(m, v112)
												mBase = m.M
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v116 = F_update_state_info(m, v11, v114, int32(2))
												mBase = m.M
												v117 = m.ExcPending
												if v117 != 0 {
													return int32(0)
												} else {
													v118 = F___pthread_mutex_unlock(m, v112)
													mBase = m.M
													if v116 != 0 {
														v121 = int32(-3)
													} else {
														v121 = int32(0)
													}
													return v121
												}
											} else {
												v123 = int32(-3)
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
												v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))))
												if v126&int32(2) != 0 {
													v139 = v123
													return v139
												} else {
													v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
													if v129 != 0 {
														v139 = v123
														return v139
													} else {
														v131 = v126 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 200, 1))) = uint8(v131)
														v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
														F__mi_report_crashed(m, v133, int32(8704042), int32(1145))
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															v139 = v123
															return v139
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN9ha_myisam9extra_optE17ha_extra_functionm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v13 = F_mi_extra(m, v10, l1, v7+int32(12))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v13
	}
}
