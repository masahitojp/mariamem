package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL25get_partition_id_with_subP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, l0, v8+int32(12), l2)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v29 = v13
			m.G0 = v8 + int32(16)
			return v29
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, l0, v8+int32(8))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v21 != 0 {
					v29 = v21
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23 + v24*v17
					v29 = int32(0)
				}
				m.G0 = v8 + int32(16)
				return v29
			}
		}
	}
}
func F__ZL25innobase_fts_find_rankingP10st_ft_infoPhj(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	mBase := m.M
	_ = mBase
	var v4 float32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 float32
	_ = v26
	var v28 float32
	_ = v28
	v4 = float32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 8)))
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	if v6 == int32(0) {
		v28 = v4
		m.G0 = v11 + int32(32)
		return v28
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		if v15 == int32(0) {
			v28 = v4
			m.G0 = v11 + int32(32)
			return v28
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v8
			v21 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v15, v11+int32(24), v11)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return float32(0)
			} else {
				if v21 != 0 {
					v28 = v4
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
					v26 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
					v28 = v26
				}
				m.G0 = v11 + int32(32)
				return v28
			}
		}
	}
}
func F__ZL25innodb_insert_sys_columnsymPKcmmmmP5trx_tb(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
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
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = F__Z16pars_info_createv(m)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v16, int32(8668071), l0)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v16, int32(8470109), l1)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v16, int32(8637849), l2)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v16, int32(8630668), l3)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v16, int32(8630661), l4)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v16, int32(8568623), l5)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v16, int32(8627168), l6)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return int32(0)
								} else {
									if l8 != 0 {
										v43 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v16, int32(8941330), l7)
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return int32(0)
										} else {
											if v43 != 0 {
												v52 = int32(8685448)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v52
												F_my_error(m, int32(1815), int32(0), v14)
												mBase = m.M
												v57 = m.ExcPending
												if v57 != 0 {
													return int32(0)
												} else {
													v60 = int32(1)
													m.G0 = v14 + int32(16)
													return v60
												}
											} else {
												v60 = int32(0)
												m.G0 = v14 + int32(16)
												return v60
											}
										}
									} else {
										v47 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v16, int32(8944546), l7)
										mBase = m.M
										v48 = m.ExcPending
										if v48 != 0 {
											return int32(0)
										} else {
											if v47 == int32(0) {
												v60 = int32(0)
												m.G0 = v14 + int32(16)
												return v60
											} else {
												v52 = int32(8685409)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v52
												F_my_error(m, int32(1815), int32(0), v14)
												mBase = m.M
												v57 = m.ExcPending
												if v57 != 0 {
													return int32(0)
												} else {
													v60 = int32(1)
													m.G0 = v14 + int32(16)
													return v60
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
func F__ZL25innodb_io_capacity_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621328, 0, 4)))
	if base.Ui32(v11) < base.Ui32(v9) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v9
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1210), int32(8427583), v7+int32(16))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			v25 = v9 << (uint(base.B2i32(base.Ui32(v9) < base.Ui32(int32(2147483647)))) % 32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621328, 0, 4))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v25
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1210), int32(8428262), v7)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621324, 0, 4))) = v9
				m.G0 = v7 + int32(32)
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621324, 0, 4))) = v9
		m.G0 = v7 + int32(32)
		return
	}
}
func F__ZL25mysql_ha_fix_cond_and_keyP11SQL_HANDLER18enum_ha_read_modesPKcP4ListI4ItemE16ha_rkey_functionPS5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int64
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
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
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int64
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int64
	_ = v356
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v419 int32
	_ = v419
	var v431 int32
	_ = v431
	v14 = m.G0
	v16 = v14 - int32(128)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 124, 4))) = l5
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if l5 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(128)
	return v431
L2:
	;
	if l2 != 0 {
		goto L26
	} else {
		goto L27
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 8))) = int64(0)
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 376, 8)))
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10192, 8)))
	if v27 != v28 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4)))
	m.T0[v31].(func(*base.Module, int32))(m, l5)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v36 = int64(4294967916)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 8))) = v36
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8))) = v36
	v47 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, v16+int32(96), v16+int32(112), int32(0))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L7
	} else {
		goto L10
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L6
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7180, 4))) = int32(9)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 124, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 68, 1))))
	if v70&int32(4) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	if v47 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
	if v51 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 4))) = int32(8775945)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4))) = int32(8744320)
	F_my_error(m, int32(1901), int32(0), v16+int32(80))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L7
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	v431 = int32(1)
	goto L1
L16:
	;
	v431 = int32(1)
	goto L1
L17:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, v69, v20, v16+int32(124))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L7
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 696, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32) int32)(m, v69, int32(1))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L7
	} else {
		goto L22
	}
L20:
	;
	if v79 != 0 {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	if v84 == int32(0) {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	goto L16
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = v419
	v431 = int32(0)
	goto L1
L25:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 260, 4)))
	v161 = v158 + v154*int32(120)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 64, 4)))
	switch v162 - int32(4) {
	case 0, 3:
		goto L43
	default:
		goto L44
	}
L26:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	if v91 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 404, 4)))
	if v146 == int32(2) {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	v114 = int32(1)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v120 = m.G0
	v121 = int32(16)
	v122 = v120 - v121
	m.G0 = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = l2
	v127 = F_strlen(m, l2)
	mBase = m.M
	v129 = F_find_type_eol(m, v122+int32(12), v115+int32(104), v114, v127+l2)
	mBase = m.M
	m.G0 = v122 + v121
	goto L33
L30:
	;
	v95 = F_strlen(m, l2)
	mBase = m.M
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 260, 4)))
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v91*int32(120))), 56, 8)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), l2, v95, base.I32_wrap_i64(v101), base.I32_wrap_i64(int64(base.Ui64(v101)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L7
	} else {
		goto L31
	}
L31:
	;
	if v110 != 0 {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v154 = v112
	goto L25
L33:
	;
	v134 = v129 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = v134
	if int32(0) < v129 {
		v154 = v134
		goto L25
	} else {
		goto L34
	}
L34:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l2
	F_my_error(m, int32(1176), int32(0), v16)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L7
	} else {
		goto L35
	}
L35:
	;
	v431 = v114
	goto L1
L36:
	;
	v419 = l1
	goto L24
L37:
	;
	goto L38
L38:
	;
	if l1 != int32(1) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v152 = l1
	goto L41
L40:
	;
	v152 = int32(0)
	goto L41
L41:
	;
	v419 = v152
	goto L24
L42:
	;
	if l1 == int32(4) {
		goto L52
	} else {
		goto L53
	}
L43:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 116, 4)))
	v177 = m.T0[v176].(func(*base.Module, int32, int32) int32)(m, v174, v154)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L7
	} else {
		goto L47
	}
L44:
	;
	if l4 == int32(0) {
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4)))
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v154*int32(120))), 8, 1))))
	if v171&int32(11) != 0 {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	goto L43
L47:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4))) = v179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v177
	F_my_error(m, int32(4143), int32(0), v16-int32(-64))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	v431 = int32(1)
	goto L1
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = v399
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = v400
	v419 = int32(4)
	goto L24
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = int32(8795219)
	F_my_error(m, int32(1210), int32(0), v16+int32(32))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L7
	} else {
		goto L103
	}
L51:
	;
	v322 = int32(0)
	v325 = v231
	v326 = v232
	v327 = v322
	v328 = v322
	v330 = v206 + int32(16)
	v333 = v238
	goto L92
L52:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4)))
	v195 = v192 + v154*int32(120)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 4)))
	if base.Ui32(v196) < base.Ui32(v191) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 388, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 404, 4)))
	if v308 != int32(1) {
		goto L82
	} else {
		goto L83
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v196
	F_my_error(m, int32(1070), int32(0), v16+int32(16))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L7
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 72, 4)))
	if base.Ui32(v196) <= base.Ui32(v191) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v431 = int32(1)
	goto L1
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7180, 4))) = int32(22)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	if v232 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 1))))
	if v208&int32(16) == int32(0) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 116, 4)))
	v216 = m.T0[v215].(func(*base.Module, int32, int32) int32)(m, v213, v154)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L7
	} else {
		goto L62
	}
L62:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v216
	F_my_error(m, int32(4143), int32(0), v16+int32(48))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L7
	} else {
		goto L63
	}
L63:
	;
	v431 = int32(1)
	goto L1
L64:
	;
	v235 = int32(0)
	v399 = v235
	v400 = v235
	goto L49
L65:
	;
	goto L66
L66:
	;
	v238 = v231 + int32(4)
	if l6 != 0 {
		goto L51
	} else {
		goto L67
	}
L67:
	;
	v239 = int32(0)
	v242 = v231
	v243 = v232
	v244 = v239
	v245 = v239
	v250 = v238
	v252 = v206
	goto L68
L68:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 68, 1))))
	if v254&int32(4) != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v399 = v301
	v400 = v297
	goto L49
L70:
	;
	v264 = int32(1)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 696, 4)))
	v268 = m.T0[v267].(func(*base.Module, int32, int32) int32)(m, v243, v264)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L7
	} else {
		goto L74
	}
L71:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 44, 4)))
	v259 = m.T0[v258].(func(*base.Module, int32, int32, int32) int32)(m, v243, v20, v250)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L7
	} else {
		goto L72
	}
L72:
	;
	if v259 == int32(0) {
		goto L70
	} else {
		goto L73
	}
L73:
	;
	v431 = int32(1)
	goto L1
L74:
	;
	if v268 != 0 {
		v431 = v264
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 236, 4)))
	v273 = m.T0[v272].(func(*base.Module, int32) int64)(m, v270)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L7
	} else {
		goto L76
	}
L76:
	;
	if v273&int64(6917529027641081855) != int64(0) {
		goto L50
	} else {
		goto L77
	}
L77:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 64, 4)))
	v283 = m.T0[v282].(func(*base.Module, int32, int32, int32) int32)(m, v270, v279, int32(1))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L7
	} else {
		goto L78
	}
L78:
	;
	if v283 < int32(0) {
		v431 = v264
		goto L1
	} else {
		goto L79
	}
L79:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16248, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 556, 4)))
	if v288 == int32(5) {
		v431 = v264
		goto L1
	} else {
		goto L80
	}
L80:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v294 = int32(1)
	v297 = v245<<(uint(v294)%32) | v294
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+int32(16))), 0, 4)))
	v301 = v300 + v244
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
	if v304 != 0 {
		v242 = v291
		v243 = v304
		v244 = v301
		v245 = v297
		v250 = v291 + int32(4)
		v252 = v252 + int32(28)
		goto L68
	} else {
		goto L81
	}
L81:
	;
	goto L69
L82:
	;
	v311 = int32(64)
	goto L84
L83:
	;
	v311 = v307
	goto L84
L84:
	;
	if v311 == v154 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v419 = l1
	goto L24
L86:
	;
	goto L87
L87:
	;
	if l1 == int32(1) {
		v419 = int32(0)
		goto L24
	} else {
		goto L88
	}
L88:
	;
	if l1 == int32(2) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v319 = int32(3)
	goto L91
L90:
	;
	v319 = l1
	goto L91
L91:
	;
	v419 = v319
	goto L24
L92:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 68, 1))))
	if v337&int32(4) != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v399 = v370
	v400 = v368
	goto L49
L94:
	;
	v347 = int32(1)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 696, 4)))
	v351 = m.T0[v350].(func(*base.Module, int32, int32) int32)(m, v326, v347)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L7
	} else {
		goto L98
	}
L95:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 44, 4)))
	v342 = m.T0[v341].(func(*base.Module, int32, int32, int32) int32)(m, v326, v20, v333)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L7
	} else {
		goto L96
	}
L96:
	;
	if v342 == int32(0) {
		goto L94
	} else {
		goto L97
	}
L97:
	;
	v431 = int32(1)
	goto L1
L98:
	;
	if v351 != 0 {
		v431 = v347
		goto L1
	} else {
		goto L99
	}
L99:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 236, 4)))
	v356 = m.T0[v355].(func(*base.Module, int32) int64)(m, v353)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L7
	} else {
		goto L100
	}
L100:
	;
	if v356&int64(6917529027641081855) != int64(0) {
		goto L50
	} else {
		goto L101
	}
L101:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v365 = int32(1)
	v368 = v328<<(uint(v365)%32) | v365
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	v370 = v369 + v327
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	if v373 != 0 {
		v325 = v362
		v326 = v373
		v327 = v370
		v328 = v368
		v330 = v330 + int32(28)
		v333 = v362 + int32(4)
		goto L92
	} else {
		goto L102
	}
L102:
	;
	goto L93
L103:
	;
	v431 = int32(1)
	goto L1
}
func F__ZL25srv_log_rebuild_if_neededv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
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
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v128 int64
	_ = v128
	var v137 int32
	_ = v137
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int64
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int64
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int64
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int64
	_ = v246
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	v1 = int32(0)
	v6 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if v8 == int32(6) {
		v274 = v1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v274
L2:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v12 != 0 {
		v274 = v1
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27621264, 0, 8)))
	if v14 != v16 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v36 = m.G0
	v37 = m.G0
	v39 = v37 - int32(176)
	m.G0 = v39
	goto L18
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746404, 0, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
	if v23 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v24 = int32(-257976419)
	goto L8
L7:
	;
	v24 = int32(1349024115)
	goto L8
L8:
	;
	if v19 != v24 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L10
L10:
	;
	F__ZL16delete_log_filesv(m)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v274 = v1
	goto L1
L14:
	;
	return int32(0)
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	v274 = v273
	goto L1
L17:
	;
	v246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 160, 8)))
	m.G0 = v39 + int32(176)
	if v246 == int64(0) {
		v273 = int32(11)
		goto L16
	} else {
		goto L87
	}
L18:
	;
	v42 = F___pthread_mutex_lock(m, int32(18739328))
	mBase = m.M
	F__ZN10recv_sys_t5applyEb(m, int32(1))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	F__ZN2ib4infoD2Ev(m, v213)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L14
	} else {
		goto L86
	}
L20:
	;
	m.ExcPending = 0
	m.G0 = v39
	F__ZSt9terminatev(m)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L14
	} else {
		goto L85
	}
L21:
	;
	v47 = F___pthread_mutex_unlock(m, int32(18739328))
	mBase = m.M
	F__Z20buf_flush_sync_batchyb(m, int64(0), int32(0))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	goto L23
L23:
	;
	v52 = int32(27746216)
	v55 = F___pthread_rwlock_trywrlock(m, v52)
	mBase = m.M
	if v55 != int32(10) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746404, 0, 4)))
	v128 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 160, 8))) = v128
	if v125 != int32(-257976419) {
		goto L52
	} else {
		goto L53
	}
L26:
	;
	goto L24
L27:
	;
	goto L26
L28:
	;
	v60 = int32(-100)
	goto L29
L29:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v62 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v75 = F___pthread_rwlock_trywrlock(m, v52)
	mBase = m.M
	if v75 != int32(10) {
		goto L27
	} else {
		goto L37
	}
L31:
	;
	goto L30
L32:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v65 != 0 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v66 = base.AtomicFence(m)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v67 == int32(0) {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v70 != 0 {
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v71 = base.AtomicFence(m)
	v73 = v60 + int32(2)
	if v73 != 0 {
		v60 = v73
		goto L29
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	goto L38
L38:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v81 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L27
L40:
	;
	v115 = F___pthread_rwlock_trywrlock(m, v52)
	mBase = m.M
	if v115 == int32(10) {
		goto L38
	} else {
		goto L50
	}
L41:
	;
	goto L42
L42:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v91 = base.AtomicRmwCmpxchg32(m, v52, int32(4), v87, v87+int32(1))
	if v87 != v91 {
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v94 = v81 | int32(-2147483648)
	v96 = base.AtomicRmwCmpxchg32(m, v52, int32(0), v81, v94)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v98 = F___timedwait(m, v52, v94)
	mBase = m.M
	goto L45
L44:
	;
	goto L43
L45:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v106 = base.AtomicRmwCmpxchg32(m, v52, int32(4), v102, v102-int32(1))
	if v102 != v106 {
		goto L45
	} else {
		goto L47
	}
L46:
	;
	if v98 == int32(0) {
		goto L40
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	if v98 != int32(27) {
		goto L27
	} else {
		goto L49
	}
L49:
	;
	goto L40
L50:
	;
	goto L39
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 156, 4))) = v204
	v207 = v39 + int32(16)
	base.MemoryFill(m, v207, int32(0), int32(140))
	v213 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v207)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L20
	} else {
		goto L80
	}
L52:
	;
	if v125 != int32(1349024115) {
		v204 = int32(8929207)
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27621264, 0, 8)))
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
	if v139 == v141 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L54
L56:
	;
	if v137 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	if v137 != 0 {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v145 = int32(8929185)
	goto L61
L60:
	;
	v145 = int32(8929005)
	goto L61
L61:
	;
	v204 = v145
	goto L51
L62:
	;
	v148 = int32(8671865)
	goto L64
L63:
	;
	v148 = int32(8599618)
	goto L64
L64:
	;
	if v137 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v151 = int32(8599594)
	goto L67
L66:
	;
	v151 = int32(8599561)
	goto L67
L67:
	;
	if int32(base.Ui32(v125)>>(uint(int32(31))%32)) == v137 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v155 = v148
	goto L70
L69:
	;
	v155 = v151
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 156, 4))) = v155
	v158 = v39 + int32(16)
	base.MemoryFill(m, v158, int32(0), int32(140))
	v164 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v158)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L20
	} else {
		goto L71
	}
L71:
	;
	v168 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v164, v39+int32(156))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L20
	} else {
		goto L72
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4))) = int32(8922013)
	v174 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v168, v39+int32(8))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L20
	} else {
		goto L73
	}
L73:
	;
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8))) = v177
	v181 = F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m, v174, v39+int32(8))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L20
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(8920984)
	v185 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v181, v39)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L20
	} else {
		goto L75
	}
L75:
	;
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27621264, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v188
	v190 = F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m, v185, v39)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L20
	} else {
		goto L76
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 172, 4))) = int32(8802417)
	v196 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v190, v39+int32(172))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L20
	} else {
		goto L77
	}
L77:
	;
	v200 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v196, v39+int32(160))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L20
	} else {
		goto L78
	}
L78:
	;
	F__ZN2ib4infoD2Ev(m, v164)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L20
	} else {
		goto L79
	}
L79:
	;
	goto L17
L80:
	;
	v217 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v213, v39+int32(156))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L20
	} else {
		goto L81
	}
L81:
	;
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27621264, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8))) = v220
	v224 = F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m, v217, v39+int32(8))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L20
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(8802417)
	v228 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v224, v39)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L20
	} else {
		goto L83
	}
L83:
	;
	v232 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v228, v39+int32(160))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L20
	} else {
		goto L84
	}
L84:
	;
	goto L19
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	goto L17
L87:
	;
	goto L88
L88:
	;
	v254 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	F__ZN5log_t10close_fileEb(m)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v258 != 0 {
		goto L94
	} else {
		goto L95
	}
L90:
	;
	m.ExcPending = 0
	m.G0 = v36
	F__ZSt9terminatev(m)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L14
	} else {
		goto L93
	}
L91:
	;
	v258 = F__ZL15create_log_fileby(m, int32(0), v246)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	goto L89
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L94:
	;
	v271 = v258
	goto L96
L95:
	;
	v268 = F__ZN5log_t13resize_renameEv(m)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L14
	} else {
		goto L97
	}
L96:
	;
	v273 = v271
	goto L16
L97:
	;
	if v268 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v270 = int32(11)
	goto L100
L99:
	;
	v270 = int32(0)
	goto L100
L100:
	;
	v271 = v270
	goto L96
}
