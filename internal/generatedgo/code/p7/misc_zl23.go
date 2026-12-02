package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL23alter_table_manage_keysP5TABLEiN10Alter_info22enum_enable_or_disableE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int64
	_ = v28
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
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
	var v48 int64
	_ = v48
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v73 int32
	_ = v73
	var v78 int64
	_ = v78
	var v83 int64
	_ = v83
	var v90 int64
	_ = v90
	var v98 int64
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	switch l2 {
	case 0:
		goto L4
	case 1:
		goto L5
	case 2:
		goto L3
	default:
		v149 = v4
		goto L1
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v149
L2:
	;
	v114 = int32(0)
	if v113 == v114 {
		v149 = v114
		goto L1
	} else {
		goto L36
	}
L3:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 644, 4)))
	if v40 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L4:
	;
	if l1 != 0 {
		goto L3
	} else {
		goto L18
	}
L5:
	;
	v15 = int32(64)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 644, 4)))
	if base.Ui32(v15) <= base.Ui32(v17) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v20 = v15
	goto L8
L7:
	;
	v20 = v17
	goto L8
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v17) <= base.Ui32(int32(63)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v35 = F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb(m, v21, v33, int32(1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v28 = int64(-1)
	v33 = v28<<(uint(base.I64_extend_i32_u(v20))%64) ^ v28
	goto L9
L11:
	;
	if v17 != 0 {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	if v20&int32(63) != 0 {
		goto L10
	} else {
		goto L15
	}
L14:
	;
	v33 = int64(0)
	goto L9
L15:
	;
	v33 = int64(-1)
	goto L9
L16:
	;
	return int32(0)
L17:
	;
	v113 = v35
	goto L2
L18:
	;
	v149 = v4
	goto L1
L19:
	;
	v149 = int32(0)
	goto L1
L20:
	;
	goto L21
L21:
	;
	v44 = base.I64_extend_i32_u(v40)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 260, 4)))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 376, 8)))
	v53 = int64(0)
	v55 = v4
	v56 = v48
	goto L22
L22:
	;
	v66 = v47 + base.I32_wrap_i64(v53)*int32(120)
	v67 = v53
	goto L26
L23:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v101 = F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m, v99, v98, int32(1))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L16
	} else {
		goto L35
	}
L24:
	;
	goto L23
L25:
	;
	v90 = v56 & base.I64_rotl(int64(-2), v67)
	if v67 != v44-int64(1) {
		v53 = v67 + int64(1)
		v55 = int32(1)
		v56 = v90
		goto L22
	} else {
		goto L34
	}
L26:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v73&int32(1) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v55&int32(1) != 0 {
		v98 = v56
		goto L24
	} else {
		goto L33
	}
L28:
	;
	v78 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 688, 4))))
	if v67 != v78 {
		goto L25
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v83 = v67 + int64(1)
	if v44 != v83 {
		v66 = v66 + int32(120)
		v67 = v83
		goto L26
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	goto L27
L33:
	;
	v149 = int32(0)
	goto L1
L34:
	;
	v98 = v90
	goto L24
L35:
	;
	v113 = v101
	goto L2
L36:
	;
	if v113 == int32(131) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 2516, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 124, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 440, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32) int32)(m, v123)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L16
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 40, 4)))
	m.T0[v142].(func(*base.Module, int32, int32, int32))(m, v139, v113, int32(0))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L16
	} else {
		goto L42
	}
L40:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 344, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v126
	v134 = int32(0)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v119, v134, int32(1031), v122, v13)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L16
	} else {
		goto L41
	}
L41:
	;
	v149 = v134
	goto L1
L42:
	;
	v149 = int32(1)
	goto L1
}
func F__ZL23create_json_schema_elseP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29, v29__h uint64
	_, _ = v29, v29__h
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(56))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			v20 = int32(0)
			base.Simd_p_v128_store(m, v7, v20, v3, v3__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 52, 4))) = v20
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4))) = v7 + int32(44)
			v29, v29__h = 0x0, 0x11b92b800000000
			base.Simd_p_v128_store(m, v7, int32(32), v29, v29__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16749224)
		} else {
		}
		return v7
	}
}
func F__ZL23create_json_schema_thenP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29, v29__h uint64
	_, _ = v29, v29__h
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(56))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			v20 = int32(0)
			base.Simd_p_v128_store(m, v7, v20, v3, v3__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 52, 4))) = v20
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4))) = v7 + int32(44)
			v29, v29__h = 0x0, 0x11b92b800000000
			base.Simd_p_v128_store(m, v7, int32(32), v29, v29__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16749144)
		} else {
		}
		return v7
	}
}
func F__ZL23fts_cache_find_wildcardP11fts_query_tPK17fts_index_cache_tPK12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	v12 = m.G0
	v14 = v12 - int32(384)
	m.G0 = v14
	v17 = l3 - int32(1)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v17)), 0, 1))))
	if v19 == int32(37) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = v17
	goto L3
L2:
	;
	v22 = l3
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 368, 4))) = v22
	v25 = v14 + int32(16)
	if (v25^l2)&int32(3) != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v202 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v22)), 0, 1))) = uint8(v202)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 364, 4))) = v25
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v212 = F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E(m, v205, v14+int32(376), v14+int32(364), v202, int32(12581))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L54
	} else {
		goto L55
	}
L5:
	;
	if v192 != 0 {
		goto L50
	} else {
		goto L51
	}
L6:
	;
	v192 = int32(0)
	v194 = v185
	goto L5
L7:
	;
	v166 = v158
	v167 = v159
	v168 = v160
	goto L44
L8:
	;
	if v148 == int32(0) {
		v185 = v149
		goto L6
	} else {
		goto L43
	}
L9:
	;
	v148 = v22
	v149 = v25
	v150 = l2
	goto L8
L10:
	;
	goto L11
L11:
	;
	v34 = int32(0)
	v35 = base.B2i32(v22 != v34)
	if l2&int32(3) == v34 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v112 == int32(0) {
		v185 = v110
		goto L6
	} else {
		goto L34
	}
L13:
	;
	v109 = v22
	v110 = v25
	v111 = l2
	v112 = v35
	goto L12
L14:
	;
	goto L15
L15:
	;
	if v22 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v109 = v22
	v110 = v25
	v111 = l2
	v112 = v35
	goto L12
L17:
	;
	goto L18
L18:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v42)
	if v42 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v192 = v22
	v194 = v25
	goto L5
L20:
	;
	goto L21
L21:
	;
	v46 = int32(1)
	v47 = v14 + int32(17)
	v49 = v22 - v46
	v50 = int32(0)
	v53 = l2 + v46
	if v53&int32(3) == v50 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v109 = v49
	v110 = v47
	v111 = v53
	v112 = base.B2i32(v49 != v50)
	goto L12
L23:
	;
	if v49 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v60)
	if v60 == int32(0) {
		v192 = v49
		v194 = v47
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v64 = int32(2)
	v65 = v14 + int32(18)
	v67 = v22 - v64
	v68 = int32(0)
	v71 = l2 + v64
	if v71&int32(3) == v68 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v109 = v67
	v110 = v65
	v111 = v71
	v112 = base.B2i32(v67 != v68)
	goto L12
L27:
	;
	if v67 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v78)
	if v78 == int32(0) {
		v192 = v67
		v194 = v65
		goto L5
	} else {
		goto L29
	}
L29:
	;
	v82 = int32(3)
	v83 = v14 + int32(19)
	v85 = v22 - v82
	v86 = int32(0)
	v89 = l2 + v82
	if v89&v82 == v86 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v109 = v85
	v110 = v83
	v111 = v89
	v112 = base.B2i32(v85 != v86)
	goto L12
L31:
	;
	if v85 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))) = uint8(v96)
	if v96 == int32(0) {
		v192 = v85
		v194 = v83
		goto L5
	} else {
		goto L33
	}
L33:
	;
	v100 = int32(4)
	v105 = v22 - v100
	v109 = v105
	v110 = v14 + int32(20)
	v111 = l2 + v100
	v112 = base.B2i32(v105 != int32(0))
	goto L12
L34:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	if v116 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v192 = v109
	v194 = v110
	goto L5
L36:
	;
	goto L37
L37:
	;
	if base.Ui32(v109) < base.Ui32(int32(4)) {
		v148 = v109
		v149 = v110
		v150 = v111
		goto L8
	} else {
		goto L38
	}
L38:
	;
	v123 = v109
	v124 = v110
	v125 = v111
	goto L39
L39:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v133 = int32(-2139062144)
	if (int32(16843008)-v130|v130)&v133 != v133 {
		v158 = v123
		v159 = v124
		v160 = v125
		goto L7
	} else {
		goto L41
	}
L40:
	;
	v148 = v143
	v149 = v139
	v150 = v141
	goto L8
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v130
	v138 = int32(4)
	v139 = v124 + v138
	v141 = v125 + v138
	v143 = v123 - v138
	if base.Ui32(int32(3)) < base.Ui32(v143) {
		v123 = v143
		v124 = v139
		v125 = v141
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v158 = v148
	v159 = v149
	v160 = v150
	goto L7
L44:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v172)
	if v172 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v185 = v177
	goto L6
L46:
	;
	v192 = v166
	v194 = v167
	goto L5
L47:
	;
	goto L48
L48:
	;
	v176 = int32(1)
	v177 = v167 + v176
	v181 = v166 - v176
	if v181 != 0 {
		v166 = v181
		v167 = v177
		v168 = v168 + v176
		goto L44
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	base.MemoryFill(m, v194, int32(0), v192)
	goto L52
L51:
	;
	goto L52
L52:
	;
	goto L4
L53:
	;
	m.G0 = v14 + int32(384)
	return
L54:
	;
	return
L55:
	;
	if v212 != 0 {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 376, 4)))
	v218 = v214
	v222 = int32(0)
	goto L57
L57:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v231 = F__Z28innobase_fts_text_cmp_prefixPKvS0_S0_(m, v226, v14+int32(364), v218+int32(16))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L54
	} else {
		goto L60
	}
L59:
	;
	v377 = v374
	v378 = v366
	v382 = v370
	goto L92
L60:
	;
	if v231 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 28, 4)))
	if v235 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L62:
	;
	goto L63
L63:
	;
	v366 = v218
	v370 = v222
	v374 = int32(2)
	goto L59
L64:
	;
	v366 = v354
	v370 = v294
	v374 = int32(1)
	goto L59
L65:
	;
	v366 = v218
	v370 = v222
	v374 = int32(0)
	goto L59
L66:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823254), int32(8704731), int32(1048))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L54
	} else {
		goto L91
	}
L67:
	;
	if v222 != 0 {
		goto L65
	} else {
		goto L77
	}
L68:
	;
	v239 = v235 + int32(8)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	if v240 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v249 = int32(0)
	goto L70
L70:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v262 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v257, v14+int32(8), v14+int32(364))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L54
	} else {
		goto L72
	}
L71:
	;
	goto L67
L72:
	;
	if v262 != 0 {
		goto L66
	} else {
		goto L73
	}
L73:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v270 = v256 + v255*v249
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 16, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 24, 4)))
	v274 = F__ZL24fts_query_filter_doc_idsP11fts_query_tPK12fts_string_tP15fts_word_freq_tPK10fts_node_tPvmm(m, l0, v14+int32(364), v266+int32(16), v270, v271, v272, int32(1))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L54
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v274
	if v274 != 0 {
		goto L53
	} else {
		goto L75
	}
L75:
	;
	v278 = v249 + int32(1)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	if base.Ui32(v278) < base.Ui32(v279) {
		v249 = v278
		goto L70
	} else {
		goto L76
	}
L76:
	;
	goto L71
L77:
	;
	v294 = int32(0)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v218 == v294 {
		v354 = v294
		goto L78
	} else {
		goto L79
	}
L78:
	;
	goto L64
L79:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	if v299 == v300 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v354 = v334
	goto L78
L81:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 4)))
	v306 = v218
	goto L84
L82:
	;
	goto L83
L83:
	;
	v324 = v299
	goto L88
L84:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 12, 4)))
	if v302 == v315 {
		v354 = int32(0)
		goto L78
	} else {
		goto L86
	}
L85:
	;
	v334 = v315
	goto L80
L86:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4)))
	if v306 == v317 {
		v306 = v315
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 8, 4)))
	if v330 != v300 {
		v324 = v330
		goto L88
	} else {
		goto L90
	}
L89:
	;
	v334 = v324
	goto L80
L90:
	;
	goto L89
L91:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L92:
	;
	switch v377 {
	case 0:
		goto L96
	case 1:
		goto L95
	default:
		goto L94
	}
L94:
	;
	if v382 != 0 {
		goto L53
	} else {
		goto L115
	}
L95:
	;
	if v378 != 0 {
		v218 = v378
		v222 = v382
		goto L57
	} else {
		goto L114
	}
L96:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v378 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v377 = int32(1)
	v378 = v420
	v382 = int32(1)
	goto L92
L98:
	;
	v420 = int32(0)
	goto L97
L99:
	;
	goto L100
L100:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	if v393 == v394 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v420 = v412
	goto L97
L102:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 4, 4)))
	v398 = v378
	goto L105
L103:
	;
	goto L104
L104:
	;
	v408 = v393
	goto L111
L105:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 12, 4)))
	if v396 == v401 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v412 = v401
	goto L101
L107:
	;
	v420 = int32(0)
	goto L97
L108:
	;
	goto L109
L109:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 8, 4)))
	if v398 == v404 {
		v398 = v401
		goto L105
	} else {
		goto L110
	}
L110:
	;
	goto L106
L111:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 4, 4)))
	if v410 != v394 {
		v408 = v410
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v412 = v408
	goto L101
L113:
	;
	goto L112
L114:
	;
	v377 = int32(2)
	goto L92
L115:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 376, 4)))
	v377 = int32(0)
	v378 = v423
	goto L92
}
func F__ZL23fts_query_add_word_freqP11fts_query_tPK12fts_string_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v17 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v14, v12+int32(40), l1)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return
	} else {
		if v17 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = int64(0)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(24))), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(36))), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v33 = v29&int32(-8) + int32(8)
			v34 = v28 + v33
			if base.Ui32(v25) < base.Ui32(v34) {
				v38 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v21, v29+int32(1))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(36))), 0, 4)))
					v44 = v38
					v45 = v42
					v46 = v42 + v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(36))), 0, 4))) = v46
					v50 = v44 + v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v52 != 0 {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						base.MemoryCopy(m, v50, v53, v52)
					} else {
					}
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
					v58 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v55)), 0, 1))) = uint8(v58)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = int64(0)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v62
					v66 = F__Z10rbt_createmPFiPKvS0_E(m, int32(16), int32(12409))
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v66
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
						v74 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v69, v12+int32(40), v12+int32(8))
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return
						} else {
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v76 + v77 + int32(120)
							m.G0 = v12 + int32(48)
							return
						}
					}
				}
			} else {
				v44 = v22
				v45 = v28
				v46 = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(36))), 0, 4))) = v46
				v50 = v44 + v45
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v50
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				if v52 != 0 {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					base.MemoryCopy(m, v50, v53, v52)
				} else {
				}
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
				v58 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v55)), 0, 1))) = uint8(v58)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = int64(0)
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v62
				v66 = F__Z10rbt_createmPFiPKvS0_E(m, int32(16), int32(12409))
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v66
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
					v74 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v69, v12+int32(40), v12+int32(8))
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v76 + v77 + int32(120)
						m.G0 = v12 + int32(48)
						return
					}
				}
			}
		} else {
			m.G0 = v12 + int32(48)
			return
		}
	}
}
func F__ZL23notify_tabledef_changedP10TABLE_LIST(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	v5 = m.G0
	v7 = v5 - int32(1040)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 812, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
		if v17 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
			v21 = v7 + int32(528)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v7 + int32(16)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v29 = F__Z21tablename_to_filenamePKcPcm(m, v26, v21)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v29
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				v35 = F__Z21tablename_to_filenamePKcPcm(m, v32, v7+int32(16))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v35
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 844, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 160, 4)))
					v46 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v19, v7+int32(8), v7, v41, v40+int32(236), v44)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						if v46 != 0 {
							v49 = int32(0)
							F_my_error(m, int32(190), v49, v49)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v58 = base.B2i32(v46 != int32(0))
								m.G0 = v7 + int32(1040)
								return v58
							}
						} else {
							v58 = base.B2i32(v46 != int32(0))
							m.G0 = v7 + int32(1040)
							return v58
						}
					}
				}
			}
		} else {
			v58 = int32(0)
			m.G0 = v7 + int32(1040)
			return v58
		}
	}
}
func F__ZL23row_sel_build_prev_versP8ReadViewP12dict_index_tPhPPtPP16mem_block_info_tS8_PS3_P5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v99 = F__Z34row_vers_build_for_consistent_readPKhP5mtr_tP12dict_index_tPPtP8ReadViewPP16mem_block_info_tSA_PPhPP8dtuple_t(m, l2, l7, l1, l3, l0, l4, v97, l6, int32(0))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L12
	} else {
		goto L23
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(40))), 0, 4)))
	v18 = v13 + v17
	if base.Ui32(v14) <= base.Ui32(v18) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v71 = int32(0)
	v74 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v71, int32(512), v71)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L12
	} else {
		goto L19
	}
L5:
	;
	v62 = v18 - v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(36))), 0, 4))) = v62
	if v56 == v13 {
		goto L1
	} else {
		goto L16
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(36))), 0, 4)))
	if base.Ui32(v18) <= base.Ui32(v14+v22) {
		v56 = v14
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v33 = v14
	goto L10
L9:
	;
	goto L8
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v13, v33)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v56 = v37
	goto L5
L12:
	;
	return int32(0)
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(36))), 0, 4)))
	if base.Ui32(v18) < base.Ui32(v37) {
		v33 = v37
		goto L10
	} else {
		goto L14
	}
L14:
	;
	if base.Ui32(v37+v44) < base.Ui32(v18) {
		v33 = v37
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(40))), 0, 4)))
	if v62 != v67 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v13, v56)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	goto L1
L19:
	;
	if v74 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v74
	goto L22
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v74
	goto L1
L23:
	;
	return v99
}
func F__ZL23store_freed_or_init_rec9page_id_tb(m *base.Module, l0 int64, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v15 = int64(base.Ui64(l0) >> (uint(int64(32)) % 64))
	v16 = base.I32_wrap_i64(v15)
	v17 = base.I32_wrap_i64(l0)
	if v15 != int64(0) {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
		if base.Ui32(v16) <= base.Ui32(v21-int32(1)) {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616620, 0, 4)))
			if v59 == int32(0) {
				m.G0 = v12 + int32(32)
				return
			} else {
				v65 = v59
				v66 = int32(27616620)
				for {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
					v73 = base.B2i32(base.Ui32(v72) < base.Ui32(v16))
					if base.Ui32(v72) < base.Ui32(v16) {
						v74 = v66
					} else {
						v74 = v65
					}
					if base.Ui32(v72) < base.Ui32(v16) {
						v77 = int32(4)
					} else {
						v77 = int32(0)
					}
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v77)), 0, 4)))
					if v79 != 0 {
						v65 = v79
						v66 = v74
						continue
					} else {
						break
					}
					break
				}
				if v74 == int32(27616620) {
					m.G0 = v12 + int32(32)
					return
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
					if v82 != v16 {
						m.G0 = v12 + int32(32)
						return
					} else {
						v85 = v74 + int32(68)
						if l1 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v17
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v17
							v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v88
							F__ZN9range_set9add_rangeE7range_t(m, v85, v12+int32(16))
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v206 = m.ExcPending
								if v206 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v12 + int32(32)
								return
							}
						} else {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4)))
							if v94 == int32(0) {
								m.G0 = v12 + int32(32)
								return
							} else {
								v98 = v74 + int32(72)
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
								if v99 == int32(0) {
									v162 = v98
									v171 = v162
									for {
										v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
										v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
										if v171 == v179 {
											v171 = v178
											continue
										} else {
											break
										}
										break
									}
									v183 = v178
								} else {
									v104 = v98
									v105 = v99
									for {
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
										v112 = base.B2i32(base.Ui32(v111) < base.Ui32(v17))
										if base.Ui32(v111) < base.Ui32(v17) {
											v113 = v104
										} else {
											v113 = v105
										}
										if base.Ui32(v111) < base.Ui32(v17) {
											v116 = int32(4)
										} else {
											v116 = int32(0)
										}
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v116)), 0, 4)))
										if v118 != 0 {
											v104 = v113
											v105 = v118
											continue
										} else {
											break
										}
										break
									}
									if v98 == v113 {
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
										if v120 == int32(0) {
											v162 = v113
											v171 = v162
											for {
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
												v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
												if v171 == v179 {
													v171 = v178
													continue
												} else {
													break
												}
												break
											}
											v183 = v178
										} else {
											v126 = v120
											for {
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
												if v132 != 0 {
													v126 = v132
													continue
												} else {
													break
												}
												break
											}
											v183 = v126
										}
									} else {
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 4)))
										if base.Ui32(v133) <= base.Ui32(v17) {
											v183 = v113
										} else {
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
											if v113 == v135 {
												v183 = v113
											} else {
												v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
												if v137 != 0 {
													v141 = v137
													for {
														v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
														if v147 != 0 {
															v141 = v147
															continue
														} else {
															break
														}
														break
													}
													v183 = v141
												} else {
													v150 = v113
													for {
														v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 4)))
														v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
														if v150 == v158 {
															v150 = v157
															continue
														} else {
															break
														}
														break
													}
													v183 = v157
												}
											}
										}
									}
								}
								F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj(m, v85, v183, v17)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v206 = m.ExcPending
									if v206 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v12 + int32(32)
									return
								}
							}
						}
					}
				}
			}
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
			if base.Ui32(v26+v21) <= base.Ui32(v16) {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616620, 0, 4)))
				if v59 == int32(0) {
					m.G0 = v12 + int32(32)
					return
				} else {
					v65 = v59
					v66 = int32(27616620)
					for {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
						v73 = base.B2i32(base.Ui32(v72) < base.Ui32(v16))
						if base.Ui32(v72) < base.Ui32(v16) {
							v74 = v66
						} else {
							v74 = v65
						}
						if base.Ui32(v72) < base.Ui32(v16) {
							v77 = int32(4)
						} else {
							v77 = int32(0)
						}
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v77)), 0, 4)))
						if v79 != 0 {
							v65 = v79
							v66 = v74
							continue
						} else {
							break
						}
						break
					}
					if v74 == int32(27616620) {
						m.G0 = v12 + int32(32)
						return
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
						if v82 != v16 {
							m.G0 = v12 + int32(32)
							return
						} else {
							v85 = v74 + int32(68)
							if l1 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v17
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v17
								v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v88
								F__ZN9range_set9add_rangeE7range_t(m, v85, v12+int32(16))
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v206 = m.ExcPending
									if v206 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v12 + int32(32)
									return
								}
							} else {
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 4)))
								if v94 == int32(0) {
									m.G0 = v12 + int32(32)
									return
								} else {
									v98 = v74 + int32(72)
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 72, 4)))
									if v99 == int32(0) {
										v162 = v98
										v171 = v162
										for {
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
											v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
											if v171 == v179 {
												v171 = v178
												continue
											} else {
												break
											}
											break
										}
										v183 = v178
									} else {
										v104 = v98
										v105 = v99
										for {
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
											v112 = base.B2i32(base.Ui32(v111) < base.Ui32(v17))
											if base.Ui32(v111) < base.Ui32(v17) {
												v113 = v104
											} else {
												v113 = v105
											}
											if base.Ui32(v111) < base.Ui32(v17) {
												v116 = int32(4)
											} else {
												v116 = int32(0)
											}
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v116)), 0, 4)))
											if v118 != 0 {
												v104 = v113
												v105 = v118
												continue
											} else {
												break
											}
											break
										}
										if v98 == v113 {
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
											if v120 == int32(0) {
												v162 = v113
												v171 = v162
												for {
													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
													v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
													if v171 == v179 {
														v171 = v178
														continue
													} else {
														break
													}
													break
												}
												v183 = v178
											} else {
												v126 = v120
												for {
													v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
													if v132 != 0 {
														v126 = v132
														continue
													} else {
														break
													}
													break
												}
												v183 = v126
											}
										} else {
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 4)))
											if base.Ui32(v133) <= base.Ui32(v17) {
												v183 = v113
											} else {
												v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
												if v113 == v135 {
													v183 = v113
												} else {
													v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
													if v137 != 0 {
														v141 = v137
														for {
															v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
															if v147 != 0 {
																v141 = v147
																continue
															} else {
																break
															}
															break
														}
														v183 = v141
													} else {
														v150 = v113
														for {
															v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 4)))
															v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
															if v150 == v158 {
																v150 = v157
																continue
															} else {
																break
															}
															break
														}
														v183 = v157
													}
												}
											}
										}
									}
									F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj(m, v85, v183, v17)
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v206 = m.ExcPending
										if v206 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v12 + int32(32)
										return
									}
								}
							}
						}
					}
				}
			} else {
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742801, 0, 1))))
				if v31 == int32(0) {
					m.G0 = v12 + int32(32)
					return
				} else {
					v34 = F__Z13fil_space_getj(m, v16)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						if l1 == int32(0) {
							F__ZN11fil_space_t9free_pageILb0EEEvj(m, v34, v17)
							mBase = m.M
							v208 = m.ExcPending
							if v208 != 0 {
								return
							} else {
								m.G0 = v12 + int32(32)
								return
							}
						} else {
							v39 = v34 + int32(140)
							F__ZNSt3__25mutex4lockEv(m, v39)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v17
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v17
								v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v44
								F__ZN9range_set9add_rangeE7range_t(m, v34+int32(164), v12+int32(8))
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									F__ZNSt3__25mutex6unlockEv(m, v39)
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										return
									} else {
										m.G0 = v12 + int32(32)
										return
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742801, 0, 1))))
		if v31 == int32(0) {
			m.G0 = v12 + int32(32)
			return
		} else {
			v34 = F__Z13fil_space_getj(m, v16)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				if l1 == int32(0) {
					F__ZN11fil_space_t9free_pageILb0EEEvj(m, v34, v17)
					mBase = m.M
					v208 = m.ExcPending
					if v208 != 0 {
						return
					} else {
						m.G0 = v12 + int32(32)
						return
					}
				} else {
					v39 = v34 + int32(140)
					F__ZNSt3__25mutex4lockEv(m, v39)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v17
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v17
						v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v44
						F__ZN9range_set9add_rangeE7range_t(m, v34+int32(164), v12+int32(8))
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F__ZNSt3__25mutex6unlockEv(m, v39)
							mBase = m.M
							v210 = m.ExcPending
							if v210 != 0 {
								return
							} else {
								m.G0 = v12 + int32(32)
								return
							}
						}
					}
				}
			}
		}
	}
}
