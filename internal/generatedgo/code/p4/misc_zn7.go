package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7FVector6createEPK11MHNSW_SharePvPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 float32
	_ = v5
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 float32
	_ = v29
	var v32 int32
	_ = v32
	var v42 float32
	_ = v42
	var v43 float32
	_ = v43
	var v46 float32
	_ = v46
	var v47 float32
	_ = v47
	var v50 float32
	_ = v50
	var v51 float32
	_ = v51
	var v52 float32
	_ = v52
	var v53 float32
	_ = v53
	var v55 float32
	_ = v55
	var v57 float32
	_ = v57
	var v59 float32
	_ = v59
	var v61 float32
	_ = v61
	var v65 int32
	_ = v65
	var v73 float32
	_ = v73
	var v76 int32
	_ = v76
	var v90 int32
	_ = v90
	var v91 float32
	_ = v91
	var v93 int32
	_ = v93
	var v102 float32
	_ = v102
	var v103 float32
	_ = v103
	var v105 float32
	_ = v105
	var v109 int32
	_ = v109
	var v114 float32
	_ = v114
	var v130 float32
	_ = v130
	var v131 float32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v146 float32
	_ = v146
	var v151 float32
	_ = v151
	var v157 float32
	_ = v157
	var v165 float32
	_ = v165
	var v169 float32
	_ = v169
	var v172 float32
	_ = v172
	var v175 float32
	_ = v175
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v206 float32
	_ = v206
	var v209 float32
	_ = v209
	var v211 float32
	_ = v211
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v236 float32
	_ = v236
	var v237 float32
	_ = v237
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v252 float32
	_ = v252
	var v257 float32
	_ = v257
	var v263 float32
	_ = v263
	var v271 float32
	_ = v271
	var v275 float32
	_ = v275
	var v278 float32
	_ = v278
	var v281 float32
	_ = v281
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v319, v319__h uint64
	_, _ = v319, v319__h
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330, v330__h uint64
	_, _ = v330, v330__h
	var v331, v331__h uint64
	_, _ = v331, v331__h
	var v336, v336__h uint64
	_, _ = v336, v336__h
	var v337, v337__h uint64
	_, _ = v337, v337__h
	var v339 int32
	_ = v339
	var v342, v342__h uint64
	_, _ = v342, v342__h
	var v343, v343__h uint64
	_, _ = v343, v343__h
	var v348, v348__h uint64
	_, _ = v348, v348__h
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v354, v354__h uint64
	_, _ = v354, v354__h
	var v356 int32
	_ = v356
	var v368 float32
	_ = v368
	var v381 float32
	_ = v381
	var v384 int32
	_ = v384
	var v392 int32
	_ = v392
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v409, v409__h uint64
	_, _ = v409, v409__h
	var v417, v417__h uint64
	_, _ = v417, v417__h
	var v418, v418__h uint64
	_, _ = v418, v418__h
	var v420, v420__h uint64
	_, _ = v420, v420__h
	var v424 int32
	_ = v424
	var v429 int64
	_ = v429
	var v437 int32
	_ = v437
	var v442 int64
	_ = v442
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v462 int64
	_ = v462
	var v466 int64
	_ = v466
	var v468 int64
	_ = v468
	var v472 int32
	_ = v472
	var v484 int64
	_ = v484
	var v505 float32
	_ = v505
	var v509 float32
	_ = v509
	var v511 int32
	_ = v511
	var v516 float32
	_ = v516
	v4 = int32(0)
	v5 = float32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4)))
	if v16 == v4 {
		v114 = v5
	} else {
		v20 = v16 & int32(3)
		if base.Ui32(int32(4)) <= base.Ui32(v16) {
			v28 = l2
			v29 = v5
			v32 = v4
			for {
				v42 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(12))), 0, 4)))
				v43 = base.F32_abs(v42)
				v46 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(8))), 0, 4)))
				v47 = base.F32_abs(v46)
				v50 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
				v51 = base.F32_abs(v50)
				v52 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v53 = base.F32_abs(v52)
				if base.F32_lt(v29, v53) != 0 {
					v55 = v53
				} else {
					v55 = v29
				}
				if base.F32_lt(v55, v51) != 0 {
					v57 = v51
				} else {
					v57 = v55
				}
				if base.F32_lt(v57, v47) != 0 {
					v59 = v47
				} else {
					v59 = v57
				}
				if base.F32_lt(v59, v43) != 0 {
					v61 = v43
				} else {
					v61 = v59
				}
				v65 = v32 + int32(4)
				if v16&int32(-4) != v65 {
					v28 = v28 + int32(16)
					v29 = v61
					v32 = v65
					continue
				} else {
					break
				}
				break
			}
			if v20 == int32(0) {
				v114 = v61
			} else {
				v73 = v61
				v76 = v65
				v90 = l2 + v76<<(uint(int32(2))%32)
				v91 = v73
				v93 = v20
				for {
					v102 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
					v103 = base.F32_abs(v102)
					if base.F32_lt(v91, v103) != 0 {
						v105 = v103
					} else {
						v105 = v91
					}
					v109 = v93 - int32(1)
					if v109 != 0 {
						v90 = v90 + int32(4)
						v91 = v105
						v93 = v109
						continue
					} else {
						break
					}
					break
				}
				v114 = v105
			}
		} else {
			v73 = v5
			v76 = v4
			v90 = l2 + v76<<(uint(int32(2))%32)
			v91 = v73
			v93 = v20
			for {
				v102 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
				v103 = base.F32_abs(v102)
				if base.F32_lt(v91, v103) != 0 {
					v105 = v103
				} else {
					v105 = v91
				}
				v109 = v93 - int32(1)
				if v109 != 0 {
					v90 = v90 + int32(4)
					v91 = v105
					v93 = v109
					continue
				} else {
					break
				}
				break
			}
			v114 = v105
		}
	}
	if base.F32_ne(v114, float32(0)) != 0 {
		v130 = base.F32_div(v114, float32(32767))
	} else {
		v130 = float32(1)
	}
	v131 = base.F32_div(v114, v130)
	v135 = base.I32_reinterpret_f32(v131)
	v139 = int32(base.Ui32(v135)>>(uint(int32(23))%32)) & int32(255)
	if base.Ui32(v139) <= base.Ui32(int32(149)) {
		if base.Ui32(v139) <= base.Ui32(int32(125)) {
			v175 = base.F32_mul(v131, float32(0))
		} else {
			v146 = base.F32_abs(v131)
			v151 = base.F32_sub(base.F32_add(base.F32_add(v146, float32(8.388608e+06)), float32(-8.388608e+06)), v146)
			if base.F32_gt(v151, float32(0.5)) != 0 {
				v165 = base.F32_add(base.F32_add(v146, v151), float32(-1))
			} else {
				v157 = base.F32_add(v146, v151)
				if base.F32_le(v151, float32(-0.5)) == int32(0) {
					v165 = v157
				} else {
					v165 = base.F32_add(v157, float32(1))
				}
			}
			if v135 < int32(0) {
				v169 = base.F32_neg(v165)
			} else {
				v169 = v165
			}
			v172 = v169
			v175 = v172
		}
	} else {
		v172 = v131
		v175 = v172
	}
	if base.F32_gt(v175, float32(32767)) != 0 {
		if base.F32_ne(v130, v130) != 0 {
			v209 = base.F32_add(v130, float32(3.4028235e+38))
		} else {
			v181 = base.I32_reinterpret_f32(v130)
			if v181 != int32(2139095039) {
				v186 = v181 & int32(2147483647)
				if v186 == int32(0) {
					v209 = float32(1e-45)
				} else {
					v192 = int32(2139095039)
					v196 = int32(0)
					if base.B2i32(base.Ui32(v186) <= base.Ui32(v192))&base.B2i32(v196 <= v181^v192) == v196 {
						v209 = base.F32_reinterpret_i32(v181 - int32(1))
					} else {
						v206 = base.F32_reinterpret_i32(v181 + int32(1))
						v209 = v206
					}
				}
			} else {
				v206 = float32(3.4028235e+38)
				v209 = v206
			}
		}
		v211 = v209
	} else {
		v211 = v130
	}
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v211
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4)))
	if v214 == int32(0) {
		v299 = int32(0)
	} else {
		v223 = l2
		v224 = l1 + int32(12)
		v227 = int32(0)
		for {
			v236 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
			v237 = base.F32_div(v236, v211)
			v241 = base.I32_reinterpret_f32(v237)
			v245 = int32(base.Ui32(v241)>>(uint(int32(23))%32)) & int32(255)
			if base.Ui32(v245) <= base.Ui32(int32(149)) {
				if base.Ui32(v245) <= base.Ui32(int32(125)) {
					v281 = base.F32_mul(v237, float32(0))
				} else {
					v252 = base.F32_abs(v237)
					v257 = base.F32_sub(base.F32_add(base.F32_add(v252, float32(8.388608e+06)), float32(-8.388608e+06)), v252)
					if base.F32_gt(v257, float32(0.5)) != 0 {
						v271 = base.F32_add(base.F32_add(v252, v257), float32(-1))
					} else {
						v263 = base.F32_add(v252, v257)
						if base.F32_le(v257, float32(-0.5)) == int32(0) {
							v271 = v263
						} else {
							v271 = base.F32_add(v263, float32(1))
						}
					}
					if v241 < int32(0) {
						v275 = base.F32_neg(v271)
					} else {
						v275 = v271
					}
					v278 = v275
					v281 = v278
				}
			} else {
				v278 = v237
				v281 = v278
			}
			v282 = base.I32_trunc_sat_f32_s(v281)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 2))) = uint16(v282)
			v289 = v227 + int32(1)
			v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4)))
			if base.Ui32(v289) < base.Ui32(v290) {
				v223 = v223 + int32(4)
				v224 = v224 + int32(2)
				v227 = v289
				continue
			} else {
				break
			}
			break
		}
		v299 = v290
	}
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 1))))
	if v307 == int32(1) {
		v314 = int32(0)
		v319, v319__h = 0x0, 0x0
		for {
			v326 = l1 + v314
			v329 = int32(0)
			v339 = int32(16)
			v354, v354__h = base.Simd_p_fx673(m, v326, v319, v319__h)
			v356 = v314 + v339
			if v356 != int32(384) {
				v314 = v356
				v319, v319__h = v354, v354__h
				continue
			} else {
				break
			}
			break
		}
		__sv1, __sv1__h = base.Simd_p_fx62(m, v354, v354__h)
		v368 = base.F32_mul(base.F32_mul(base.F32_mul(v211, v211), base.F32_convert_i64_u(base.Simd_p_i64x2_extract_lane(__sv1, __sv1__h, int32(0)))), float32(0.5))
		*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v368
		v381 = v368
		v384 = v299 - int32(192)
		v392 = int32(396)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
		v381 = float32(0)
		v384 = v299
		v392 = int32(12)
	}
	if v384 != 0 {
		if v384 == int32(1) {
			v437 = int32(0)
			v442 = int64(0)
			v453 = l1 + (v392 + v437<<(uint(int32(1))%32))
			v454 = v384 - v437
			v462 = v442
			for {
				v466 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 2))))
				v468 = v462 + v466*v466
				v472 = v454 - int32(1)
				if v472 != 0 {
					v453 = v453 + int32(2)
					v454 = v472
					v462 = v468
					continue
				} else {
					break
				}
				break
			}
			v484 = v468
		} else {
			v400 = v384 & int32(-2)
			v403 = l1 + v392
			v404 = v400
			v409, v409__h = 0x0, 0x0
			for {
				v420, v420__h = base.Simd_p_fx674(m, v403, v409, v409__h)
				v424 = v404 - int32(2)
				if v424 != 0 {
					v403 = v403 + int32(4)
					v404 = v424
					v409, v409__h = v420, v420__h
					continue
				} else {
					break
				}
				break
			}
			__sv2, __sv2__h = base.Simd_p_fx62(m, v420, v420__h)
			v429 = base.Simd_p_i64x2_extract_lane(__sv2, __sv2__h, int32(0))
			if v400 == v384 {
				v484 = v429
			} else {
				v437 = v400
				v442 = v429
				v453 = l1 + (v392 + v437<<(uint(int32(1))%32))
				v454 = v384 - v437
				v462 = v442
				for {
					v466 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 2))))
					v468 = v462 + v466*v466
					v472 = v454 - int32(1)
					if v472 != 0 {
						v453 = v453 + int32(2)
						v454 = v472
						v462 = v468
						continue
					} else {
						break
					}
					break
				}
				v484 = v468
			}
		}
		v505 = base.F32_convert_i64_u(v484)
	} else {
		v505 = float32(0)
	}
	v509 = base.F32_add(v381, base.F32_mul(base.F32_mul(base.F32_mul(v211, v211), v505), float32(0.5)))
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v509
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
	if v511 == int32(1) {
		if base.F32_gt(v509, float32(0)) != 0 {
			v516 = base.F32_add(v509, v509)
			*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = base.F32_div(v381, v516)
			*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = base.F32_div(v211, base.F32_sqrt(v516))
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1056964608)
	} else {
	}
	return l1
}
func F__ZN7Item_sp17init_result_fieldEP3THDjjPbP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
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
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v127 int64
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	v10 = m.G0
	v12 = v10 - int32(128)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 184, 1))))
	if v17 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 184, 1))) = uint8(v20)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4)))
	F_my_free(m, v22)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4))) = v15
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4))) = l1
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v35 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 504, 1))) = uint8(v35)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 336, 8))) = v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 352, 8))) = v40
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 484, 4))) = l2
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v47 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L3
L6:
	;
	m.G0 = v12 + int32(128)
	return v214
L7:
	;
	v48 = int32(0)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v49 != int32(16057568) {
		v214 = v48
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 204, 4)))
	if v91 != 0 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 588, 4)))
	if v54 == int32(0) {
		v214 = v48
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v57 = int32(0)
	v61 = v57
	v64 = v57
	goto L12
L12:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v64)), 0, 4)))
	v74 = F___dynamic_cast(m, v70, int32(16263628), int32(16277932), int32(0))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L4
	} else {
		goto L14
	}
L13:
	;
	v214 = v48
	goto L6
L14:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v64)), 0, 4)))
	F__ZN10Item_field9set_fieldEP5Field(m, v74, v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 52, 8))) = v81
	v86 = v61 + int32(1)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 588, 4)))
	if base.Ui32(v86) < base.Ui32(v88) {
		v61 = v86
		v64 = v64 + int32(4)
		goto L12
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	v214 = int32(1)
	goto L6
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v149
	if v149 == int32(0) {
		goto L17
	} else {
		goto L26
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(18767492)
	v94, v94__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(16), v94, v94__h)
	v97 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v97
	v99 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 8))) = v99
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 42, 1))) = uint8(v97)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 2))) = uint16(v97)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(18519724)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 8))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v97
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 8))) = v99
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 1))) = uint8(v97)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = v97
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 1))) = uint8(v97)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 4))) = v97
	base.Simd_p_v128_store(m, v12, int32(104), v94, v94__h)
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v12 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = int32(18584248)
	v136 = F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition(m, v91, l1, v12+int32(8))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L4
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v147 = F__ZNK7sp_head19create_result_fieldEjPK25st_mysql_const_lex_stringRK17Column_definitionP5TABLE(m, v90, l4, v90+int32(88), v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L4
	} else {
		goto L25
	}
L22:
	;
	if v136 != 0 {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v142 = F__ZNK7sp_head19create_result_fieldEjPK25st_mysql_const_lex_stringRK17Column_definitionP5TABLE(m, v138, l4, v12+int32(8), v141)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v149 = v142
	goto L18
L25:
	;
	v149 = v147
	goto L18
L26:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 152, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v149)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if base.Ui32(int32(65)) <= base.Ui32(v155) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4))) = v172
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 4))) = l3
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v178 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 102, 1))) = uint8(v178)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4)))
	if v181 == int32(0) {
		v190 = v180
		goto L35
	} else {
		goto L36
	}
L29:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 152, 4)))
	v162 = m.T0[v161].(func(*base.Module, int32) int32)(m, v157)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L4
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v172 = l0 + int32(20)
	v173 = v157
	goto L28
L32:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v165 = F_alloc_root(m, v164, v162)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L4
	} else {
		goto L33
	}
L33:
	;
	if v165 == int32(0) {
		goto L17
	} else {
		goto L34
	}
L34:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v172 = v165
	v173 = v169
	goto L28
L35:
	;
	v191 = int32(0)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	if v192 != int32(16057568) {
		v214 = v191
		goto L6
	} else {
		goto L38
	}
L36:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 102, 1))))
	v186 = v184 | v185
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))) = uint8(v186)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v188 != 0 {
		v190 = v188
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v214 = int32(0)
	goto L6
L38:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v198 = F__ZN9Field_row17row_create_fieldsEP3THDRK16Spvar_definition(m, v190, l1, v195+int32(88))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	if v198 != 0 {
		goto L17
	} else {
		goto L40
	}
L40:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 148, 4)))
	v203 = F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table(m, l0+int32(132), l1, v202)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L4
	} else {
		goto L41
	}
L41:
	;
	if v203 == int32(0) {
		v214 = v191
		goto L6
	} else {
		goto L42
	}
L42:
	;
	goto L17
}
func F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = l0 + int32(48)
	F__ZNSt3__25mutex4lockEv(m, v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 534, 1))))
		if v15 == int32(0) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
			if v18 != v19 {
				v27 = (v18-v19)<<(uint(int32(7))%32) - int32(1)
			} else {
				v27 = int32(0)
			}
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
			v30 = v28 + v29
			if v27 == v30 {
				F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE19__add_back_capacityEv(m, l0+int32(504))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					v75 = int32(m.ExcTag)
					v76 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZNSt3__25mutex6unlockEv(m, v12)
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
					} else {
						{
							m.ExcTag = uint32(v75)
							m.ExcVals[0] = uint64(v76)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4)))
					v40 = v37 + v38
					v41 = v36
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(base.Ui32(v40)>>(uint(int32(7))%32))&int32(33554428))), 0, 4)))
					v52 = v47 + v40&int32(511)<<(uint(int32(3))%32)
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v53
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v55
					if v55 != 0 {
						v59 = base.AtomicRmwAdd32(m, v55, int32(4), int32(1))
					} else {
					}
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = v60 + int32(1)
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
					if v64 != 0 {
						F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(168))
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return
						} else {
							F__ZNSt3__25mutex6unlockEv(m, v12)
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								return
							} else {
								m.G0 = v9 + int32(16)
								return
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = l0
						v70 = F__ZNSt3__26threadC2IZN7Manager12scheduleKillERKNS_10shared_ptrI7SessionEEEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSA_DpOT0_(m, v9+int32(12), v9+int32(8))
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							v75 = int32(m.ExcTag)
							v76 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZNSt3__25mutex6unlockEv(m, v12)
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
							} else {
								{
									m.ExcTag = uint32(v75)
									m.ExcVals[0] = uint64(v76)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
							if v82 != 0 {
								F__ZSt9terminatev(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v83
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(0)
								v87 = F__ZNSt3__26threadD2Ev(m, v70)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return
								} else {
									F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(168))
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										return
									} else {
										F__ZNSt3__25mutex6unlockEv(m, v12)
										mBase = m.M
										v98 = m.ExcPending
										if v98 != 0 {
											return
										} else {
											m.G0 = v9 + int32(16)
											return
										}
									}
								}
							}
						}
					}
				}
			} else {
				v40 = v30
				v41 = v19
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(base.Ui32(v40)>>(uint(int32(7))%32))&int32(33554428))), 0, 4)))
				v52 = v47 + v40&int32(511)<<(uint(int32(3))%32)
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v53
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v55
				if v55 != 0 {
					v59 = base.AtomicRmwAdd32(m, v55, int32(4), int32(1))
				} else {
				}
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = v60 + int32(1)
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
				if v64 != 0 {
					F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(168))
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return
					} else {
						F__ZNSt3__25mutex6unlockEv(m, v12)
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							return
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = l0
					v70 = F__ZNSt3__26threadC2IZN7Manager12scheduleKillERKNS_10shared_ptrI7SessionEEEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSA_DpOT0_(m, v9+int32(12), v9+int32(8))
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						v75 = int32(m.ExcTag)
						v76 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZNSt3__25mutex6unlockEv(m, v12)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
						} else {
							{
								m.ExcTag = uint32(v75)
								m.ExcVals[0] = uint64(v76)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
						if v82 != 0 {
							F__ZSt9terminatev(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v83
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(0)
							v87 = F__ZNSt3__26threadD2Ev(m, v70)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return
							} else {
								F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(168))
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									return
								} else {
									F__ZNSt3__25mutex6unlockEv(m, v12)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										return
									} else {
										m.G0 = v9 + int32(16)
										return
									}
								}
							}
						}
					}
				}
			}
		} else {
			F__ZNSt3__25mutex6unlockEv(m, v12)
			mBase = m.M
			v98 = m.ExcPending
			if v98 != 0 {
				return
			} else {
				m.G0 = v9 + int32(16)
				return
			}
		}
	}
}
func F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v27 int32
	_ = v27
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 288, 1))) = uint8(v4)
	v7 = l0 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8))) = v10 + int64(1)
		F__ZNSt3__218condition_variable10notify_oneEv(m, l0+int32(120))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			F__ZNSt3__25mutex6unlockEv(m, v7)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8))) = v20 + int64(1)
				F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(72))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F__ZN7Sql_cmd12get_dml_statERyS0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v4
	return
}
func F__ZN7analyse14change_columnsEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = l2
	v17 = F_alloc_root(m, v10, int32(104))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v17 != 0 {
			v27 = F__ZN4ItemC2EP3THD(m, v17, l1)
			mBase = m.M
			v28 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 2))) = uint16(v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4))) = int32(10)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4))) = int32(8637349)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16828468)
			v38, v38__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v27, int32(84), v38, v38__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = int32(255)
			v43 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 101, 1))) = uint8(v43)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v17
		v48 = F_alloc_root(m, v10, int32(104))
		mBase = m.M
		v49 = m.ExcPending
		if v49 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v56 = F__ZN4ItemC2EP3THD(m, v48, l1)
			mBase = m.M
			v57 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 100, 2))) = uint16(v57)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 56, 4))) = int32(9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 52, 4))) = int32(8616731)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 80, 4))) = int32(18519724)
			v65 = int32(16828468)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v65
			v67, v67__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v56, int32(84), v67, v67__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = int32(255)
			v72 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 101, 1))) = uint8(v72)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v56
			v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 68, 2))))
			v77 = v75 | v72
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 68, 2))) = uint16(v77)
			v80 = F_alloc_root(m, v10, int32(104))
			mBase = m.M
			v81 = m.ExcPending
			if v81 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v88 = F__ZN4ItemC2EP3THD(m, v80, l1)
				mBase = m.M
				v89 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 100, 2))) = uint16(v89)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 4))) = int32(9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 52, 4))) = int32(8616654)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 80, 4))) = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v65
				base.Simd_p_v128_store(m, v88, int32(84), v8, v8__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = int32(255)
				v102 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 101, 1))) = uint8(v102)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v88
				v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 2))))
				v107 = v105 | v102
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 2))) = uint16(v107)
				v110 = F_alloc_root(m, v10, int32(88))
				mBase = m.M
				v111 = m.ExcPending
				if v111 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v110 != 0 {
						v118 = F__ZN4ItemC2EP3THD(m, v110, l1)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 56, 4))) = int32(10)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 52, 4))) = int32(8590043)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = int32(11)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16827564)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v110
					v130 = F_alloc_root(m, v10, int32(88))
					mBase = m.M
					v131 = m.ExcPending
					if v131 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v137 = m.ExcPending
						if v137 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v130 != 0 {
							v138 = F__ZN4ItemC2EP3THD(m, v130, l1)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 56, 4))) = int32(10)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 52, 4))) = int32(8589876)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = int32(11)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16827564)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v130
						v150 = F_alloc_root(m, v10, int32(88))
						mBase = m.M
						v151 = m.ExcPending
						if v151 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v157 = m.ExcPending
							if v157 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v150 != 0 {
								v158 = F__ZN4ItemC2EP3THD(m, v150, l1)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 56, 4))) = int32(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 52, 4))) = int32(8469311)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4))) = int32(11)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = int32(16827564)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v150
							v170 = F_alloc_root(m, v10, int32(88))
							mBase = m.M
							v171 = m.ExcPending
							if v171 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v177 = m.ExcPending
								if v177 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v170 != 0 {
									v178 = F__ZN4ItemC2EP3THD(m, v170, l1)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 56, 4))) = int32(5)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 52, 4))) = int32(8478353)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = int32(11)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(16827564)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v170
								v190 = F_alloc_root(m, v10, int32(104))
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v190 != 0 {
										v198 = F__ZN4ItemC2EP3THD(m, v190, l1)
										mBase = m.M
										v199 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 100, 2))) = uint16(v199)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 56, 4))) = int32(23)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 52, 4))) = int32(8590091)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 80, 4))) = int32(18519724)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))) = int32(16828468)
										base.Simd_p_v128_store(m, v198, int32(84), v8, v8__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4))) = int32(255)
										v213 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 101, 1))) = uint8(v213)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v190
									v218 = F_alloc_root(m, v10, int32(104))
									mBase = m.M
									v219 = m.ExcPending
									if v219 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v225 = m.ExcPending
										if v225 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v226 = F__ZN4ItemC2EP3THD(m, v218, l1)
										mBase = m.M
										v227 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 100, 2))) = uint16(v227)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 56, 4))) = int32(3)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 52, 4))) = int32(8660261)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 80, 4))) = int32(18519724)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = int32(16828468)
										base.Simd_p_v128_store(m, v226, int32(84), v8, v8__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = int32(255)
										v241 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 101, 1))) = uint8(v241)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v226
										v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 68, 2))))
										v246 = v244 | v241
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 68, 2))) = uint16(v246)
										v249 = F_alloc_root(m, v10, int32(104))
										mBase = m.M
										v250 = m.ExcPending
										if v250 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v256 = m.ExcPending
											if v256 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v249 != 0 {
												v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
												v258 = F__ZN4ItemC2EP3THD(m, v249, l1)
												mBase = m.M
												v259 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 100, 2))) = uint16(v259)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 56, 4))) = int32(17)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 52, 4))) = int32(8630683)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 80, 4))) = int32(18519724)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = int32(16828468)
												base.Simd_p_v128_store(m, v258, int32(84), v8, v8__h)
												v271 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 101, 1))) = uint8(v271)
												v273 = int32(1024)
												if base.Ui32(v257) <= base.Ui32(v273) {
													v276 = v273
												} else {
													v276 = v257
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4))) = v276
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v249
											v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											v284 = F_alloc_root(m, v282, int32(8))
											mBase = m.M
											v285 = m.ExcPending
											if v285 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v475 = m.ExcPending
												if v475 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v284 == int32(0) {
													v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4))) = v281
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4))) = int32(18584248)
													v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4))) = v284
													v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v297
													v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v299 + int32(1)
												}
												v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
												v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
												v306 = F_alloc_root(m, v304, int32(8))
												mBase = m.M
												v307 = m.ExcPending
												if v307 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v475 = m.ExcPending
													if v475 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v306 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 4, 4))) = v303
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4))) = int32(18584248)
														v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v306
														v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
														v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v314
														v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v316 + int32(1)
													} else {
														v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = int32(0)
													}
													v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
													v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
													v326 = F_alloc_root(m, v324, int32(8))
													mBase = m.M
													v327 = m.ExcPending
													if v327 != 0 {
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v475 = m.ExcPending
														if v475 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v326 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 4))) = v323
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = int32(18584248)
															v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v326
															v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
															v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v334
															v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v336 + int32(1)
														} else {
															v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4))) = int32(0)
														}
														v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
														v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
														v346 = F_alloc_root(m, v344, int32(8))
														mBase = m.M
														v347 = m.ExcPending
														if v347 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v475 = m.ExcPending
															if v475 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v346 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4))) = v343
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(18584248)
																v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4))) = v346
																v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v354
																v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v356 + int32(1)
															} else {
																v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4))) = int32(0)
															}
															v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
															v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
															v366 = F_alloc_root(m, v364, int32(8))
															mBase = m.M
															v367 = m.ExcPending
															if v367 != 0 {
																m.ExcPending = 0
																m.G0 = v9
																F__ZSt9terminatev(m)
																mBase = m.M
																v475 = m.ExcPending
																if v475 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v366 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4))) = v363
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = int32(18584248)
																	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4))) = v366
																	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v374
																	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v376 + int32(1)
																} else {
																	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4))) = int32(0)
																}
																v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
																v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																v386 = F_alloc_root(m, v384, int32(8))
																mBase = m.M
																v387 = m.ExcPending
																if v387 != 0 {
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v475 = m.ExcPending
																	if v475 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v386 != 0 {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 4, 4))) = v383
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = int32(18584248)
																		v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4))) = v386
																		v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																		v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v394
																		v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v396 + int32(1)
																	} else {
																		v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4))) = int32(0)
																	}
																	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
																	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																	v406 = F_alloc_root(m, v404, int32(8))
																	mBase = m.M
																	v407 = m.ExcPending
																	if v407 != 0 {
																		m.ExcPending = 0
																		m.G0 = v9
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v475 = m.ExcPending
																		if v475 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		if v406 != 0 {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 4, 4))) = v403
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4))) = int32(18584248)
																			v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4))) = v406
																			v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																			v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v414
																			v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v416 + int32(1)
																		} else {
																			v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 4))) = int32(0)
																		}
																		v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
																		v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																		v426 = F_alloc_root(m, v424, int32(8))
																		mBase = m.M
																		v427 = m.ExcPending
																		if v427 != 0 {
																			m.ExcPending = 0
																			m.G0 = v9
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v475 = m.ExcPending
																			if v475 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			if v426 != 0 {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 4, 4))) = v423
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4))) = int32(18584248)
																				v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4))) = v426
																				v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																				v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v434
																				v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v436 + int32(1)
																			} else {
																				v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4))) = int32(0)
																			}
																			v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
																			v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																			v446 = F_alloc_root(m, v444, int32(8))
																			mBase = m.M
																			v447 = m.ExcPending
																			if v447 != 0 {
																				m.ExcPending = 0
																				m.G0 = v9
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v475 = m.ExcPending
																				if v475 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				if v446 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 4, 4))) = v443
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4))) = int32(18584248)
																					v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 4))) = v446
																					v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																					v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v454
																					v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v456 + int32(1)
																				} else {
																					v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 4))) = int32(0)
																				}
																				v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
																				v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																				v466 = F_alloc_root(m, v464, int32(8))
																				mBase = m.M
																				v467 = m.ExcPending
																				if v467 != 0 {
																					m.ExcPending = 0
																					m.G0 = v9
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v475 = m.ExcPending
																					if v475 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					if v466 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 4, 4))) = v463
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4))) = int32(18584248)
																						v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = v466
																						v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																						v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v482
																						v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																						v486 = v484 + int32(1)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v486
																						v492 = v486
																					} else {
																						v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4))) = int32(0)
																						v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																						v492 = v491
																					}
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v492
																					v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v494
																					v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																					if v492 != 0 {
																						v499 = v496
																					} else {
																						v499 = l0 + int32(76)
																					}
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v499
																					return int32(0)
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
					}
				}
			}
		}
	}
}
func F__ZN7handler11engine_nameEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3<<(uint(int32(2))%32))), 27458080, 4)))
	return v6
}
func F__ZN7handler12ha_write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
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
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v127 int64
	_ = v127
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	var v177 int64
	_ = v177
	var v180 int64
	_ = v180
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v189 int64
	_ = v189
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int64
	_ = v203
	var v207 int64
	_ = v207
	var v208 int64
	_ = v208
	var v210 int64
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int64
	_ = v260
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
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
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v306 int64
	_ = v306
	var v307 int64
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int64
	_ = v361
	var v363 int64
	_ = v363
	var v365 int32
	_ = v365
	var v366 int64
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v383 int64
	_ = v383
	var v384 int64
	_ = v384
	var v389 int64
	_ = v389
	var v392 int64
	_ = v392
	var v399 int32
	_ = v399
	var v400 int64
	_ = v400
	var v401 int64
	_ = v401
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int64
	_ = v418
	var v422 int64
	_ = v422
	var v423 int64
	_ = v423
	var v425 int64
	_ = v425
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	if v9&int32(64) != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	if v216 != 0 {
		v439 = v216
		goto L65
	} else {
		goto L66
	}
L2:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 32, 4)))
	v163 = m.G0
	v165 = v163 - int32(16)
	m.G0 = v165
	v168 = F_gettimeofday(m, v165)
	mBase = m.M
	if v168 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 472, 4))) = v17
	return v153
L4:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 128, 4)))
	if v139 == int32(0) {
		v151 = v50
		v153 = v48
		goto L3
	} else {
		goto L45
	}
L5:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v77 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 4)))
	if v12 != v15 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 472, 4)))
	v19 = F__ZN7handler17ha_check_overlapsEPKhS1_(m, l0, int32(0), l1)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v19 != 0 {
		v151 = v23
		v153 = v19
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 733, 1))))
	if v25 != int32(1) {
		v62 = v23
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 472, 4))) = v17
	goto L5
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4))) = int32(-1)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 644, 4)))
	if v31 == int32(0) {
		v62 = v23
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v37 = v23
	v38 = int32(64)
	v39 = v30
	v40 = int32(0)
	goto L14
L14:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v38)), 0, 4)))
	if v45 == int32(5) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v62 = v52
	goto L11
L16:
	;
	v48 = F__ZN7handler30check_duplicate_long_entry_keyEPKhj(m, l0, l1, v40)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L8
	} else {
		goto L19
	}
L17:
	;
	v52 = v37
	v53 = v39
	goto L18
L18:
	;
	v57 = v40 + int32(1)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 644, 4)))
	if base.Ui32(v57) < base.Ui32(v58) {
		v37 = v52
		v38 = v38 + int32(120)
		v39 = v53
		v40 = v57
		goto L14
	} else {
		goto L21
	}
L19:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v48 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = v50
	v53 = v51
	goto L18
L21:
	;
	goto L15
L22:
	;
	v80 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v80)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v85 != 0 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	goto L24
L24:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 32, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3560, 4))) = v119 + int32(1)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 32, 4)))
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 10112, 8)))
	v127 = v125 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 10112, 8))) = v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 48, 4)))
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4544, 8)))
	if base.Ui64(v130) < base.Ui64(v127) {
		goto L39
	} else {
		goto L40
	}
L25:
	;
	goto L24
L26:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v94 = v89 + v91<<(uint(int32(5))%32)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 7560, 4)))
	if v95 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 32, 4)))
	if v86 != 0 {
		v89 = v86
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v88 = F__current_thd(m)
	mBase = m.M
	v89 = v88
	goto L26
L30:
	;
	goto L29
L31:
	;
	goto L25
L32:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v98 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 10, 1))))
	if v106&int32(1) == int32(0) {
		goto L31
	} else {
		goto L38
	}
L34:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 552, 4)))
	if v99 != 0 {
		v105 = v90
		goto L33
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 7564, 1))))
	v102 = v100 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 7564, 1))) = uint8(v102)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v105 = v104
	goto L33
L37:
	;
	goto L36
L38:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 7564, 1))))
	v113 = v111 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 7564, 1))) = uint8(v113)
	goto L31
L39:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v124)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L8
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	if v134 != 0 {
		goto L2
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 648, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L8
	} else {
		goto L44
	}
L44:
	;
	v216 = v137
	goto L1
L45:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	if v142&int32(64) != 0 {
		v151 = v50
		v153 = v48
		goto L3
	} else {
		goto L46
	}
L46:
	;
	v145 = F__ZN7handler21update_auto_incrementEv(m, l0)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L8
	} else {
		goto L47
	}
L47:
	;
	if v145 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v147 = v145
	goto L50
L49:
	;
	v147 = v48
	goto L50
L50:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v151 = v148
	v153 = v147
	goto L3
L51:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 8))) = v180
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 10640, 4)))
	if v187 != 0 {
		goto L57
	} else {
		goto L58
	}
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v180
	m.G0 = v165 + int32(16)
	goto L51
L53:
	;
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 8)))
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
	v180 = v171 + v172*int64(1000000)
	goto L52
L54:
	;
	goto L55
L55:
	;
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v180 = v177 + int64(1)
	goto L52
L56:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 648, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L8
	} else {
		goto L60
	}
L57:
	;
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 8)))
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 8))) = v188 + (v180 - v189)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 10640, 4))) = int32(0)
	goto L59
L58:
	;
	goto L59
L59:
	;
	goto L56
L60:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 32, 4)))
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 8))) = v203 + int64(1)
	v207 = F_my_timer_microseconds(m)
	mBase = m.M
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 8)))
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 8))) = v207 - v208 + v210
	F__Z24process_gap_time_trackerP3THDy(m, v201, v207)
	mBase = m.M
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 24, 4)))
	if v214 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v216 = v197
	goto L1
L62:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v201, v214, v207)
	mBase = m.M
	goto L64
L63:
	;
	goto L64
L64:
	;
	goto L61
L65:
	;
	return v439
L66:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	if v220&int32(64) == int32(0) {
		v241 = v219
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if l0 == v332 {
		goto L114
	} else {
		goto L115
	}
L68:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 156, 4)))
	if v243 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L69:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 112, 4)))
	if v225 != v227 {
		v241 = v219
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 472, 4)))
	v231 = F__ZN7handler17ha_check_overlapsEPKhS1_(m, l0, int32(0), l1)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L8
	} else {
		goto L71
	}
L71:
	;
	if v231 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 472, 4))) = v229
	v331 = v231
	goto L67
L73:
	;
	goto L74
L74:
	;
	v236 = F__ZN7handler21ha_check_long_uniquesEPKhS1_(m, l0, int32(0), l1)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L8
	} else {
		goto L75
	}
L75:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 472, 4))) = v229
	if v236 != 0 {
		v331 = v236
		goto L67
	} else {
		goto L76
	}
L76:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v241 = v240
	goto L68
L77:
	;
	if v259 != 0 {
		v439 = v259
		goto L65
	} else {
		goto L83
	}
L78:
	;
	v259 = int32(0)
	goto L77
L79:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 32, 4)))
	if v246 == int32(0) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 112, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 644, 4)))
	v255 = F__Z12mhnsw_insertP5TABLEP6st_key(m, v241, v249+v251*int32(120))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L8
	} else {
		goto L81
	}
L81:
	;
	if v255 != 0 {
		v259 = v255
		goto L77
	} else {
		goto L82
	}
L82:
	;
	goto L78
L83:
	;
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 8))) = v260 + int64(1)
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 1))))
	if v264 != int32(1) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	return int32(0)
L85:
	;
	goto L86
L86:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1210, 1))))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 32, 4)))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 9624, 1))))
	if v272 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v279 = F__ZN3THD21binlog_setup_trx_dataEv(m, v271)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L8
	} else {
		goto L91
	}
L88:
	;
	v273 = F__ZN3THD23binlog_write_table_mapsEv(m, v271)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L8
	} else {
		goto L89
	}
L89:
	;
	if v273 == int32(0) {
		goto L87
	} else {
		goto L90
	}
L90:
	;
	return int32(161)
L91:
	;
	if v279 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	return int32(128)
L93:
	;
	goto L94
L94:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 1904, 4)))
	v292 = int32(1)
	v293 = (int32(base.Ui32(v288)>>(uint(int32(25))%32)) | v269) & v292
	if v293 != 0 {
		v320 = v292
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v323 != 0 {
		goto L107
	} else {
		goto L108
	}
L96:
	;
	v323 = v320
	goto L95
L97:
	;
	v297 = F_thd_get_ha_data(m, v271, int32(27468872))
	mBase = m.M
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 9620, 4)))
	if v298 == int32(2) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v323 = int32(0)
	goto L95
L99:
	;
	goto L100
L100:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 2455, 1))))
	if v302 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v323 = int32(0)
	goto L95
L102:
	;
	goto L103
L103:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 496, 4)))
	if v304 != 0 {
		v320 = v292
		goto L96
	} else {
		goto L104
	}
L104:
	;
	v306 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 528, 4))))
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 272, 8)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 312, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 304, 4)))
	if v306 == v307+base.I64_extend_i32_s(v308-v309) {
		v320 = int32(0)
		goto L96
	} else {
		goto L105
	}
L105:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 500, 1))))
	v320 = base.B2i32(v314&int32(10) != int32(0))
	goto L96
L106:
	;
	v328 = F__ZN3THD16binlog_write_rowEP5TABLEP9Event_logP17binlog_cache_databPKh(m, v271, v270, int32(27464520), v279+v326, v293, l1)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L8
	} else {
		goto L110
	}
L107:
	;
	v326 = int32(272)
	goto L109
L108:
	;
	v326 = int32(8)
	goto L109
L109:
	;
	goto L106
L110:
	;
	if v328 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v330 = int32(161)
	goto L113
L112:
	;
	v330 = int32(0)
	goto L113
L113:
	;
	v439 = v330
	goto L65
L114:
	;
	return v331
L115:
	;
	goto L116
L116:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 640, 4)))
	v338 = m.T0[v337].(func(*base.Module, int32, int32) int32)(m, v332, int32(0))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L8
	} else {
		goto L117
	}
L117:
	;
	if v338 != 0 {
		v439 = v338
		goto L65
	} else {
		goto L118
	}
L118:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 316, 4)))
	m.T0[v341].(func(*base.Module, int32, int32))(m, l0, l1)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L8
	} else {
		goto L119
	}
L119:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 292, 4)))
	v349 = m.T0[v348].(func(*base.Module, int32, int32, int32) int32)(m, v344, v345, v346)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L8
	} else {
		goto L120
	}
L120:
	;
	if v349 != 0 {
		v439 = v349
		goto L65
	} else {
		goto L121
	}
L121:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 32, 4)))
	v354 = v352 + int32(3496)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4))) = v355 + int32(1)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 32, 4)))
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 10112, 8)))
	v363 = v361 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 10112, 8))) = v363
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 48, 4)))
	v366 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4544, 8)))
	if base.Ui64(v366) < base.Ui64(v363) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v360)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L8
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	if v370 != 0 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	goto L124
L126:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 32, 4)))
	v375 = m.G0
	v377 = v375 - int32(16)
	m.G0 = v377
	v380 = F_gettimeofday(m, v377)
	mBase = m.M
	if v380 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L127:
	;
	goto L128
L128:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 660, 4)))
	v412 = m.T0[v411].(func(*base.Module, int32, int32) int32)(m, v409, l1)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L8
	} else {
		goto L138
	}
L129:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 16, 8))) = v392
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 10640, 4)))
	if v399 != 0 {
		goto L135
	} else {
		goto L136
	}
L130:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v392
	m.G0 = v377 + int32(16)
	goto L129
L131:
	;
	v383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 8, 8)))
	v384 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 8)))
	v392 = v383 + v384*int64(1000000)
	goto L130
L132:
	;
	goto L133
L133:
	;
	v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v392 = v389 + int64(1)
	goto L130
L134:
	;
	goto L128
L135:
	;
	v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 8)))
	v401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 8))) = v400 + (v392 - v401)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 10640, 4))) = int32(0)
	goto L137
L136:
	;
	goto L137
L137:
	;
	goto L134
L138:
	;
	if v370 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 32, 4)))
	v418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 8))) = v418 + int64(1)
	v422 = F_my_timer_microseconds(m)
	mBase = m.M
	v423 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 16, 8)))
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 8))) = v422 - v423 + v425
	F__Z24process_gap_time_trackerP3THDy(m, v416, v422)
	mBase = m.M
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 24, 4)))
	if v429 != 0 {
		goto L143
	} else {
		goto L144
	}
L140:
	;
	goto L141
L141:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 644, 4)))
	v434 = m.T0[v433].(func(*base.Module, int32) int32)(m, v431)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L8
	} else {
		goto L146
	}
L142:
	;
	goto L141
L143:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v416, v429, v422)
	mBase = m.M
	goto L145
L144:
	;
	goto L145
L145:
	;
	goto L142
L146:
	;
	if v412 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v436 = v412
	goto L149
L148:
	;
	v436 = v331
	goto L149
L149:
	;
	return v436
}
func F__ZN7handler12rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = v8
	v12 = v7
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v14 = F__Z15rename_file_extPKcS0_S0_(m, l1, l2, v9)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v49 = v12 + int32(4)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v50 != 0 {
		v9 = v50
		v12 = v49
		goto L4
	} else {
		goto L19
	}
L7:
	;
	return int32(0)
L8:
	;
	if v14 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v20 = m.G1
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(368))), 0, 4)))
	goto L10
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v24 == int32(44) {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	if v24 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return v24
L13:
	;
	if base.Ui32(v12) < base.Ui32(v7) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v33 = v12
	goto L15
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v36 = F__Z15rename_file_extPKcS0_S0_(m, l2, l1, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L7
	} else {
		goto L17
	}
L16:
	;
	goto L12
L17:
	;
	v39 = v33 - int32(4)
	if base.Ui32(v7) <= base.Ui32(v39) {
		v33 = v39
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	goto L5
}
func F__ZN7handler13ha_index_initEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 632, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(0)
		} else {
		}
		return v6
	}
}
func F__ZN7handler14index_read_mapEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	v6 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4)))
	v14 = v11 + v9*int32(120)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1867, 1))))
	if v18&int32(8) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 732, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, v51, l4)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	goto L1
L3:
	;
	v21 = int32(24)
	goto L5
L4:
	;
	v21 = int32(16)
	goto L5
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v21)), 0, 4)))
	if v23 == int32(0) {
		v51 = v6
		goto L2
	} else {
		goto L6
	}
L6:
	;
	if l3 == int32(0) {
		v51 = v6
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
	v35 = v28 + int32(16)
	v37 = l3
	v38 = int32(0)
	goto L8
L8:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v40 = v39 + v38
	if base.Ui32(v28+v23*int32(28)) <= base.Ui32(v35+int32(12)) {
		v51 = v40
		goto L2
	} else {
		goto L10
	}
L9:
	;
	v51 = v40
	goto L2
L10:
	;
	v47 = int32(base.Ui32(v37) >> (uint(int32(1)) % 32))
	if v47 != 0 {
		v35 = v35 + int32(28)
		v37 = v47
		v38 = v40
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	return int32(0)
L13:
	;
	return v54
}
func F__ZN7handler15delete_all_rowsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v2 = m.G1
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(368))), 0, 4)))
	v6 = int32(131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v6
	return v6
}
func F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v36 int64
	_ = v36
	var v39 int64
	_ = v39
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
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
	var v62 int64
	_ = v62
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v69 int64
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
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
	var v134 int64
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	if v9 == int32(0) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v75 = v14
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 32, 4)))
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 3508, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 3508, 4))) = v80 + int32(1)
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 32, 4)))
			v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 10112, 8)))
			v88 = v86 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 10112, 8))) = v88
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 48, 4)))
			v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4544, 8)))
			if base.Ui64(v91) < base.Ui64(v88) {
				F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v85)
				mBase = m.M
				v94 = m.ExcPending
				if v94 != 0 {
					return int32(0)
				} else {
					if v75 == int32(0) {
						v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
						v98 = int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8))) = v97 + v98
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						v104 = l0 + v101<<(uint(int32(3))%32)
						v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 504, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 504, 8))) = v105 + v98
						v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
						if v111 != 0 {
							v112 = int32(456)
						} else {
							v112 = int32(448)
						}
						v113 = l0 + v112
						v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v114 + int64(1)
						v118 = int32(0)
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 120, 4)))
						if v120 == v118 {
							v140 = v118
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
							return v75
						} else {
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 36, 4)))
							if l1 != v123 {
								v140 = v118
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
								return v75
							} else {
								v126 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v119, l0, int32(0))
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									return int32(0)
								} else {
									v140 = v118
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
									return v75
								}
							}
						}
					} else {
						v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 32, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3512, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3512, 4))) = v130 + int32(1)
						v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = v134 + int64(1)
						v140 = int32(2)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
						return v75
					}
				}
			} else {
				if v75 == int32(0) {
					v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
					v98 = int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8))) = v97 + v98
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
					v104 = l0 + v101<<(uint(int32(3))%32)
					v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 504, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 504, 8))) = v105 + v98
					v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
					if v111 != 0 {
						v112 = int32(456)
					} else {
						v112 = int32(448)
					}
					v113 = l0 + v112
					v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v114 + int64(1)
					v118 = int32(0)
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 120, 4)))
					if v120 == v118 {
						v140 = v118
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
						return v75
					} else {
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 36, 4)))
						if l1 != v123 {
							v140 = v118
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
							return v75
						} else {
							v126 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v119, l0, int32(0))
							mBase = m.M
							v127 = m.ExcPending
							if v127 != 0 {
								return int32(0)
							} else {
								v140 = v118
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
								return v75
							}
						}
					}
				} else {
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 32, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3512, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3512, 4))) = v130 + int32(1)
					v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = v134 + int64(1)
					v140 = int32(2)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
					return v75
				}
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
		v22 = m.G0
		v24 = v22 - int32(16)
		m.G0 = v24
		v27 = F_gettimeofday(m, v24)
		mBase = m.M
		if v27 == int32(0) {
			v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8)))
			v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
			v39 = v30 + v31*int64(1000000)
		} else {
			v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
			v39 = v36 + int64(1)
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v39
		m.G0 = v24 + int32(16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v39
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10640, 4)))
		if v46 != 0 {
			v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
			v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10648, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v47 + (v39 - v48)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10640, 4))) = int32(0)
		} else {
		}
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 196, 4)))
		v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
		mBase = m.M
		v57 = m.ExcPending
		if v57 != 0 {
			return int32(0)
		} else {
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 32, 4)))
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = v62 + int64(1)
			v66 = F_my_timer_microseconds(m)
			mBase = m.M
			v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 8)))
			v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 8))) = v66 - v67 + v69
			F__Z24process_gap_time_trackerP3THDy(m, v60, v66)
			mBase = m.M
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 4)))
			if v73 != 0 {
				F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v60, v73, v66)
				mBase = m.M
			} else {
			}
			v75 = v56
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 32, 4)))
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 3508, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 3508, 4))) = v80 + int32(1)
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 32, 4)))
			v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 10112, 8)))
			v88 = v86 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 10112, 8))) = v88
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 48, 4)))
			v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4544, 8)))
			if base.Ui64(v91) < base.Ui64(v88) {
				F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v85)
				mBase = m.M
				v94 = m.ExcPending
				if v94 != 0 {
					return int32(0)
				} else {
					if v75 == int32(0) {
						v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
						v98 = int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8))) = v97 + v98
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						v104 = l0 + v101<<(uint(int32(3))%32)
						v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 504, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 504, 8))) = v105 + v98
						v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
						if v111 != 0 {
							v112 = int32(456)
						} else {
							v112 = int32(448)
						}
						v113 = l0 + v112
						v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v114 + int64(1)
						v118 = int32(0)
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 120, 4)))
						if v120 == v118 {
							v140 = v118
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
							return v75
						} else {
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 36, 4)))
							if l1 != v123 {
								v140 = v118
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
								return v75
							} else {
								v126 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v119, l0, int32(0))
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									return int32(0)
								} else {
									v140 = v118
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
									return v75
								}
							}
						}
					} else {
						v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 32, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3512, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3512, 4))) = v130 + int32(1)
						v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = v134 + int64(1)
						v140 = int32(2)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
						return v75
					}
				}
			} else {
				if v75 == int32(0) {
					v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
					v98 = int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8))) = v97 + v98
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
					v104 = l0 + v101<<(uint(int32(3))%32)
					v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 504, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 504, 8))) = v105 + v98
					v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
					if v111 != 0 {
						v112 = int32(456)
					} else {
						v112 = int32(448)
					}
					v113 = l0 + v112
					v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v114 + int64(1)
					v118 = int32(0)
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 120, 4)))
					if v120 == v118 {
						v140 = v118
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
						return v75
					} else {
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 36, 4)))
						if l1 != v123 {
							v140 = v118
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
							return v75
						} else {
							v126 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v119, l0, int32(0))
							mBase = m.M
							v127 = m.ExcPending
							if v127 != 0 {
								return int32(0)
							} else {
								v140 = v118
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
								return v75
							}
						}
					}
				} else {
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 32, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3512, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 3512, 4))) = v130 + int32(1)
					v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = v134 + int64(1)
					v140 = int32(2)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 472, 4))) = v140
					return v75
				}
			}
		}
	}
}
func F__ZN7handler18direct_update_rowsEPyS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return int32(131)
}
func F__ZN7handler21ha_check_long_uniquesEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	v4 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 733, 1))))
	if v11 != int32(1) {
		v95 = v4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(0)
L2:
	;
	return v95
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4))) = int32(-1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 644, 4)))
	if v17 == int32(0) {
		v95 = v4
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if l1 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v24 = v9
	v25 = v4
	v26 = int32(64)
	goto L8
L6:
	;
	goto L7
L7:
	;
	v57 = v9
	v58 = v4
	v59 = int32(64)
	v61 = v16
	goto L18
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4)))
	v30 = v29 + v26
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v31 != int32(5) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L1
L10:
	;
	v48 = v25 + int32(1)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 644, 4)))
	if base.Ui32(v48) < base.Ui32(v51) {
		v24 = v49
		v25 = v48
		v26 = v26 + int32(120)
		goto L8
	} else {
		goto L17
	}
L11:
	;
	v36 = F__ZL25long_unique_fields_differP6st_keyPKh(m, v30+int32(-64), l1)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	if v36 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v42 = F__ZN7handler30check_duplicate_long_entry_keyEPKhj(m, l0, l2, v25)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	if v42 != 0 {
		v95 = v42
		goto L2
	} else {
		goto L16
	}
L16:
	;
	goto L10
L17:
	;
	goto L9
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 112, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v59)), 0, 4)))
	if v64 == int32(5) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 128, 4)))
	if v80 == int32(0) {
		v95 = v67
		goto L2
	} else {
		goto L27
	}
L20:
	;
	goto L19
L21:
	;
	v67 = F__ZN7handler30check_duplicate_long_entry_keyEPKhj(m, l0, l2, v58)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L12
	} else {
		goto L24
	}
L22:
	;
	v71 = v57
	v73 = v61
	goto L23
L23:
	;
	v77 = v58 + int32(1)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 644, 4)))
	if base.Ui32(v77) < base.Ui32(v78) {
		v57 = v71
		v58 = v77
		v59 = v59 + int32(120)
		v61 = v73
		goto L18
	} else {
		goto L26
	}
L24:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v67 != 0 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = v69
	v73 = v70
	goto L23
L26:
	;
	goto L1
L27:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	if v83&int32(64) != 0 {
		v95 = v67
		goto L2
	} else {
		goto L28
	}
L28:
	;
	v86 = F__ZN7handler21update_auto_incrementEv(m, l0)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L12
	} else {
		goto L29
	}
L29:
	;
	if v86 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v88 = v86
	goto L32
L31:
	;
	v88 = v67
	goto L32
L32:
	;
	v95 = v88
	goto L2
}
func F__ZN7handler21multi_range_read_nextEPPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 365, 1))))
	if v4 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v68
	return v67
L2:
	;
	v29 = v26
	goto L16
L3:
	;
	v26 = int32(1)
	goto L2
L4:
	;
	v26 = int32(0)
	goto L2
L5:
	;
	v7 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 365, 1))) = uint8(v7)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if v9 != int32(48) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 256, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v20 = F__ZN7handler27ha_was_semi_consistent_readEv(m, l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L11
	} else {
		goto L14
	}
L11:
	;
	return int32(0)
L12:
	;
	if v14 == int32(137) {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v67 = v14
	goto L1
L14:
	;
	if v20 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	goto L4
L16:
	;
	if v29 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v29 = int32(1)
	goto L16
L19:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, v32, l0+int32(292))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	if v44 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	if v36 == int32(0) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v67 = int32(137)
	goto L1
L24:
	;
	v45 = l0 + int32(292)
	goto L26
L25:
	;
	v45 = int32(0)
	goto L26
L26:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v49 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v50 = l0 + int32(308)
	goto L29
L28:
	;
	v50 = int32(0)
	goto L29
L29:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 1))))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 252, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v45, v50, int32(base.Ui32(v51&int32(32))>>(uint(int32(5))%32)), v56)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	if v59 != int32(137) {
		v67 = v59
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v29 = int32(0)
	goto L16
}
func F__ZN7handler26cancel_pushed_rowid_filterEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4))) = int32(0)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 1))))
	if v4 == int32(1) {
		v7 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 1))) = uint8(v7)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 576, 4)))
		m.T0[v10].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN7handler27multi_range_read_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int64 {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v15 int32
	_ = v15
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v177 int32
	_ = v177
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int64
	_ = v215
	var v218 int64
	_ = v218
	var v222 int32
	_ = v222
	var v234 int64
	_ = v234
	var v237 int64
	_ = v237
	var v238 int32
	_ = v238
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v245 int64
	_ = v245
	var v246 int64
	_ = v246
	var v253 int64
	_ = v253
	var v254 int64
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v280 int64
	_ = v280
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int64
	_ = v303
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v317 float64
	_ = v317
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int64
	_ = v333
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v347 float64
	_ = v347
	var v348 int64
	_ = v348
	var v353 int64
	_ = v353
	var v358 int64
	_ = v358
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int64
	_ = v366
	var v367 int32
	_ = v367
	var v370 int64
	_ = v370
	var v376 int64
	_ = v376
	var v377 int64
	_ = v377
	var v379 int64
	_ = v379
	var v384 int64
	_ = v384
	var v388 int64
	_ = v388
	var v390 int64
	_ = v390
	var v392 int64
	_ = v392
	var v399 int64
	_ = v399
	var v402 int64
	_ = v402
	var v404 int64
	_ = v404
	var v409 int64
	_ = v409
	var v418 int64
	_ = v418
	var v419 int64
	_ = v419
	var v421 int64
	_ = v421
	var v426 int64
	_ = v426
	var v428 int64
	_ = v428
	var v430 int64
	_ = v430
	var v432 int64
	_ = v432
	var v433 int64
	_ = v433
	var v434 int64
	_ = v434
	var v436 int64
	_ = v436
	var v438 int64
	_ = v438
	var v439 int64
	_ = v439
	var v441 int64
	_ = v441
	var v442 int64
	_ = v442
	var v443 int64
	_ = v443
	var v444 int64
	_ = v444
	var v445 int64
	_ = v445
	var v446 int64
	_ = v446
	var v449 int32
	_ = v449
	var v450 int64
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v472 int64
	_ = v472
	var v473 int64
	_ = v473
	var v477 int32
	_ = v477
	var v479 int64
	_ = v479
	var v485 int64
	_ = v485
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v502 int64
	_ = v502
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 float64
	_ = v516
	var v517 float64
	_ = v517
	var v519 float64
	_ = v519
	var v521 float64
	_ = v521
	var v523 float64
	_ = v523
	var v525 float64
	_ = v525
	var v527 float64
	_ = v527
	var v529 float64
	_ = v529
	var v531 float64
	_ = v531
	var v558 int64
	_ = v558
	v10 = int64(0)
	v15 = int32(0)
	v33 = m.G0
	v35 = v33 - int32(128)
	m.G0 = v35
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 112, 4)))
	v44 = v41 + l1*int32(120)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 84, 4)))
	if v45 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	v58 = int32(0)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2408, 4)))
	v60 = m.G0
	v62 = v60 - int32(48)
	m.G0 = v62
	if v59 != 0 {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v55 = v45
	goto L4
L3:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 9, 1))))
	if v46&int32(2) != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v56 = v55
	goto L1
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 428, 4)))
	v56 = v50
	goto L1
L6:
	;
	goto L7
L7:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 396, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v55 = v52 + v53
	goto L4
L8:
	;
	m.G0 = v62 + int32(48)
	v194 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v194
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v199 = m.T0[v198].(func(*base.Module, int32, int32, int32) int32)(m, l3, v194, v197)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L12
	} else {
		goto L25
	}
L9:
	;
	v64 = int32(0)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v67 = m.T0[v66].(func(*base.Module, int32, int32, int32) int32)(m, l3, v64, v64)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v177 = int32(0)
	goto L8
L12:
	;
	return int64(0)
L13:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32) int32)(m, v67, v62+int32(8))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if v74 != 0 {
		v177 = v15
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v104 = v15
	goto L16
L16:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 44, 4)))
	if v108&int32(96) == int32(32) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L11
L18:
	;
	v113 = int32(1)
	v115 = v104 + v113
	if base.Ui32(v59) <= base.Ui32(v115) {
		v177 = v113
		goto L8
	} else {
		goto L21
	}
L19:
	;
	v118 = v104
	goto L20
L20:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32, int32) int32)(m, v67, v62+int32(8))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L12
	} else {
		goto L22
	}
L21:
	;
	v118 = v115
	goto L20
L22:
	;
	if v122 == int32(0) {
		v104 = v118
		goto L16
	} else {
		goto L23
	}
L23:
	;
	goto L17
L24:
	;
	m.G0 = v35 + int32(128)
	return v558
L25:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v204 = m.T0[v203].(func(*base.Module, int32, int32) int32)(m, v199, v35+int32(88))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L12
	} else {
		goto L26
	}
L26:
	;
	if v204 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v212 = base.I32_div_u_s(int32(base.Ui32(v57*int32(3))>>(uint(int32(2))%32)), v56)
	v213 = int32(1)
	v215 = base.I64_extend_i32_u(v212 + v213)
	v218 = int64(-1)
	v222 = l1 * int32(120)
	v234 = v10
	v237 = v218
	v238 = v58
	v240 = v10
	v241 = v10
	v245 = v10
	v246 = v10
	v253 = v10
	v254 = v10
	goto L30
L28:
	;
	v472 = v10
	v473 = v10
	v477 = v58
	v479 = v10
	v485 = v10
	goto L29
L29:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v497 = v495 | int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v497
	v500 = v477 - base.I32_wrap_i64(v479)
	if base.Ui64(v485) < base.Ui64(v37) {
		goto L89
	} else {
		goto L90
	}
L30:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 10404, 4)))
	if v256 != 0 {
		v558 = v218
		goto L24
	} else {
		goto L32
	}
L31:
	;
	if v450 == int64(-1) {
		v558 = v218
		goto L24
	} else {
		goto L88
	}
L32:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 124, 4)))
	if v257&int32(128) != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v257&int32(80) == int32(16) {
		goto L44
	} else {
		goto L45
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 100, 4))) = v257 & int32(-129)
	v274 = v35 + int32(88)
	v275 = int32(0)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4)))
	if v269 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v270 = v35 + int32(88)
	goto L39
L38:
	;
	v270 = int32(0)
	goto L39
L39:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 108, 4)))
	if v272 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v273 = v35 + int32(104)
	goto L42
L41:
	;
	v273 = int32(0)
	goto L42
L42:
	;
	v274 = v270
	v275 = v273
	goto L33
L43:
	;
	v449 = v238 + int32(1)
	v450 = v438 + v246
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v454 = m.T0[v453].(func(*base.Module, int32, int32) int32)(m, v199, v35+int32(88))
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L12
	} else {
		goto L86
	}
L44:
	;
	v280 = int64(1)
	v438 = v280
	v439 = v234
	v441 = v237
	v442 = v240 + v280
	v443 = v241
	v444 = v245
	v445 = v253
	v446 = v254
	goto L43
L45:
	;
	goto L46
L46:
	;
	if v177^v213|base.B2i32(v257&int32(96) != int32(32)) != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v358 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8))) = v358
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 8))) = v358
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 312, 4)))
	v366 = m.T0[v365].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, v274, v275, v35+int32(8))
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L12
	} else {
		goto L64
	}
L48:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 112, 4)))
	v290 = v289 + v222
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 4)))
	v293 = int32(1)
	v294 = base.I32_popcnt(v291) - v293
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 32, 1))))
	if v295 == v293 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if base.F64_gt(v317, float64(0.5)) == int32(0) {
		goto L47
	} else {
		goto L56
	}
L50:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 88, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v294<<(uint(int32(3))%32))), 0, 8)))
	v317 = base.F64_div(base.F64_convert_i64_u(v303), float64(100000))
	goto L49
L51:
	;
	goto L52
L52:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 80, 4)))
	if v307 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v317 = float64(0)
	goto L49
L54:
	;
	goto L55
L55:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+v294<<(uint(int32(2))%32))), 0, 4)))
	v317 = base.F64_convert_i32_u(v314)
	goto L49
L56:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 112, 4)))
	v324 = v323 + v222
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 32, 1))))
	if v325 == int32(1) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v348 = base.I64_trunc_sat_f64_u(v347)
	v353 = base.I64_div_u_s(v348-base.I64_extend_i32_u(base.B2i32(v348 != int64(0))), v215)
	v438 = v348
	v439 = v234 + v353 + int64(1)
	v441 = v237
	v442 = v240
	v443 = v241
	v444 = v245
	v445 = v253
	v446 = v254
	goto L43
L58:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 88, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+v294<<(uint(int32(3))%32))), 0, 8)))
	v347 = base.F64_div(base.F64_convert_i64_u(v333), float64(100000))
	goto L57
L59:
	;
	goto L60
L60:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 80, 4)))
	if v337 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v347 = float64(0)
	goto L57
L62:
	;
	goto L63
L63:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+v294<<(uint(int32(2))%32))), 0, 4)))
	v347 = base.F64_convert_i32_u(v344)
	goto L57
L64:
	;
	if v366 == int64(-1) {
		v558 = v218
		goto L24
	} else {
		goto L65
	}
L65:
	;
	v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 8)))
	if v370 == int64(-1) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v376 = v366 - base.I64_extend_i32_u(base.B2i32(v366 != int64(0)))
	v377 = base.I64_div_u_s(v376, v215)
	v379 = int64(1)
	if base.Ui64(v376) < base.Ui64(v215) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	if v370 == v237 {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	v384 = v379
	goto L71
L70:
	;
	v384 = int64(2)
	goto L71
L71:
	;
	v438 = v366
	v439 = v234 + v377 + v379
	v441 = v237
	v442 = v240
	v443 = v384 + v241
	v444 = v245
	v445 = v253
	v446 = v254
	goto L43
L72:
	;
	v438 = v366
	v439 = v430
	v441 = v432
	v442 = v240
	v443 = v433
	v444 = v240
	v445 = v436
	v446 = v434
	goto L43
L73:
	;
	v388 = v253 + (v240 - v245)
	v390 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8)))
	if v390 == v237 {
		v430 = v234
		v432 = v237
		v433 = v241
		v434 = v254
		v436 = v388 + v366
		goto L72
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v418 = v366 - base.I64_extend_i32_u(base.B2i32(v366 != int64(0)))
	v419 = base.I64_div_u_s(v418, v215)
	v421 = int64(1)
	if base.Ui64(v418) < base.Ui64(v215) {
		goto L83
	} else {
		goto L84
	}
L76:
	;
	v392 = int64(1)
	if base.Ui64(v388) < base.Ui64(v215) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v399 = v366 - int64(base.Ui64(v215-v388)>>(uint(int64(1))%64))
	if base.Ui64(v399) <= base.Ui64(v366) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v404 = v366
	goto L79
L79:
	;
	v409 = base.I64_div_u_s(v404-base.I64_extend_i32_u(base.B2i32(v404 != int64(0))), v215)
	v438 = v366
	v439 = v234 + v409 + int64(1)
	v441 = v390
	v442 = v240
	v443 = v241 + v392
	v444 = v240
	v445 = v392
	v446 = v254
	goto L43
L80:
	;
	v402 = v399
	goto L82
L81:
	;
	v402 = int64(0)
	goto L82
L82:
	;
	v404 = v402
	goto L79
L83:
	;
	v426 = v421
	goto L85
L84:
	;
	v426 = int64(2)
	goto L85
L85:
	;
	v428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8)))
	v430 = v234 + v419 + v421
	v432 = v428
	v433 = v426 + v241
	v434 = v254 - v245 + v240
	v436 = int64(1)
	goto L72
L86:
	;
	if v454 == int32(0) {
		v234 = v439
		v237 = v441
		v238 = v449
		v240 = v442
		v241 = v443
		v245 = v444
		v246 = v450
		v253 = v445
		v254 = v446
		goto L30
	} else {
		goto L87
	}
L87:
	;
	goto L31
L88:
	;
	v472 = v442 - v444 + v446
	v473 = v439 - v443
	v477 = v449
	v479 = v442
	v485 = v450
	goto L29
L89:
	;
	v502 = v485
	goto L91
L90:
	;
	v502 = v37
	goto L91
L91:
	;
	F__ZN7handler15calculate_costsEP13Cost_estimatejjjjyyy(m, l0, l8, l1, v477, v500, v497, v502, v473, v472)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L12
	} else {
		goto L92
	}
L92:
	;
	if base.Ui64(v502) <= base.Ui64(l7) {
		v558 = v502
		goto L24
	} else {
		goto L93
	}
L93:
	;
	v507 = v35 + int32(8)
	base.MemoryFill(m, v507, int32(0), int32(80))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	F__ZN7handler15calculate_costsEP13Cost_estimatejjjjyyy(m, l0, v507, l1, v477, v500, v513, l7, v473, v472)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L12
	} else {
		goto L94
	}
L94:
	;
	v516 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 8)))
	v517 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 72, 8)))
	v519 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 8)))
	v521 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 8)))
	v523 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8)))
	v525 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 8)))
	v527 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 8)))
	v529 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8)))
	v531 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 32, 8))) = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_add(v516, v517), v519), v521), v523), v525), v527), v529), v531)
	v558 = v502
	goto L24
}
func F__ZN7handler30check_duplicate_long_entry_keyEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int64
	_ = v91
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v207 int64
	_ = v207
	var v214 int32
	_ = v214
	var v215, v215__h uint64
	_, _ = v215, v215__h
	var v216 int32
	_ = v216
	var v217, v217__h uint64
	_, _ = v217, v217__h
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
	v22 = v19 + l2*int32(120)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v360
L2:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 102, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v26&v27 != 0 {
		v360 = int32(0)
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v30 = v17 & int64(4611686018427387904)
	if v30 != int64(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L4
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 316, 4)))
	m.T0[v35].(func(*base.Module, int32, int32))(m, l0, v33)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	F__Z8key_copyPhPKhPK6st_keyjb(m, v15+int32(7), l1, v22, v42, int32(0))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L9
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L8
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 632, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, v46, l2, int32(0))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	if v50 != 0 {
		v360 = v50
		goto L1
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 388, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 404, 4))) = int32(1)
	v55 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 352, 4))) = v55
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 600, 4)))
	v66 = v15 - (v59*int32(24)+int32(15))&int32(-16)
	m.G0 = v66
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 120, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	if v71 == v55 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 424, 4)))
	if v142 != 0 {
		goto L32
	} else {
		goto L33
	}
L15:
	;
	goto L14
L16:
	;
	goto L17
L17:
	;
	v78 = v71
	v79 = v66
	v81 = v70 + int32(4)
	goto L20
L20:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 96, 1))))
	if v82&int32(16) == int32(0) {
		v105 = v79
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L15
L22:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if v108 != 0 {
		v78 = v108
		v79 = v105
		v81 = v81 + int32(4)
		goto L20
	} else {
		goto L25
	}
L23:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 124, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	if v88 == int32(1) {
		v105 = v79
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 8))) = v91
	v95 = int32(0)
	base.Simd_p_fx324(m, v78, v79)
	v97 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 156, 8))) = v97
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 164, 8))) = v97
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 172, 2))) = uint16(v95)
	v105 = v79 + int32(24)
	goto L22
L25:
	;
	goto L21
L32:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 136, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 36, 4)))
	base.MemoryCopy(m, v144, v145, v142)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 36, 4)))
	v154 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v147, v149, v15+int32(7), int32(-1), int32(0))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L9
	} else {
		goto L36
	}
L35:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 424, 4)))
	if v327 != 0 {
		goto L73
	} else {
		goto L74
	}
L36:
	;
	if v154 != 0 {
		v316 = v154
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v166 = base.B2i32(v30 != int64(0))
	goto L38
L38:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 120, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v172 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v316 = v309
	goto L35
L40:
	;
	v178 = v172
	v180 = v171 + int32(4)
	goto L43
L41:
	;
	goto L42
L42:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v244 = F__ZL25long_unique_fields_differP6st_keyPKh(m, v22, v243)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L9
	} else {
		goto L51
	}
L43:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 124, 4)))
	if v187 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L42
L45:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	if v230 != 0 {
		v178 = v230
		v180 = v180 + int32(4)
		goto L43
	} else {
		goto L50
	}
L46:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	if v190 == int32(1) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 96, 1))))
	if v193&int32(16) == int32(0) {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 336, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 100, 2))))
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(base.Ui32(v201)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if int64(base.Ui64(v207)>>(uint(base.I64_extend_i32_u(v201))%64))&int64(1) == int64(0) {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v214 = int32(176)
	v216 = int32(152)
	base.Simd_p_fx323(m, v178)
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 172, 1))))
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 196, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 172, 1))) = uint8(v223)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 196, 1))) = uint8(v222)
	goto L45
L50:
	;
	goto L44
L51:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v244 != 0 {
		v302 = v246
		v303 = v166
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 36, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v309 = F__ZN7handler18ha_index_next_sameEPhPKhj(m, v302, v305, v15+int32(7), v308)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L9
	} else {
		goto L71
	}
L53:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 36, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 316, 4)))
	m.T0[v250].(func(*base.Module, int32, int32))(m, v246, v248)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L9
	} else {
		goto L54
	}
L54:
	;
	if v166&int32(1) != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v255 = int32(0)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 124, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if v259 == v255 {
		v284 = v255
		goto L59
	} else {
		goto L60
	}
L56:
	;
	goto L57
L57:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 376, 4))) = l2
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if v294 != 0 {
		goto L68
	} else {
		goto L69
	}
L58:
	;
	if v284 == int32(0) {
		v302 = v257
		v303 = v255
		goto L52
	} else {
		goto L67
	}
L59:
	;
	goto L58
L60:
	;
	v265 = v256
	v266 = v258
	v267 = v259
	goto L61
L61:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	if v271 == v272 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v284 = v271 - v272
	goto L59
L63:
	;
	v274 = int32(1)
	v279 = v267 - v274
	if v279 != 0 {
		v265 = v265 + v274
		v266 = v266 + v274
		v267 = v279
		goto L61
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	v284 = v255
	goto L59
L67:
	;
	goto L57
L68:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 128, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 124, 4)))
	base.MemoryCopy(m, v297, v299, v294)
	goto L70
L69:
	;
	goto L70
L70:
	;
	v316 = int32(121)
	goto L35
L71:
	;
	if v309 == int32(0) {
		v166 = v303
		goto L38
	} else {
		goto L72
	}
L72:
	;
	goto L39
L73:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 36, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 136, 4)))
	base.MemoryCopy(m, v328, v330, v327)
	goto L75
L74:
	;
	goto L75
L75:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F__ZN5TABLE19restore_blob_valuesEP6Stringb(m, v332, v66, int32(0))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L9
	} else {
		goto L76
	}
L76:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 388, 4))) = int32(64)
	v339 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 404, 4))) = v339
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 352, 4))) = v339
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 332, 4))) = v339
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 636, 4)))
	v347 = m.T0[v346].(func(*base.Module, int32) int32)(m, v336)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L9
	} else {
		goto L77
	}
L77:
	;
	if v316 != int32(120) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v352 = v316
	goto L80
L79:
	;
	v352 = int32(0)
	goto L80
L80:
	;
	if v316 != int32(137) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v356 = v352
	goto L83
L82:
	;
	v356 = int32(0)
	goto L83
L83:
	;
	v360 = v356
	goto L1
}
func F__ZN7handler8ha_closeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v6 int64
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 32, 4)))
	if v4 != 0 {
		v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 3816, 8)))
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 3816, 8))) = v5 + v6
	} else {
	}
	v9 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v9
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 228, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		return v17
	}
}
func F__ZN7set_var11light_checkEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	if v12&int32(1024) != 0 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(8414411)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v15
		F_my_error(m, int32(1238), int32(0), v9+int32(16))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v82 = int32(-1)
			m.G0 = v9 + int32(32)
			return v82
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		switch v12 & int32(1023) {
		case 0:
			if v28 == int32(2) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, v11, l1)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v37 == int32(0) {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v44 == int32(0) {
							v82 = int32(0)
							m.G0 = v9 + int32(32)
							return v82
						} else {
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 68, 1))))
							if v47&int32(4) != 0 {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 696, 4)))
								v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v44, int32(1))
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									if v62 == int32(0) {
										v82 = int32(0)
									} else {
										v82 = int32(-1)
									}
									m.G0 = v9 + int32(32)
									return v82
								}
							} else {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 44, 4)))
								v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v44, l1, l0+int32(8))
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									if v54 == int32(0) {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 696, 4)))
										v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v44, int32(1))
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											return int32(0)
										} else {
											if v62 == int32(0) {
												v82 = int32(0)
											} else {
												v82 = int32(-1)
											}
											m.G0 = v9 + int32(32)
											return v82
										}
									} else {
										v82 = int32(-1)
										m.G0 = v9 + int32(32)
										return v82
									}
								}
							}
						}
					} else {
						v82 = int32(1)
						m.G0 = v9 + int32(32)
						return v82
					}
				}
			} else {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v68
				if v28 == int32(2) {
					v74 = int32(1228)
				} else {
					v74 = int32(1229)
				}
				F_my_error(m, v74, int32(0), v9)
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					return int32(0)
				} else {
					v82 = int32(-1)
					m.G0 = v9 + int32(32)
					return v82
				}
			}
		case 1:
			if v28 != int32(2) {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v44 == int32(0) {
					v82 = int32(0)
					m.G0 = v9 + int32(32)
					return v82
				} else {
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 68, 1))))
					if v47&int32(4) != 0 {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 696, 4)))
						v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v44, int32(1))
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							if v62 == int32(0) {
								v82 = int32(0)
							} else {
								v82 = int32(-1)
							}
							m.G0 = v9 + int32(32)
							return v82
						}
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 44, 4)))
						v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v44, l1, l0+int32(8))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							if v54 == int32(0) {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 696, 4)))
								v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v44, int32(1))
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									if v62 == int32(0) {
										v82 = int32(0)
									} else {
										v82 = int32(-1)
									}
									m.G0 = v9 + int32(32)
									return v82
								}
							} else {
								v82 = int32(-1)
								m.G0 = v9 + int32(32)
								return v82
							}
						}
					}
				}
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, v11, l1)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v37 == int32(0) {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v44 == int32(0) {
							v82 = int32(0)
							m.G0 = v9 + int32(32)
							return v82
						} else {
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 68, 1))))
							if v47&int32(4) != 0 {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 696, 4)))
								v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v44, int32(1))
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									if v62 == int32(0) {
										v82 = int32(0)
									} else {
										v82 = int32(-1)
									}
									m.G0 = v9 + int32(32)
									return v82
								}
							} else {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 44, 4)))
								v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v44, l1, l0+int32(8))
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									if v54 == int32(0) {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 696, 4)))
										v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v44, int32(1))
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											return int32(0)
										} else {
											if v62 == int32(0) {
												v82 = int32(0)
											} else {
												v82 = int32(-1)
											}
											m.G0 = v9 + int32(32)
											return v82
										}
									} else {
										v82 = int32(-1)
										m.G0 = v9 + int32(32)
										return v82
									}
								}
							}
						}
					} else {
						v82 = int32(1)
						m.G0 = v9 + int32(32)
						return v82
					}
				}
			}
		case 2:
			if v28 == int32(2) {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v68
				if v28 == int32(2) {
					v74 = int32(1228)
				} else {
					v74 = int32(1229)
				}
				F_my_error(m, v74, int32(0), v9)
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					return int32(0)
				} else {
					v82 = int32(-1)
					m.G0 = v9 + int32(32)
					return v82
				}
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v44 == int32(0) {
					v82 = int32(0)
					m.G0 = v9 + int32(32)
					return v82
				} else {
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 68, 1))))
					if v47&int32(4) != 0 {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 696, 4)))
						v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v44, int32(1))
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							if v62 == int32(0) {
								v82 = int32(0)
							} else {
								v82 = int32(-1)
							}
							m.G0 = v9 + int32(32)
							return v82
						}
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 44, 4)))
						v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v44, l1, l0+int32(8))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							if v54 == int32(0) {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 696, 4)))
								v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v44, int32(1))
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									if v62 == int32(0) {
										v82 = int32(0)
									} else {
										v82 = int32(-1)
									}
									m.G0 = v9 + int32(32)
									return v82
								}
							} else {
								v82 = int32(-1)
								m.G0 = v9 + int32(32)
								return v82
							}
						}
					}
				}
			}
		default:
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v68
			if v28 == int32(2) {
				v74 = int32(1228)
			} else {
				v74 = int32(1229)
			}
			F_my_error(m, v74, int32(0), v9)
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return int32(0)
			} else {
				v82 = int32(-1)
				m.G0 = v9 + int32(32)
				return v82
			}
		}
	}
}
