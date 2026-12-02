package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z12check_accessP3THD11privilege_tPKcPS1_P22st_grant_internal_infobb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(1099511627775)
	} else {
	}
	return int32(0)
}
func F__Z12cmp_longlongPvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v8 int64
	_ = v8
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	if v7 != v8 {
		v11 = base.B2i32(v7 == int64(0))
		if v11 == int32(0) {
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			if v14 < int64(0) {
				if v7 == int64(0) {
					v25 = int32(-1)
				} else {
					v25 = int32(1)
				}
				return v25
			} else {
				v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				if v8 == int64(0) {
					v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					return base.B2i32(v17 < v27) - base.B2i32(v27 < v17)
				} else {
					if int64(0) <= v17 {
						v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						return base.B2i32(v17 < v27) - base.B2i32(v27 < v17)
					} else {
						if v7 == int64(0) {
							v25 = int32(-1)
						} else {
							v25 = int32(1)
						}
						return v25
					}
				}
			}
		} else {
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			if v8 == int64(0) {
				v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				return base.B2i32(v17 < v27) - base.B2i32(v27 < v17)
			} else {
				if int64(0) <= v17 {
					v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					return base.B2i32(v17 < v27) - base.B2i32(v27 < v17)
				} else {
					if v7 == int64(0) {
						v25 = int32(-1)
					} else {
						v25 = int32(1)
					}
					return v25
				}
			}
		}
	} else {
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		if v7 != int64(0) {
			return base.B2i32(base.Ui64(v32) < base.Ui64(v33)) - base.B2i32(base.Ui64(v33) < base.Ui64(v32))
		} else {
			return base.B2i32(v32 < v33) - base.B2i32(v33 < v32)
		}
	}
}
func F__Z12create_indexP5trx_tPK5TABLERK22ha_table_option_structP12dict_table_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	v6 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v29 = v26 + l4*int32(120)
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 8)))
	v32 = int64(32)
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16878160, 0, 8)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v30), base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(v32)%64))), base.I32_wrap_i64(v36), base.I32_wrap_i64(int64(base.Ui64(v36)>>(uint(v32)%64))), v6)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706011), int32(11293))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L2
	} else {
		goto L60
	}
L2:
	;
	return int32(0)
L3:
	;
	if v45 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 64, 4)))
	switch v49 - int32(2) {
	case 0, 2:
		goto L9
	default:
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8883758), int32(8706011), int32(11215))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L2
	} else {
		goto L59
	}
L7:
	;
	m.G0 = v23 + int32(16)
	return v380
L8:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 684, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v174 = F_my_malloc(m, v170<<(uint(int32(2))%32), int32(8))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L2
	} else {
		goto L25
	}
L9:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 4)))
	if v49 == int32(2) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v57 = int32(64)
	goto L12
L11:
	;
	v57 = int32(32)
	goto L12
L12:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v59 = F__Z21dict_mem_index_createP12dict_table_tPKcmm(m, l3, v52, v57, v58)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	if v61 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v71 = v6
	v72 = v6
	goto L17
L15:
	;
	goto L16
L16:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v160 = F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj(m, v59, l0, int32(0), v158, v159)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L2
	} else {
		goto L23
	}
L17:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 72, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v71)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 124, 4)))
	if v85 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 24, 2))))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 24, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4))) = (v94-int32(-1048576))&int32(1072693248) | v94&int32(-1072693249)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 40, 4)))
	v110 = v103 + int32(base.Ui32(v94)>>(uint(int32(20))%32))&int32(1023)*int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4))) = v93
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 2))))
	v114 = v110 + int32(10)
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	v116 = int32(16)
	v120 = (v112 | v115<<(uint(v116)%32)) & int32(12578816)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 2))) = uint16(v120)
	v128 = int32(base.Ui32(v120|v92&int32(128)<<(uint(int32(15))%32)) >> (uint(v116) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))) = uint8(v128)
	v133 = v72 + int32(1)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	if base.Ui32(v133) < base.Ui32(v134) {
		v71 = v71 + int32(28)
		v72 = v133
		goto L17
	} else {
		goto L22
	}
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v88 == int32(1) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v380 = int32(138)
	goto L7
L22:
	;
	goto L18
L23:
	;
	v165 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v160, v156&int32(16383), int32(0))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	v380 = v165
	goto L7
L25:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v184 = F__Z21dict_mem_index_createP12dict_table_tPKcmm(m, l3, v176, v169<<(uint(int32(1))%32)&int32(2)|base.B2i32(l4 == v168), v183)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	if v186 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v197 = int32(24)
	v198 = v174
	v203 = v6
	goto L30
L28:
	;
	goto L29
L29:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v367 = F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj(m, v184, l0, v174, v365, v366)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L2
	} else {
		goto L56
	}
L30:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 72, 4)))
	v210 = v209 + v197
	v212 = v210 - int32(24)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 100, 2))))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v214<<(uint(int32(2))%32))), 0, 4)))
	if v218 == int32(0) {
		goto L1
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 24, 4)))
	v224 = F__Z33get_innobase_type_from_mysql_typePjPK5Field(m, v23+int32(12), v213)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L2
	} else {
		goto L37
	}
L33:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210-int32(12))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))) = v285
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 124, 4)))
	if v288 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L34:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 352, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v272
	F__Z15sql_print_errorPKcz(m, int32(8836945), v23)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L2
	} else {
		goto L51
	}
L35:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210-int32(12))), 0, 4)))
	v281 = v268 & int32(4095)
	goto L33
L36:
	;
	v229 = v210 - int32(12)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 152, 4)))
	v233 = m.T0[v232].(func(*base.Module, int32) int32)(m, v218)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L2
	} else {
		goto L39
	}
L37:
	;
	switch v224 - int32(5) {
	case 0, 9:
		goto L35
	default:
		goto L36
	}
L38:
	;
	if base.Ui32(int32(11)) < base.Ui32(v224) {
		goto L35
	} else {
		goto L49
	}
L39:
	;
	if base.Ui32(v230) < base.Ui32(v233) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 240, 4)))
	v238 = m.T0[v237].(func(*base.Module, int32) int32)(m, v218)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L2
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v242 = int32(0)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 240, 4)))
	v245 = m.T0[v244].(func(*base.Module, int32) int32)(m, v218)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L2
	} else {
		goto L45
	}
L43:
	;
	if v238 != int32(15) {
		goto L38
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	if v245 != int32(15) {
		v281 = v242
		goto L33
	} else {
		goto L46
	}
L46:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 152, 4)))
	v252 = m.T0[v251].(func(*base.Module, int32) int32)(m, v218)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L2
	} else {
		goto L47
	}
L47:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 148, 4)))
	if base.Ui32(v252-v254) <= base.Ui32(v249) {
		v281 = v242
		goto L33
	} else {
		goto L48
	}
L48:
	;
	goto L38
L49:
	;
	if int32(1)<<(uint(v224)%32)&int32(3648) != 0 {
		goto L34
	} else {
		goto L50
	}
L50:
	;
	goto L35
L51:
	;
	v281 = int32(0)
	goto L33
L52:
	;
	v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 2))))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 28, 4))) = (v299-int32(-1048576))&int32(1072693248) | v299&int32(-1072693249)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 40, 4)))
	v315 = v308 + int32(base.Ui32(v299)>>(uint(int32(20))%32))&int32(1023)*int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4))) = v221
	v317 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 2))))
	v319 = v315 + int32(10)
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	v321 = int32(16)
	v331 = (v317|v320<<(uint(v321)%32))&int32(12578816) | (v298&int32(128)<<(uint(int32(15))%32) | v281)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 2))) = uint16(v331)
	v334 = int32(base.Ui32(v331) >> (uint(v321) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))) = uint8(v334)
	v341 = v203 + int32(1)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	if base.Ui32(v341) < base.Ui32(v342) {
		v197 = v197 + int32(28)
		v198 = v198 + int32(4)
		v203 = v341
		goto L30
	} else {
		goto L55
	}
L53:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
	if v291 == int32(1) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 24, 4))) = v294 | int32(8192)
	goto L52
L55:
	;
	goto L31
L56:
	;
	v372 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v367, v364&int32(16383), int32(0))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L2
	} else {
		goto L57
	}
L57:
	;
	F_my_free(m, v174)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L2
	} else {
		goto L58
	}
L58:
	;
	v380 = v372
	goto L7
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z12ddl_log_syncv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v2 = F___pthread_mutex_lock(m, int32(27498744))
	mBase = m.M
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v6 = F_my_sync(m, v4, int32(16))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v9 = F___pthread_mutex_unlock(m, int32(27498744))
		mBase = m.M
		return
	}
}
func F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = int32(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v8 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = int32(1)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = v8
	} else {
	}
	if v8 == int32(0) {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8876190), int32(8703975), int32(164))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		F__Z15que_run_threadsP9que_thr_t(m, v8)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4)))
			return v25
		}
	}
}
func F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v92 int64
	_ = v92
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int64
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int64
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int64
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int64
	_ = v248
	var v249 int32
	_ = v249
	var v250 int64
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v322 int32
	_ = v322
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v25 = v23
	goto L3
L2:
	;
	v25 = int32(1)
	goto L3
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4064, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l3
	if l6 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4064, 8)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2320, 4)))
	v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 608, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4064, 8))) = v31 | int64(1)<<(uint(v34)%64)
	goto L6
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7180, 4))) = l7
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2320, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 496, 4))) = v40 & int32(-2)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v44 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2748, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v56 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v49 = v47 << (uint(int32(2)) % 32)
	if v49 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	base.MemoryFill(m, v44, int32(0), v49)
	goto L7
L10:
	;
	v63 = v56
	v64 = v55
	goto L13
L11:
	;
	goto L12
L12:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 612, 4))) = int32(0)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	if v121 != 0 {
		goto L28
	} else {
		goto L29
	}
L13:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 140, 4)))
	if v74 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	goto L12
L15:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	if v99 != 0 {
		v63 = v99
		v64 = v98
		goto L13
	} else {
		goto L26
	}
L16:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 24, 8))) = v95
	goto L15
L17:
	;
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 152, 8)))
	if v75 == v76 {
		v94 = v74
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v83 = F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb(m, l0+int32(1664), v63+int32(144), int32(0))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L19
L21:
	;
	return int32(0)
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 140, 4))) = v83
	if v83 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 152, 8))) = int64(0)
	goto L15
L24:
	;
	goto L25
L25:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 152, 8))) = v92
	v94 = v83
	goto L16
L26:
	;
	goto L14
L27:
	;
	m.G0 = v20 + int32(16)
	return v322
L28:
	;
	v128 = v120 + int32(4)
	v129 = v44
	v132 = v120
	v133 = v121
	goto L31
L29:
	;
	goto L30
L30:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2320, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 496, 4))) = v289&int32(-2) | v40&int32(1)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 612, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4064, 8))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v28
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 556, 4)))
	v322 = base.B2i32(v302 == int32(5))
	goto L27
L31:
	;
	if base.B2i32(v25 == int32(0)) == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L30
L33:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 1))))
	if v178&int32(4) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L34:
	;
	goto L35
L35:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v146 == int32(5) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	if v152 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L37:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L21
	} else {
		goto L42
	}
L38:
	;
	v149 = l0 + int32(12)
	goto L40
L39:
	;
	v149 = v145
	goto L40
L40:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
	v152 = F_alloc_root(m, v150, int32(8))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	goto L36
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(0)
	goto L33
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(18584248)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v152
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v171
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v173 + int32(1)
	goto L33
L46:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	if v129 != 0 {
		goto L55
	} else {
		goto L56
	}
L47:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2320, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 496, 4)))
	v198 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 496, 4))) = v195&int32(-2) | v40&v198
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4064, 8))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v28
	v322 = v198
	goto L27
L48:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 44, 4)))
	v185 = m.T0[v184].(func(*base.Module, int32, int32, int32) int32)(m, v133, l0, v128)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L21
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 696, 4)))
	v190 = m.T0[v189].(func(*base.Module, int32, int32) int32)(m, v133, int32(1))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L21
	} else {
		goto L53
	}
L51:
	;
	if v185 != 0 {
		goto L47
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	if v190 == int32(0) {
		goto L46
	} else {
		goto L54
	}
L54:
	;
	goto L47
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v205
	v210 = v129 + int32(4)
	goto L57
L56:
	;
	v210 = int32(0)
	goto L57
L57:
	;
	if l4 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 236, 4)))
	v240 = m.T0[v239].(func(*base.Module, int32) int64)(m, v205)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L21
	} else {
		goto L68
	}
L59:
	;
	v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 70, 2))))
	if v213&int32(8) != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v228
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 328, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v228
	m.T0[v231].(func(*base.Module, int32, int32, int32, int32, int32))(m, v205, l0, v20, l4, int32(2))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L21
	} else {
		goto L67
	}
L61:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 112, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32) int32)(m, v205)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L21
	} else {
		goto L64
	}
L62:
	;
	v223 = v213
	goto L63
L63:
	;
	if v223&int32(2) == int32(0) {
		goto L58
	} else {
		goto L66
	}
L64:
	;
	if v218 != int32(2) {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 70, 2))))
	v223 = v222
	goto L63
L66:
	;
	goto L60
L67:
	;
	goto L58
L68:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2320, 4)))
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 632, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 632, 8))) = v240 | v243
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 236, 4)))
	v248 = m.T0[v247].(func(*base.Module, int32) int64)(m, v205)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L21
	} else {
		goto L69
	}
L69:
	;
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4528, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4528, 8))) = v248 | v250
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2320, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 612, 4)))
	v255 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 612, 4))) = v254 + v255
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2320, 4)))
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 648, 1))))
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 70, 1))))
	v265 = v259 | int32(base.Ui32(v260)>>(uint(int32(5))%32))&v255
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 648, 1))) = uint8(v265)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4)))
	if v270 != 0 {
		v128 = v267 + int32(4)
		v129 = v210
		v132 = v267
		v133 = v270
		goto L31
	} else {
		goto L70
	}
L70:
	;
	goto L32
}
func F__Z12ut_copy_fileP8_IO_FILES0_(m *base.Module, l0 int32, l1 int32) {
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v7 = m.G0
	v9 = v7 - int32(4096)
	m.G0 = v9
	v11 = F_ftell(m, l1)
	F_rewind(m, l1)
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v16 = v11
	goto L3
L3:
	;
	v20 = int32(1)
	v22 = int32(4096)
	if v22 <= v16 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v9 + int32(4096)
	return
L5:
	;
	v25 = v22
	goto L7
L6:
	;
	v25 = v16
	goto L7
L7:
	;
	v26 = F_fread(m, v9, v20, v25, l1)
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v28 = F_fwrite(m, v9, v20, v26, l0)
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if v28 != v26 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	F_perror(m)
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v25) <= base.Ui32(v26) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L12
L14:
	;
	v34 = v16 - v26
	if int32(0) < v34 {
		v16 = v34
		goto L3
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L4
L17:
	;
	goto L16
}
