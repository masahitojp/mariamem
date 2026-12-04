package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__mi_calc_total_blob_length(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 312, 4)))
	if v8 == v3 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		v16 = v15
		v20 = v3
		v21 = v8 * int32(12)
		for {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v23 = l1 + v22
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
			switch v27 - int32(1) {
			case 0:
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
				v40 = v30
			case 1:
				v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
				v40 = v31
			case 2:
				v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(2))), 0, 1))))
				v40 = v32 | v35<<(uint(int32(16))%32)
			case 3:
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v40 = v39
			default:
				v40 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 0, 4))) = v40
			v44 = int32(12)
			v46 = v40 + v20
			v48 = v21 - v44
			if v48 != 0 {
				v16 = v16 + v44
				v20 = v46
				v21 = v48
				continue
			} else {
				break
			}
			break
		}
		return v46
	}
}
func F__mi_ck_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 420, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	v14 = F__mi_ck_real_delete(m, l0, v6+l1*int32(68), l2, l3, v10+l1<<(uint(int32(3))%32))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		return v14
	}
}
func F__mi_cmp_dynamic_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int64
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int64
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int64
	_ = v240
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int64
	_ = v252
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v351 int32
	_ = v351
	v11 = m.G0
	v13 = v11 - int32(8272)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	if v15&int32(16) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(8272)
	return v351
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v18 & int32(-2305)
	v26 = F_my_b_flush_io_cache(m, l0+int32(376), int32(1))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v31 = v15
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v31&int32(4) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	return int32(0)
L6:
	;
	if v26 != 0 {
		v351 = int32(-1)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	v31 = v30
	goto L4
L8:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v332 != v327 {
		goto L90
	} else {
		goto L91
	}
L9:
	;
	v317 = m.G1
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+int32(368))), 0, 4)))
	goto L89
L10:
	;
	v309 = int32(0)
	v312 = v34
	goto L9
L11:
	;
	goto L12
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 312, 4)))
	if v41 == int32(0) {
		v95 = v34
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v100 = int32(0)
	v101 = F__mi_rec_pack(m, l0, v95, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4))) = v100
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 8))) = v104
	if v101 == v100 {
		v309 = v100
		v312 = v95
		goto L9
	} else {
		goto L25
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 272, 4)))
	v50 = v46
	v54 = v41 * int32(12)
	v57 = int32(0)
	goto L15
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v59 = l1 + v58
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(4))), 0, 4)))
	switch v63 - int32(1) {
	case 0:
		goto L21
	case 1:
		goto L20
	case 2:
		goto L19
	case 3:
		goto L18
	default:
		v76 = int32(0)
		goto L17
	}
L16:
	;
	v87 = F_my_malloc(m, v47+v82, int32(0))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L5
	} else {
		goto L23
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(8))), 0, 4))) = v76
	v80 = int32(12)
	v82 = v76 + v57
	v84 = v54 - v80
	if v84 != 0 {
		v50 = v50 + v80
		v54 = v84
		v57 = v82
		goto L15
	} else {
		goto L22
	}
L18:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v76 = v75
	goto L17
L19:
	;
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(2))), 0, 1))))
	v76 = v68 | v71<<(uint(int32(16))%32)
	goto L17
L20:
	;
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))))
	v76 = v67
	goto L17
L21:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	v76 = v66
	goto L17
L22:
	;
	goto L16
L23:
	;
	if v87 != 0 {
		v95 = v87
		goto L13
	} else {
		goto L24
	}
L24:
	;
	v351 = int32(-1)
	goto L1
L25:
	;
	v110 = v101
	v111 = int32(1)
	v117 = v95
	goto L26
L26:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 8)))
	v123 = F__mi_get_block_info(m, v13+int32(8), v121, v122)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L5
	} else {
		goto L28
	}
L27:
	;
	v309 = v305
	v312 = v95
	goto L9
L28:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v123) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if v123&int32(20) == int32(0) {
		v327 = v95
		goto L8
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	if v111&int32(1) != 0 {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v309 = int32(123)
	v312 = v95
	goto L9
L33:
	;
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 8)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	if base.Ui32(v141) < base.Ui32(int32(8193)) {
		goto L43
	} else {
		goto L44
	}
L34:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	v141 = v140
	goto L33
L35:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	if v110 == v134 {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	if base.Ui32(v137) <= base.Ui32(v110) {
		v141 = v137
		goto L33
	} else {
		goto L39
	}
L38:
	;
	v309 = int32(123)
	v312 = v95
	goto L9
L39:
	;
	v309 = int32(127)
	v312 = v95
	goto L9
L40:
	;
	v275 = int32(0)
	if v248 == v275 {
		v299 = v275
		goto L77
	} else {
		goto L78
	}
L41:
	;
	v309 = int32(123)
	v312 = v95
	goto L9
L42:
	;
	v258 = F_my_pread(m, v143, v13+int32(80), v248, v252, int32(4))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L5
	} else {
		goto L74
	}
L43:
	;
	v247 = v117
	v248 = v141
	v252 = v142
	goto L42
L44:
	;
	goto L45
L45:
	;
	v152 = int32(8192) - base.I32_wrap_i64(v142)&int32(4095)
	v154 = F_my_pread(m, v143, v13+int32(80), v152, v142, int32(4))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L5
	} else {
		goto L46
	}
L46:
	;
	if v154 != 0 {
		goto L41
	} else {
		goto L47
	}
L47:
	;
	v158 = int32(0)
	if v152 == v158 {
		v182 = v158
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v182 != 0 {
		goto L41
	} else {
		goto L57
	}
L49:
	;
	goto L48
L50:
	;
	v163 = v117
	v164 = v13 + int32(80)
	v165 = v152
	goto L51
L51:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	if v169 == v170 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v182 = v169 - v170
	goto L49
L53:
	;
	v172 = int32(1)
	v177 = v165 - v172
	if v177 != 0 {
		v163 = v163 + v172
		v164 = v164 + v172
		v165 = v177
		goto L51
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	goto L52
L56:
	;
	v182 = v158
	goto L49
L57:
	;
	v185 = v152 + v117
	v187 = v142 + base.I64_extend_i32_u(v152)
	v188 = v141 - v152
	if base.Ui32(v188) < base.Ui32(int32(8193)) {
		v247 = v185
		v248 = v188
		v252 = v187
		goto L42
	} else {
		goto L58
	}
L58:
	;
	v193 = v185
	v194 = v188
	v198 = v187
	goto L59
L59:
	;
	v205 = F_my_pread(m, v143, v13+int32(80), int32(8192), v198, int32(4))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L5
	} else {
		goto L61
	}
L60:
	;
	v247 = v238
	v248 = v242
	v252 = v240
	goto L42
L61:
	;
	if v205 != 0 {
		goto L41
	} else {
		goto L62
	}
L62:
	;
	goto L65
L63:
	;
	if v234 != 0 {
		goto L41
	} else {
		goto L72
	}
L64:
	;
	goto L63
L65:
	;
	v215 = v193
	v216 = v13 + int32(80)
	v217 = int32(8192)
	goto L66
L66:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))))
	if v221 == v222 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v234 = v221 - v222
	goto L64
L68:
	;
	v224 = int32(1)
	v229 = v217 - v224
	if v229 != 0 {
		v215 = v215 + v224
		v216 = v216 + v224
		v217 = v229
		goto L66
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	goto L67
L71:
	;
	v234 = int32(0)
	goto L64
L72:
	;
	v237 = int32(-8192)
	v238 = v193 - v237
	v240 = v198 - int64(-8192)
	v242 = v194 + v237
	if base.Ui32(int32(8192)) < base.Ui32(v242) {
		v193 = v238
		v194 = v242
		v198 = v240
		goto L59
	} else {
		goto L73
	}
L73:
	;
	goto L60
L74:
	;
	if v258 == int32(0) {
		goto L40
	} else {
		goto L75
	}
L75:
	;
	goto L41
L76:
	;
	if v299 != 0 {
		goto L85
	} else {
		goto L86
	}
L77:
	;
	goto L76
L78:
	;
	v280 = v247
	v281 = v13 + int32(80)
	v282 = v248
	goto L79
L79:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 1))))
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))))
	if v286 == v287 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v299 = v286 - v287
	goto L77
L81:
	;
	v289 = int32(1)
	v294 = v282 - v289
	if v294 != 0 {
		v280 = v280 + v289
		v281 = v281 + v289
		v282 = v294
		goto L79
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	goto L80
L84:
	;
	v299 = v275
	goto L77
L85:
	;
	v309 = int32(123)
	v312 = v95
	goto L9
L86:
	;
	goto L87
L87:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	v305 = int32(0)
	v306 = v110 - v141
	if v306 != 0 {
		v110 = v306
		v111 = v305
		v117 = v117 + v303
		goto L26
	} else {
		goto L88
	}
L88:
	;
	goto L27
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = v309
	v327 = v312
	goto L8
L90:
	;
	F_my_free(m, v327)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L5
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v336 = m.G1
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336+int32(368))), 0, 4)))
	goto L94
L93:
	;
	goto L92
L94:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v351 = v340
	goto L1
}
func F__mi_get_last_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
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
	var v81 int32
	_ = v81
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v14 < v7 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 300, 4)))
	v19 = v18
	goto L3
L2:
	;
	v19 = v7
	goto L3
L3:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v20&int32(40) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v12 + int32(16)
	return v81
L5:
	;
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v25
	v28 = l4 - v25 - v19
	if base.Ui32(v28) <= base.Ui32(l2) {
		v81 = v28
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v35 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v35)
	v39 = l2 + v19 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v39
	if base.Ui32(l4) <= base.Ui32(v39) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v31 = v19 + v30
	if v31 == int32(0) {
		v81 = v28
		goto L4
	} else {
		goto L9
	}
L9:
	;
	base.MemoryCopy(m, l3, v28, v31)
	v81 = v28
	goto L4
L10:
	;
	v81 = v39
	goto L4
L11:
	;
	goto L12
L12:
	;
	v44 = v39
	goto L13
L13:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v19, v12+int32(12), l3)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 464, 4)))
	F_mi_report_error(m, int32(126), v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L16
	} else {
		goto L20
	}
L15:
	;
	goto L14
L16:
	;
	return int32(0)
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v54
	if v54 == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if base.Ui32(v61) < base.Ui32(l4) {
		v44 = v61
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v81 = v44
	goto L4
L20:
	;
	v68 = m.G1
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(368))), 0, 4)))
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(126)
	v81 = int32(0)
	goto L4
}
func F__mi_keylength(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v7&int32(40) == int32(0) {
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))))
		return v12
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 1))))
		if v15 == int32(0) {
			v70 = v14
			v71 = l1
		} else {
			v20 = v14
			v21 = l1
			for {
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(14))), 0, 2))))
				if v26&int32(16) == int32(0) {
					v36 = v21
					if v26&int32(41) != 0 {
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
						if v40 != int32(255) {
							v50 = v40
							v51 = int32(1)
						} else {
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
							v50 = v44 | v45<<(uint(int32(8))%32)
							v51 = int32(3)
						}
						v62 = v36 + v51 + v50
					} else {
						v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(16))), 0, 2))))
						v62 = v36 + v56
					}
				} else {
					v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
					v33 = v21 + int32(1)
					if v31 == int32(0) {
						v62 = v33
					} else {
						v36 = v33
						if v26&int32(41) != 0 {
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
							if v40 != int32(255) {
								v50 = v40
								v51 = int32(1)
							} else {
								v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
								v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
								v50 = v44 | v45<<(uint(int32(8))%32)
								v51 = int32(3)
							}
							v62 = v36 + v51 + v50
						} else {
							v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(16))), 0, 2))))
							v62 = v36 + v56
						}
					}
				}
				v64 = v20 + int32(24)
				v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(44))), 0, 1))))
				if v67 != 0 {
					v20 = v64
					v21 = v62
					continue
				} else {
					break
				}
				break
			}
			v70 = v64
			v71 = v62
		}
		v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 2))))
		return v74 + (v71 - l1)
	}
}
func F__mi_prefix_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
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
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v471 int32
	_ = v471
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v594 int32
	_ = v594
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v654 int32
	_ = v654
	var v689 int32
	_ = v689
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v744 int32
	_ = v744
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v780 int32
	_ = v780
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v858 int32
	_ = v858
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v883 int32
	_ = v883
	var v887 int32
	_ = v887
	var v891 int32
	_ = v891
	var v899 int32
	_ = v899
	var v906 int32
	_ = v906
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v930 int32
	_ = v930
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	v10 = int32(0)
	v38 = m.G0
	v40 = v38 - int32(1232)
	m.G0 = v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 52, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 18, 1))) = uint8(v10)
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 14, 2))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v55 = v48 + (l2 + v49<<(uint(int32(8))%32)&int32(32512))
	if v49 < v10 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 300, 4)))
	v60 = v59
	goto L3
L2:
	;
	v60 = v10
	goto L3
L3:
	;
	v63 = l2 + v60 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v63
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v65 != int32(255) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v75 = v65
	v76 = int32(1)
	goto L6
L5:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v75 = v69 | v70<<(uint(int32(8))%32)
	v76 = int32(3)
	goto L6
L6:
	;
	v78 = v47 & int32(128)
	if base.Ui32(v55) <= base.Ui32(v63) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	m.G0 = v976 + int32(1232)
	return v975
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 1))) = uint8(base.B2i32(v930 == v55))
	v975 = v936
	v976 = v937
	goto L7
L9:
	;
	if v78 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v88 = v76 + v75
	v89 = l4 - v88
	if v89 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v82 = int32(1)
	goto L14
L13:
	;
	v82 = int32(-1)
	goto L14
L14:
	;
	v930 = v63
	v936 = v82
	v937 = v40
	goto L8
L15:
	;
	v92 = l4 - v76
	goto L17
L16:
	;
	v92 = v75
	goto L17
L17:
	;
	if l5&int32(264) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v101 = int32(-1)
	goto L20
L19:
	;
	v101 = int32(1)
	goto L20
L20:
	;
	v104 = v76 + l3
	v116 = v47
	v117 = v63
	v119 = int32(0)
	v120 = int32(-1)
	v122 = v10
	v123 = v10
	v126 = v10
	v130 = v10
	v139 = v10
	goto L23
L21:
	;
	if v883 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L22:
	;
	if v78 != 0 {
		goto L138
	} else {
		goto L139
	}
L23:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	v145 = base.I32_extend8_s(v144)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16, 2))))
	if base.Ui32(int32(127)) <= base.Ui32(v147) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v839 = v797
	v842 = v800
	v846 = v350
	v850 = v182
	v858 = v824
	goto L22
L25:
	;
	if int32(0) <= v145 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 1, 1))))
	v162 = v117 + int32(2)
	v163 = v152 | v144<<(uint(int32(8))%32)&int32(32512)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v162 = v117 + int32(1)
	v163 = v145 & int32(127)
	goto L25
L29:
	;
	v185 = v184 + v183
	v187 = base.B2i32(base.Ui32(int32(254)) < base.Ui32(v185))
	if base.Ui32(int32(255)) <= base.Ui32(v185) {
		goto L39
	} else {
		goto L40
	}
L30:
	;
	v182 = v162
	v183 = v163
	v184 = int32(0)
	goto L29
L31:
	;
	goto L32
L32:
	;
	if v163 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v182 = v162
	v183 = int32(0)
	v184 = v122
	goto L29
L34:
	;
	goto L35
L35:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	if v170 != int32(255) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v182 = v162 + int32(1)
	v183 = v170
	v184 = v163
	goto L29
L37:
	;
	goto L38
L38:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2, 1))))
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 1, 1))))
	v182 = v162 + int32(3)
	v183 = v175 | v176<<(uint(int32(8))%32)
	v184 = v163
	goto L29
L39:
	;
	v190 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 1))) = uint8(v190)
	v193 = int32(base.Ui32(v185) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 17, 1))) = uint8(v193)
	goto L41
L40:
	;
	goto L41
L41:
	;
	if base.Ui32(int32(254)) < base.Ui32(v185) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v197 = int32(3)
	goto L44
L43:
	;
	v197 = int32(1)
	goto L44
L44:
	;
	if base.Ui32(int32(254)) < base.Ui32(v185) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v200 = v40 + int32(16)
	goto L47
L46:
	;
	v200 = v40 + int32(16) | int32(2)
	goto L47
L47:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 18, 1))) = uint8(v185)
	if base.Ui32(v184) <= base.Ui32(v119) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v210 = v182 + v183
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 44, 1))))
	if v211 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v203 = v184 - v119
	if v203 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	base.MemoryCopy(m, v197+v200+v119, v116, v203)
	goto L48
L51:
	;
	v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 40, 2))))
	v333 = v298 + v332
	v334 = v333 + v60
	if base.Ui32(v55) < base.Ui32(v334) {
		goto L69
	} else {
		goto L70
	}
L52:
	;
	v298 = v210
	v305 = v146
	goto L51
L53:
	;
	goto L54
L54:
	;
	v216 = v146
	v217 = v210
	goto L55
L55:
	;
	v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(38))), 0, 2))))
	if v253&int32(16) == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v298 = v289
	v305 = v293
	goto L51
L57:
	;
	v293 = v216 + int32(24)
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(68))), 0, 1))))
	if v294 != 0 {
		v216 = v293
		v217 = v289
		goto L55
	} else {
		goto L68
	}
L58:
	;
	if v253&int32(41) != 0 {
		goto L64
	} else {
		goto L65
	}
L59:
	;
	v263 = v217
	goto L58
L60:
	;
	goto L61
L61:
	;
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))))
	v260 = v217 + int32(1)
	if v258 == int32(0) {
		v289 = v260
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v263 = v260
	goto L58
L63:
	;
	v289 = v282 + v283
	goto L57
L64:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
	if v269 != int32(255) {
		v282 = v269
		v283 = v263 + int32(1)
		goto L63
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v281 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(40))), 0, 2))))
	v282 = v281
	v283 = v263
	goto L63
L67:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 2, 1))))
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 1, 1))))
	v282 = v272 | v273<<(uint(int32(8))%32)
	v283 = v263 + int32(3)
	goto L63
L68:
	;
	goto L56
L69:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 464, 4)))
	F_mi_report_error(m, int32(126), v338)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L71
L71:
	;
	v350 = v333 - v182
	if base.Ui32(v184) <= base.Ui32(v126) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	return int32(0)
L73:
	;
	v343 = m.G1
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(368))), 0, 4)))
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(126)
	v975 = int32(2147483647)
	v976 = v40
	goto L7
L75:
	;
	v352 = v92 - v184
	if base.Ui32(v352) <= base.Ui32(v92) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v797 = v120
	v800 = v123
	v803 = v126
	goto L77
L77:
	;
	v821 = v184 + v197
	if v821 != 0 {
		goto L134
	} else {
		goto L135
	}
L78:
	;
	v355 = v352
	goto L80
L79:
	;
	v355 = int32(0)
	goto L80
L80:
	;
	if base.Ui32(v92) < base.Ui32(v185) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v357 = v355
	goto L83
L82:
	;
	v357 = v183
	goto L83
L83:
	;
	v358 = v357 + v184
	v359 = v184 + v104
	if v44 != 0 {
		goto L88
	} else {
		goto L89
	}
L84:
	;
	if v78 != 0 {
		goto L130
	} else {
		goto L131
	}
L85:
	;
	if base.Ui32(v185) < base.Ui32(v92) {
		goto L103
	} else {
		goto L104
	}
L86:
	;
	v416 = v359
	v417 = v357
	v418 = v182
	goto L97
L87:
	;
	v364 = v359
	v365 = v357
	v366 = v182
	goto L93
L88:
	;
	if v357 != 0 {
		goto L87
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	if v357 != 0 {
		goto L86
	} else {
		goto L92
	}
L91:
	;
	v462 = v359
	v471 = v182
	goto L85
L92:
	;
	v462 = v359
	v471 = v182
	goto L85
L93:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))))
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v399)), 0, 1))))
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))))
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v402)), 0, 1))))
	v405 = v401 - v404
	if v405 != 0 {
		v744 = v365
		v754 = v405
		v755 = v358
		v757 = v123
		goto L84
	} else {
		goto L95
	}
L94:
	;
	v462 = v358 + v104
	v471 = v357 + v182
	goto L85
L95:
	;
	v406 = int32(1)
	v411 = v365 - v406
	if v411 != 0 {
		v364 = v364 + v406
		v365 = v411
		v366 = v366 + v406
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 1))))
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))))
	v453 = v451 - v452
	if v453 != 0 {
		v744 = v417
		v754 = v453
		v755 = v358
		v757 = v123
		goto L84
	} else {
		goto L99
	}
L98:
	;
	v462 = v358 + v104
	v471 = v357 + v182
	goto L85
L99:
	;
	v454 = int32(1)
	v459 = v417 - v454
	if v459 != 0 {
		v416 = v416 + v454
		v417 = v459
		v418 = v418 + v454
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v736 = int32(0)
	if l5&int32(258) != 0 {
		goto L126
	} else {
		goto L127
	}
L102:
	;
	if v89 <= int32(0) {
		goto L101
	} else {
		goto L123
	}
L103:
	;
	v498 = int32(-1)
	v499 = int32(0)
	v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 20, 1))))
	if base.Ui32(int32(17)) < base.Ui32(v500) {
		v744 = v499
		v754 = v498
		v755 = v358
		v757 = v123
		goto L84
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	if base.Ui32(v185) <= base.Ui32(v92) {
		v654 = v462
		goto L102
	} else {
		goto L115
	}
L106:
	;
	if int32(1)<<(uint(v500)%32)&int32(163842) == int32(0) {
		v744 = v499
		v754 = v498
		v755 = v358
		v757 = v123
		goto L84
	} else {
		goto L107
	}
L107:
	;
	v510 = v462 + (v92 - v185)
	if v185 == v92 {
		v557 = v462
		goto L108
	} else {
		goto L109
	}
L108:
	;
	if v557 == v510 {
		v654 = v510
		goto L102
	} else {
		goto L114
	}
L109:
	;
	v514 = v462
	goto L110
L110:
	;
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 1))))
	if v549 != int32(32) {
		v557 = v514
		goto L108
	} else {
		goto L112
	}
L111:
	;
	v557 = v553
	goto L108
L112:
	;
	v553 = v514 + int32(1)
	if base.Ui32(v553) < base.Ui32(v510) {
		v514 = v553
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 1))))
	v744 = v499
	v754 = int32(32) - v594
	v755 = v358
	v757 = v123
	goto L84
L115:
	;
	if int32(base.Ui32(l5)>>(uint(int32(7))%32))&base.B2i32(l4 == v88) != 0 {
		goto L101
	} else {
		goto L116
	}
L116:
	;
	v610 = v471
	v613 = v358
	goto L117
L117:
	;
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 1))))
	if v636 == int32(32) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 0, 1))))
	v744 = int32(0)
	v754 = v646 - int32(32)
	v755 = v645
	v757 = v123
	goto L84
L119:
	;
	v639 = int32(1)
	v640 = v613 + v639
	v642 = v610 + v639
	if base.Ui32(v642) < base.Ui32(v471+(v185-v92)) {
		v610 = v642
		v613 = v640
		goto L117
	} else {
		goto L122
	}
L120:
	;
	v644 = v610
	v645 = v613
	goto L121
L121:
	;
	goto L118
L122:
	;
	v644 = v642
	v645 = v640
	goto L121
L123:
	;
	v689 = int32(0)
	v695 = F_ha_key_cmp(m, v146+int32(24), v471, v654, v89, l5, v40+int32(8))
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L72
	} else {
		goto L124
	}
L124:
	;
	if int32(0) <= v695 {
		v883 = v695
		v887 = v130
		v891 = v116
		v899 = v139
		goto L21
	} else {
		goto L125
	}
L125:
	;
	v744 = v689
	v754 = v689
	v755 = v358
	v757 = v695
	goto L84
L126:
	;
	v738 = v101
	goto L128
L127:
	;
	v738 = v123
	goto L128
L128:
	;
	if int32(0) <= v738 {
		v883 = v738
		v887 = v130
		v891 = v116
		v899 = v139
		goto L21
	} else {
		goto L129
	}
L129:
	;
	v744 = v736
	v754 = v736
	v755 = v358
	v757 = v738
	goto L84
L130:
	;
	v780 = int32(0) - v754
	goto L132
L131:
	;
	v780 = v754
	goto L132
L132:
	;
	if int32(0) < v780 {
		v839 = v754
		v842 = v757
		v846 = v130
		v850 = v116
		v858 = v139
		goto L22
	} else {
		goto L133
	}
L133:
	;
	v797 = v754
	v800 = v757
	v803 = v755 - v744
	goto L77
L134:
	;
	base.MemoryCopy(m, l7, v200, v821)
	goto L136
L135:
	;
	goto L136
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v334
	v824 = v821 + l7
	if base.Ui32(v334) < base.Ui32(v55) {
		v116 = v182
		v117 = v334
		v119 = v184
		v120 = v797
		v122 = v185
		v123 = v800
		v126 = v803
		v130 = v350
		v139 = v824
		goto L23
	} else {
		goto L137
	}
L137:
	;
	goto L24
L138:
	;
	v865 = int32(0) - v839
	goto L140
L139:
	;
	v865 = v839
	goto L140
L140:
	;
	if v839 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v866 = v865
	goto L143
L142:
	;
	v866 = v842
	goto L143
L143:
	;
	v883 = v866
	v887 = v846
	v891 = v850
	v899 = v858
	goto L21
L144:
	;
	v906 = v184 + v197
	if v906 != 0 {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v911 = v883
	v912 = v887
	v913 = v891
	v914 = v899
	goto L146
L146:
	;
	if v912 == int32(0) {
		v930 = v334
		v936 = v911
		v937 = v40
		goto L8
	} else {
		goto L150
	}
L147:
	;
	base.MemoryCopy(m, l7, v200, v906)
	goto L149
L148:
	;
	goto L149
L149:
	;
	v911 = int32(0)
	v912 = v350
	v913 = v182
	v914 = v906 + l7
	goto L146
L150:
	;
	if v912 == int32(0) {
		v930 = v334
		v936 = v911
		v937 = v40
		goto L8
	} else {
		goto L151
	}
L151:
	;
	base.MemoryCopy(m, v914, v913, v912)
	v930 = v334
	v936 = v911
	v937 = v40
	goto L8
}
func F__mi_read_cache(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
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
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v158 int32
	_ = v158
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(l2) < base.Ui64(v11) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v158
L2:
	;
	v13 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v17 = v11 - l2
	v18 = base.I64_extend_i32_u(l3)
	if base.Ui64(v17) < base.Ui64(v18) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v35 = l1
	v36 = l2
	v37 = l3
	v38 = v11
	goto L4
L4:
	;
	v42 = int32(0)
	if base.Ui64(v36) < base.Ui64(v38) {
		v64 = v35
		v65 = v36
		v66 = v37
		v69 = v42
		goto L14
	} else {
		goto L15
	}
L5:
	;
	v20 = v17
	goto L7
L6:
	;
	v20 = v18
	goto L7
L7:
	;
	v21 = base.I32_wrap_i64(v20)
	v23 = F_my_pread(m, v16, l1, v21, l2, int32(4))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v23 != 0 {
		v158 = v13
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v27 = l3 - v21
	if v27 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	goto L13
L13:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v35 = l1 + v21
	v36 = l2 + v20
	v37 = v27
	v38 = v33
	goto L4
L14:
	;
	if l4&int32(1) != 0 {
		goto L27
	} else {
		goto L28
	}
L15:
	;
	v44 = v36 - v38
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui64(base.I64_extend_i32_s(v45-v46)) <= base.Ui64(v44) {
		v64 = v35
		v65 = v36
		v66 = v37
		v69 = v42
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v51 = v46 + base.I32_wrap_i64(v44)
	v52 = v45 - v51
	if base.Ui32(v37) < base.Ui32(v52) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v54 = v37
	goto L19
L18:
	;
	v54 = v52
	goto L19
L19:
	;
	if v54 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	base.MemoryCopy(m, v35, v51, v54)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v56 = v37 - v54
	if v56 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(0)
L24:
	;
	goto L25
L25:
	;
	v64 = v35 + v54
	v65 = v36 + base.I64_extend_i32_u(v54)
	v66 = v56
	v69 = v54
	goto L14
L26:
	;
	if l4&int32(2) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L27:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v73+base.I64_extend_i32_u(v74-v75) != v65 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
	v95 = int32(0)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v98 = F_my_pread(m, v96, v64, v66, v65, v95)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L8
	} else {
		goto L37
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v75
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v65
	v84 = v75
	goto L32
L31:
	;
	v84 = v74
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v84
	v86 = F__my_b_read(m, l0, v64, v66)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L8
	} else {
		goto L33
	}
L33:
	;
	if v86 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	return int32(0)
L35:
	;
	goto L36
L36:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v101 = v92
	goto L26
L37:
	;
	if v98 == v66 {
		v158 = v95
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v101 = v98
	goto L26
L39:
	;
	v145 = int32(0)
	v147 = int32(20) - v110
	if v147 == v145 {
		v158 = v145
		goto L1
	} else {
		goto L52
	}
L40:
	;
	v114 = m.G1
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(368))), 0, 4)))
	goto L45
L41:
	;
	if v101 == int32(-1) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v110 = v101 + v69
	if base.Ui32(int32(2)) < base.Ui32(v110) {
		goto L39
	} else {
		goto L43
	}
L43:
	;
	goto L40
L44:
	;
	v137 = m.G1
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(368))), 0, 4)))
	goto L51
L45:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v118 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v121 = m.G1
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(368))), 0, 4)))
	goto L47
L47:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v125 == int32(-1) {
		goto L44
	} else {
		goto L48
	}
L48:
	;
	v128 = m.G1
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(368))), 0, 4)))
	goto L49
L49:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if v132 == int32(175) {
		goto L44
	} else {
		goto L50
	}
L50:
	;
	return int32(1)
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = int32(127)
	return int32(1)
L52:
	;
	base.MemoryFill(m, v101+v64, int32(0), v147)
	v158 = v145
	goto L1
}
func F__mi_read_key_record(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 620, 4)))
	if v6 == int32(0) {
		v10 = F__mi_writeinfo(m, l0, int32(0))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if l1 != int64(-1) {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
				if int32(0) <= v16 {
					v20 = F__mi_put_key_in_record(m, l0, v16, int32(1), l2)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						if v20 != 0 {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 464, 4)))
							F_mi_report_error(m, int32(126), v24)
							mBase = m.M
							v26 = m.ExcPending
							if v26 != 0 {
								return int32(0)
							} else {
								v27 = m.G1
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(126)
								return int32(-1)
							}
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v35 | int32(2)
							return int32(0)
						}
					}
				} else {
					v41 = m.G1
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(124)
					return int32(-1)
				}
			} else {
				return int32(-1)
			}
		}
	} else {
		if l1 != int64(-1) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
			if int32(0) <= v16 {
				v20 = F__mi_put_key_in_record(m, l0, v16, int32(1), l2)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v20 != 0 {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 464, 4)))
						F_mi_report_error(m, int32(126), v24)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							v27 = m.G1
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(126)
							return int32(-1)
						}
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v35 | int32(2)
						return int32(0)
					}
				}
			} else {
				v41 = m.G1
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(124)
				return int32(-1)
			}
		} else {
			return int32(-1)
		}
	}
}
func F__mi_read_rnd_static_record(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int64
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int64
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	v5 = int32(0)
	v10 = m.G0
	v11 = int32(16)
	v12 = v10 - v11
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	if v15&v11 == v5 {
		v32 = v15
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v215
L2:
	;
	v210 = m.G1
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(368))), 0, 4)))
	goto L89
L3:
	;
	v33 = int32(1)
	if v32&int32(2) == int32(0) {
		v67 = v5
		v68 = v33
		goto L12
	} else {
		goto L13
	}
L4:
	;
	if l3 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 8)))
	if base.Ui64(l2) < base.Ui64(v22) {
		v32 = v15
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v27 = F_my_b_flush_io_cache(m, l0+int32(376), int32(1))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L7
L9:
	;
	return int32(0)
L10:
	;
	if v27 != 0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	v32 = v31
	goto L3
L12:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v69 != int32(2) {
		v95 = v33
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 8)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
	if v44 == int32(2) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v64 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = v64
	v67 = v5
	v68 = v64
	goto L12
L15:
	;
	v47 = int32(40)
	goto L17
L16:
	;
	v47 = int32(16)
	goto L17
L17:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(376)+v47)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
	if l2 != v39+base.I64_extend_i32_s(v49-v50) {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	if base.B2i32(l3 == int32(0))&base.B2i32(l2 != int64(0)) != 0 {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	v67 = v60 - v61
	v68 = int32(0)
	goto L12
L20:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 40, 8)))
	if base.Ui64(v97) <= base.Ui64(l2) {
		goto L33
	} else {
		goto L34
	}
L21:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 40, 8)))
	if base.Ui64(v73) <= base.Ui64(l2) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v75 = int32(0)
	v78 = F__mi_readinfo(m, l0, v75, v75)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L9
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if v68 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	if v78 == int32(0) {
		v95 = v75
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v82 = m.G1
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
	goto L27
L27:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v215 = v86
	goto L1
L28:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 268, 4)))
	if base.Ui32(v89) <= base.Ui32(v67) {
		v95 = v33
		goto L20
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 620, 4)))
	if v91 != 0 {
		v95 = v33
		goto L20
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 592, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v95 = int32(0)
	goto L20
L33:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 620, 4)))
	if v100 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = l2
	v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 272, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = l2 + v114
	if v68 != 0 {
		goto L41
	} else {
		goto L42
	}
L36:
	;
	v104 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L9
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v107 = m.G1
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(368))), 0, 4)))
	goto L40
L39:
	;
	goto L38
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(137)
	v215 = int32(137)
	goto L1
L41:
	;
	v117 = F__mi_read_static_record(m, l0, l2, l1)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L9
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v133 = l0 + int32(376)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 268, 4)))
	if base.Ui32(v135+v136) <= base.Ui32(v134) {
		goto L53
	} else {
		goto L54
	}
L44:
	;
	if v117 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v215 = int32(0)
	goto L1
L46:
	;
	goto L47
L47:
	;
	v122 = m.G1
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(368))), 0, 4)))
	goto L48
L48:
	;
	if int32(0) < v117 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v128 = int32(134)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v128
	v215 = v128
	goto L1
L50:
	;
	goto L51
L51:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v215 = v131
	goto L1
L52:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 272, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 268, 4)))
	if v148 == v149 {
		v162 = v146
		goto L60
	} else {
		goto L61
	}
L53:
	;
	if v136 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	v144 = F__my_b_read(m, v133, l1, v136)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L9
	} else {
		goto L59
	}
L56:
	;
	base.MemoryCopy(m, l1, v135, v136)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v140 + v136
	v146 = int32(0)
	goto L52
L59:
	;
	v146 = v144
	goto L52
L60:
	;
	if v95 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L61:
	;
	if v146 != 0 {
		v162 = v146
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v151 = v148 - v149
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	v153 = v151 + v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if base.Ui32(v153) <= base.Ui32(v154) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v153
	v162 = int32(0)
	goto L60
L64:
	;
	goto L65
L65:
	;
	v160 = F__my_b_read(m, v133, v12+int32(8), v151)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L9
	} else {
		goto L66
	}
L66:
	;
	v162 = v160
	goto L60
L67:
	;
	v167 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L9
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	if v162 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L69
L71:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v171 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	if v186 == int32(-1) {
		goto L79
	} else {
		goto L80
	}
L74:
	;
	v175 = m.G1
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+int32(368))), 0, 4)))
	goto L77
L75:
	;
	goto L76
L76:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v181 | int32(130)
	v215 = int32(0)
	goto L1
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(134)
	v215 = int32(134)
	goto L1
L78:
	;
	v205 = m.G1
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(368))), 0, 4)))
	goto L88
L79:
	;
	v189 = m.G1
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(368))), 0, 4)))
	goto L82
L80:
	;
	v195 = v186
	goto L81
L81:
	;
	v196 = m.G1
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+int32(368))), 0, 4)))
	goto L84
L82:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	if v193 != 0 {
		goto L78
	} else {
		goto L83
	}
L83:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v195 = v194
	goto L81
L84:
	;
	if v195 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v202 = int32(127)
	goto L87
L86:
	;
	v202 = int32(137)
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = v202
	goto L78
L88:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	v215 = v209
	goto L1
L89:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v215 = v214
	goto L1
}
func F__mi_readinfo(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	v4 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v6 == int32(2) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 620, 4)))
		if v10 == int32(0) {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 4)))
			v16 = F_mi_state_info_read_dsk(m, v15, v9)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v16 != 0 {
					v62 = m.G1
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(368))), 0, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
					if v66 != 0 {
						v67 = m.G1
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(368))), 0, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
						v73 = v71
					} else {
						v73 = int32(175)
					}
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 4)))
					v75 = m.G1
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v73
					return int32(1)
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v21 = v20
					if l2 == int32(0) {
						v57 = v21
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
						return int32(0)
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4)))
						if v24 != v25 {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 548, 4)))
							if v33 != v24 {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 472, 4)))
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 592, 4)))
								v40 = F_flush_key_blocks(m, v35, v36, v21+int32(480), int32(1))
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									return int32(0)
								} else {
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
									v43 = v42
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v57 = v55
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
									return int32(0)
								}
							} else {
								v43 = v24
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v57 = v55
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
								return int32(0)
							}
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
							if v27 != v28 {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 548, 4)))
								if v33 != v24 {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 472, 4)))
									v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 592, 4)))
									v40 = F_flush_key_blocks(m, v35, v36, v21+int32(480), int32(1))
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return int32(0)
									} else {
										v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
										v43 = v42
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v57 = v55
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
										return int32(0)
									}
								} else {
									v43 = v24
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v57 = v55
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
									return int32(0)
								}
							} else {
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
								if v30 == v31 {
									v57 = v21
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
									return int32(0)
								} else {
									v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 548, 4)))
									if v33 != v24 {
										v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 472, 4)))
										v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 592, 4)))
										v40 = F_flush_key_blocks(m, v35, v36, v21+int32(480), int32(1))
										mBase = m.M
										v41 = m.ExcPending
										if v41 != 0 {
											return int32(0)
										} else {
											v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
											v43 = v42
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
											v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
											v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
											v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v57 = v55
											v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
											return int32(0)
										}
									} else {
										v43 = v24
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v57 = v55
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
										return int32(0)
									}
								}
							}
						}
					}
				}
			}
		} else {
			v21 = v9
			if l2 == int32(0) {
				v57 = v21
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
				return int32(0)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4)))
				if v24 != v25 {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 548, 4)))
					if v33 != v24 {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 472, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 592, 4)))
						v40 = F_flush_key_blocks(m, v35, v36, v21+int32(480), int32(1))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
							v43 = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v57 = v55
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
							return int32(0)
						}
					} else {
						v43 = v24
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v57 = v55
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
						return int32(0)
					}
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
					if v27 != v28 {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 548, 4)))
						if v33 != v24 {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 472, 4)))
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 592, 4)))
							v40 = F_flush_key_blocks(m, v35, v36, v21+int32(480), int32(1))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
								v43 = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v57 = v55
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
								return int32(0)
							}
						} else {
							v43 = v24
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v57 = v55
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
							return int32(0)
						}
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
						if v30 == v31 {
							v57 = v21
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
							return int32(0)
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 548, 4)))
							if v33 != v24 {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 472, 4)))
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 592, 4)))
								v40 = F_flush_key_blocks(m, v35, v36, v21+int32(480), int32(1))
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									return int32(0)
								} else {
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
									v43 = v42
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v57 = v55
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
									return int32(0)
								}
							} else {
								v43 = v24
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v43
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v45
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v49 | int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(1)
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v57 = v55
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 540, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v58
								return int32(0)
							}
						}
					}
				}
			}
		}
	} else {
		if l1 != int32(1) {
			v91 = v4
		} else {
			if v6 != 0 {
				v91 = v4
			} else {
				v84 = m.G1
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = int32(2)
				v91 = int32(-1)
			}
		}
		return v91
	}
}
func F__mi_rec_check(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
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
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v213 int32
	_ = v213
	var v239 int32
	_ = v239
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v339 int32
	_ = v339
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 316, 4)))
	v19 = l2 + v18
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 288, 4)))
	if v21 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v339
L2:
	;
	v339 = int32(1)
	goto L1
L3:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 520, 4)))
	if l3 != v284-l2+base.B2i32(v295 != int32(0)) {
		goto L2
	} else {
		goto L72
	}
L4:
	;
	v284 = v19
	v286 = int32(1)
	v289 = v20
	goto L3
L5:
	;
	goto L6
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 432, 4)))
	v28 = l1
	v33 = v19
	v35 = int32(1)
	v36 = v25
	v38 = v20
	v41 = l2
	v42 = v21
	goto L7
L7:
	;
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 2))))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	switch v44 {
	case 0:
		goto L14
	default:
		goto L15
	case 3:
		goto L16
	case 4:
		goto L17
	}
L8:
	;
	v284 = v263
	v286 = v265
	v289 = v268
	goto L3
L9:
	;
	v277 = v42 - int32(1)
	if v277 != 0 {
		v28 = v28 + v43
		v33 = v263
		v35 = v265
		v36 = v36 + int32(36)
		v38 = v268
		v41 = v271
		v42 = v277
		goto L7
	} else {
		goto L71
	}
L10:
	;
	v250 = v35 << (uint(int32(1)) % 32)
	if base.Ui32(v250) < base.Ui32(int32(256)) {
		v263 = v239
		v265 = v250
		v268 = v38
		v271 = v41
		goto L9
	} else {
		goto L70
	}
L11:
	;
	v239 = v33 + v43
	goto L10
L12:
	;
	v183 = v177 - v172
	v188 = base.B2i32(base.Ui32(int32(255)) < base.Ui32(v43)) & base.B2i32(base.Ui32(int32(127)) < base.Ui32(v183))
	if base.Ui32(v43) <= base.Ui32(v183+v188+int32(1)) {
		goto L11
	} else {
		goto L61
	}
L13:
	;
	if v43 == int32(0) {
		v172 = v28
		v177 = v99
		goto L12
	} else {
		goto L56
	}
L14:
	;
	v263 = v33 + v43
	v265 = v35
	v268 = v38
	v271 = v41
	goto L9
L15:
	;
	if base.Ui32(v44) <= base.Ui32(int32(2)) {
		goto L38
	} else {
		goto L39
	}
L16:
	;
	v69 = int32(0)
	if v43 == v69 {
		v93 = v69
		goto L28
	} else {
		goto L29
	}
L17:
	;
	switch v43 - int32(9) {
	case 0:
		goto L22
	case 1:
		goto L21
	case 2:
		goto L20
	case 3:
		goto L19
	default:
		v58 = int32(0)
		goto L18
	}
L18:
	;
	if v58|v35&v38 == int32(0) {
		goto L2
	} else {
		goto L23
	}
L19:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v58 = v57
	goto L18
L20:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(2))), 0, 1))))
	v58 = v50 | v53<<(uint(int32(16))%32)
	goto L18
L21:
	;
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	v58 = v49
	goto L18
L22:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v58 = v48
	goto L18
L23:
	;
	if v58 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v67 = v33 + (v43 - int32(8)) + v58
	goto L26
L25:
	;
	v67 = v33
	goto L26
L26:
	;
	v239 = v67
	goto L10
L27:
	;
	if v93 != 0 {
		goto L11
	} else {
		goto L36
	}
L28:
	;
	goto L27
L29:
	;
	v74 = v28
	v75 = int32(18999600)
	v76 = v43
	goto L30
L30:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	if v80 == v81 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v93 = v80 - v81
	goto L28
L32:
	;
	v83 = int32(1)
	v88 = v76 - v83
	if v88 != 0 {
		v74 = v74 + v83
		v75 = v75 + v83
		v76 = v88
		goto L30
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L31
L35:
	;
	v93 = v69
	goto L28
L36:
	;
	if v35&v38 != 0 {
		v239 = v33
		goto L10
	} else {
		goto L37
	}
L37:
	;
	goto L2
L38:
	;
	v99 = v28 + v43
	if v44 != int32(1) {
		goto L13
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if v44 != int32(8) {
		goto L14
	} else {
		goto L49
	}
L41:
	;
	if v43 == int32(0) {
		v172 = v28
		v177 = v99
		goto L12
	} else {
		goto L42
	}
L42:
	;
	v114 = v99
	goto L43
L43:
	;
	v121 = v114 - int32(1)
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v122 != int32(32) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v172 = v28
	v177 = v121
	goto L12
L45:
	;
	v172 = v28
	v177 = v114
	goto L12
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v28) < base.Ui32(v121) {
		v114 = v121
		goto L43
	} else {
		goto L48
	}
L48:
	;
	goto L44
L49:
	;
	if base.Ui32(v43) <= base.Ui32(int32(256)) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v263 = v33 + v130 + int32(1)
	v265 = v35
	v268 = v38
	v271 = v41
	goto L9
L51:
	;
	goto L52
L52:
	;
	v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	if base.Ui32(int32(254)) < base.Ui32(v136) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v139 = int32(3)
	goto L55
L54:
	;
	v139 = int32(1)
	goto L55
L55:
	;
	v263 = v33 + v139 + v136
	v265 = v35
	v268 = v38
	v271 = v41
	goto L9
L56:
	;
	v150 = v28
	goto L57
L57:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	if v161 != int32(32) {
		v172 = v150
		v177 = v99
		goto L12
	} else {
		goto L59
	}
L58:
	;
	v172 = v165
	v177 = v99
	goto L12
L59:
	;
	v165 = v150 + int32(1)
	if base.Ui32(v165) < base.Ui32(v99) {
		v150 = v165
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	if v35&v38 == int32(0) {
		goto L2
	} else {
		goto L62
	}
L62:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v188 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v239 = v213 + v33 + v183
	goto L10
L64:
	;
	if v183&int32(127)|int32(128) != v196 {
		goto L2
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	if v196 != v183&int32(255) {
		goto L2
	} else {
		goto L69
	}
L67:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1, 1))))
	if v202 != int32(base.Ui32(v183)>>(uint(int32(7))%32))&int32(255) {
		goto L2
	} else {
		goto L68
	}
L68:
	;
	v213 = int32(2)
	goto L63
L69:
	;
	v213 = int32(1)
	goto L63
L70:
	;
	v253 = int32(1)
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	v263 = v239
	v265 = v253
	v268 = v254
	v271 = v41 + v253
	goto L9
L71:
	;
	goto L8
L72:
	;
	v302 = int32(0)
	if v289&(v302-v286) != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v306 = base.B2i32(v286 != int32(1))
	goto L75
L74:
	;
	v306 = v302
	goto L75
L75:
	;
	if v306 != 0 {
		goto L2
	} else {
		goto L76
	}
L76:
	;
	v307 = int32(0)
	if l4 == v307 {
		v339 = v307
		goto L1
	} else {
		goto L77
	}
L77:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 1))))
	if v310 == v311 {
		v339 = v307
		goto L1
	} else {
		goto L78
	}
L78:
	;
	goto L2
}
func F__mi_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v280 int32
	_ = v280
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 316, 4)))
	v17 = l1 + v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 288, 4)))
	if v18 == int32(0) {
		v280 = v17
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 520, 4)))
	if v292 != 0 {
		goto L92
	} else {
		goto L93
	}
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 432, 4)))
	v25 = l2
	v26 = v17
	v31 = v21
	v32 = v22
	v34 = v18
	v35 = l1
	goto L3
L3:
	;
	v41 = v25
	v42 = v26
	v46 = int32(0)
	v47 = v31
	v48 = v32
	v49 = int32(1)
	v50 = v34
	goto L5
L4:
	;
	if v267 == int32(1) {
		v280 = v260
		goto L1
	} else {
		goto L91
	}
L5:
	;
	v54 = v50 - int32(1)
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 2))))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	switch v56 {
	case 0:
		goto L13
	default:
		goto L14
	case 3:
		goto L15
	case 4:
		goto L16
	}
L6:
	;
	goto L4
L7:
	;
	if v54 != 0 {
		v41 = v41 + v55
		v42 = v260
		v46 = v264
		v47 = v265
		v48 = v48 + int32(36)
		v49 = v267
		v50 = v54
		goto L5
	} else {
		goto L90
	}
L8:
	;
	v248 = v49 << (uint(int32(1)) % 32)
	if base.Ui32(v248) <= base.Ui32(int32(255)) {
		v260 = v236
		v264 = v240
		v265 = v241
		v267 = v248
		goto L7
	} else {
		goto L88
	}
L9:
	;
	v205 = v197 - v195
	v210 = base.B2i32(base.Ui32(int32(255)) < base.Ui32(v55)) & base.B2i32(base.Ui32(int32(127)) < base.Ui32(v205))
	if base.Ui32(v205+v210+int32(1)) < base.Ui32(v55) {
		goto L75
	} else {
		goto L76
	}
L10:
	;
	if v55 == int32(0) {
		v195 = v41
		v197 = v110
		goto L9
	} else {
		goto L70
	}
L11:
	;
	v260 = v42 + v55
	v264 = v46
	v265 = v47
	v267 = v49
	goto L7
L12:
	;
	base.MemoryCopy(m, v42, v41, v55)
	goto L11
L13:
	;
	if v55 == int32(0) {
		goto L11
	} else {
		goto L69
	}
L14:
	;
	if base.Ui32(v56) <= base.Ui32(int32(2)) {
		goto L41
	} else {
		goto L42
	}
L15:
	;
	v76 = int32(0)
	if v55 == v76 {
		v100 = v76
		goto L27
	} else {
		goto L28
	}
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v57 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v236 = v42
	v240 = v46 | v49
	v241 = v47 + int32(12)
	goto L8
L18:
	;
	goto L19
L19:
	;
	v64 = v55 - int32(8)
	if v64 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	base.MemoryCopy(m, v42, v41, v64)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v66 = v42 + v64
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v67 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v64)), 0, 4)))
	base.MemoryCopy(m, v66, v69, v67)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	v236 = v66 + v71
	v240 = v46
	v241 = v47 + int32(12)
	goto L8
L26:
	;
	if v100 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L27:
	;
	goto L26
L28:
	;
	v81 = v41
	v82 = int32(18999600)
	v83 = v55
	goto L29
L29:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v87 == v88 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v100 = v87 - v88
	goto L27
L31:
	;
	v90 = int32(1)
	v95 = v83 - v90
	if v95 != 0 {
		v81 = v81 + v90
		v82 = v82 + v90
		v83 = v95
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	v100 = v76
	goto L27
L35:
	;
	v236 = v42
	v240 = v46 | v49
	v241 = v47
	goto L8
L36:
	;
	goto L37
L37:
	;
	if v55 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	base.MemoryCopy(m, v42, v41, v55)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v236 = v42 + v55
	v240 = v46
	v241 = v47
	goto L8
L41:
	;
	v110 = v41 + v55
	if v56 != int32(1) {
		goto L10
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	if v56 == int32(8) {
		goto L52
	} else {
		goto L53
	}
L44:
	;
	if v55 == int32(0) {
		v195 = v41
		v197 = v110
		goto L9
	} else {
		goto L45
	}
L45:
	;
	v121 = v110
	goto L46
L46:
	;
	v130 = v121 - int32(1)
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if v131 != int32(32) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v195 = v41
	v197 = v130
	goto L9
L48:
	;
	v195 = v41
	v197 = v121
	goto L9
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v41) < base.Ui32(v130) {
		v121 = v130
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	if base.Ui32(v55) <= base.Ui32(int32(256)) {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	goto L54
L54:
	;
	if v55 != 0 {
		goto L12
	} else {
		goto L68
	}
L55:
	;
	if v155 != 0 {
		goto L62
	} else {
		goto L63
	}
L56:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))) = uint8(v140)
	v148 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v148)
	v151 = int32(base.Ui32(v140) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))) = uint8(v151)
	v155 = v140
	v156 = v42 + int32(3)
	goto L55
L57:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v143)
	v155 = v143
	v156 = v42 + int32(1)
	goto L55
L58:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	v143 = v139
	goto L57
L59:
	;
	goto L60
L60:
	;
	v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))))
	if base.Ui32(int32(254)) < base.Ui32(v140) {
		goto L56
	} else {
		goto L61
	}
L61:
	;
	v143 = v140
	goto L57
L62:
	;
	if base.Ui32(v55) < base.Ui32(int32(257)) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	v260 = v156 + v155
	v264 = v46
	v265 = v47
	v267 = v49
	goto L7
L65:
	;
	v161 = int32(1)
	goto L67
L66:
	;
	v161 = int32(2)
	goto L67
L67:
	;
	base.MemoryCopy(m, v156, v41+v161, v155)
	goto L64
L68:
	;
	goto L11
L69:
	;
	goto L12
L70:
	;
	v175 = v41
	goto L71
L71:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	if v185 != int32(32) {
		v195 = v175
		v197 = v110
		goto L9
	} else {
		goto L73
	}
L72:
	;
	v195 = v189
	v197 = v110
	goto L9
L73:
	;
	v189 = v175 + int32(1)
	if base.Ui32(v189) < base.Ui32(v110) {
		v175 = v189
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	if v210 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	goto L77
L77:
	;
	if v55 != 0 {
		goto L85
	} else {
		goto L86
	}
L78:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v225)
	v227 = v42 + v224
	if v205 != 0 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v224 = int32(1)
	v225 = v205
	goto L78
L80:
	;
	goto L81
L81:
	;
	v219 = int32(base.Ui32(v205) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))) = uint8(v219)
	v224 = int32(2)
	v225 = v205 | int32(-128)
	goto L78
L82:
	;
	base.MemoryCopy(m, v227, v195, v205)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v236 = v227 + v205
	v240 = v46 | v49
	v241 = v47
	goto L8
L85:
	;
	base.MemoryCopy(m, v42, v41, v55)
	goto L87
L86:
	;
	goto L87
L87:
	;
	v236 = v42 + v55
	v240 = v46
	v241 = v47
	goto L8
L88:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))) = uint8(v240)
	if v54 != 0 {
		v25 = v41 + v55
		v26 = v236
		v31 = v241
		v32 = v48 + int32(36)
		v34 = v54
		v35 = v35 + int32(1)
		goto L3
	} else {
		goto L89
	}
L89:
	;
	v280 = v236
	goto L1
L90:
	;
	goto L6
L91:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))) = uint8(v264)
	v280 = v260
	goto L1
L92:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 1))) = uint8(v293)
	v297 = v280 + int32(1)
	goto L94
L93:
	;
	v297 = v280
	goto L94
L94:
	;
	return v297 - l1
}
func F__mi_split_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var __phi75 int32
	_ = __phi75
	var v76 int32
	_ = v76
	var __phi76 int32
	_ = __phi76
	var v80 int32
	_ = v80
	var __phi80 int32
	_ = __phi80
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v211 int64
	_ = v211
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	v16 = m.G0
	v18 = v16 - int32(1216)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 420, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	if l1 == v21+v22*int32(68) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v27 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v27)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v29 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v29)
	v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v31 < int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 300, 4)))
	v35 = v34
	goto L6
L5:
	;
	v35 = int32(0)
	goto L6
L6:
	;
	v37 = v31 & int32(255)
	v39 = v35 + int32(2)
	if l5 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v187 = int32(-1)
	if v179 == int32(0) {
		v348 = v187
		goto L48
	} else {
		goto L49
	}
L8:
	;
	v41 = l3 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1212, 4))) = v41
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v48 = v43 | v37<<(uint(int32(8))%32)&int32(32512)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v49&int32(46) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v110 = l3 + v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v110
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v118 = v112 | v37<<(uint(int32(8))%32)&int32(32512) - v39
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v119&int32(46) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L11:
	;
	v54 = int32(2)
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v57 = base.I32_div_u_s(v48-v54, v56)
	v61 = v41 + (v57-v54)*v56
	if v56 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v64)
	__phi75 = v41
	__phi76 = v64
	__phi80 = v41
	v75 = __phi75
	v76 = __phi76
	v80 = __phi80
	goto L17
L14:
	;
	base.MemoryCopy(m, l4, v61, v56)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v177 = v56 + v61
	v179 = v61
	goto L7
L17:
	;
	if v76 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v177 = v80
	v179 = v75
	goto L7
L19:
	;
	base.MemoryCopy(m, l4, v18, v76)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, int32(0), v18+int32(1212), v18)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	if v90 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 464, 4)))
	F_mi_report_error(m, int32(126), v98)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1212, 4)))
	if base.Ui32(v108) < base.Ui32(l3+v48-int32(2)) {
		__phi75 = v80
		__phi76 = v90
		__phi80 = v108
		v75 = __phi75
		v76 = __phi76
		v80 = __phi80
		goto L17
	} else {
		goto L29
	}
L27:
	;
	v101 = m.G1
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(368))), 0, 4)))
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(126)
	v177 = v80
	v179 = int32(0)
	goto L7
L29:
	;
	goto L18
L30:
	;
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v125 = v35 + v124
	v128 = base.I32_div_u_s(v118, v125<<(uint(int32(1))%32))
	v130 = v110 + v125*v128
	if v125 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v133)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v35, v18, l4)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L22
	} else {
		goto L36
	}
L33:
	;
	base.MemoryCopy(m, l4, v130, v125)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v177 = v125 + v130
	v179 = v130
	goto L7
L36:
	;
	if v136 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v177 = l5
	v179 = int32(0)
	goto L7
L38:
	;
	goto L39
L39:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v147 = v110 + int32(base.Ui32(v118)>>(uint(int32(1))%32)) - v35 - int32(2)
	if base.Ui32(v147) <= base.Ui32(v141) {
		v177 = v141
		v179 = v110
		goto L7
	} else {
		goto L40
	}
L40:
	;
	v154 = v141
	goto L41
L41:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v165 = m.T0[v164].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v35, v18, l4)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L22
	} else {
		goto L43
	}
L42:
	;
	v177 = v170
	v179 = v154
	goto L7
L43:
	;
	if v165 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v177 = v154
	v179 = int32(0)
	goto L7
L45:
	;
	goto L46
L46:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if base.Ui32(v170) < base.Ui32(v147) {
		v154 = v170
		goto L41
	} else {
		goto L47
	}
L47:
	;
	goto L42
L48:
	;
	m.G0 = v18 + int32(1216)
	return v348
L49:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v191 = v179 - l3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))) = uint8(v191)
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v35 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v196 = int32(32768)
	goto L52
L51:
	;
	v196 = int32(0)
	goto L52
L52:
	;
	v199 = int32(base.Ui32(v191+v196) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v199)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1212, 4))) = v177
	if v35 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v211 = F__mi_new(m, l0, l1)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L22
	} else {
		goto L56
	}
L54:
	;
	if v35 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	base.MemoryCopy(m, v206+int32(2), v177-v35, v35)
	goto L53
L56:
	;
	if v211 == int64(-1) {
		v348 = v187
		goto L48
	} else {
		goto L57
	}
L57:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v219&int32(40) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	F__mi_kpointer(m, l0, v297+l2, v211)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L22
	} else {
		goto L85
	}
L59:
	;
	if v297 != 0 {
		goto L82
	} else {
		goto L83
	}
L60:
	;
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v297 = v224
	goto L59
L61:
	;
	goto L62
L62:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 20, 1))))
	if v226 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 2))))
	v297 = v287 + (v284 - l4)
	goto L59
L64:
	;
	v283 = v225
	v284 = l4
	goto L63
L65:
	;
	goto L66
L66:
	;
	v232 = v225
	v233 = l4
	goto L67
L67:
	;
	v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+int32(14))), 0, 2))))
	if v238&int32(16) == int32(0) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	v283 = v276
	v284 = v274
	goto L63
L69:
	;
	v276 = v232 + int32(24)
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+int32(44))), 0, 1))))
	if v279 != 0 {
		v232 = v276
		v233 = v274
		goto L67
	} else {
		goto L81
	}
L70:
	;
	if v238&int32(41) != 0 {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	v248 = v233
	goto L70
L72:
	;
	goto L73
L73:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	v245 = v233 + int32(1)
	if v243 == int32(0) {
		v274 = v245
		goto L69
	} else {
		goto L74
	}
L74:
	;
	v248 = v245
	goto L70
L75:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))))
	if v252 != int32(255) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	v268 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+int32(16))), 0, 2))))
	v274 = v248 + v268
	goto L69
L78:
	;
	v262 = v252
	v263 = int32(1)
	goto L80
L79:
	;
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 2, 1))))
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))))
	v262 = v256 | v257<<(uint(int32(8))%32)
	v263 = int32(3)
	goto L80
L80:
	;
	v274 = v248 + v263 + v262
	goto L69
L81:
	;
	goto L68
L82:
	;
	base.MemoryCopy(m, l2, l4, v297)
	goto L84
L83:
	;
	goto L84
L84:
	;
	goto L58
L85:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v305 = m.T0[v304].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v35, v18+int32(1212), l4)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L22
	} else {
		goto L86
	}
L86:
	;
	if v305 == int32(0) {
		v348 = v187
		goto L48
	} else {
		goto L87
	}
L87:
	;
	v309 = int32(0)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v313 = m.T0[v312].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v35, v309, v309, v309, l4, v18)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L22
	} else {
		goto L88
	}
L88:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1212, 4)))
	v322 = l3 + v193<<(uint(int32(8))%32)&int32(32512) + v190 - v321
	if v322 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	base.MemoryCopy(m, v323+v39+v313, v321, v322)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	m.T0[v329].(func(*base.Module, int32, int32, int32))(m, l1, v327+v39, v18)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L22
	} else {
		goto L92
	}
L92:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v334 = v313 + v39 + v322
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 1, 1))) = uint8(v334)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v339 = int32(base.Ui32(v334+v196) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))) = uint8(v339)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v344 = F__mi_write_keypage(m, l0, l1, v211, v343)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L22
	} else {
		goto L93
	}
L93:
	;
	if v344 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v346 = int32(-1)
	goto L96
L95:
	;
	v346 = int32(2)
	goto L96
L96:
	;
	v348 = v346
	goto L48
}
func F__mi_write_blob_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	v3 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 312, 4)))
	if v11 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		v17 = v14
		v20 = v3
		v21 = v11 * int32(12)
		for {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v24 = l1 + v23
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
			switch v28 - int32(1) {
			case 0:
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
				v41 = v31
			case 1:
				v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
				v41 = v32
			case 2:
				v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(2))), 0, 1))))
				v41 = v33 | v36<<(uint(int32(16))%32)
			case 3:
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v41 = v40
			default:
				v41 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(8))), 0, 4))) = v41
			v45 = int32(12)
			v47 = v41 + v20
			v49 = v21 - v45
			if v49 != 0 {
				v17 = v17 + v45
				v20 = v47
				v21 = v49
				continue
			} else {
				break
			}
			break
		}
		v55 = v47
	} else {
		v55 = v3
	}
	v62 = F_my_malloc(m, v55+v10+int32(93), int32(0))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		return int32(0)
	} else {
		if v62 == int32(0) {
			v68 = m.G1
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(128)
			return int32(-1)
		} else {
			v77 = v62 + int32(24)
			v78 = F__mi_rec_pack(m, l0, v77, l1)
			mBase = m.M
			v79 = F_write_dynamic_record_1(m, l0, v77, v78)
			mBase = m.M
			v80 = m.ExcPending
			if v80 != 0 {
				return int32(0)
			} else {
				F_my_free(m, v62)
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					return int32(0)
				} else {
					return v79
				}
			}
		}
	}
}
func F__mi_writeinfo(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 620, 4)))
	if v7 == v3 {
		v10 = m.G1
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(368))), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		if l1 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 548, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 552, 4))) = v15
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 4))) = v15
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 108, 4))) = v18
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
			v22 = int32(1)
			v23 = v21 + v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4))) = v23
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 592, 4)))
			v29 = F_mi_state_info_write(m, v27, v6, v22)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				if v29 != 0 {
					v33 = m.G1
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(368))), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v38 = v37
				} else {
					v38 = v14
				}
				if l1&int32(2) != 0 {
					v44 = v29
					v45 = v38
				} else {
					v41 = v29
					v42 = v38
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 592, 4)))
					if v41 != 0 {
						v44 = v41
						v45 = v42
					} else {
						v44 = v41
						v45 = v42
					}
				}
				v46 = m.G1
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v45
				return v44
			}
		} else {
			v41 = v3
			v42 = v14
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 592, 4)))
			if v41 != 0 {
				v44 = v41
				v45 = v42
			} else {
				v44 = v41
				v45 = v42
			}
			v46 = m.G1
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v45
			return v44
		}
	} else {
		if l1 != 0 {
			v53 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 639, 1))) = uint8(v53)
		} else {
		}
		return int32(0)
	}
}
func F_mi_delete(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int64
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int64
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int64
	_ = v117
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v145 int64
	_ = v145
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int64
	_ = v221
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 1))))
	if v15&int32(2) == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v318
L2:
	;
	v21 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(368))), 0, 4)))
	goto L5
L3:
	;
	goto L4
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 562, 1))))
	if v28&int32(1) != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(120)
	v318 = int32(120)
	goto L1
L6:
	;
	v32 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(368))), 0, 4)))
	goto L9
L7:
	;
	goto L8
L8:
	;
	v38 = int32(1)
	v40 = F__mi_readinfo(m, l0, v38, v38)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(2)
	v318 = int32(2)
	goto L1
L10:
	;
	return int32(0)
L11:
	;
	if v40 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v44 = m.G1
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(368))), 0, 4)))
	goto L15
L13:
	;
	goto L14
L14:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 520, 4)))
	if v50 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v318 = v48
	goto L1
L16:
	;
	v51 = m.T0[v50].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 516, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L10
	} else {
		goto L21
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v51
	goto L18
L20:
	;
	v216 = m.G1
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(368))), 0, 4)))
	goto L52
L21:
	;
	if v55 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v57 = F__mi_mark_file_changed(m, l0)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L10
	} else {
		goto L23
	}
L23:
	;
	if v57 != 0 {
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 304, 4)))
	if v59 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v64 = int64(0)
	v66 = v59
	v67 = int32(64)
	v69 = v4
	goto L28
L26:
	;
	goto L27
L27:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 508, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L10
	} else {
		goto L43
	}
L28:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 152, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v73)>>(uint(v64)%64))&int64(1)) != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 420, 4)))
	v81 = v78 + v67 - int32(40)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v82 + int32(1)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 420, 4)))
	v88 = v87 + v67
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-int32(56))), 0, 1))))
	if v91 == int32(4) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v111 = v66
	goto L32
L32:
	;
	v117 = v64 + int64(1)
	if base.Ui64(v117) < base.Ui64(base.I64_extend_i32_u(v111)) {
		v64 = v117
		v66 = v111
		v67 = v67 + int32(68)
		v69 = v69 + int32(1)
		goto L28
	} else {
		goto L42
	}
L33:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v106 & int32(-4097)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 304, 4)))
	v111 = v110
	goto L32
L34:
	;
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v95 = F__mi_ft_del(m, l0, v69, v60, l1, v94)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L10
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v101 = F__mi_make_key(m, l0, v69, v60, l1, v100)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L10
	} else {
		goto L39
	}
L37:
	;
	if v95 == int32(0) {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L20
L39:
	;
	v103 = m.T0[v99].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v69, v60, v101)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L10
	} else {
		goto L40
	}
L40:
	;
	if v103 != 0 {
		goto L20
	} else {
		goto L41
	}
L41:
	;
	goto L33
L42:
	;
	goto L29
L43:
	;
	if v131 != 0 {
		goto L20
	} else {
		goto L44
	}
L44:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 48, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 48, 4))) = v134 - v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = int32(1033)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 8))) = v141 - int64(1)
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v165 = base.I32_wrap_i64(v145)
	v174 = int32(8)
	v181 = int32(0)
	__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v145) >> (uint(int64(56)) % 64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v145)>>(uint(int64(48))%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v145)>>(uint(int64(40))%64))))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v145)>>(uint(int64(32))%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(4), int32(base.Ui32(v165)>>(uint(int32(24))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v165)>>(uint(int32(16))%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v165)>>(uint(v174)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v165)
	base.Simd_p_v128_store64_lane(m, v13, v174, v181, __sv1, __sv1__h)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
	if v181 <= v185 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v189 = int32(8)
	F__myisam_log_command(m, int32(3), l0, v13+v189, v189, int32(0))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L10
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v196 = F__mi_writeinfo(m, l0, int32(1))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L10
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	if v198 == int32(0) {
		v318 = v181
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	m.T0[v198].(func(*base.Module, int32))(m, v201)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L10
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = int32(0)
	v318 = v181
	goto L1
L52:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v241 = base.I32_wrap_i64(v221)
	v250 = int32(8)
	v257 = int32(0)
	__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v221) >> (uint(int64(56)) % 64))))
	__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v221)>>(uint(int64(48))%64))))
	__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v221)>>(uint(int64(40))%64))))
	__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v221)>>(uint(int64(32))%64))))
	__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(4), int32(base.Ui32(v241)>>(uint(int32(24))%32)))
	__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(5), int32(base.Ui32(v241)>>(uint(int32(16))%32)))
	__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(6), int32(base.Ui32(v241)>>(uint(v250)%32)))
	__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(7), v241)
	base.Simd_p_v128_store64_lane(m, v13, v250, v257, __sv9, __sv9__h)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
	if v257 <= v260 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v264 = int32(8)
	F__myisam_log_command(m, int32(3), l0, v13+v264, v264, int32(0))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L10
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if v220 != int32(123) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L55
L57:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 464, 4)))
	F_mi_report_error(m, int32(126), v274)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L10
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v288 = F__mi_writeinfo(m, l0, int32(1))
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L10
	} else {
		goto L62
	}
L60:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 200, 1))))
	v280 = v278 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 200, 1))) = uint8(v280)
	F__mi_report_crashed(m, l0, int32(8707133), int32(121))
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L10
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v290 | int32(4)
	v294 = m.G1
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294+int32(368))), 0, 4)))
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4))) = v220
	if v220 == int32(120) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 464, 4)))
	F_mi_report_error(m, int32(126), v303)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L10
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v312 = m.G1
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+int32(368))), 0, 4)))
	goto L69
L67:
	;
	v306 = m.G1
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+int32(368))), 0, 4)))
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4))) = int32(126)
	goto L66
L69:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	v318 = v316
	goto L1
}
func F_mi_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int64
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int64
	_ = v239
	var v241 int64
	_ = v241
	var v243 int32
	_ = v243
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v282 int64
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v300 int32
	_ = v300
	var v304 int64
	_ = v304
	var v307 int64
	_ = v307
	var v309 int32
	_ = v309
	var v313 int64
	_ = v313
	var v314 int64
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v334, v334__h uint64
	_, _ = v334, v334__h
	var v338, v338__h uint64
	_, _ = v338, v338__h
	var v342, v342__h uint64
	_, _ = v342, v342__h
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v428 int64
	_ = v428
	var v431, v431__h uint64
	_, _ = v431, v431__h
	var v434 int32
	_ = v434
	var v435, v435__h uint64
	_, _ = v435, v435__h
	var v439, v439__h uint64
	_, _ = v439, v439__h
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int64
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v627 int32
	_ = v627
	var v635 int32
	_ = v635
	var v643 int32
	_ = v643
	v2 = l1
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v2 {
	case 0:
		v520 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))) = uint8(v520)
		v627 = v4
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 1:
		v522 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))) = uint8(v522)
		v627 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	default:
		v627 = v4
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 3:
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
		if v47 != int32(2) {
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 468, 4)))
			if v64 != 0 {
				v627 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
				if v65&int32(16) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v65 & int32(-17)
					v73 = F_end_io_cache(m, l0+int32(376))
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						if v73 != 0 {
							v627 = v73
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
							v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
							if int32(0) <= v635 {
								F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
								mBase = m.M
								v643 = m.ExcPending
								if v643 != 0 {
									return int32(0)
								} else {
									m.G0 = v13 + int32(16)
									return v627
								}
							} else {
								m.G0 = v13 + int32(16)
								return v627
							}
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
							v77 = v75
							v78 = int32(0)
							if v77&int32(50) != 0 {
								v627 = v78
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
								v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
								if int32(0) <= v635 {
									F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
									mBase = m.M
									v643 = m.ExcPending
									if v643 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(16)
										return v627
									}
								} else {
									m.G0 = v13 + int32(16)
									return v627
								}
							} else {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 8)))
								v87 = v85 + int64(1)
								if l2 != 0 {
									v89 = l2
								} else {
									v89 = int32(18129048)
								}
								v90 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))))
								if base.Ui64(v87) < base.Ui64(v90) {
									v92 = v87
								} else {
									v92 = v90
								}
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 628, 4)))
								v102 = F_init_io_cache_ext(m, l0+int32(376), v83, base.I32_wrap_i64(v92), int32(1), int64(0), base.B2i32(v96 != int32(2)), v99&int32(32))
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									if v102 == int32(0) {
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v106 | int32(2)
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v110 & int32(-1025)
									} else {
									}
									v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 644, 1))))
									if v114 == int32(0) {
										v627 = v78
									} else {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 40, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v118
										v627 = int32(0)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
									v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
									if int32(0) <= v635 {
										F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
										mBase = m.M
										v643 = m.ExcPending
										if v643 != 0 {
											return int32(0)
										} else {
											m.G0 = v13 + int32(16)
											return v627
										}
									} else {
										m.G0 = v13 + int32(16)
										return v627
									}
								}
							}
						}
					}
				} else {
					v77 = v65
					v78 = int32(0)
					if v77&int32(50) != 0 {
						v627 = v78
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
						v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
						if int32(0) <= v635 {
							F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
							mBase = m.M
							v643 = m.ExcPending
							if v643 != 0 {
								return int32(0)
							} else {
								m.G0 = v13 + int32(16)
								return v627
							}
						} else {
							m.G0 = v13 + int32(16)
							return v627
						}
					} else {
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 8)))
						v87 = v85 + int64(1)
						if l2 != 0 {
							v89 = l2
						} else {
							v89 = int32(18129048)
						}
						v90 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))))
						if base.Ui64(v87) < base.Ui64(v90) {
							v92 = v87
						} else {
							v92 = v90
						}
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 628, 4)))
						v102 = F_init_io_cache_ext(m, l0+int32(376), v83, base.I32_wrap_i64(v92), int32(1), int64(0), base.B2i32(v96 != int32(2)), v99&int32(32))
						mBase = m.M
						v103 = m.ExcPending
						if v103 != 0 {
							return int32(0)
						} else {
							if v102 == int32(0) {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v106 | int32(2)
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v110 & int32(-1025)
							} else {
							}
							v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 644, 1))))
							if v114 == int32(0) {
								v627 = v78
							} else {
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 40, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v118
								v627 = int32(0)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
							v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
							if int32(0) <= v635 {
								F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
								mBase = m.M
								v643 = m.ExcPending
								if v643 != 0 {
									return int32(0)
								} else {
									m.G0 = v13 + int32(16)
									return v627
								}
							} else {
								m.G0 = v13 + int32(16)
								return v627
							}
						}
					}
				}
			}
		} else {
			v50 = int32(1)
			v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 560, 1))))
			if v51&v50 == int32(0) {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 468, 4)))
				if v64 != 0 {
					v627 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
					v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
					if int32(0) <= v635 {
						F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
						mBase = m.M
						v643 = m.ExcPending
						if v643 != 0 {
							return int32(0)
						} else {
							m.G0 = v13 + int32(16)
							return v627
						}
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
					if v65&int32(16) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v65 & int32(-17)
						v73 = F_end_io_cache(m, l0+int32(376))
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							if v73 != 0 {
								v627 = v73
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
								v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
								if int32(0) <= v635 {
									F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
									mBase = m.M
									v643 = m.ExcPending
									if v643 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(16)
										return v627
									}
								} else {
									m.G0 = v13 + int32(16)
									return v627
								}
							} else {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
								v77 = v75
								v78 = int32(0)
								if v77&int32(50) != 0 {
									v627 = v78
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
									v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
									if int32(0) <= v635 {
										F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
										mBase = m.M
										v643 = m.ExcPending
										if v643 != 0 {
											return int32(0)
										} else {
											m.G0 = v13 + int32(16)
											return v627
										}
									} else {
										m.G0 = v13 + int32(16)
										return v627
									}
								} else {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 8)))
									v87 = v85 + int64(1)
									if l2 != 0 {
										v89 = l2
									} else {
										v89 = int32(18129048)
									}
									v90 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))))
									if base.Ui64(v87) < base.Ui64(v90) {
										v92 = v87
									} else {
										v92 = v90
									}
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 628, 4)))
									v102 = F_init_io_cache_ext(m, l0+int32(376), v83, base.I32_wrap_i64(v92), int32(1), int64(0), base.B2i32(v96 != int32(2)), v99&int32(32))
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										return int32(0)
									} else {
										if v102 == int32(0) {
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v106 | int32(2)
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v110 & int32(-1025)
										} else {
										}
										v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 644, 1))))
										if v114 == int32(0) {
											v627 = v78
										} else {
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 40, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v118
											v627 = int32(0)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
										v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
										if int32(0) <= v635 {
											F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
											mBase = m.M
											v643 = m.ExcPending
											if v643 != 0 {
												return int32(0)
											} else {
												m.G0 = v13 + int32(16)
												return v627
											}
										} else {
											m.G0 = v13 + int32(16)
											return v627
										}
									}
								}
							}
						}
					} else {
						v77 = v65
						v78 = int32(0)
						if v77&int32(50) != 0 {
							v627 = v78
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
							v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
							if int32(0) <= v635 {
								F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
								mBase = m.M
								v643 = m.ExcPending
								if v643 != 0 {
									return int32(0)
								} else {
									m.G0 = v13 + int32(16)
									return v627
								}
							} else {
								m.G0 = v13 + int32(16)
								return v627
							}
						} else {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 8)))
							v87 = v85 + int64(1)
							if l2 != 0 {
								v89 = l2
							} else {
								v89 = int32(18129048)
							}
							v90 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))))
							if base.Ui64(v87) < base.Ui64(v90) {
								v92 = v87
							} else {
								v92 = v90
							}
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 628, 4)))
							v102 = F_init_io_cache_ext(m, l0+int32(376), v83, base.I32_wrap_i64(v92), int32(1), int64(0), base.B2i32(v96 != int32(2)), v99&int32(32))
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								if v102 == int32(0) {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v106 | int32(2)
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v110 & int32(-1025)
								} else {
								}
								v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 644, 1))))
								if v114 == int32(0) {
									v627 = v78
								} else {
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 40, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v118
									v627 = int32(0)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
								v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
								if int32(0) <= v635 {
									F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
									mBase = m.M
									v643 = m.ExcPending
									if v643 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(16)
										return v627
									}
								} else {
									m.G0 = v13 + int32(16)
									return v627
								}
							}
						}
					}
				}
			} else {
				v56 = m.G1
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(2)
				v627 = v50
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			}
		}
	case 4:
		v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
		if v181&int32(18) == int32(0) {
			v627 = v4
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
			v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
			if int32(0) <= v635 {
				F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
				mBase = m.M
				v643 = m.ExcPending
				if v643 != 0 {
					return int32(0)
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v181 & int32(-19)
			v191 = F_end_io_cache(m, l0+int32(376))
			mBase = m.M
			v192 = m.ExcPending
			if v192 != 0 {
				return int32(0)
			} else {
				v627 = v191
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			}
		}
	case 5:
		v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v219 & int32(-5)
		v627 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 6:
		v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v223 | int32(4)
		v627 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 7, 18:
		v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v227 | int32(64)
		v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
		if v231 != 0 {
			v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 324, 4)))
			base.MemoryCopy(m, v232+v233<<(uint(int32(1))%32), v232, v231)
		} else {
		}
		v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 8))) = v239
		v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8))) = v241
		v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v243
		if v2 == int32(18) {
			v627 = int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = int32(843)
			v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v252 | int32(8)
			v627 = int32(0)
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 8, 19:
		v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
		if v256&int32(64) != 0 {
			v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
			if v259 != 0 {
				v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 324, 4)))
				base.MemoryCopy(m, v260, v260+v261<<(uint(int32(1))%32), v259)
			} else {
			}
			v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
			if v2 == int32(19) {
				v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				v276 = v270&int32(4096) | v267&int32(-4097)
			} else {
				v276 = v267
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v276 | int32(4)
			v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v280
			v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v282
			v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v284
			v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
			v288 = v286
		} else {
			v288 = v256
		}
		v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 496, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v288 & int32(-73)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v289
		v627 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 9:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = int32(-1)
		v627 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 12:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4))) = int32(0)
		v627 = v4
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 13:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4))) = int32(64)
		v627 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 14:
		v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
		if v147 == int32(2) {
			v627 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
			v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
			if int32(0) <= v635 {
				F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
				mBase = m.M
				v643 = m.ExcPending
				if v643 != 0 {
					return int32(0)
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
			if v151&int32(50) != 0 {
				v627 = v4
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 19, 1))))
				if v154 != 0 {
					v627 = v4
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
					v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
					if int32(0) <= v635 {
						F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
						mBase = m.M
						v643 = m.ExcPending
						if v643 != 0 {
							return int32(0)
						} else {
							m.G0 = v13 + int32(16)
							return v627
						}
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
					if l2 != 0 {
						v159 = l2
					} else {
						v159 = int32(18129048)
					}
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
					v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 40, 8)))
					v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 628, 4)))
					v168 = F_init_io_cache_ext(m, l0+int32(376), v157, v160, int32(2), v163, int32(1), v165&int32(32))
					mBase = m.M
					v169 = m.ExcPending
					if v169 != 0 {
						return int32(0)
					} else {
						if v168 != 0 {
							v627 = v4
						} else {
							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v170 | int32(16)
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v174 & int32(-3329)
							v627 = int32(0)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
						v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
						if int32(0) <= v635 {
							F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
							mBase = m.M
							v643 = m.ExcPending
							if v643 != 0 {
								return int32(0)
							} else {
								m.G0 = v13 + int32(16)
								return v627
							}
						} else {
							m.G0 = v13 + int32(16)
							return v627
						}
					}
				}
			}
		}
	case 15:
		v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
		if v193&int32(16) == int32(0) {
			v627 = v4
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
			v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
			if int32(0) <= v635 {
				F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
				mBase = m.M
				v643 = m.ExcPending
				if v643 != 0 {
					return int32(0)
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			v201 = F_my_b_flush_io_cache(m, l0+int32(376), int32(1))
			mBase = m.M
			v202 = m.ExcPending
			if v202 != 0 {
				return int32(0)
			} else {
				if v201 == int32(0) {
					v627 = v4
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
					v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
					if int32(0) <= v635 {
						F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
						mBase = m.M
						v643 = m.ExcPending
						if v643 != 0 {
							return int32(0)
						} else {
							m.G0 = v13 + int32(16)
							return v627
						}
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 464, 4)))
					F_mi_report_error(m, int32(126), v207)
					mBase = m.M
					v209 = m.ExcPending
					if v209 != 0 {
						return int32(0)
					} else {
						v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 200, 1))))
						v213 = v211 | int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 200, 1))) = uint8(v213)
						F__mi_report_crashed(m, l0, int32(8707352), int32(171))
						mBase = m.M
						v218 = m.ExcPending
						if v218 != 0 {
							return int32(0)
						} else {
							v627 = v201
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
							v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
							if int32(0) <= v635 {
								F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
								mBase = m.M
								v643 = m.ExcPending
								if v643 != 0 {
									return int32(0)
								} else {
									m.G0 = v13 + int32(16)
									return v627
								}
							} else {
								m.G0 = v13 + int32(16)
								return v627
							}
						}
					}
				}
			}
		}
	case 16:
		v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
		if v300 == int32(2) {
			v627 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
			v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
			if int32(0) <= v635 {
				F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
				mBase = m.M
				v643 = m.ExcPending
				if v643 != 0 {
					return int32(0)
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 8)))
			if v304 == int64(0) {
				v627 = v4
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				if v307 != v304 {
					v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v309 | int32(1)
					v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					v314 = v313
				} else {
					v314 = v304
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 8))) = v314
				v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 639, 1))))
				if v316 != 0 {
				} else {
					v317 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 639, 1))) = uint8(v317)
					v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 1))))
					v321 = v319 | int32(9)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 1))) = uint8(v321)
					v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 640, 1))))
					if v323 != 0 {
					} else {
						v324 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 640, 1))) = uint8(v324)
						v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4))) = v326 + v324
					}
				}
				v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 48, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 8))) = v331
				base.Simd_p_fx92(m, v330, v15)
				v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
				v347 = F_mi_state_info_write(m, v345, v15, int32(3))
				mBase = m.M
				v348 = m.ExcPending
				if v348 != 0 {
					return int32(0)
				} else {
					v627 = v347
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
					v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
					if int32(0) <= v635 {
						F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
						mBase = m.M
						v643 = m.ExcPending
						if v643 != 0 {
							return int32(0)
						} else {
							m.G0 = v13 + int32(16)
							return v627
						}
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				}
			}
		}
	case 17:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = int32(843)
		v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v252 | int32(8)
		v627 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 20:
		v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
		if v120&int32(2) == int32(0) {
			v627 = v4
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
			v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
			if int32(0) <= v635 {
				F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
				mBase = m.M
				v643 = m.ExcPending
				if v643 != 0 {
					return int32(0)
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
			v128 = int32(1)
			v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
			v135 = F_reinit_io_cache(m, l0+int32(376), v128, v129, int32(base.Ui32(v130)>>(uint(int32(10))%32))&v128)
			mBase = m.M
			v136 = m.ExcPending
			if v136 != 0 {
				return int32(0)
			} else {
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v137 & int32(-1025)
				v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 644, 1))))
				if v141 == int32(0) {
					v627 = v4
				} else {
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 40, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v145
					v627 = int32(0)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			}
		}
	case 21:
		v349 = int32(18968660)
		v350 = F___pthread_mutex_lock(m, v349)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 556, 4))) = int32(0)
		v354 = F___pthread_mutex_unlock(m, v349)
		mBase = m.M
		v627 = v4
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 22, 53:
		v407 = v15 + int32(764)
		v408 = F___pthread_mutex_lock(m, v407)
		mBase = m.M
		v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 642, 1))))
		if v409 != 0 {
			v458 = v4
			v461 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 545, 1))) = uint8(v461)
			F__mi_decrement_open_count(m, l0)
			mBase = m.M
			v464 = m.ExcPending
			if v464 != 0 {
				return int32(0)
			} else {
				v465 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 545, 1))) = uint8(v465)
				v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 641, 1))))
				if v467 == v465 {
					v511 = v458
					v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
					if v513 != 0 {
						v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
						mBase = m.M
						v518 = m.ExcPending
						if v518 != 0 {
							return int32(0)
						} else {
							v519 = F___pthread_mutex_unlock(m, v407)
							mBase = m.M
							v627 = v511
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
							v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
							if int32(0) <= v635 {
								F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
								mBase = m.M
								v643 = m.ExcPending
								if v643 != 0 {
									return int32(0)
								} else {
									m.G0 = v13 + int32(16)
									return v627
								}
							} else {
								m.G0 = v13 + int32(16)
								return v627
							}
						}
					} else {
						v519 = F___pthread_mutex_unlock(m, v407)
						mBase = m.M
						v627 = v511
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
						v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
						if int32(0) <= v635 {
							F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
							mBase = m.M
							v643 = m.ExcPending
							if v643 != 0 {
								return int32(0)
							} else {
								m.G0 = v13 + int32(16)
								return v627
							}
						} else {
							m.G0 = v13 + int32(16)
							return v627
						}
					}
				} else {
					v470 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 641, 1))) = uint8(v470)
					v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
					v474 = F_my_sync(m, v472, v470)
					mBase = m.M
					v475 = m.ExcPending
					if v475 != 0 {
						return int32(0)
					} else {
						if v474 != 0 {
							v476 = m.G1
							v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476+int32(368))), 0, 4)))
							v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
							v481 = v480
						} else {
							v481 = v458
						}
						v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
						v484 = F_my_sync(m, v482, int32(0))
						mBase = m.M
						v485 = m.ExcPending
						if v485 != 0 {
							return int32(0)
						} else {
							if v484 != 0 {
								v486 = m.G1
								v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486+int32(368))), 0, 4)))
								v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
								v491 = v490
							} else {
								v491 = v481
							}
							if v491 == int32(0) {
								v511 = int32(0)
								v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
								if v513 != 0 {
									v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
									mBase = m.M
									v518 = m.ExcPending
									if v518 != 0 {
										return int32(0)
									} else {
										v519 = F___pthread_mutex_unlock(m, v407)
										mBase = m.M
										v627 = v511
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
										v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
										if int32(0) <= v635 {
											F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
											mBase = m.M
											v643 = m.ExcPending
											if v643 != 0 {
												return int32(0)
											} else {
												m.G0 = v13 + int32(16)
												return v627
											}
										} else {
											m.G0 = v13 + int32(16)
											return v627
										}
									}
								} else {
									v519 = F___pthread_mutex_unlock(m, v407)
									mBase = m.M
									v627 = v511
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
									v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
									if int32(0) <= v635 {
										F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
										mBase = m.M
										v643 = m.ExcPending
										if v643 != 0 {
											return int32(0)
										} else {
											m.G0 = v13 + int32(16)
											return v627
										}
									} else {
										m.G0 = v13 + int32(16)
										return v627
									}
								}
							} else {
								v495 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 639, 1))) = uint8(v495)
								v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 464, 4)))
								F_mi_report_error(m, int32(126), v499)
								mBase = m.M
								v501 = m.ExcPending
								if v501 != 0 {
									return int32(0)
								} else {
									v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 200, 1))))
									v505 = v503 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 200, 1))) = uint8(v505)
									F__mi_report_crashed(m, l0, int32(8707352), int32(334))
									mBase = m.M
									v510 = m.ExcPending
									if v510 != 0 {
										return int32(0)
									} else {
										v511 = v491
										v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
										if v513 != 0 {
											v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
											mBase = m.M
											v518 = m.ExcPending
											if v518 != 0 {
												return int32(0)
											} else {
												v519 = F___pthread_mutex_unlock(m, v407)
												mBase = m.M
												v627 = v511
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
												v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
												if int32(0) <= v635 {
													F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
													mBase = m.M
													v643 = m.ExcPending
													if v643 != 0 {
														return int32(0)
													} else {
														m.G0 = v13 + int32(16)
														return v627
													}
												} else {
													m.G0 = v13 + int32(16)
													return v627
												}
											}
										} else {
											v519 = F___pthread_mutex_unlock(m, v407)
											mBase = m.M
											v627 = v511
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
											v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
											if int32(0) <= v635 {
												F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
												mBase = m.M
												v643 = m.ExcPending
												if v643 != 0 {
													return int32(0)
												} else {
													m.G0 = v13 + int32(16)
													return v627
												}
											} else {
												m.G0 = v13 + int32(16)
												return v627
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
			v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 472, 4)))
			v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
			v415 = F_flush_key_blocks(m, v410, v411, v15+int32(480), int32(0))
			mBase = m.M
			v416 = m.ExcPending
			if v416 != 0 {
				return int32(0)
			} else {
				if v415 != 0 {
					v417 = m.G1
					v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(368))), 0, 4)))
					v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 4)))
					v422 = v421
				} else {
					v422 = v4
				}
				v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v423 != l0+int32(8) {
					v458 = v422
					v461 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 545, 1))) = uint8(v461)
					F__mi_decrement_open_count(m, l0)
					mBase = m.M
					v464 = m.ExcPending
					if v464 != 0 {
						return int32(0)
					} else {
						v465 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 545, 1))) = uint8(v465)
						v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 641, 1))))
						if v467 == v465 {
							v511 = v458
							v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
							if v513 != 0 {
								v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
								mBase = m.M
								v518 = m.ExcPending
								if v518 != 0 {
									return int32(0)
								} else {
									v519 = F___pthread_mutex_unlock(m, v407)
									mBase = m.M
									v627 = v511
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
									v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
									if int32(0) <= v635 {
										F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
										mBase = m.M
										v643 = m.ExcPending
										if v643 != 0 {
											return int32(0)
										} else {
											m.G0 = v13 + int32(16)
											return v627
										}
									} else {
										m.G0 = v13 + int32(16)
										return v627
									}
								}
							} else {
								v519 = F___pthread_mutex_unlock(m, v407)
								mBase = m.M
								v627 = v511
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
								v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
								if int32(0) <= v635 {
									F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
									mBase = m.M
									v643 = m.ExcPending
									if v643 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(16)
										return v627
									}
								} else {
									m.G0 = v13 + int32(16)
									return v627
								}
							}
						} else {
							v470 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 641, 1))) = uint8(v470)
							v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
							v474 = F_my_sync(m, v472, v470)
							mBase = m.M
							v475 = m.ExcPending
							if v475 != 0 {
								return int32(0)
							} else {
								if v474 != 0 {
									v476 = m.G1
									v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476+int32(368))), 0, 4)))
									v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
									v481 = v480
								} else {
									v481 = v458
								}
								v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
								v484 = F_my_sync(m, v482, int32(0))
								mBase = m.M
								v485 = m.ExcPending
								if v485 != 0 {
									return int32(0)
								} else {
									if v484 != 0 {
										v486 = m.G1
										v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486+int32(368))), 0, 4)))
										v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
										v491 = v490
									} else {
										v491 = v481
									}
									if v491 == int32(0) {
										v511 = int32(0)
										v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
										if v513 != 0 {
											v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
											mBase = m.M
											v518 = m.ExcPending
											if v518 != 0 {
												return int32(0)
											} else {
												v519 = F___pthread_mutex_unlock(m, v407)
												mBase = m.M
												v627 = v511
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
												v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
												if int32(0) <= v635 {
													F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
													mBase = m.M
													v643 = m.ExcPending
													if v643 != 0 {
														return int32(0)
													} else {
														m.G0 = v13 + int32(16)
														return v627
													}
												} else {
													m.G0 = v13 + int32(16)
													return v627
												}
											}
										} else {
											v519 = F___pthread_mutex_unlock(m, v407)
											mBase = m.M
											v627 = v511
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
											v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
											if int32(0) <= v635 {
												F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
												mBase = m.M
												v643 = m.ExcPending
												if v643 != 0 {
													return int32(0)
												} else {
													m.G0 = v13 + int32(16)
													return v627
												}
											} else {
												m.G0 = v13 + int32(16)
												return v627
											}
										}
									} else {
										v495 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 639, 1))) = uint8(v495)
										v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 464, 4)))
										F_mi_report_error(m, int32(126), v499)
										mBase = m.M
										v501 = m.ExcPending
										if v501 != 0 {
											return int32(0)
										} else {
											v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 200, 1))))
											v505 = v503 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 200, 1))) = uint8(v505)
											F__mi_report_crashed(m, l0, int32(8707352), int32(334))
											mBase = m.M
											v510 = m.ExcPending
											if v510 != 0 {
												return int32(0)
											} else {
												v511 = v491
												v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
												if v513 != 0 {
													v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
													mBase = m.M
													v518 = m.ExcPending
													if v518 != 0 {
														return int32(0)
													} else {
														v519 = F___pthread_mutex_unlock(m, v407)
														mBase = m.M
														v627 = v511
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
														v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
														if int32(0) <= v635 {
															F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
															mBase = m.M
															v643 = m.ExcPending
															if v643 != 0 {
																return int32(0)
															} else {
																m.G0 = v13 + int32(16)
																return v627
															}
														} else {
															m.G0 = v13 + int32(16)
															return v627
														}
													}
												} else {
													v519 = F___pthread_mutex_unlock(m, v407)
													mBase = m.M
													v627 = v511
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
													v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
													if int32(0) <= v635 {
														F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
														mBase = m.M
														v643 = m.ExcPending
														if v643 != 0 {
															return int32(0)
														} else {
															m.G0 = v13 + int32(16)
															return v627
														}
													} else {
														m.G0 = v13 + int32(16)
														return v627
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
					v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 48, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 72, 8))) = v428
					v434 = int32(16)
					base.Simd_p_fx92(m, v423, v427)
					v442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
					if v442&v434 != 0 {
						v448 = F_my_b_flush_io_cache(m, l0+int32(376), int32(0))
						mBase = m.M
						v449 = m.ExcPending
						if v449 != 0 {
							return int32(0)
						} else {
							if v448 != 0 {
								v450 = v448
							} else {
								v450 = v422
							}
							v451 = v450
							v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
							v455 = F_mi_state_info_write(m, v453, v15, int32(1))
							mBase = m.M
							v456 = m.ExcPending
							if v456 != 0 {
								return int32(0)
							} else {
								if v455 != 0 {
									v457 = v455
								} else {
									v457 = v451
								}
								v458 = v457
								v461 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 545, 1))) = uint8(v461)
								F__mi_decrement_open_count(m, l0)
								mBase = m.M
								v464 = m.ExcPending
								if v464 != 0 {
									return int32(0)
								} else {
									v465 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 545, 1))) = uint8(v465)
									v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 641, 1))))
									if v467 == v465 {
										v511 = v458
										v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
										if v513 != 0 {
											v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
											mBase = m.M
											v518 = m.ExcPending
											if v518 != 0 {
												return int32(0)
											} else {
												v519 = F___pthread_mutex_unlock(m, v407)
												mBase = m.M
												v627 = v511
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
												v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
												if int32(0) <= v635 {
													F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
													mBase = m.M
													v643 = m.ExcPending
													if v643 != 0 {
														return int32(0)
													} else {
														m.G0 = v13 + int32(16)
														return v627
													}
												} else {
													m.G0 = v13 + int32(16)
													return v627
												}
											}
										} else {
											v519 = F___pthread_mutex_unlock(m, v407)
											mBase = m.M
											v627 = v511
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
											v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
											if int32(0) <= v635 {
												F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
												mBase = m.M
												v643 = m.ExcPending
												if v643 != 0 {
													return int32(0)
												} else {
													m.G0 = v13 + int32(16)
													return v627
												}
											} else {
												m.G0 = v13 + int32(16)
												return v627
											}
										}
									} else {
										v470 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 641, 1))) = uint8(v470)
										v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
										v474 = F_my_sync(m, v472, v470)
										mBase = m.M
										v475 = m.ExcPending
										if v475 != 0 {
											return int32(0)
										} else {
											if v474 != 0 {
												v476 = m.G1
												v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476+int32(368))), 0, 4)))
												v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
												v481 = v480
											} else {
												v481 = v458
											}
											v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
											v484 = F_my_sync(m, v482, int32(0))
											mBase = m.M
											v485 = m.ExcPending
											if v485 != 0 {
												return int32(0)
											} else {
												if v484 != 0 {
													v486 = m.G1
													v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486+int32(368))), 0, 4)))
													v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
													v491 = v490
												} else {
													v491 = v481
												}
												if v491 == int32(0) {
													v511 = int32(0)
													v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
													if v513 != 0 {
														v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
														mBase = m.M
														v518 = m.ExcPending
														if v518 != 0 {
															return int32(0)
														} else {
															v519 = F___pthread_mutex_unlock(m, v407)
															mBase = m.M
															v627 = v511
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
															v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
															if int32(0) <= v635 {
																F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
																mBase = m.M
																v643 = m.ExcPending
																if v643 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v13 + int32(16)
																	return v627
																}
															} else {
																m.G0 = v13 + int32(16)
																return v627
															}
														}
													} else {
														v519 = F___pthread_mutex_unlock(m, v407)
														mBase = m.M
														v627 = v511
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
														v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
														if int32(0) <= v635 {
															F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
															mBase = m.M
															v643 = m.ExcPending
															if v643 != 0 {
																return int32(0)
															} else {
																m.G0 = v13 + int32(16)
																return v627
															}
														} else {
															m.G0 = v13 + int32(16)
															return v627
														}
													}
												} else {
													v495 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 639, 1))) = uint8(v495)
													v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 464, 4)))
													F_mi_report_error(m, int32(126), v499)
													mBase = m.M
													v501 = m.ExcPending
													if v501 != 0 {
														return int32(0)
													} else {
														v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 200, 1))))
														v505 = v503 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 200, 1))) = uint8(v505)
														F__mi_report_crashed(m, l0, int32(8707352), int32(334))
														mBase = m.M
														v510 = m.ExcPending
														if v510 != 0 {
															return int32(0)
														} else {
															v511 = v491
															v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
															if v513 != 0 {
																v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
																mBase = m.M
																v518 = m.ExcPending
																if v518 != 0 {
																	return int32(0)
																} else {
																	v519 = F___pthread_mutex_unlock(m, v407)
																	mBase = m.M
																	v627 = v511
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
																	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
																	if int32(0) <= v635 {
																		F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
																		mBase = m.M
																		v643 = m.ExcPending
																		if v643 != 0 {
																			return int32(0)
																		} else {
																			m.G0 = v13 + int32(16)
																			return v627
																		}
																	} else {
																		m.G0 = v13 + int32(16)
																		return v627
																	}
																}
															} else {
																v519 = F___pthread_mutex_unlock(m, v407)
																mBase = m.M
																v627 = v511
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
																v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
																if int32(0) <= v635 {
																	F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
																	mBase = m.M
																	v643 = m.ExcPending
																	if v643 != 0 {
																		return int32(0)
																	} else {
																		m.G0 = v13 + int32(16)
																		return v627
																	}
																} else {
																	m.G0 = v13 + int32(16)
																	return v627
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
						v451 = v422
						v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
						v455 = F_mi_state_info_write(m, v453, v15, int32(1))
						mBase = m.M
						v456 = m.ExcPending
						if v456 != 0 {
							return int32(0)
						} else {
							if v455 != 0 {
								v457 = v455
							} else {
								v457 = v451
							}
							v458 = v457
							v461 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 545, 1))) = uint8(v461)
							F__mi_decrement_open_count(m, l0)
							mBase = m.M
							v464 = m.ExcPending
							if v464 != 0 {
								return int32(0)
							} else {
								v465 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 545, 1))) = uint8(v465)
								v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 641, 1))))
								if v467 == v465 {
									v511 = v458
									v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
									if v513 != 0 {
										v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
										mBase = m.M
										v518 = m.ExcPending
										if v518 != 0 {
											return int32(0)
										} else {
											v519 = F___pthread_mutex_unlock(m, v407)
											mBase = m.M
											v627 = v511
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
											v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
											if int32(0) <= v635 {
												F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
												mBase = m.M
												v643 = m.ExcPending
												if v643 != 0 {
													return int32(0)
												} else {
													m.G0 = v13 + int32(16)
													return v627
												}
											} else {
												m.G0 = v13 + int32(16)
												return v627
											}
										}
									} else {
										v519 = F___pthread_mutex_unlock(m, v407)
										mBase = m.M
										v627 = v511
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
										v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
										if int32(0) <= v635 {
											F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
											mBase = m.M
											v643 = m.ExcPending
											if v643 != 0 {
												return int32(0)
											} else {
												m.G0 = v13 + int32(16)
												return v627
											}
										} else {
											m.G0 = v13 + int32(16)
											return v627
										}
									}
								} else {
									v470 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 641, 1))) = uint8(v470)
									v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
									v474 = F_my_sync(m, v472, v470)
									mBase = m.M
									v475 = m.ExcPending
									if v475 != 0 {
										return int32(0)
									} else {
										if v474 != 0 {
											v476 = m.G1
											v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476+int32(368))), 0, 4)))
											v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
											v481 = v480
										} else {
											v481 = v458
										}
										v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
										v484 = F_my_sync(m, v482, int32(0))
										mBase = m.M
										v485 = m.ExcPending
										if v485 != 0 {
											return int32(0)
										} else {
											if v484 != 0 {
												v486 = m.G1
												v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486+int32(368))), 0, 4)))
												v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
												v491 = v490
											} else {
												v491 = v481
											}
											if v491 == int32(0) {
												v511 = int32(0)
												v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
												if v513 != 0 {
													v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
													mBase = m.M
													v518 = m.ExcPending
													if v518 != 0 {
														return int32(0)
													} else {
														v519 = F___pthread_mutex_unlock(m, v407)
														mBase = m.M
														v627 = v511
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
														v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
														if int32(0) <= v635 {
															F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
															mBase = m.M
															v643 = m.ExcPending
															if v643 != 0 {
																return int32(0)
															} else {
																m.G0 = v13 + int32(16)
																return v627
															}
														} else {
															m.G0 = v13 + int32(16)
															return v627
														}
													}
												} else {
													v519 = F___pthread_mutex_unlock(m, v407)
													mBase = m.M
													v627 = v511
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
													v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
													if int32(0) <= v635 {
														F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
														mBase = m.M
														v643 = m.ExcPending
														if v643 != 0 {
															return int32(0)
														} else {
															m.G0 = v13 + int32(16)
															return v627
														}
													} else {
														m.G0 = v13 + int32(16)
														return v627
													}
												}
											} else {
												v495 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 639, 1))) = uint8(v495)
												v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 464, 4)))
												F_mi_report_error(m, int32(126), v499)
												mBase = m.M
												v501 = m.ExcPending
												if v501 != 0 {
													return int32(0)
												} else {
													v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 200, 1))))
													v505 = v503 | int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 200, 1))) = uint8(v505)
													F__mi_report_crashed(m, l0, int32(8707352), int32(334))
													mBase = m.M
													v510 = m.ExcPending
													if v510 != 0 {
														return int32(0)
													} else {
														v511 = v491
														v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 312, 4)))
														if v513 != 0 {
															v517 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
															mBase = m.M
															v518 = m.ExcPending
															if v518 != 0 {
																return int32(0)
															} else {
																v519 = F___pthread_mutex_unlock(m, v407)
																mBase = m.M
																v627 = v511
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
																v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
																if int32(0) <= v635 {
																	F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
																	mBase = m.M
																	v643 = m.ExcPending
																	if v643 != 0 {
																		return int32(0)
																	} else {
																		m.G0 = v13 + int32(16)
																		return v627
																	}
																} else {
																	m.G0 = v13 + int32(16)
																	return v627
																}
															}
														} else {
															v519 = F___pthread_mutex_unlock(m, v407)
															mBase = m.M
															v627 = v511
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
															v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
															if int32(0) <= v635 {
																F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
																mBase = m.M
																v643 = m.ExcPending
																if v643 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v13 + int32(16)
																	return v627
																}
															} else {
																m.G0 = v13 + int32(16)
																return v627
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
	case 23:
		v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 19, 1))))
		if v524 != 0 {
			v627 = v4
		} else {
			v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v525 | int32(32)
			v627 = int32(0)
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 24:
		v16 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v16)
		v18 = int64(-1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 8))) = v18
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = int32(0)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
		if v24&int32(2) != 0 {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
			v30 = int32(1)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
			v37 = F_reinit_io_cache(m, l0+int32(376), v30, int64(0), int32(base.Ui32(v32)>>(uint(int32(10))%32))&v30)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v41&int32(1) | int32(48)
				v627 = v4
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			}
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v41&int32(1) | int32(48)
			v627 = v4
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
			v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
			if int32(0) <= v635 {
				F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
				mBase = m.M
				v643 = m.ExcPending
				if v643 != 0 {
					return int32(0)
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		}
	case 27:
		v355 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 640, 1))) = uint8(v355)
		v357 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 645, 1))) = uint8(v357)
		v359 = F__mi_mark_file_changed(m, l0)
		mBase = m.M
		v360 = m.ExcPending
		if v360 != 0 {
			return int32(0)
		} else {
			v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 642, 1))))
			if v361 != 0 {
				v627 = v4
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				v363 = F___pthread_mutex_lock(m, int32(18968660))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 556, 4))) = int32(0)
				v367 = v15 + int32(764)
				v368 = F___pthread_mutex_lock(m, v367)
				mBase = m.M
				v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 472, 4)))
				v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
				if v2 == int32(27) {
					v377 = int32(2)
				} else {
					v377 = int32(1)
				}
				v378 = F_flush_key_blocks(m, v369, v370, v15+int32(480), v377)
				mBase = m.M
				v379 = m.ExcPending
				if v379 != 0 {
					return int32(0)
				} else {
					if v378 != 0 {
						v380 = m.G1
						v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+int32(368))), 0, 4)))
						v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
						v385 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 639, 1))) = uint8(v385)
						v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 464, 4)))
						F_mi_report_error(m, int32(126), v389)
						mBase = m.M
						v391 = m.ExcPending
						if v391 != 0 {
							return int32(0)
						} else {
							v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 200, 1))))
							v395 = v393 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 200, 1))) = uint8(v395)
							F__mi_report_crashed(m, l0, int32(8707352), int32(289))
							mBase = m.M
							v400 = m.ExcPending
							if v400 != 0 {
								return int32(0)
							} else {
								v402 = v384
								v403 = F___pthread_mutex_unlock(m, v367)
								mBase = m.M
								v405 = F___pthread_mutex_unlock(m, int32(18968660))
								mBase = m.M
								v627 = v402
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
								v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
								if int32(0) <= v635 {
									F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
									mBase = m.M
									v643 = m.ExcPending
									if v643 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(16)
										return v627
									}
								} else {
									m.G0 = v13 + int32(16)
									return v627
								}
							}
						}
					} else {
						v402 = v4
						v403 = F___pthread_mutex_unlock(m, v367)
						mBase = m.M
						v405 = F___pthread_mutex_unlock(m, int32(18968660))
						mBase = m.M
						v627 = v402
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
						v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
						if int32(0) <= v635 {
							F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
							mBase = m.M
							v643 = m.ExcPending
							if v643 != 0 {
								return int32(0)
							} else {
								m.G0 = v13 + int32(16)
								return v627
							}
						} else {
							m.G0 = v13 + int32(16)
							return v627
						}
					}
				}
			}
		}
	case 28:
		v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 632, 4)))
		if v178 != int32(1) {
			v627 = v4
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
			v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
			if int32(0) <= v635 {
				F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
				mBase = m.M
				v643 = m.ExcPending
				if v643 != 0 {
					return int32(0)
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
			if v181&int32(18) == int32(0) {
				v627 = v4
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v181 & int32(-19)
				v191 = F_end_io_cache(m, l0+int32(376))
				mBase = m.M
				v192 = m.ExcPending
				if v192 != 0 {
					return int32(0)
				} else {
					v627 = v191
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
					v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
					if int32(0) <= v635 {
						F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
						mBase = m.M
						v643 = m.ExcPending
						if v643 != 0 {
							return int32(0)
						} else {
							m.G0 = v13 + int32(16)
							return v627
						}
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				}
			}
		}
	case 29:
		v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4))) = v529
		v627 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 30, 31:
		v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 304, 4)))
		if v531 == int32(0) {
			v627 = v4
		} else {
			if v2 != int32(30) {
				v539 = int32(6)
				v540 = v15
				v542 = v4
				for {
					v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 420, 4)))
					v548 = v547 + v539
					v549 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 2))))
					v551 = v549 & int32(65534)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 2))) = uint16(v551)
					v556 = v542 + int32(1)
					v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 304, 4)))
					if base.Ui32(v556) < base.Ui32(v558) {
						v539 = v539 + int32(68)
						v540 = v557
						v542 = v556
						continue
					} else {
						break
					}
					break
				}
				v627 = v4
			} else {
				v563 = int32(6)
				v564 = v15
				v566 = v4
				for {
					v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 420, 4)))
					v572 = v571 + v563
					v573 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 2))))
					v574 = int32(1)
					v575 = v573 | v574
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 2))) = uint16(v575)
					v580 = v566 + v574
					v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 304, 4)))
					if base.Ui32(v580) < base.Ui32(v582) {
						v563 = v563 + int32(68)
						v564 = v581
						v566 = v580
						continue
					} else {
						break
					}
					break
				}
				v627 = v4
			}
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 33:
		v585 = v15 + int32(764)
		v586 = F___pthread_mutex_lock(m, v585)
		mBase = m.M
		v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 468, 4)))
		if v587 != 0 {
			v600 = v4
			v601 = F___pthread_mutex_unlock(m, v585)
			mBase = m.M
			v627 = v600
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
			v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
			if int32(0) <= v635 {
				F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
				mBase = m.M
				v643 = m.ExcPending
				if v643 != 0 {
					return int32(0)
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			v588 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 8)))
			v589 = F_mi_dynmap_file(m, l0, v588)
			mBase = m.M
			v590 = m.ExcPending
			if v590 != 0 {
				return int32(0)
			} else {
				if v589 == int32(0) {
					v600 = v4
				} else {
					v593 = m.G1
					v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 4)))
					v595 = m.G1
					v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4))) = v594
					v600 = v594
				}
				v601 = F___pthread_mutex_unlock(m, v585)
				mBase = m.M
				v627 = v600
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			}
		}
	case 36:
		v603 = v15 + int32(764)
		v604 = F___pthread_mutex_lock(m, v603)
		mBase = m.M
		v605 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 636, 1))) = uint8(v605)
		v607 = F___pthread_mutex_unlock(m, v603)
		mBase = m.M
		v627 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	case 42:
		v363 = F___pthread_mutex_lock(m, int32(18968660))
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 556, 4))) = int32(0)
		v367 = v15 + int32(764)
		v368 = F___pthread_mutex_lock(m, v367)
		mBase = m.M
		v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 472, 4)))
		v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4)))
		if v2 == int32(27) {
			v377 = int32(2)
		} else {
			v377 = int32(1)
		}
		v378 = F_flush_key_blocks(m, v369, v370, v15+int32(480), v377)
		mBase = m.M
		v379 = m.ExcPending
		if v379 != 0 {
			return int32(0)
		} else {
			if v378 != 0 {
				v380 = m.G1
				v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+int32(368))), 0, 4)))
				v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
				v385 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 639, 1))) = uint8(v385)
				v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 464, 4)))
				F_mi_report_error(m, int32(126), v389)
				mBase = m.M
				v391 = m.ExcPending
				if v391 != 0 {
					return int32(0)
				} else {
					v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 200, 1))))
					v395 = v393 | int32(2)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 200, 1))) = uint8(v395)
					F__mi_report_crashed(m, l0, int32(8707352), int32(289))
					mBase = m.M
					v400 = m.ExcPending
					if v400 != 0 {
						return int32(0)
					} else {
						v402 = v384
						v403 = F___pthread_mutex_unlock(m, v367)
						mBase = m.M
						v405 = F___pthread_mutex_unlock(m, int32(18968660))
						mBase = m.M
						v627 = v402
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
						v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
						if int32(0) <= v635 {
							F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
							mBase = m.M
							v643 = m.ExcPending
							if v643 != 0 {
								return int32(0)
							} else {
								m.G0 = v13 + int32(16)
								return v627
							}
						} else {
							m.G0 = v13 + int32(16)
							return v627
						}
					}
				}
			} else {
				v402 = v4
				v403 = F___pthread_mutex_unlock(m, v367)
				mBase = m.M
				v405 = F___pthread_mutex_unlock(m, int32(18968660))
				mBase = m.M
				v627 = v402
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
				v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				if int32(0) <= v635 {
					F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
					mBase = m.M
					v643 = m.ExcPending
					if v643 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v627
					}
				} else {
					m.G0 = v13 + int32(16)
					return v627
				}
			}
		}
	case 47:
		v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4))) = v608 & int32(-2049)
		v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4))) = v612 & int32(-3)
		v627 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v2)
		v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
		if int32(0) <= v635 {
			F__myisam_log_command(m, int32(5), l0, v13+int32(15), int32(1), v627)
			mBase = m.M
			v643 = m.ExcPending
			if v643 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v627
			}
		} else {
			m.G0 = v13 + int32(16)
			return v627
		}
	}
}
func F_mi_mmap_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 644, 1))))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v173
L2:
	;
	v10 = v7 + int32(804)
	v13 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v13 != int32(10) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v82 = v7
	goto L4
L4:
	;
	v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 796, 4))))
	if base.Ui64(l3+base.I64_extend_i32_u(l2)) <= base.Ui64(v83) {
		goto L30
	} else {
		goto L31
	}
L5:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v82 = v81
	goto L4
L6:
	;
	goto L5
L7:
	;
	v18 = int32(-100)
	goto L8
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v20 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v33 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v33 != int32(10) {
		goto L6
	} else {
		goto L16
	}
L10:
	;
	goto L9
L11:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v23 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v24 = base.AtomicFence(m)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v25 == int32(0) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v28 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v29 = base.AtomicFence(m)
	v31 = v18 + int32(2)
	if v31 != 0 {
		v18 = v31
		goto L8
	} else {
		goto L15
	}
L15:
	;
	goto L10
L16:
	;
	goto L17
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v40 = int32(2147483647)
	if v39&v40 != v40 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L6
L19:
	;
	v75 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v75 == int32(10) {
		goto L17
	} else {
		goto L29
	}
L20:
	;
	goto L21
L21:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v51 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v47, v47+int32(1))
	if v47 != v51 {
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v53 = int32(-1)
	v55 = base.AtomicRmwCmpxchg32(m, v10, int32(0), v39, v53)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v58 = F___timedwait(m, v10, v53)
	mBase = m.M
	goto L24
L23:
	;
	goto L22
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v66 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v62, v62-int32(1))
	if v62 != v66 {
		goto L24
	} else {
		goto L26
	}
L25:
	;
	if v58 == int32(0) {
		goto L19
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	if v58 != int32(27) {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	goto L19
L29:
	;
	goto L18
L30:
	;
	if l2 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 644, 1))))
	if v132 != 0 {
		goto L50
	} else {
		goto L51
	}
L33:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 468, 4)))
	base.MemoryCopy(m, l1, v87+base.I32_wrap_i64(l3), l2)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v91 = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 644, 1))))
	if v93 == v91 {
		v173 = v91
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v97 = v92 + int32(804)
	goto L38
L37:
	;
	return int32(0)
L38:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v109 = int32(1)
	v113 = v108 & int32(2147483647)
	if v113 != v109 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v120 != 0 {
		goto L47
	} else {
		goto L48
	}
L40:
	;
	v116 = v108 - v109
	goto L42
L41:
	;
	v116 = int32(0)
	goto L42
L42:
	;
	if v113 != int32(2147483647) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v120 = v116
	goto L45
L44:
	;
	v120 = int32(0)
	goto L45
L45:
	;
	v122 = base.AtomicRmwCmpxchg32(m, v97, int32(0), v108, v120)
	if v122 != v108 {
		goto L38
	} else {
		goto L46
	}
L46:
	;
	goto L39
L47:
	;
	goto L37
L48:
	;
	v124 = int32(0)
	if base.B2i32(v107 == v124)&base.B2i32(v124 <= v108) != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	F___wasilibc_futex_wake_wasix(m, v97, v113)
	mBase = m.M
	goto L47
L50:
	;
	v134 = v82 + int32(804)
	goto L54
L51:
	;
	goto L52
L52:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v168 = F_my_pread(m, v167, l1, l2, l3, l4)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L66
	} else {
		goto L67
	}
L53:
	;
	goto L52
L54:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v146 = int32(1)
	v150 = v145 & int32(2147483647)
	if v150 != v146 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v157 != 0 {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v153 = v145 - v146
	goto L58
L57:
	;
	v153 = int32(0)
	goto L58
L58:
	;
	if v150 != int32(2147483647) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v157 = v153
	goto L61
L60:
	;
	v157 = int32(0)
	goto L61
L61:
	;
	v159 = base.AtomicRmwCmpxchg32(m, v134, int32(0), v145, v157)
	if v159 != v145 {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	goto L55
L63:
	;
	goto L53
L64:
	;
	v161 = int32(0)
	if base.B2i32(v144 == v161)&base.B2i32(v161 <= v145) != 0 {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	F___wasilibc_futex_wake_wasix(m, v134, v150)
	mBase = m.M
	goto L63
L66:
	;
	return int32(0)
L67:
	;
	v173 = v168
	goto L1
}
func F_mi_panic(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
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
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	v2 = int32(0)
	v8 = F___pthread_mutex_lock(m, int32(18968660))
	mBase = m.M
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999636, 0, 4)))
	if v10 == v2 {
		v138 = v2
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v164 = m.G1
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(368))), 0, 4)))
	goto L65
L2:
	;
	v154 = v10
	goto L62
L3:
	;
	if l0 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L4:
	;
	switch l0 {
	case 0:
		goto L7
	case 1:
		goto L6
	case 2:
		goto L5
	default:
		goto L2
	}
L5:
	;
	v117 = v10
	v118 = v2
	goto L45
L6:
	;
	v36 = v10
	v37 = v2
	goto L17
L7:
	;
	v14 = v10
	v15 = l0
	goto L8
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v22 = F___pthread_mutex_unlock(m, int32(18968660))
	mBase = m.M
	v23 = F_mi_close(m, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v138 = v32
	goto L3
L10:
	;
	return int32(0)
L11:
	;
	if v23 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v27 = m.G1
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(368))), 0, 4)))
	goto L15
L13:
	;
	v32 = v15
	goto L14
L14:
	;
	v34 = F___pthread_mutex_lock(m, int32(18968660))
	mBase = m.M
	if v19 != 0 {
		v14 = v19
		v15 = v32
		goto L8
	} else {
		goto L16
	}
L15:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = v31
	goto L14
L16:
	;
	goto L9
L17:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 472, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 592, 4)))
	v49 = F_flush_key_blocks(m, v44, v45, v43+int32(480), int32(1))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L10
	} else {
		goto L19
	}
L18:
	;
	v138 = v115
	goto L3
L19:
	;
	if v49 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v51 = m.G1
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(368))), 0, 4)))
	goto L23
L21:
	;
	v56 = v37
	goto L22
L22:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 300, 1))))
	if v57&int32(16) == int32(0) {
		v74 = v56
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = v55
	goto L22
L24:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 300, 1))))
	if v75&int32(2) != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v65 = F_my_b_flush_io_cache(m, v41+int32(376), int32(1))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L10
	} else {
		goto L26
	}
L26:
	;
	if v65 == int32(0) {
		v74 = v56
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v69 = m.G1
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
	goto L28
L28:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = v73
	goto L24
L29:
	;
	v79 = v41 + int32(376)
	v81 = F_my_b_flush_io_cache(m, v79, int32(1))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L10
	} else {
		goto L32
	}
L30:
	;
	v97 = v74
	goto L31
L31:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 344, 4)))
	if v100 == int32(2) {
		v115 = v97
		goto L38
	} else {
		goto L39
	}
L32:
	;
	if v81 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v83 = m.G1
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(368))), 0, 4)))
	goto L36
L34:
	;
	v88 = v74
	goto L35
L35:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 344, 4)))
	v92 = int32(1)
	v95 = F_reinit_io_cache(m, v79, v92, int64(0), v92)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L10
	} else {
		goto L37
	}
L36:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v88 = v87
	goto L35
L37:
	;
	v97 = v88
	goto L31
L38:
	;
	if v42 != 0 {
		v36 = v42
		v37 = v115
		goto L17
	} else {
		goto L44
	}
L39:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 544, 1))))
	if v103 != 0 {
		v115 = v97
		goto L38
	} else {
		goto L40
	}
L40:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 544, 1))) = uint8(v100)
	v106 = F_mi_lock_database(m, v41, int32(2))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L10
	} else {
		goto L41
	}
L41:
	;
	if v106 == int32(0) {
		v115 = v97
		goto L38
	} else {
		goto L42
	}
L42:
	;
	v110 = m.G1
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(368))), 0, 4)))
	goto L43
L43:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v115 = v114
	goto L38
L44:
	;
	goto L18
L45:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v124 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 544, 1))))
	if v124 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v138 = v135
	goto L3
L47:
	;
	v125 = F_mi_lock_database(m, v123, v124)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L10
	} else {
		goto L50
	}
L48:
	;
	v135 = v118
	goto L49
L49:
	;
	if v122 != 0 {
		v117 = v122
		v118 = v135
		goto L45
	} else {
		goto L55
	}
L50:
	;
	if v125 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v127 = m.G1
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(368))), 0, 4)))
	goto L54
L52:
	;
	v132 = v118
	goto L53
L53:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 544, 1))) = uint8(v133)
	v135 = v132
	goto L49
L54:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v132 = v131
	goto L53
L55:
	;
	goto L46
L56:
	;
	F_mi_log(m, int32(0))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L10
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v150 = F___pthread_mutex_unlock(m, int32(18968660))
	mBase = m.M
	if v138 != 0 {
		goto L1
	} else {
		goto L61
	}
L59:
	;
	F_ft_free_stopwords(m)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L10
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	return int32(0)
L62:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	if v159 != 0 {
		v154 = v159
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v161 = F___pthread_mutex_unlock(m, int32(18968660))
	mBase = m.M
	return int32(0)
L64:
	;
	goto L63
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v138
	return v138
}
func F_mi_report_error(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = F_strlen(m, l1)
	mBase = m.M
	if base.Ui32(int32(64)) < base.Ui32(v9) {
		v15 = l1 + v9 + int32(-64)
	} else {
		v15 = l1
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v15
	F_my_error(m, l0, int32(64), v7)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return
	} else {
		m.G0 = v7 + int32(16)
		return
	}
}
func F_mi_reset(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	if v5&int32(18) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v5 & int32(-19)
		v13 = F_end_io_cache(m, l0+int32(376))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v18 = v13
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 312, 4)))
			if v19 != 0 {
				v23 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = int32(0)
					v27 = int32(256)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 2))) = uint16(v27)
					v29 = int64(-1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 8))) = v29
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v29
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v33 & int32(-73)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v37&int32(1) | int32(48)
					return v18
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = int32(0)
				v27 = int32(256)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 2))) = uint16(v27)
				v29 = int64(-1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 8))) = v29
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v29
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v33 & int32(-73)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v37&int32(1) | int32(48)
				return v18
			}
		}
	} else {
		v18 = int32(0)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 312, 4)))
		if v19 != 0 {
			v23 = F_mi_alloc_rec_buff(m, l0, int32(-1), l0+int32(180))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = int32(0)
				v27 = int32(256)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 2))) = uint16(v27)
				v29 = int64(-1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 8))) = v29
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v29
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v33 & int32(-73)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v37&int32(1) | int32(48)
				return v18
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = int32(0)
			v27 = int32(256)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 2))) = uint16(v27)
			v29 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 8))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v29
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v33 & int32(-73)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v37&int32(1) | int32(48)
			return v18
		}
	}
}
func F_mi_rnext(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v30 int32
	_ = v30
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int64
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int64
	_ = v194
	var v197 int32
	_ = v197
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
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v229 int64
	_ = v229
	var v231 int64
	_ = v231
	var v233 int64
	_ = v233
	var v236 int64
	_ = v236
	var v238 int64
	_ = v238
	var v240 int64
	_ = v240
	var v242 int64
	_ = v242
	var v264 int64
	_ = v264
	var v273 int64
	_ = v273
	var v281 int64
	_ = v281
	var v287 int64
	_ = v287
	var v293 int64
	_ = v293
	var v303 int64
	_ = v303
	var v314 int64
	_ = v314
	var v326 int64
	_ = v326
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v344 int64
	_ = v344
	var v345 int64
	_ = v345
	var v349 int64
	_ = v349
	var v353 int64
	_ = v353
	var v357 int64
	_ = v357
	var v358 int64
	_ = v358
	var v362 int64
	_ = v362
	var v366 int64
	_ = v366
	var v367 int64
	_ = v367
	var v372 int64
	_ = v372
	var v373 int32
	_ = v373
	var v376 int64
	_ = v376
	var v378 int64
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int64
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v428 int64
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v437 int32
	_ = v437
	var v454 int32
	_ = v454
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int64
	_ = v464
	var v465 int32
	_ = v465
	var v466 int64
	_ = v466
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int64
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v599 int64
	_ = v599
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v608 int64
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	v11 = F__mi_check_index(m, l0, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v11 < int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v17 = m.G1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if v23 != int64(-1) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	return v21
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v38 != int32(2) {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v36 = int32(0)
	v37 = int32(8)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 1))))
	v34 = int32(base.Ui32(v30&int32(32)) >> (uint(int32(5)) % 32))
	if v34 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v35 = int32(0)
	goto L13
L12:
	;
	v35 = int32(8)
	goto L13
L13:
	;
	v36 = v34
	v37 = v35
	goto L7
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 644, 1))))
	if v54 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v43 = F__mi_readinfo(m, l0, int32(0), int32(1))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v43 == int32(0) {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v47 = m.G1
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(368))), 0, 4)))
	goto L18
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	return v51
L19:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 792, 4)))
	v58 = v55 + v11*int32(36)
	v61 = F___pthread_rwlock_tryrdlock(m, v58)
	mBase = m.M
	if v61 != int32(10) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L21
L21:
	;
	v129 = F__mi_test_if_changed(m, l0)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L1
	} else {
		goto L47
	}
L22:
	;
	goto L21
L23:
	;
	goto L22
L24:
	;
	v66 = int32(-100)
	goto L25
L25:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v68 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v81 = F___pthread_rwlock_tryrdlock(m, v58)
	mBase = m.M
	if v81 != int32(10) {
		goto L23
	} else {
		goto L33
	}
L27:
	;
	goto L26
L28:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v71 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v72 = base.AtomicFence(m)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v73 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v76 != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	v77 = base.AtomicFence(m)
	v79 = v66 + int32(2)
	if v79 != 0 {
		v66 = v79
		goto L25
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	goto L34
L34:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v88 = int32(2147483647)
	if v87&v88 != v88 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L23
L36:
	;
	v123 = F___pthread_rwlock_tryrdlock(m, v58)
	mBase = m.M
	if v123 == int32(10) {
		goto L34
	} else {
		goto L46
	}
L37:
	;
	goto L38
L38:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v99 = base.AtomicRmwCmpxchg32(m, v58, int32(4), v95, v95+int32(1))
	if v95 != v99 {
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v101 = int32(-1)
	v103 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v87, v101)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	v106 = F___timedwait(m, v58, v101)
	mBase = m.M
	goto L41
L40:
	;
	goto L39
L41:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v114 = base.AtomicRmwCmpxchg32(m, v58, int32(4), v110, v110-int32(1))
	if v110 != v114 {
		goto L41
	} else {
		goto L43
	}
L42:
	;
	if v106 == int32(0) {
		goto L36
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	if v106 != int32(27) {
		goto L23
	} else {
		goto L45
	}
L45:
	;
	goto L36
L46:
	;
	goto L35
L47:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 420, 4)))
	v135 = v132 + v11*int32(68)
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 1))))
	if v36 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 644, 1))))
	if v527 != 0 {
		goto L123
	} else {
		goto L124
	}
L49:
	;
	v517 = v513
	v525 = int32(16)
	goto L48
L50:
	;
	v454 = int32(1)
	goto L103
L51:
	;
	if v136&int32(255) == int32(2) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	if v136&int32(255) == int32(2) {
		goto L67
	} else {
		goto L68
	}
L54:
	;
	if v179 == int32(0) {
		goto L50
	} else {
		goto L65
	}
L55:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 128, 4)))
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v11<<(uint(int32(3))%32))), 0, 8)))
	if v147 == int64(-1) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	goto L57
L57:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 128, 4)))
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v11<<(uint(int32(3))%32))), 0, 8)))
	v175 = F__mi_search_first(m, l0, v135, v174)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L1
	} else {
		goto L64
	}
L58:
	;
	v179 = v169
	goto L54
L59:
	;
	v150 = m.G1
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(368))), 0, 4)))
	goto L62
L60:
	;
	goto L61
L61:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 420, 4)))
	v158 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v158)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = int32(-1)
	v166 = F_rtree_get_req(m, l0, v157+v11*int32(68), v147, int32(0))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L1
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(137)
	v169 = int32(-1)
	goto L58
L63:
	;
	v169 = v166
	goto L58
L64:
	;
	v179 = v175
	goto L54
L65:
	;
	v517 = int32(1)
	v525 = int32(48)
	goto L48
L66:
	;
	if v437 == int32(0) {
		goto L50
	} else {
		goto L101
	}
L67:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 128, 4)))
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+v11<<(uint(int32(3))%32))), 0, 8)))
	if v194 == int64(-1) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L69
L69:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v129 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L70:
	;
	v437 = v411
	goto L66
L71:
	;
	v197 = m.G1
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(368))), 0, 4)))
	goto L74
L72:
	;
	goto L73
L73:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 420, 4)))
	v207 = v204 + v11*int32(68)
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
	if v208 != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = int32(137)
	v411 = int32(-1)
	goto L70
L75:
	;
	v411 = v402
	goto L70
L76:
	;
	v399 = F_rtree_get_req(m, l0, v207, v194, int32(0))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L1
	} else {
		goto L95
	}
L77:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
	if v209 != 0 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 296, 4)))
	v211 = int32(0)
	v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 14, 2))))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v218 = v213 + (v214 + v216)
	v219 = v218 + v213
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 576, 4)))
	v225 = v219 - (v211 + v223)
	switch v223 - int32(2) {
	case 0:
		goto L81
	case 1:
		goto L82
	case 2:
		goto L83
	case 3:
		goto L84
	case 4:
		goto L85
	case 5:
		goto L86
	case 6:
		goto L87
	default:
		v372 = int64(0)
		goto L80
	}
L79:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v378
	v380 = v213 - v210
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v380 + v382
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 296, 4)))
	v386 = v385 + v380
	if v386 != 0 {
		goto L91
	} else {
		goto L92
	}
L80:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 560, 1))))
	if v373&int32(5) != 0 {
		goto L88
	} else {
		goto L89
	}
L81:
	;
	v366 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1, 1))))
	v367 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v372 = v366 | v367<<(uint(int64(8))%64)
	goto L80
L82:
	;
	v357 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 2, 1))))
	v358 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1, 1))))
	v362 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v372 = v357 | v358<<(uint(int64(8))%64) | v362<<(uint(int64(16))%64)
	goto L80
L83:
	;
	v344 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 3, 1))))
	v345 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 2, 1))))
	v349 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1, 1))))
	v353 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v372 = v344 | v345<<(uint(int64(8))%64) | v349<<(uint(int64(16))%64) | v353<<(uint(int64(24))%64)
	goto L80
L84:
	;
	v326 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(1))), 0, 4)))
	v337 = int32(8)
	v372 = v326<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v331^base.I32_rotr(v331, int32(16)))&int32(-16711936))>>(uint(v337)%32))^base.I32_rotr(v331, v337))
	goto L80
L85:
	;
	v293 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))))
	v303 = int64(8)
	v314 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(4))), 0, 2))))
	v372 = v293<<(uint(int64(40))%64)&int64(280375465082880) | v293<<(uint(int64(24))%64)&int64(1095216660480) | (v293<<(uint(v303)%64)&int64(4278190080) | int64(base.Ui64(v293)>>(uint(v303)%64))&int64(16711680) | (v314<<(uint(v303)%64)&int64(65280) | int64(base.Ui64(v314<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L80
L86:
	;
	v264 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))))
	v273 = int64(16)
	v281 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 2))))
	v287 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 6, 1))))
	v372 = v264<<(uint(int64(48))%64)&int64(71776119061217280) | (v264<<(uint(int64(32))%64)&int64(280375465082880) | v264<<(uint(v273)%64)&int64(1095216660480)) | (v264&int64(4278190080) | v281<<(uint(v273)%64)&int64(16711680) | (v287 | v281&int64(65280)))
	goto L80
L87:
	;
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 8)))
	v229 = int64(56)
	v231 = int64(65280)
	v233 = int64(40)
	v236 = int64(16711680)
	v238 = int64(24)
	v240 = int64(4278190080)
	v242 = int64(8)
	v372 = v228<<(uint(v229)%64) | v228&v231<<(uint(v233)%64) | (v228&v236<<(uint(v238)%64) | v228&v240<<(uint(v242)%64)) | (int64(base.Ui64(v228)>>(uint(v242)%64))&v240 | int64(base.Ui64(v228)>>(uint(v238)%64))&v236 | (int64(base.Ui64(v228)>>(uint(v233)%64))&v231 | int64(base.Ui64(v228)>>(uint(v229)%64))))
	goto L80
L88:
	;
	v378 = v372
	goto L90
L89:
	;
	v376 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 272, 4))))
	v378 = v372 * v376
	goto L90
L90:
	;
	goto L79
L91:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryCopy(m, v387, v218, v386)
	goto L93
L92:
	;
	goto L93
L93:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = v218 - v390
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if base.Ui32(v219) < base.Ui32(v393) {
		v402 = v211
		goto L75
	} else {
		goto L94
	}
L94:
	;
	v395 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v395)
	v411 = int32(0)
	goto L70
L95:
	;
	v402 = v399
	goto L75
L96:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 128, 4)))
	v420 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+v11<<(uint(int32(3))%32))), 0, 8)))
	v421 = F__mi_search_next(m, l0, v135, v412, v415, v37, v420)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L1
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 128, 4)))
	v428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+v11<<(uint(int32(3))%32))), 0, 8)))
	v429 = F__mi_search(m, l0, v135, v412, int32(2416), v37, v428)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L1
	} else {
		goto L100
	}
L99:
	;
	v437 = v421
	goto L66
L100:
	;
	v437 = v429
	goto L66
L101:
	;
	v513 = int32(1)
	goto L49
L102:
	;
	v513 = v499 | base.B2i32(v498 != int32(1))
	goto L49
L103:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 644, 1))))
	if v463 != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v498 = v477
	v499 = int32(1)
	goto L102
L105:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if base.Ui32(v479) <= base.Ui32(v478) {
		goto L116
	} else {
		goto L117
	}
L106:
	;
	v464 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 40, 8)))
	if base.Ui64(v466) <= base.Ui64(v464) {
		v477 = v454
		goto L105
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 551, 1))))
	if v469 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	goto L108
L110:
	;
	v473 = int32(0)
	v474 = F_mi_check_index_tuple_real(m, l0, v11, l1)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L1
	} else {
		goto L113
	}
L111:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	if v470 != 0 {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v498 = int32(1)
	v499 = int32(0)
	goto L102
L113:
	;
	if v474 != 0 {
		v498 = v474
		v499 = v473
		goto L102
	} else {
		goto L114
	}
L114:
	;
	v477 = v473
	goto L105
L115:
	;
	goto L104
L116:
	;
	v481 = F_mi_yield_and_check_if_killed(m, l0, v11)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L1
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 420, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 128, 4)))
	v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+v11<<(uint(int32(3))%32))), 0, 8)))
	v492 = F__mi_search_next(m, l0, v484+v11*int32(68), v486, v487, int32(8), v491)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L1
	} else {
		goto L121
	}
L119:
	;
	if v481 != 0 {
		goto L115
	} else {
		goto L120
	}
L120:
	;
	goto L118
L121:
	;
	if v492 == int32(0) {
		v454 = v477
		goto L103
	} else {
		goto L122
	}
L122:
	;
	goto L115
L123:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 792, 4)))
	v531 = v528 + v11*int32(36)
	goto L127
L124:
	;
	goto L125
L125:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v564&int32(1025) | v525
	if v517 != 0 {
		goto L140
	} else {
		goto L141
	}
L126:
	;
	goto L125
L127:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 4, 4)))
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 4)))
	v543 = int32(1)
	v547 = v542 & int32(2147483647)
	if v547 != v543 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v554 != 0 {
		goto L136
	} else {
		goto L137
	}
L129:
	;
	v550 = v542 - v543
	goto L131
L130:
	;
	v550 = int32(0)
	goto L131
L131:
	;
	if v547 != int32(2147483647) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v554 = v550
	goto L134
L133:
	;
	v554 = int32(0)
	goto L134
L134:
	;
	v556 = base.AtomicRmwCmpxchg32(m, v531, int32(0), v542, v554)
	if v556 != v542 {
		goto L127
	} else {
		goto L135
	}
L135:
	;
	goto L128
L136:
	;
	goto L126
L137:
	;
	v558 = int32(0)
	if base.B2i32(v541 == v558)&base.B2i32(v558 <= v542) != 0 {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	F___wasilibc_futex_wake_wasix(m, v531, v547)
	mBase = m.M
	goto L136
L139:
	;
	v619 = m.G1
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619+int32(368))), 0, 4)))
	goto L162
L140:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 620, 4)))
	if v570 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	goto L142
L142:
	;
	if l1 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L143:
	;
	v574 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L1
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v576 = m.G1
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576+int32(368))), 0, 4)))
	goto L147
L146:
	;
	goto L145
L147:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 4)))
	if v580 != int32(120) {
		goto L139
	} else {
		goto L148
	}
L148:
	;
	v583 = m.G1
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583+int32(368))), 0, 4)))
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4))) = int32(137)
	goto L139
L150:
	;
	return v617
L151:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 620, 4)))
	if v592 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	goto L153
L153:
	;
	v608 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v610 = m.T0[v609].(func(*base.Module, int32, int64, int32) int32)(m, l0, v608, l1)
	mBase = m.M
	v611 = m.ExcPending
	if v611 != 0 {
		goto L1
	} else {
		goto L160
	}
L154:
	;
	v596 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v597 = m.ExcPending
	if v597 != 0 {
		goto L1
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v599 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if v599 != int64(-1) {
		v617 = int32(0)
		goto L150
	} else {
		goto L158
	}
L157:
	;
	goto L156
L158:
	;
	v602 = m.G1
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602+int32(368))), 0, 4)))
	goto L159
L159:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 4)))
	return v606
L160:
	;
	if v610 != 0 {
		goto L139
	} else {
		goto L161
	}
L161:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v612 | int32(2)
	v617 = int32(0)
	goto L150
L162:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
	return v623
}
func F_mi_state_info_read(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	var v50 int64
	_ = v50
	var v73 int64
	_ = v73
	var v110 int64
	_ = v110
	var v147 int64
	_ = v147
	var v184 int64
	_ = v184
	var v221 int64
	_ = v221
	var v258 int64
	_ = v258
	var v295 int64
	_ = v295
	var v332 int64
	_ = v332
	var v369 int64
	_ = v369
	var v386 int64
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v400 int32
	_ = v400
	var v412 int32
	_ = v412
	var v424 int32
	_ = v424
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v505 int32
	_ = v505
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v517 int64
	_ = v517
	var v518 int64
	_ = v518
	var v520 int64
	_ = v520
	var v522 int64
	_ = v522
	var v525 int64
	_ = v525
	var v527 int64
	_ = v527
	var v529 int64
	_ = v529
	var v531 int64
	_ = v531
	var v554 int32
	_ = v554
	var v560 int64
	_ = v560
	var v597 int32
	_ = v597
	var v603 int64
	_ = v603
	var v640 int32
	_ = v640
	var v646 int64
	_ = v646
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v699 int32
	_ = v699
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v723 int32
	_ = v723
	var v725 int64
	_ = v725
	var v726 int64
	_ = v726
	var v728 int64
	_ = v728
	var v730 int64
	_ = v730
	var v733 int64
	_ = v733
	var v735 int64
	_ = v735
	var v737 int64
	_ = v737
	var v739 int64
	_ = v739
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v815 int64
	_ = v815
	var v816 int64
	_ = v816
	var v818 int64
	_ = v818
	var v820 int64
	_ = v820
	var v823 int64
	_ = v823
	var v825 int64
	_ = v825
	var v827 int64
	_ = v827
	var v829 int64
	_ = v829
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v858 int64
	_ = v858
	var v895 int32
	_ = v895
	var v901 int64
	_ = v901
	var v938 int32
	_ = v938
	var v940 int64
	_ = v940
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v994 int32
	_ = v994
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1019 int32
	_ = v1019
	var v1021 int64
	_ = v1021
	var v1022 int64
	_ = v1022
	var v1024 int64
	_ = v1024
	var v1026 int64
	_ = v1026
	var v1029 int64
	_ = v1029
	var v1031 int64
	_ = v1031
	var v1033 int64
	_ = v1033
	var v1035 int64
	_ = v1035
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1091 int32
	_ = v1091
	var v1103 int32
	_ = v1103
	var v1115 int64
	_ = v1115
	var v1116 int64
	_ = v1116
	var v1118 int64
	_ = v1118
	var v1120 int64
	_ = v1120
	var v1123 int64
	_ = v1123
	var v1125 int64
	_ = v1125
	var v1127 int64
	_ = v1127
	var v1129 int64
	_ = v1129
	var v1152 int64
	_ = v1152
	var v1189 int64
	_ = v1189
	var v1226 int64
	_ = v1226
	var v1263 int64
	_ = v1263
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1308 int32
	_ = v1308
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1327 int32
	_ = v1327
	var v1329 int32
	_ = v1329
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1344 int32
	_ = v1344
	var v1350 int32
	_ = v1350
	var v1363 int32
	_ = v1363
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1389 int32
	_ = v1389
	var v1393 int32
	_ = v1393
	var v1399 int32
	_ = v1399
	var v1410 int32
	_ = v1410
	v4 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v20
	base.Simd_p_fx0(m, l0, l1)
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	v28 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4))) = v26 | v27<<(uint(v28)%32)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 200, 1))) = uint8(v32)
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4))) = v34
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
	v37 = int64(56)
	v39 = int64(65280)
	v41 = int64(40)
	v44 = int64(16711680)
	v46 = int64(24)
	v48 = int64(4278190080)
	v50 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v36<<(uint(v37)%64) | v36&v39<<(uint(v41)%64) | (v36&v44<<(uint(v46)%64) | v36&v48<<(uint(v50)%64)) | (int64(base.Ui64(v36)>>(uint(v50)%64))&v48 | int64(base.Ui64(v36)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v36)>>(uint(v41)%64))&v39 | int64(base.Ui64(v36)>>(uint(v37)%64))))
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v73<<(uint(v37)%64) | v73&v39<<(uint(v41)%64) | (v73&v44<<(uint(v46)%64) | v73&v48<<(uint(v50)%64)) | (int64(base.Ui64(v73)>>(uint(v50)%64))&v48 | int64(base.Ui64(v73)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v73)>>(uint(v41)%64))&v39 | int64(base.Ui64(v73)>>(uint(v37)%64))))
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8))) = v110<<(uint(v37)%64) | v110&v39<<(uint(v41)%64) | (v110&v44<<(uint(v46)%64) | v110&v48<<(uint(v50)%64)) | (int64(base.Ui64(v110)>>(uint(v50)%64))&v48 | int64(base.Ui64(v110)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v110)>>(uint(v41)%64))&v39 | int64(base.Ui64(v110)>>(uint(v37)%64))))
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v147<<(uint(v37)%64) | v147&v39<<(uint(v41)%64) | (v147&v44<<(uint(v46)%64) | v147&v48<<(uint(v50)%64)) | (int64(base.Ui64(v147)>>(uint(v50)%64))&v48 | int64(base.Ui64(v147)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v147)>>(uint(v41)%64))&v39 | int64(base.Ui64(v147)>>(uint(v37)%64))))
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v184<<(uint(v37)%64) | v184&v39<<(uint(v41)%64) | (v184&v44<<(uint(v46)%64) | v184&v48<<(uint(v50)%64)) | (int64(base.Ui64(v184)>>(uint(v50)%64))&v48 | int64(base.Ui64(v184)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v184)>>(uint(v41)%64))&v39 | int64(base.Ui64(v184)>>(uint(v37)%64))))
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v221<<(uint(v37)%64) | v221&v39<<(uint(v41)%64) | (v221&v44<<(uint(v46)%64) | v221&v48<<(uint(v50)%64)) | (int64(base.Ui64(v221)>>(uint(v50)%64))&v48 | int64(base.Ui64(v221)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v221)>>(uint(v41)%64))&v39 | int64(base.Ui64(v221)>>(uint(v37)%64))))
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v258<<(uint(v37)%64) | v258&v39<<(uint(v41)%64) | (v258&v44<<(uint(v46)%64) | v258&v48<<(uint(v50)%64)) | (int64(base.Ui64(v258)>>(uint(v50)%64))&v48 | int64(base.Ui64(v258)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v258)>>(uint(v41)%64))&v39 | int64(base.Ui64(v258)>>(uint(v37)%64))))
	v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v295<<(uint(v37)%64) | v295&v39<<(uint(v41)%64) | (v295&v44<<(uint(v46)%64) | v295&v48<<(uint(v50)%64)) | (int64(base.Ui64(v295)>>(uint(v50)%64))&v48 | int64(base.Ui64(v295)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v295)>>(uint(v41)%64))&v39 | int64(base.Ui64(v295)>>(uint(v37)%64))))
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v332<<(uint(v37)%64) | v332&v39<<(uint(v41)%64) | (v332&v44<<(uint(v46)%64) | v332&v48<<(uint(v50)%64)) | (int64(base.Ui64(v332)>>(uint(v50)%64))&v48 | int64(base.Ui64(v332)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v332)>>(uint(v41)%64))&v39 | int64(base.Ui64(v332)>>(uint(v37)%64))))
	v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
	v386 = int64(base.Ui64(v369)>>(uint(v50)%64))&v48 | int64(base.Ui64(v369)>>(uint(v46)%64))&v44 | (int64(base.Ui64(v369)>>(uint(v41)%64))&v39 | int64(base.Ui64(v369)>>(uint(v37)%64)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = uint32(v386)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v389 = int32(16)
	v392 = int32(-16711936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = int32(base.Ui32((v388^base.I32_rotr(v388, v389))&v392)>>(uint(v28)%32)) ^ base.I32_rotr(v388, v28)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = int32(base.Ui32((v400^base.I32_rotr(v400, v389))&v392)>>(uint(v28)%32)) ^ base.I32_rotr(v400, v28)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))) = int32(base.Ui32((v412^base.I32_rotr(v412, v389))&v392)>>(uint(v28)%32)) ^ base.I32_rotr(v412, v28)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4))) = int32(base.Ui32((v424^base.I32_rotr(v424, v389))&v392)>>(uint(v28)%32)) ^ base.I32_rotr(v424, v28)
	v437 = l1 + int32(120)
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))))
	v440 = v438 << (uint(v28) % 32)
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 15, 1))))
	v442 = v440 | v441
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4)))
	v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 18, 1))))
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	if v446 == v4 {
		v449 = int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v449)), 0, 4))) = l1 + int32(132)
		v456 = int32(3)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(20))), 0, 4))) = v445 << (uint(v456) % 32)
		v459 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(24))), 0, 4))) = v459
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v437
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v442 << (uint(int32(2)) % 32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = l1 + int32(128)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v444 << (uint(v456) % 32)
		v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999656, 0, 4)))
		v477 = F_my_multi_malloc(m, v449, v18)
		mBase = m.M
		v480 = m.ExcPending
		if v480 != 0 {
			return int32(0)
		} else {
			if v477 == int32(0) {
				v1410 = v459
			} else {
				v485 = l0 + v443
				v487 = v485 + int32(124)
				if v444 == int32(0) {
					v768 = v487
				} else {
					v491 = v444 & int32(3)
					if base.Ui32(int32(4)) <= base.Ui32(v444) {
						v497 = int32(124)
						v505 = v4
						for {
							v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
							v516 = v497 + v485
							v517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 8)))
							v518 = int64(56)
							v520 = int64(65280)
							v522 = int64(40)
							v525 = int64(16711680)
							v527 = int64(24)
							v529 = int64(4278190080)
							v531 = int64(8)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512+v497-int32(124))), 0, 8))) = v517<<(uint(v518)%64) | v517&v520<<(uint(v522)%64) | (v517&v525<<(uint(v527)%64) | v517&v529<<(uint(v531)%64)) | (int64(base.Ui64(v517)>>(uint(v531)%64))&v529 | int64(base.Ui64(v517)>>(uint(v527)%64))&v525 | (int64(base.Ui64(v517)>>(uint(v522)%64))&v520 | int64(base.Ui64(v517)>>(uint(v518)%64))))
							v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
							v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(8))), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+v497-int32(116))), 0, 8))) = v560<<(uint(v518)%64) | v560&v520<<(uint(v522)%64) | (v560&v525<<(uint(v527)%64) | v560&v529<<(uint(v531)%64)) | (int64(base.Ui64(v560)>>(uint(v531)%64))&v529 | int64(base.Ui64(v560)>>(uint(v527)%64))&v525 | (int64(base.Ui64(v560)>>(uint(v522)%64))&v520 | int64(base.Ui64(v560)>>(uint(v518)%64))))
							v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
							v603 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(16))), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597+v497-int32(108))), 0, 8))) = v603<<(uint(v518)%64) | v603&v520<<(uint(v522)%64) | (v603&v525<<(uint(v527)%64) | v603&v529<<(uint(v531)%64)) | (int64(base.Ui64(v603)>>(uint(v531)%64))&v529 | int64(base.Ui64(v603)>>(uint(v527)%64))&v525 | (int64(base.Ui64(v603)>>(uint(v522)%64))&v520 | int64(base.Ui64(v603)>>(uint(v518)%64))))
							v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
							v646 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(24))), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640+v497-int32(100))), 0, 8))) = v646<<(uint(v518)%64) | v646&v520<<(uint(v522)%64) | (v646&v525<<(uint(v527)%64) | v646&v529<<(uint(v531)%64)) | (int64(base.Ui64(v646)>>(uint(v531)%64))&v529 | int64(base.Ui64(v646)>>(uint(v527)%64))&v525 | (int64(base.Ui64(v646)>>(uint(v522)%64))&v520 | int64(base.Ui64(v646)>>(uint(v518)%64))))
							v684 = v497 + int32(32)
							v686 = v505 + int32(4)
							if v444&int32(252) != v686 {
								v497 = v684
								v505 = v686
								continue
							} else {
								break
							}
							break
						}
						v688 = v684 + v485
						if v491 == int32(0) {
							v768 = v688
						} else {
							v691 = v688
							v699 = v686
							v708 = v691
							v711 = v699 << (uint(int32(3)) % 32)
							v712 = v491
							for {
								v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
								v725 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 8)))
								v726 = int64(56)
								v728 = int64(65280)
								v730 = int64(40)
								v733 = int64(16711680)
								v735 = int64(24)
								v737 = int64(4278190080)
								v739 = int64(8)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+v711)), 0, 8))) = v725<<(uint(v726)%64) | v725&v728<<(uint(v730)%64) | (v725&v733<<(uint(v735)%64) | v725&v737<<(uint(v739)%64)) | (int64(base.Ui64(v725)>>(uint(v739)%64))&v737 | int64(base.Ui64(v725)>>(uint(v735)%64))&v733 | (int64(base.Ui64(v725)>>(uint(v730)%64))&v728 | int64(base.Ui64(v725)>>(uint(v726)%64))))
								v762 = int32(8)
								v765 = v708 + v762
								v767 = v712 - int32(1)
								if v767 != 0 {
									v708 = v765
									v711 = v711 + v762
									v712 = v767
									continue
								} else {
									break
								}
								break
							}
							v768 = v765
						}
					} else {
						v691 = v487
						v699 = v4
						v708 = v691
						v711 = v699 << (uint(int32(3)) % 32)
						v712 = v491
						for {
							v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
							v725 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 8)))
							v726 = int64(56)
							v728 = int64(65280)
							v730 = int64(40)
							v733 = int64(16711680)
							v735 = int64(24)
							v737 = int64(4278190080)
							v739 = int64(8)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+v711)), 0, 8))) = v725<<(uint(v726)%64) | v725&v728<<(uint(v730)%64) | (v725&v733<<(uint(v735)%64) | v725&v737<<(uint(v739)%64)) | (int64(base.Ui64(v725)>>(uint(v739)%64))&v737 | int64(base.Ui64(v725)>>(uint(v735)%64))&v733 | (int64(base.Ui64(v725)>>(uint(v730)%64))&v728 | int64(base.Ui64(v725)>>(uint(v726)%64))))
							v762 = int32(8)
							v765 = v708 + v762
							v767 = v712 - int32(1)
							if v767 != 0 {
								v708 = v765
								v711 = v711 + v762
								v712 = v767
								continue
							} else {
								break
							}
							break
						}
						v768 = v765
					}
				}
				if v445 == int32(0) {
					v1064 = v768
				} else {
					v786 = v445 & int32(3)
					v787 = int32(0)
					if base.Ui32(int32(4)) <= base.Ui32(v445) {
						v796 = int32(24)
						v800 = v787
						for {
							v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
							v810 = int32(24)
							v812 = v768 + v796
							v814 = v812 - v810
							v815 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 0, 8)))
							v816 = int64(56)
							v818 = int64(65280)
							v820 = int64(40)
							v823 = int64(16711680)
							v825 = int64(24)
							v827 = int64(4278190080)
							v829 = int64(8)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808+v796-v810)), 0, 8))) = v815<<(uint(v816)%64) | v815&v818<<(uint(v820)%64) | (v815&v823<<(uint(v825)%64) | v815&v827<<(uint(v829)%64)) | (int64(base.Ui64(v815)>>(uint(v829)%64))&v827 | int64(base.Ui64(v815)>>(uint(v825)%64))&v823 | (int64(base.Ui64(v815)>>(uint(v820)%64))&v818 | int64(base.Ui64(v815)>>(uint(v816)%64))))
							v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
							v854 = int32(16)
							v856 = int32(8)
							v858 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814+v856)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852+v796-v854)), 0, 8))) = v858<<(uint(v816)%64) | v858&v818<<(uint(v820)%64) | (v858&v823<<(uint(v825)%64) | v858&v827<<(uint(v829)%64)) | (int64(base.Ui64(v858)>>(uint(v829)%64))&v827 | int64(base.Ui64(v858)>>(uint(v825)%64))&v823 | (int64(base.Ui64(v858)>>(uint(v820)%64))&v818 | int64(base.Ui64(v858)>>(uint(v816)%64))))
							v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
							v901 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814+v854)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895+v796-v856)), 0, 8))) = v901<<(uint(v816)%64) | v901&v818<<(uint(v820)%64) | (v901&v823<<(uint(v825)%64) | v901&v827<<(uint(v829)%64)) | (int64(base.Ui64(v901)>>(uint(v829)%64))&v827 | int64(base.Ui64(v901)>>(uint(v825)%64))&v823 | (int64(base.Ui64(v901)>>(uint(v820)%64))&v818 | int64(base.Ui64(v901)>>(uint(v816)%64))))
							v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
							v940 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938+v796)), 0, 8))) = v940<<(uint(v816)%64) | v940&v818<<(uint(v820)%64) | (v940&v823<<(uint(v825)%64) | v940&v827<<(uint(v829)%64)) | (int64(base.Ui64(v940)>>(uint(v829)%64))&v827 | int64(base.Ui64(v940)>>(uint(v825)%64))&v823 | (int64(base.Ui64(v940)>>(uint(v820)%64))&v818 | int64(base.Ui64(v940)>>(uint(v816)%64))))
							v978 = v796 + int32(32)
							v980 = v800 + int32(4)
							if v445&int32(252) != v980 {
								v796 = v978
								v800 = v980
								continue
							} else {
								break
							}
							break
						}
						v984 = v768 + v978 - int32(24)
						if v786 == int32(0) {
							v1064 = v984
						} else {
							v987 = v984
							v994 = v980
							v1004 = v987
							v1007 = v994 << (uint(int32(3)) % 32)
							v1008 = v786
							for {
								v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
								v1021 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 8)))
								v1022 = int64(56)
								v1024 = int64(65280)
								v1026 = int64(40)
								v1029 = int64(16711680)
								v1031 = int64(24)
								v1033 = int64(4278190080)
								v1035 = int64(8)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019+v1007)), 0, 8))) = v1021<<(uint(v1022)%64) | v1021&v1024<<(uint(v1026)%64) | (v1021&v1029<<(uint(v1031)%64) | v1021&v1033<<(uint(v1035)%64)) | (int64(base.Ui64(v1021)>>(uint(v1035)%64))&v1033 | int64(base.Ui64(v1021)>>(uint(v1031)%64))&v1029 | (int64(base.Ui64(v1021)>>(uint(v1026)%64))&v1024 | int64(base.Ui64(v1021)>>(uint(v1022)%64))))
								v1058 = int32(8)
								v1061 = v1004 + v1058
								v1063 = v1008 - int32(1)
								if v1063 != 0 {
									v1004 = v1061
									v1007 = v1007 + v1058
									v1008 = v1063
									continue
								} else {
									break
								}
								break
							}
							v1064 = v1061
						}
					} else {
						v987 = v768
						v994 = v787
						v1004 = v987
						v1007 = v994 << (uint(int32(3)) % 32)
						v1008 = v786
						for {
							v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
							v1021 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 8)))
							v1022 = int64(56)
							v1024 = int64(65280)
							v1026 = int64(40)
							v1029 = int64(16711680)
							v1031 = int64(24)
							v1033 = int64(4278190080)
							v1035 = int64(8)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019+v1007)), 0, 8))) = v1021<<(uint(v1022)%64) | v1021&v1024<<(uint(v1026)%64) | (v1021&v1029<<(uint(v1031)%64) | v1021&v1033<<(uint(v1035)%64)) | (int64(base.Ui64(v1021)>>(uint(v1035)%64))&v1033 | int64(base.Ui64(v1021)>>(uint(v1031)%64))&v1029 | (int64(base.Ui64(v1021)>>(uint(v1026)%64))&v1024 | int64(base.Ui64(v1021)>>(uint(v1022)%64))))
							v1058 = int32(8)
							v1061 = v1004 + v1058
							v1063 = v1008 - int32(1)
							if v1063 != 0 {
								v1004 = v1061
								v1007 = v1007 + v1058
								v1008 = v1063
								continue
							} else {
								break
							}
							break
						}
						v1064 = v1061
					}
				}
				v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 4)))
				v1080 = int32(16)
				v1083 = int32(-16711936)
				v1085 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4))) = int32(base.Ui32((v1079^base.I32_rotr(v1079, v1080))&v1083)>>(uint(v1085)%32)) ^ base.I32_rotr(v1079, v1085)
				v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = int32(base.Ui32((v1091^base.I32_rotr(v1091, v1080))&v1083)>>(uint(v1085)%32)) ^ base.I32_rotr(v1091, v1085)
				v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = int32(base.Ui32((v1103^base.I32_rotr(v1103, v1080))&v1083)>>(uint(v1085)%32)) ^ base.I32_rotr(v1103, v1085)
				v1115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 12, 8)))
				v1116 = int64(56)
				v1118 = int64(65280)
				v1120 = int64(40)
				v1123 = int64(16711680)
				v1125 = int64(24)
				v1127 = int64(4278190080)
				v1129 = int64(8)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 8))) = v1115<<(uint(v1116)%64) | v1115&v1118<<(uint(v1120)%64) | (v1115&v1123<<(uint(v1125)%64) | v1115&v1127<<(uint(v1129)%64)) | (int64(base.Ui64(v1115)>>(uint(v1129)%64))&v1127 | int64(base.Ui64(v1115)>>(uint(v1125)%64))&v1123 | (int64(base.Ui64(v1115)>>(uint(v1120)%64))&v1118 | int64(base.Ui64(v1115)>>(uint(v1116)%64))))
				v1152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 20, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 8))) = v1152<<(uint(v1116)%64) | v1152&v1118<<(uint(v1120)%64) | (v1152&v1123<<(uint(v1125)%64) | v1152&v1127<<(uint(v1129)%64)) | (int64(base.Ui64(v1152)>>(uint(v1129)%64))&v1127 | int64(base.Ui64(v1152)>>(uint(v1125)%64))&v1123 | (int64(base.Ui64(v1152)>>(uint(v1120)%64))&v1118 | int64(base.Ui64(v1152)>>(uint(v1116)%64))))
				v1189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 28, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 8))) = v1189<<(uint(v1116)%64) | v1189&v1118<<(uint(v1120)%64) | (v1189&v1123<<(uint(v1125)%64) | v1189&v1127<<(uint(v1129)%64)) | (int64(base.Ui64(v1189)>>(uint(v1129)%64))&v1127 | int64(base.Ui64(v1189)>>(uint(v1125)%64))&v1123 | (int64(base.Ui64(v1189)>>(uint(v1120)%64))&v1118 | int64(base.Ui64(v1189)>>(uint(v1116)%64))))
				v1226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 36, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 8))) = v1226<<(uint(v1116)%64) | v1226&v1118<<(uint(v1120)%64) | (v1226&v1123<<(uint(v1125)%64) | v1226&v1127<<(uint(v1129)%64)) | (int64(base.Ui64(v1226)>>(uint(v1129)%64))&v1127 | int64(base.Ui64(v1226)>>(uint(v1125)%64))&v1123 | (int64(base.Ui64(v1226)>>(uint(v1120)%64))&v1118 | int64(base.Ui64(v1226)>>(uint(v1116)%64))))
				v1263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 44, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8))) = v1263<<(uint(v1116)%64) | v1263&v1118<<(uint(v1120)%64) | (v1263&v1123<<(uint(v1125)%64) | v1263&v1127<<(uint(v1129)%64)) | (int64(base.Ui64(v1263)>>(uint(v1129)%64))&v1127 | int64(base.Ui64(v1263)>>(uint(v1125)%64))&v1123 | (int64(base.Ui64(v1263)>>(uint(v1120)%64))&v1118 | int64(base.Ui64(v1263)>>(uint(v1116)%64))))
				v1301 = v1064 + int32(52)
				if v442 == int32(0) {
					v1410 = v1301
				} else {
					v1304 = int32(0)
					if v442 != int32(1) {
						v1308 = v441 & int32(1)
						v1313 = v1304
						v1316 = int32(0)
						for {
							v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
							v1329 = v1064 + v1313
							v1332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329+int32(52))), 0, 4)))
							v1333 = int32(16)
							v1336 = int32(-16711936)
							v1338 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1327+v1313)), 0, 4))) = int32(base.Ui32((v1332^base.I32_rotr(v1332, v1333))&v1336)>>(uint(v1338)%32)) ^ base.I32_rotr(v1332, v1338)
							v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
							v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329+int32(56))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344+v1313+int32(4))), 0, 4))) = int32(base.Ui32((v1350^base.I32_rotr(v1350, v1333))&v1336)>>(uint(v1338)%32)) ^ base.I32_rotr(v1350, v1338)
							v1363 = v1313 + v1338
							v1365 = v1316 - int32(2)
							if v1308-v441-v440 != v1365 {
								v1313 = v1363
								v1316 = v1365
								continue
							} else {
								break
							}
							break
						}
						v1369 = v1064 + v1363 + int32(52)
						if v1308 == int32(0) {
							v1410 = v1369
						} else {
							v1375 = int32(0) - v1365
							v1377 = v1369
							v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
							v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
							v1399 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+v1375<<(uint(int32(2))%32))), 0, 4))) = int32(base.Ui32((v1393^base.I32_rotr(v1393, int32(16)))&int32(-16711936))>>(uint(v1399)%32)) ^ base.I32_rotr(v1393, v1399)
							v1410 = v1377 + int32(4)
						}
					} else {
						v1375 = v1304
						v1377 = v1301
						v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
						v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
						v1399 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+v1375<<(uint(int32(2))%32))), 0, 4))) = int32(base.Ui32((v1393^base.I32_rotr(v1393, int32(16)))&int32(-16711936))>>(uint(v1399)%32)) ^ base.I32_rotr(v1393, v1399)
						v1410 = v1377 + int32(4)
					}
				}
			}
			m.G0 = v18 + int32(32)
			return v1410
		}
	} else {
		v485 = l0 + v443
		v487 = v485 + int32(124)
		if v444 == int32(0) {
			v768 = v487
		} else {
			v491 = v444 & int32(3)
			if base.Ui32(int32(4)) <= base.Ui32(v444) {
				v497 = int32(124)
				v505 = v4
				for {
					v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
					v516 = v497 + v485
					v517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 8)))
					v518 = int64(56)
					v520 = int64(65280)
					v522 = int64(40)
					v525 = int64(16711680)
					v527 = int64(24)
					v529 = int64(4278190080)
					v531 = int64(8)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512+v497-int32(124))), 0, 8))) = v517<<(uint(v518)%64) | v517&v520<<(uint(v522)%64) | (v517&v525<<(uint(v527)%64) | v517&v529<<(uint(v531)%64)) | (int64(base.Ui64(v517)>>(uint(v531)%64))&v529 | int64(base.Ui64(v517)>>(uint(v527)%64))&v525 | (int64(base.Ui64(v517)>>(uint(v522)%64))&v520 | int64(base.Ui64(v517)>>(uint(v518)%64))))
					v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
					v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(8))), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+v497-int32(116))), 0, 8))) = v560<<(uint(v518)%64) | v560&v520<<(uint(v522)%64) | (v560&v525<<(uint(v527)%64) | v560&v529<<(uint(v531)%64)) | (int64(base.Ui64(v560)>>(uint(v531)%64))&v529 | int64(base.Ui64(v560)>>(uint(v527)%64))&v525 | (int64(base.Ui64(v560)>>(uint(v522)%64))&v520 | int64(base.Ui64(v560)>>(uint(v518)%64))))
					v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
					v603 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(16))), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597+v497-int32(108))), 0, 8))) = v603<<(uint(v518)%64) | v603&v520<<(uint(v522)%64) | (v603&v525<<(uint(v527)%64) | v603&v529<<(uint(v531)%64)) | (int64(base.Ui64(v603)>>(uint(v531)%64))&v529 | int64(base.Ui64(v603)>>(uint(v527)%64))&v525 | (int64(base.Ui64(v603)>>(uint(v522)%64))&v520 | int64(base.Ui64(v603)>>(uint(v518)%64))))
					v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
					v646 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(24))), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640+v497-int32(100))), 0, 8))) = v646<<(uint(v518)%64) | v646&v520<<(uint(v522)%64) | (v646&v525<<(uint(v527)%64) | v646&v529<<(uint(v531)%64)) | (int64(base.Ui64(v646)>>(uint(v531)%64))&v529 | int64(base.Ui64(v646)>>(uint(v527)%64))&v525 | (int64(base.Ui64(v646)>>(uint(v522)%64))&v520 | int64(base.Ui64(v646)>>(uint(v518)%64))))
					v684 = v497 + int32(32)
					v686 = v505 + int32(4)
					if v444&int32(252) != v686 {
						v497 = v684
						v505 = v686
						continue
					} else {
						break
					}
					break
				}
				v688 = v684 + v485
				if v491 == int32(0) {
					v768 = v688
				} else {
					v691 = v688
					v699 = v686
					v708 = v691
					v711 = v699 << (uint(int32(3)) % 32)
					v712 = v491
					for {
						v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
						v725 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 8)))
						v726 = int64(56)
						v728 = int64(65280)
						v730 = int64(40)
						v733 = int64(16711680)
						v735 = int64(24)
						v737 = int64(4278190080)
						v739 = int64(8)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+v711)), 0, 8))) = v725<<(uint(v726)%64) | v725&v728<<(uint(v730)%64) | (v725&v733<<(uint(v735)%64) | v725&v737<<(uint(v739)%64)) | (int64(base.Ui64(v725)>>(uint(v739)%64))&v737 | int64(base.Ui64(v725)>>(uint(v735)%64))&v733 | (int64(base.Ui64(v725)>>(uint(v730)%64))&v728 | int64(base.Ui64(v725)>>(uint(v726)%64))))
						v762 = int32(8)
						v765 = v708 + v762
						v767 = v712 - int32(1)
						if v767 != 0 {
							v708 = v765
							v711 = v711 + v762
							v712 = v767
							continue
						} else {
							break
						}
						break
					}
					v768 = v765
				}
			} else {
				v691 = v487
				v699 = v4
				v708 = v691
				v711 = v699 << (uint(int32(3)) % 32)
				v712 = v491
				for {
					v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
					v725 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 8)))
					v726 = int64(56)
					v728 = int64(65280)
					v730 = int64(40)
					v733 = int64(16711680)
					v735 = int64(24)
					v737 = int64(4278190080)
					v739 = int64(8)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+v711)), 0, 8))) = v725<<(uint(v726)%64) | v725&v728<<(uint(v730)%64) | (v725&v733<<(uint(v735)%64) | v725&v737<<(uint(v739)%64)) | (int64(base.Ui64(v725)>>(uint(v739)%64))&v737 | int64(base.Ui64(v725)>>(uint(v735)%64))&v733 | (int64(base.Ui64(v725)>>(uint(v730)%64))&v728 | int64(base.Ui64(v725)>>(uint(v726)%64))))
					v762 = int32(8)
					v765 = v708 + v762
					v767 = v712 - int32(1)
					if v767 != 0 {
						v708 = v765
						v711 = v711 + v762
						v712 = v767
						continue
					} else {
						break
					}
					break
				}
				v768 = v765
			}
		}
		if v445 == int32(0) {
			v1064 = v768
		} else {
			v786 = v445 & int32(3)
			v787 = int32(0)
			if base.Ui32(int32(4)) <= base.Ui32(v445) {
				v796 = int32(24)
				v800 = v787
				for {
					v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					v810 = int32(24)
					v812 = v768 + v796
					v814 = v812 - v810
					v815 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 0, 8)))
					v816 = int64(56)
					v818 = int64(65280)
					v820 = int64(40)
					v823 = int64(16711680)
					v825 = int64(24)
					v827 = int64(4278190080)
					v829 = int64(8)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808+v796-v810)), 0, 8))) = v815<<(uint(v816)%64) | v815&v818<<(uint(v820)%64) | (v815&v823<<(uint(v825)%64) | v815&v827<<(uint(v829)%64)) | (int64(base.Ui64(v815)>>(uint(v829)%64))&v827 | int64(base.Ui64(v815)>>(uint(v825)%64))&v823 | (int64(base.Ui64(v815)>>(uint(v820)%64))&v818 | int64(base.Ui64(v815)>>(uint(v816)%64))))
					v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					v854 = int32(16)
					v856 = int32(8)
					v858 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814+v856)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852+v796-v854)), 0, 8))) = v858<<(uint(v816)%64) | v858&v818<<(uint(v820)%64) | (v858&v823<<(uint(v825)%64) | v858&v827<<(uint(v829)%64)) | (int64(base.Ui64(v858)>>(uint(v829)%64))&v827 | int64(base.Ui64(v858)>>(uint(v825)%64))&v823 | (int64(base.Ui64(v858)>>(uint(v820)%64))&v818 | int64(base.Ui64(v858)>>(uint(v816)%64))))
					v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					v901 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814+v854)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895+v796-v856)), 0, 8))) = v901<<(uint(v816)%64) | v901&v818<<(uint(v820)%64) | (v901&v823<<(uint(v825)%64) | v901&v827<<(uint(v829)%64)) | (int64(base.Ui64(v901)>>(uint(v829)%64))&v827 | int64(base.Ui64(v901)>>(uint(v825)%64))&v823 | (int64(base.Ui64(v901)>>(uint(v820)%64))&v818 | int64(base.Ui64(v901)>>(uint(v816)%64))))
					v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					v940 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938+v796)), 0, 8))) = v940<<(uint(v816)%64) | v940&v818<<(uint(v820)%64) | (v940&v823<<(uint(v825)%64) | v940&v827<<(uint(v829)%64)) | (int64(base.Ui64(v940)>>(uint(v829)%64))&v827 | int64(base.Ui64(v940)>>(uint(v825)%64))&v823 | (int64(base.Ui64(v940)>>(uint(v820)%64))&v818 | int64(base.Ui64(v940)>>(uint(v816)%64))))
					v978 = v796 + int32(32)
					v980 = v800 + int32(4)
					if v445&int32(252) != v980 {
						v796 = v978
						v800 = v980
						continue
					} else {
						break
					}
					break
				}
				v984 = v768 + v978 - int32(24)
				if v786 == int32(0) {
					v1064 = v984
				} else {
					v987 = v984
					v994 = v980
					v1004 = v987
					v1007 = v994 << (uint(int32(3)) % 32)
					v1008 = v786
					for {
						v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
						v1021 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 8)))
						v1022 = int64(56)
						v1024 = int64(65280)
						v1026 = int64(40)
						v1029 = int64(16711680)
						v1031 = int64(24)
						v1033 = int64(4278190080)
						v1035 = int64(8)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019+v1007)), 0, 8))) = v1021<<(uint(v1022)%64) | v1021&v1024<<(uint(v1026)%64) | (v1021&v1029<<(uint(v1031)%64) | v1021&v1033<<(uint(v1035)%64)) | (int64(base.Ui64(v1021)>>(uint(v1035)%64))&v1033 | int64(base.Ui64(v1021)>>(uint(v1031)%64))&v1029 | (int64(base.Ui64(v1021)>>(uint(v1026)%64))&v1024 | int64(base.Ui64(v1021)>>(uint(v1022)%64))))
						v1058 = int32(8)
						v1061 = v1004 + v1058
						v1063 = v1008 - int32(1)
						if v1063 != 0 {
							v1004 = v1061
							v1007 = v1007 + v1058
							v1008 = v1063
							continue
						} else {
							break
						}
						break
					}
					v1064 = v1061
				}
			} else {
				v987 = v768
				v994 = v787
				v1004 = v987
				v1007 = v994 << (uint(int32(3)) % 32)
				v1008 = v786
				for {
					v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					v1021 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 8)))
					v1022 = int64(56)
					v1024 = int64(65280)
					v1026 = int64(40)
					v1029 = int64(16711680)
					v1031 = int64(24)
					v1033 = int64(4278190080)
					v1035 = int64(8)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019+v1007)), 0, 8))) = v1021<<(uint(v1022)%64) | v1021&v1024<<(uint(v1026)%64) | (v1021&v1029<<(uint(v1031)%64) | v1021&v1033<<(uint(v1035)%64)) | (int64(base.Ui64(v1021)>>(uint(v1035)%64))&v1033 | int64(base.Ui64(v1021)>>(uint(v1031)%64))&v1029 | (int64(base.Ui64(v1021)>>(uint(v1026)%64))&v1024 | int64(base.Ui64(v1021)>>(uint(v1022)%64))))
					v1058 = int32(8)
					v1061 = v1004 + v1058
					v1063 = v1008 - int32(1)
					if v1063 != 0 {
						v1004 = v1061
						v1007 = v1007 + v1058
						v1008 = v1063
						continue
					} else {
						break
					}
					break
				}
				v1064 = v1061
			}
		}
		v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 4)))
		v1080 = int32(16)
		v1083 = int32(-16711936)
		v1085 = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4))) = int32(base.Ui32((v1079^base.I32_rotr(v1079, v1080))&v1083)>>(uint(v1085)%32)) ^ base.I32_rotr(v1079, v1085)
		v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = int32(base.Ui32((v1091^base.I32_rotr(v1091, v1080))&v1083)>>(uint(v1085)%32)) ^ base.I32_rotr(v1091, v1085)
		v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = int32(base.Ui32((v1103^base.I32_rotr(v1103, v1080))&v1083)>>(uint(v1085)%32)) ^ base.I32_rotr(v1103, v1085)
		v1115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 12, 8)))
		v1116 = int64(56)
		v1118 = int64(65280)
		v1120 = int64(40)
		v1123 = int64(16711680)
		v1125 = int64(24)
		v1127 = int64(4278190080)
		v1129 = int64(8)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 8))) = v1115<<(uint(v1116)%64) | v1115&v1118<<(uint(v1120)%64) | (v1115&v1123<<(uint(v1125)%64) | v1115&v1127<<(uint(v1129)%64)) | (int64(base.Ui64(v1115)>>(uint(v1129)%64))&v1127 | int64(base.Ui64(v1115)>>(uint(v1125)%64))&v1123 | (int64(base.Ui64(v1115)>>(uint(v1120)%64))&v1118 | int64(base.Ui64(v1115)>>(uint(v1116)%64))))
		v1152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 20, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 8))) = v1152<<(uint(v1116)%64) | v1152&v1118<<(uint(v1120)%64) | (v1152&v1123<<(uint(v1125)%64) | v1152&v1127<<(uint(v1129)%64)) | (int64(base.Ui64(v1152)>>(uint(v1129)%64))&v1127 | int64(base.Ui64(v1152)>>(uint(v1125)%64))&v1123 | (int64(base.Ui64(v1152)>>(uint(v1120)%64))&v1118 | int64(base.Ui64(v1152)>>(uint(v1116)%64))))
		v1189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 28, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 8))) = v1189<<(uint(v1116)%64) | v1189&v1118<<(uint(v1120)%64) | (v1189&v1123<<(uint(v1125)%64) | v1189&v1127<<(uint(v1129)%64)) | (int64(base.Ui64(v1189)>>(uint(v1129)%64))&v1127 | int64(base.Ui64(v1189)>>(uint(v1125)%64))&v1123 | (int64(base.Ui64(v1189)>>(uint(v1120)%64))&v1118 | int64(base.Ui64(v1189)>>(uint(v1116)%64))))
		v1226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 36, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 8))) = v1226<<(uint(v1116)%64) | v1226&v1118<<(uint(v1120)%64) | (v1226&v1123<<(uint(v1125)%64) | v1226&v1127<<(uint(v1129)%64)) | (int64(base.Ui64(v1226)>>(uint(v1129)%64))&v1127 | int64(base.Ui64(v1226)>>(uint(v1125)%64))&v1123 | (int64(base.Ui64(v1226)>>(uint(v1120)%64))&v1118 | int64(base.Ui64(v1226)>>(uint(v1116)%64))))
		v1263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 44, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8))) = v1263<<(uint(v1116)%64) | v1263&v1118<<(uint(v1120)%64) | (v1263&v1123<<(uint(v1125)%64) | v1263&v1127<<(uint(v1129)%64)) | (int64(base.Ui64(v1263)>>(uint(v1129)%64))&v1127 | int64(base.Ui64(v1263)>>(uint(v1125)%64))&v1123 | (int64(base.Ui64(v1263)>>(uint(v1120)%64))&v1118 | int64(base.Ui64(v1263)>>(uint(v1116)%64))))
		v1301 = v1064 + int32(52)
		if v442 == int32(0) {
			v1410 = v1301
		} else {
			v1304 = int32(0)
			if v442 != int32(1) {
				v1308 = v441 & int32(1)
				v1313 = v1304
				v1316 = int32(0)
				for {
					v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
					v1329 = v1064 + v1313
					v1332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329+int32(52))), 0, 4)))
					v1333 = int32(16)
					v1336 = int32(-16711936)
					v1338 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1327+v1313)), 0, 4))) = int32(base.Ui32((v1332^base.I32_rotr(v1332, v1333))&v1336)>>(uint(v1338)%32)) ^ base.I32_rotr(v1332, v1338)
					v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
					v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329+int32(56))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344+v1313+int32(4))), 0, 4))) = int32(base.Ui32((v1350^base.I32_rotr(v1350, v1333))&v1336)>>(uint(v1338)%32)) ^ base.I32_rotr(v1350, v1338)
					v1363 = v1313 + v1338
					v1365 = v1316 - int32(2)
					if v1308-v441-v440 != v1365 {
						v1313 = v1363
						v1316 = v1365
						continue
					} else {
						break
					}
					break
				}
				v1369 = v1064 + v1363 + int32(52)
				if v1308 == int32(0) {
					v1410 = v1369
				} else {
					v1375 = int32(0) - v1365
					v1377 = v1369
					v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
					v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
					v1399 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+v1375<<(uint(int32(2))%32))), 0, 4))) = int32(base.Ui32((v1393^base.I32_rotr(v1393, int32(16)))&int32(-16711936))>>(uint(v1399)%32)) ^ base.I32_rotr(v1393, v1399)
					v1410 = v1377 + int32(4)
				}
			} else {
				v1375 = v1304
				v1377 = v1301
				v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
				v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
				v1399 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+v1375<<(uint(int32(2))%32))), 0, 4))) = int32(base.Ui32((v1393^base.I32_rotr(v1393, int32(16)))&int32(-16711936))>>(uint(v1399)%32)) ^ base.I32_rotr(v1393, v1399)
				v1410 = v1377 + int32(4)
			}
		}
		m.G0 = v18 + int32(32)
		return v1410
	}
}
func F_mi_uniquedef_write(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 14, 2))) = uint16(v8)
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v11 = int32(8)
	v15 = v10<<(uint(v11)%32) | int32(base.Ui32(v10)>>(uint(v11)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 2))) = uint16(v15)
	v19 = int32(4)
	v21 = F_my_write(m, l0, v6+int32(12), v19, v19)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(16)
		return base.B2i32(v21 != int32(0))
	}
}
