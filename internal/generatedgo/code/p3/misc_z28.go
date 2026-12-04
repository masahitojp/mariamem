package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z28TIME_to_longlong_time_packedPK13st_mysql_time(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v21 int64
	_ = v21
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	v4 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v21 = v4 + base.I64_extend_i32_s(v5|((v6+v7*int32(24))<<(uint(int32(12))%32)|v13<<(uint(int32(6))%32)))<<(uint(int64(24))%64)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v23 != 0 {
		v24 = int64(0) - v21
	} else {
		v24 = v21
	}
	return v24
}
func F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	v6 = m.G0
	v8 = v6 - int32(272)
	m.G0 = v8
	if l3 == int32(0) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v14 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l1, v12, v13)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v46 = v14
			m.G0 = v8 + int32(272)
			return v46
		}
	} else {
		v18 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 268, 4))) = v18
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))) = uint8(v18)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
		v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v23, v24, v25, v8+int32(8), int32(256))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 268, 4))) = v31
			v35 = v8 + int32(8)
			v37 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v35)), 0, 1))) = uint8(v37)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 268, 4)))
			v42 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l1, v35, v41)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				v46 = v42
				m.G0 = v8 + int32(272)
				return v46
			}
		}
	}
}
func F__Z28backup_reset_alter_copy_lockP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v3 == int32(0) {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
		v13 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l0+int32(296), v3, int32(10), base.F64_convert_i32_u(v11))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v13
		}
	}
}
func F__Z28dict_table_get_index_on_nameP12dict_table_tPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = v3
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 37, 1))))
	if v6&int32(16) != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 60, 4)))
	if v40 != 0 {
		v4 = v40
		goto L4
	} else {
		goto L17
	}
L7:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	if v13 == int32(0) {
		v36 = v12
		v37 = v13
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v37-v36 != 0 {
		goto L6
	} else {
		goto L16
	}
L9:
	;
	goto L8
L10:
	;
	if v12 != v13 {
		v36 = v12
		v37 = v13
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v17 = int32(1)
	v21 = v9 + v17
	v22 = l1 + v17
	goto L12
L12:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v26 == int32(0) {
		v36 = v25
		v37 = v26
		goto L9
	} else {
		goto L14
	}
L13:
	;
	v36 = v25
	v37 = v26
	goto L9
L14:
	;
	v29 = int32(1)
	if v25 == v26 {
		v21 = v21 + v29
		v22 = v22 + v29
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	return v4
L17:
	;
	goto L5
}
func F__Z28fts_cache_node_add_positionsP11fts_cache_tP10fts_node_tyP11ib_vector_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v441 int32
	_ = v441
	var v452 int32
	_ = v452
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v474 int64
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v491 int64
	_ = v491
	var v496 int32
	_ = v496
	var v504 int32
	_ = v504
	v5 = int32(0)
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v21 = l2 - v20
	if base.Ui64(v21) < base.Ui64(int64(128)) {
		v50 = int32(1)
	} else {
		if base.Ui64(v21) < base.Ui64(int64(16384)) {
			v50 = int32(2)
		} else {
			if base.Ui64(v21) < base.Ui64(int64(2097152)) {
				v50 = int32(3)
			} else {
				if base.Ui64(v21) < base.Ui64(int64(268435456)) {
					v50 = int32(4)
				} else {
					if base.Ui64(v21) < base.Ui64(int64(34359738368)) {
						v50 = int32(5)
					} else {
						if base.Ui64(v21) < base.Ui64(int64(4398046511104)) {
							v50 = int32(6)
						} else {
							if base.Ui64(v21) < base.Ui64(int64(562949953421312)) {
								v50 = int32(7)
							} else {
								if base.Ui64(v21) < base.Ui64(int64(72057594037927936)) {
									v50 = int32(8)
								} else {
									if int64(0) <= v21 {
										v49 = int32(9)
									} else {
										v49 = int32(10)
									}
									v50 = v49
								}
							}
						}
					}
				}
			}
		}
	}
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(8))), 0, 4)))
	if v53 == int32(0) {
		v207 = v50
	} else {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
		if base.Ui32(v53) < base.Ui32(int32(4)) {
			v146 = v5
			v147 = v50
			v148 = v5
			v165 = v57 + v148*v56
			v167 = v146
			v168 = v147
			v170 = v53 - v148
			for {
				v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
				v181 = v180 - v167
				if base.Ui32(v181) < base.Ui32(int32(128)) {
					v195 = int32(1)
				} else {
					if base.Ui32(v181) < base.Ui32(int32(16384)) {
						v195 = int32(2)
					} else {
						if base.Ui32(v181) < base.Ui32(int32(2097152)) {
							v195 = int32(3)
						} else {
							if base.Ui32(v181) < base.Ui32(int32(268435456)) {
								v194 = int32(4)
							} else {
								v194 = int32(5)
							}
							v195 = v194
						}
					}
				}
				v197 = v168 + v195
				v199 = v170 - int32(1)
				if v199 != 0 {
					v165 = v165 + v56
					v167 = v180
					v168 = v197
					v170 = v199
					continue
				} else {
					break
				}
				break
			}
			v207 = v197
		} else {
			if v56 != int32(1) {
				v146 = v5
				v147 = v50
				v148 = v5
				v165 = v57 + v148*v56
				v167 = v146
				v168 = v147
				v170 = v53 - v148
				for {
					v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
					v181 = v180 - v167
					if base.Ui32(v181) < base.Ui32(int32(128)) {
						v195 = int32(1)
					} else {
						if base.Ui32(v181) < base.Ui32(int32(16384)) {
							v195 = int32(2)
						} else {
							if base.Ui32(v181) < base.Ui32(int32(2097152)) {
								v195 = int32(3)
							} else {
								if base.Ui32(v181) < base.Ui32(int32(268435456)) {
									v194 = int32(4)
								} else {
									v194 = int32(5)
								}
								v195 = v194
							}
						}
					}
					v197 = v168 + v195
					v199 = v170 - int32(1)
					if v199 != 0 {
						v165 = v165 + v56
						v167 = v180
						v168 = v197
						v170 = v199
						continue
					} else {
						break
					}
					break
				}
				v207 = v197
			} else {
				v66 = v53 & int32(-4)
				v71 = v57
				v74 = v66
				v81, v81__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v50)
				v83, v83__h = 0x0, 0x0
				for {
					v85 = int32(2)
					v87 = int32(1)
					v89 = int32(0)
					v96, v96__h = base.Simd_p_fx595(m, v71)
					v103 = int32(3)
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v103)), 0, 4)))
					v107, v107__h = base.Simd_p_i32x4_replace_lane(v96, v96__h, v103, v105)
					v108, v108__h = base.Simd_p_fx596(m, v107, v107__h, v83, v83__h, v96, v96__h)
					__sv3, __sv3__h = base.Simd_p_fx597(m, 0x400000004, 0x400000004, 0x500000005, 0x500000005, v108, v108__h, 0x1000000010000000, 0x1000000010000000, 0x100000001, 0x100000001, 0x7f0000007f, 0x7f0000007f)
					__sv4, __sv4__h = base.Simd_p_fx598(m, v108, v108__h, 0xffffff80ffffff80, 0xffffff80ffffff80, 0x3f8000003f80, 0x3f8000003f80)
					__sv2, __sv2__h = base.Simd_p_v128_bitselect(0x200000002, 0x200000002, __sv3, __sv3__h, __sv4, __sv4__h)
					__sv5, __sv5__h = base.Simd_p_fx599(m, v108, v108__h, 0xffffc000ffffc000, 0xffffc000ffffc000, 0x1fc000001fc000, 0x1fc000001fc000)
					__sv1, __sv1__h = base.Simd_p_v128_bitselect(0x300000003, 0x300000003, __sv2, __sv2__h, __sv5, __sv5__h)
					v126, v126__h = base.Simd_p_i32x4_add(__sv1, __sv1__h, v81, v81__h)
					v127 = int32(4)
					v130 = v74 - v127
					if v130 != 0 {
						v71 = v71 + v127
						v74 = v130
						v81, v81__h = v126, v126__h
						v83, v83__h = v107, v107__h
						continue
					} else {
						break
					}
					break
				}
				v133, v133__h = base.Simd_p_fx104(m, v126, v126__h, v108, v108__h)
				__sv6, __sv6__h = base.Simd_p_fx97(m, v133, v133__h)
				v138 = base.Simd_p_i32x4_extract_lane(__sv6, __sv6__h, int32(0))
				if v66 == v53 {
					v207 = v138
				} else {
					v146 = v105
					v147 = v138
					v148 = v66
					v165 = v57 + v148*v56
					v167 = v146
					v168 = v147
					v170 = v53 - v148
					for {
						v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
						v181 = v180 - v167
						if base.Ui32(v181) < base.Ui32(int32(128)) {
							v195 = int32(1)
						} else {
							if base.Ui32(v181) < base.Ui32(int32(16384)) {
								v195 = int32(2)
							} else {
								if base.Ui32(v181) < base.Ui32(int32(2097152)) {
									v195 = int32(3)
								} else {
									if base.Ui32(v181) < base.Ui32(int32(268435456)) {
										v194 = int32(4)
									} else {
										v194 = int32(5)
									}
									v195 = v194
								}
							}
						}
						v197 = v168 + v195
						v199 = v170 - int32(1)
						if v199 != 0 {
							v165 = v165 + v56
							v167 = v180
							v168 = v197
							v170 = v199
							continue
						} else {
							break
						}
						break
					}
					v207 = v197
				}
			}
		}
	}
	v219 = v207 + int32(1)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if base.Ui32(v219) <= base.Ui32(v220-v221) {
		v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v253 = v224 + v221
		v254 = v5
		if base.Ui64(int64(128)) <= base.Ui64(v21) {
			if base.Ui64(int64(16384)) <= base.Ui64(v21) {
				if base.Ui64(int64(2097152)) <= base.Ui64(v21) {
					if base.Ui64(int64(268435456)) <= base.Ui64(v21) {
						if base.Ui64(int64(34359738368)) <= base.Ui64(v21) {
							if base.Ui64(int64(4398046511104)) <= base.Ui64(v21) {
								if base.Ui64(int64(562949953421312)) <= base.Ui64(v21) {
									if base.Ui64(int64(72057594037927936)) <= base.Ui64(v21) {
										if v21 < int64(0) {
											v273 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))) = uint8(v273)
											v277 = v253 + v273
										} else {
											v277 = v253
										}
										v282 = base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(56))%64))) & int32(127)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v282)
										v286 = v277 + int32(1)
									} else {
										v286 = v253
									}
									v291 = base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(49))%64))) & int32(127)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))) = uint8(v291)
									v295 = v286 + int32(1)
								} else {
									v295 = v253
								}
								v300 = base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(42))%64))) & int32(127)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v300)
								v304 = v295 + int32(1)
							} else {
								v304 = v253
							}
							v309 = base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(35))%64))) & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))) = uint8(v309)
							v313 = v304 + int32(1)
						} else {
							v313 = v253
						}
						v318 = base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(28))%64))) & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))) = uint8(v318)
						v322 = v313 + int32(1)
					} else {
						v322 = v253
					}
					v327 = int32(base.Ui32(base.I32_wrap_i64(v21))>>(uint(int32(21))%32)) & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v327)
					v331 = v322 + int32(1)
				} else {
					v331 = v253
				}
				v336 = int32(base.Ui32(base.I32_wrap_i64(v21))>>(uint(int32(14))%32)) & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))) = uint8(v336)
				v340 = v331 + int32(1)
			} else {
				v340 = v253
			}
			v345 = int32(base.Ui32(base.I32_wrap_i64(v21))>>(uint(int32(7))%32)) & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v345)
			v350 = v340 + int32(1)
		} else {
			v350 = v253
		}
		v353 = base.I32_wrap_i64(v21) | int32(128)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))) = uint8(v353)
		v356 = l3 + int32(8)
		v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
		if v357 != 0 {
			v360 = int32(0)
			v366 = v360
			v368 = v350 + int32(1)
			v369 = v350
			v371 = v360
			for {
				v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
				v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v381*v371)), 0, 4)))
				v385 = v384 - v366
				if base.Ui32(v385) < base.Ui32(int32(128)) {
					v424 = v368
				} else {
					if base.Ui32(int32(16384)) <= base.Ui32(v385) {
						if base.Ui32(int32(2097152)) <= base.Ui32(v385) {
							if base.Ui32(int32(268435456)) <= base.Ui32(v385) {
								v395 = int32(base.Ui32(v385) >> (uint(int32(28)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 1, 1))) = uint8(v395)
								v399 = v369 + int32(2)
							} else {
								v399 = v368
							}
							v403 = int32(base.Ui32(v385)>>(uint(int32(21))%32)) & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 1))) = uint8(v403)
							v407 = v399 + int32(1)
						} else {
							v407 = v368
						}
						v411 = int32(base.Ui32(v385)>>(uint(int32(14))%32)) & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v411)
						v415 = v407 + int32(1)
					} else {
						v415 = v368
					}
					v419 = int32(base.Ui32(v385)>>(uint(int32(7))%32)) & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))) = uint8(v419)
					v424 = v415 + int32(1)
				}
				v426 = v385 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 1))) = uint8(v426)
				v428 = int32(1)
				v431 = v371 + v428
				v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
				if base.Ui32(v431) < base.Ui32(v432) {
					v366 = v384
					v368 = v424 + v428
					v369 = v424
					v371 = v431
					continue
				} else {
					break
				}
				break
			}
			v441 = v424
		} else {
			v441 = v350
		}
		v452 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 1, 1))) = uint8(v452)
		if v441-v253+int32(2) == v219 {
			v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			if v254 != 0 {
				v459 = int32(0)
				if v458 == v459 {
					v485 = v459
				} else {
					v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					if v458 != 0 {
						base.MemoryCopy(m, v254, v462, v458)
					} else {
					}
					if v462 == int32(0) {
					} else {
						v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v467 == int32(0) {
						} else {
							v471 = F_malloc_usable_size(m, v462)
							mBase = m.M
							v474 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v471))
						}
					}
					F_dlfree(m, v462)
					mBase = m.M
					v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
					if l0 == int32(0) {
						v485 = v476
					} else {
						v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v479 - v476
						v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
						v485 = v482
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v254
				v487 = v485
			} else {
				v487 = v458
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v487 + v219
			v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			if v491 == int64(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = l2
			} else {
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = l2
			v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v496 + int32(1)
			return
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8869532), int32(8702712), int32(1197))
			mBase = m.M
			v504 = m.ExcPending
			if v504 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		v226 = int32(16)
		v227 = v221 + v219
		if base.Ui32(v227) < base.Ui32(v226) {
			v240 = v226
		} else {
			v230 = int32(32)
			if base.Ui32(v227) < base.Ui32(v230) {
				v240 = v230
			} else {
				v233 = int32(48)
				if base.Ui32(v227) < base.Ui32(v233) {
					v240 = v233
				} else {
					v239 = base.I32_div_u_s(v227*int32(6), int32(5))
					v240 = v239
				}
			}
		}
		v241 = F___wrap_malloc(m, v240)
		mBase = m.M
		v242 = m.ExcPending
		if v242 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v240
			v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			v245 = v241 + v244
			if l0 == int32(0) {
				v253 = v245
				v254 = v241
			} else {
				v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v248 + v240
				v253 = v245
				v254 = v241
			}
			if base.Ui64(int64(128)) <= base.Ui64(v21) {
				if base.Ui64(int64(16384)) <= base.Ui64(v21) {
					if base.Ui64(int64(2097152)) <= base.Ui64(v21) {
						if base.Ui64(int64(268435456)) <= base.Ui64(v21) {
							if base.Ui64(int64(34359738368)) <= base.Ui64(v21) {
								if base.Ui64(int64(4398046511104)) <= base.Ui64(v21) {
									if base.Ui64(int64(562949953421312)) <= base.Ui64(v21) {
										if base.Ui64(int64(72057594037927936)) <= base.Ui64(v21) {
											if v21 < int64(0) {
												v273 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))) = uint8(v273)
												v277 = v253 + v273
											} else {
												v277 = v253
											}
											v282 = base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(56))%64))) & int32(127)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v282)
											v286 = v277 + int32(1)
										} else {
											v286 = v253
										}
										v291 = base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(49))%64))) & int32(127)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))) = uint8(v291)
										v295 = v286 + int32(1)
									} else {
										v295 = v253
									}
									v300 = base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(42))%64))) & int32(127)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v300)
									v304 = v295 + int32(1)
								} else {
									v304 = v253
								}
								v309 = base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(35))%64))) & int32(127)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))) = uint8(v309)
								v313 = v304 + int32(1)
							} else {
								v313 = v253
							}
							v318 = base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(28))%64))) & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))) = uint8(v318)
							v322 = v313 + int32(1)
						} else {
							v322 = v253
						}
						v327 = int32(base.Ui32(base.I32_wrap_i64(v21))>>(uint(int32(21))%32)) & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v327)
						v331 = v322 + int32(1)
					} else {
						v331 = v253
					}
					v336 = int32(base.Ui32(base.I32_wrap_i64(v21))>>(uint(int32(14))%32)) & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))) = uint8(v336)
					v340 = v331 + int32(1)
				} else {
					v340 = v253
				}
				v345 = int32(base.Ui32(base.I32_wrap_i64(v21))>>(uint(int32(7))%32)) & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v345)
				v350 = v340 + int32(1)
			} else {
				v350 = v253
			}
			v353 = base.I32_wrap_i64(v21) | int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))) = uint8(v353)
			v356 = l3 + int32(8)
			v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
			if v357 != 0 {
				v360 = int32(0)
				v366 = v360
				v368 = v350 + int32(1)
				v369 = v350
				v371 = v360
				for {
					v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
					v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
					v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v381*v371)), 0, 4)))
					v385 = v384 - v366
					if base.Ui32(v385) < base.Ui32(int32(128)) {
						v424 = v368
					} else {
						if base.Ui32(int32(16384)) <= base.Ui32(v385) {
							if base.Ui32(int32(2097152)) <= base.Ui32(v385) {
								if base.Ui32(int32(268435456)) <= base.Ui32(v385) {
									v395 = int32(base.Ui32(v385) >> (uint(int32(28)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 1, 1))) = uint8(v395)
									v399 = v369 + int32(2)
								} else {
									v399 = v368
								}
								v403 = int32(base.Ui32(v385)>>(uint(int32(21))%32)) & int32(127)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 1))) = uint8(v403)
								v407 = v399 + int32(1)
							} else {
								v407 = v368
							}
							v411 = int32(base.Ui32(v385)>>(uint(int32(14))%32)) & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v411)
							v415 = v407 + int32(1)
						} else {
							v415 = v368
						}
						v419 = int32(base.Ui32(v385)>>(uint(int32(7))%32)) & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))) = uint8(v419)
						v424 = v415 + int32(1)
					}
					v426 = v385 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 1))) = uint8(v426)
					v428 = int32(1)
					v431 = v371 + v428
					v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
					if base.Ui32(v431) < base.Ui32(v432) {
						v366 = v384
						v368 = v424 + v428
						v369 = v424
						v371 = v431
						continue
					} else {
						break
					}
					break
				}
				v441 = v424
			} else {
				v441 = v350
			}
			v452 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 1, 1))) = uint8(v452)
			if v441-v253+int32(2) == v219 {
				v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				if v254 != 0 {
					v459 = int32(0)
					if v458 == v459 {
						v485 = v459
					} else {
						v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						if v458 != 0 {
							base.MemoryCopy(m, v254, v462, v458)
						} else {
						}
						if v462 == int32(0) {
						} else {
							v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v467 == int32(0) {
							} else {
								v471 = F_malloc_usable_size(m, v462)
								mBase = m.M
								v474 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v471))
							}
						}
						F_dlfree(m, v462)
						mBase = m.M
						v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
						if l0 == int32(0) {
							v485 = v476
						} else {
							v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v479 - v476
							v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
							v485 = v482
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v254
					v487 = v485
				} else {
					v487 = v458
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v487 + v219
				v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				if v491 == int64(0) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = l2
				} else {
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = l2
				v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v496 + int32(1)
				return
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8869532), int32(8702712), int32(1197))
				mBase = m.M
				v504 = m.ExcPending
				if v504 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func F__Z28innobase_binlog_write_directP11st_io_cacheP31handler_binlog_event_group_infoPK8rpl_gtid(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v63 int64
	_ = v63
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v105 int64
	_ = v105
	var v106 int64
	_ = v106
	var v111 int32
	_ = v111
	var v115 int64
	_ = v115
	var v118 int64
	_ = v118
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621272, 0, 4)))
	F__Z15log_write_up_toybPK19completion_callback(m, v8, v10&int32(1), int32(0))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8)))
	if v18 == int64(-1) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8))) = int64(-1)
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8)))
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8)))
	v30 = F___pthread_mutex_lock(m, int32(27589428))
	mBase = m.M
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614384, 0, 8)))
	if base.Ui64(v23) <= base.Ui64(v32) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L1
L7:
	;
	v153 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	goto L6
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4)))
	if v35 != v37+int32(1024) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v43 = v35 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4))) = v43
	v45 = v43
	goto L11
L10:
	;
	v45 = v35
	goto L11
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614384, 0, 8))) = v23
	v53 = (v45 - int32(1)) & int32(1023) * int32(24)
	v55 = v53 + int32(27589800)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 8))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8))) = v23
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(27589816))), 0, 8))) = v24
	v63 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	if v45 == v37 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614376, 0, 8)))
	if v142 != int64(0) {
		goto L7
	} else {
		goto L29
	}
L13:
	;
	v70 = v37&int32(1023)*int32(24) + int32(27589800)
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
	if base.Ui64(v63) < base.Ui64(v71) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v74 = v37 + int32(1)
	if v45 == v74 {
		v97 = v45
		v100 = v70
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4))) = v97
	v105 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 8)))
	if base.Ui64(v105) <= base.Ui64(v106+int64(1)) {
		goto L23
	} else {
		goto L24
	}
L16:
	;
	v80 = v74
	v82 = v70
	goto L17
L17:
	;
	v88 = v80&int32(1023)*int32(24) + int32(27589800)
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8)))
	if base.Ui64(v63) < base.Ui64(v89) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v97 = v45
	v100 = v88
	goto L15
L19:
	;
	v97 = v80
	v100 = v82
	goto L15
L20:
	;
	goto L21
L21:
	;
	v92 = v80 + int32(1)
	if v45 != v92 {
		v80 = v92
		v82 = v88
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	v111 = int32(3)
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 8)))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v106)&v111<<(uint(v111)%32), int32(27589536), 8))), uint64(v115))
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 8)))
	v119 = v118
	goto L25
L24:
	;
	v119 = v106
	goto L25
L25:
	;
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8)))
	if v119 != v121 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v124 = int32(3)
	v127 = base.I32_wrap_i64(v121) & v124 << (uint(v124) % 32)
	v129 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v127, int32(27589568), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v127, int32(27589536), 8))), uint64(v129))
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v133
	goto L28
L27:
	;
	goto L28
L28:
	;
	v137 = F_pthread_cond_broadcast(m, int32(27589456))
	mBase = m.M
	v139 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	goto L6
L29:
	;
	v146 = F_pthread_cond_signal(m, int32(27589456))
	mBase = m.M
	goto L7
}
func F__Z28print_keyuse_array_for_traceP3THDP16st_dynamic_array(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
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
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v223 int64
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v235 int64
	_ = v235
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v269 int32
	_ = v269
	var v270 int64
	_ = v270
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	goto L2
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = int32(16259480)
	if v78 != 0 {
		goto L92
	} else {
		goto L93
	}
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v17 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v269 = int32(m.ExcTag)
	v270 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v275 = F__ZN18Json_writer_objectD2Ev(m, v15+int32(32))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L90
	} else {
		goto L91
	}
L5:
	;
	v80 = v15 + int32(4)
	v89 = v3
	goto L27
L6:
	;
	v60 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(16764744)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v64
	if v64 == v60 {
		goto L22
	} else {
		goto L23
	}
L7:
	;
	v54 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v54)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(16764744)
	v77 = v3
	v78 = v53
	goto L5
L8:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 36, 4)))
	if v48 == int32(0) {
		goto L6
	} else {
		goto L21
	}
L9:
	;
	if v40 == int32(0) {
		v53 = v42
		goto L7
	} else {
		goto L20
	}
L10:
	;
	v28 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))) = uint8(v28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = int32(16259480)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v32
	if v32 == v28 {
		v45 = v17
		v47 = v3
		goto L8
	} else {
		goto L15
	}
L11:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	if v18 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v21 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))) = uint8(v21)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = int32(16259480)
	v40 = v17
	v42 = v21
	goto L9
L14:
	;
	goto L13
L15:
	;
	goto L16
L16:
	;
	F__ZN11Json_writer12start_objectEv(m, v32)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	v40 = v39
	v42 = v32
	goto L9
L18:
	;
	goto L4
L19:
	;
	goto L17
L20:
	;
	v45 = v40
	v47 = v42
	goto L8
L21:
	;
	v53 = v47
	goto L7
L22:
	;
	v77 = int32(0)
	v78 = v47
	goto L5
L23:
	;
	goto L24
L24:
	;
	v71 = F__ZN11Json_writer10add_memberEPKc(m, v64, int32(8486090))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	F__ZN11Json_writer11start_arrayEv(m, v64)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	v77 = v64
	v78 = v47
	goto L5
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v93) <= base.Ui32(v89) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if v77 == int32(0) {
		goto L1
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v108 = v105 + v106*v89
	goto L39
L32:
	;
	goto L33
L33:
	;
	F__ZN11Json_writer9end_arrayEv(m, v77)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L4
	} else {
		goto L37
	}
L36:
	;
	goto L1
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	v89 = v89 + int32(1)
	goto L27
L39:
	;
	goto L42
L40:
	;
	goto L85
L41:
	;
	v234 = int32(m.ExcTag)
	v235 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v240 = F__ZN17Json_writer_arrayD2Ev(m, v15+int32(16))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L4
	} else {
		goto L84
	}
L42:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v109 != 0 {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	goto L40
L44:
	;
	v222 = int32(m.ExcTag)
	v223 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v226 = F__ZN18Json_writer_objectD2Ev(m, v15)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L41
	} else {
		goto L83
	}
L45:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 20, 4)))
	if v145 != int32(4106) {
		goto L60
	} else {
		goto L61
	}
L46:
	;
	v121 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))) = uint8(v121)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16259480)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v126
	if v126 == v121 {
		v142 = v121
		v144 = int32(1)
		goto L45
	} else {
		goto L51
	}
L47:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 36, 4)))
	if v110 == int32(0) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 1))) = uint8(v113)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16259480)
	v142 = v113
	v144 = int32(1)
	goto L45
L50:
	;
	goto L49
L51:
	;
	goto L52
L52:
	;
	F__ZN11Json_writer12start_objectEv(m, v126)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 548, 4)))
	v137 = F__ZN11Json_writer10add_memberEPKc(m, v126, int32(8647212))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L44
	} else {
		goto L56
	}
L54:
	;
	goto L41
L55:
	;
	goto L53
L56:
	;
	F__ZN11Json_writer14add_table_nameEPK13st_join_table(m, v126, v135)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L44
	} else {
		goto L57
	}
L57:
	;
	v142 = v126
	v144 = int32(0)
	goto L45
L58:
	;
	v199 = F__ZN11Json_writer10add_memberEPKc(m, v142, int32(8665317))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L44
	} else {
		goto L77
	}
L59:
	;
	v197 = int32(8800747)
	goto L58
L60:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4)))
	if v148 != int32(64) {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	goto L62
L62:
	;
	if v144 != 0 {
		goto L38
	} else {
		goto L76
	}
L63:
	;
	if v144 != 0 {
		goto L38
	} else {
		goto L75
	}
L64:
	;
	if v144 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	v172 = v145
	goto L66
L66:
	;
	if v144 != 0 {
		goto L38
	} else {
		goto L74
	}
L67:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 112, 4)))
	v156 = F__ZN11Json_writer10add_memberEPKc(m, v142, int32(8421124))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L44
	} else {
		goto L70
	}
L68:
	;
	v168 = v145
	goto L69
L69:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4)))
	if v169 != int32(64) {
		goto L63
	} else {
		goto L73
	}
L70:
	;
	v160 = v154 + v148*int32(120)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 56, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 60, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v142, v161, v162)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L44
	} else {
		goto L71
	}
L71:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 20, 4)))
	if v165 == int32(4106) {
		goto L59
	} else {
		goto L72
	}
L72:
	;
	v168 = v165
	goto L69
L73:
	;
	v172 = v168
	goto L66
L74:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 116, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v172<<(uint(int32(2))%32))), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 24, 4)))
	v197 = v180
	goto L58
L75:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 112, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v169*int32(120))), 72, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+v168*int32(28))), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 24, 4)))
	v197 = v191
	goto L58
L76:
	;
	goto L59
L77:
	;
	F__ZN11Json_writer7add_strEPKc(m, v142, v197)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L44
	} else {
		goto L78
	}
L78:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	v205 = F__ZN11Json_writer10add_memberEPKc(m, v142, int32(8478657))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L44
	} else {
		goto L79
	}
L79:
	;
	F__ZN11Json_writer7add_strEP4Item(m, v142, v203)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L44
	} else {
		goto L80
	}
L80:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 1))))
	v211 = F__ZN11Json_writer10add_memberEPKc(m, v142, int32(8602012))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L44
	} else {
		goto L81
	}
L81:
	;
	F__ZN11Json_writer8add_boolEb(m, v142, v209&int32(1))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L44
	} else {
		goto L82
	}
L82:
	;
	goto L43
L83:
	;
	{
		m.ExcTag = uint32(v222)
		m.ExcVals[0] = uint64(v223)
		m.ExcPending = 1
	}
	goto L41
L84:
	;
	{
		m.ExcTag = uint32(v234)
		m.ExcVals[0] = uint64(v235)
		m.ExcPending = 1
	}
	goto L4
L85:
	;
	F__ZN11Json_writer10end_objectEv(m, v142)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L38
L87:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L4
	} else {
		goto L89
	}
L88:
	;
	goto L86
L89:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L90:
	;
	return
L91:
	;
	{
		m.ExcTag = uint32(v269)
		m.ExcVals[0] = uint64(v270)
		m.ExcPending = 1
	}
	goto L90
L92:
	;
	goto L95
L93:
	;
	goto L94
L94:
	;
	m.G0 = v15 + int32(48)
	return
L95:
	;
	F__ZN11Json_writer10end_objectEv(m, v78)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L94
L97:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L90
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
