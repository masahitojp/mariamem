package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Field_assoc_array13get_prior_keyEPK6StringPS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN17Field_assoc_array21get_next_or_prior_keyEPK6StringPS0_b(m, l0, l1, l2, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN17Field_assoc_array18expr_event_handlerEP3THD12expr_event_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	if l2&int32(31) == int32(0) {
		return
	} else {
		v11 = F_delete_tree(m, l0+int32(148), int32(0))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v13 == int32(0) {
			} else {
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
				v18 = v16 | v17
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v18)
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v20 == int32(0) {
				} else {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v25 = v23 | v24
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v25)
				}
			}
			return
		}
	}
}
func F__ZN17Field_assoc_array21make_item_field_spvarEP3THDRK16Spvar_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v60 int32
	_ = v60
	var v64 int64
	_ = v64
	var v85 int64
	_ = v85
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v111 int32
	_ = v111
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v117 int64
	_ = v117
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141 int64
	_ = v141
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int64
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int64
	_ = v181
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227, v227__h uint64
	_, _ = v227, v227__h
	var v230 int32
	_ = v230
	var v232 int64
	_ = v232
	var v253 int64
	_ = v253
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int64
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v425 int32
	_ = v425
	v11 = m.G0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v14 = F_alloc_root(m, v12, int32(184))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v11
		F__ZSt9terminatev(m)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v24 = int32(0)
		if v14 == v24 {
			v425 = v24
			return v425
		} else {
			v27 = F__ZN10Item_fieldC2EP3THDP5Field(m, v14, l1, l0)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 176, 4))) = int32(16896032)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 148, 4))) = int32(16895992)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16895080)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 152, 4)))
				if v35 == int32(0) {
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					if v38 != int32(16883924) {
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 492, 4))) = v41
					}
				}
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
				if v43 == int32(0) {
					v46 = m.G0
					v48 = v46 - int32(288)
					m.G0 = v48
					v50 = int32(18584248)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 276, 4))) = v50
					v52 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v48 + int32(276)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 136, 4))) = int32(18767492)
					v59, v59__h = 0x0, 0x0
					v60 = int32(144)
					base.Simd_p_v128_store(m, v48, v60, v59, v59__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 180, 4))) = v52
					v64 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 172, 8))) = v64
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 170, 1))) = uint8(v52)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 168, 2))) = uint16(v52)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 164, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 160, 4))) = int32(18519724)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 220, 8))) = v64
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 208, 4))) = v52
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 200, 8))) = v64
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 196, 1))) = uint8(v52)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 192, 4))) = v52
					v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 184, 8))) = v85
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 228, 1))) = uint8(v52)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 248, 4))) = v52
					base.Simd_p_v128_store(m, v48, int32(232), v59, v59__h)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 264, 8))) = v64
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 212, 4))) = v50
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 252, 8))) = v64
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 260, 1))) = uint8(v52)
					v103 = v48 + int32(212)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 216, 4))) = v103
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
					v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 160, 8))) = v109
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 31, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 167, 4))) = v111
					base.Simd_p_fx155(m, v107, v48)
					v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 68, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 204, 8))) = v117
					base.Simd_p_fx848(m, v107, v48)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 136, 4))) = v108
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 84, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 220, 4))) = v128
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 76, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 212, 4))) = v130
					v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 80, 4)))
					if v128 != 0 {
						v133 = v132
					} else {
						v133 = v103
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 216, 4))) = v133
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 112, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 248, 4))) = v135
					base.Simd_p_fx849(m, v107, v48)
					v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 88, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 224, 8))) = v141
					base.Simd_p_fx850(m, v107, v48)
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 132, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 268, 4))) = v147
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 28, 4)))
					v151 = m.T0[v150].(func(*base.Module, int32) int32)(m, v108)
					mBase = m.M
					v152 = m.ExcPending
					if v152 != 0 {
						return int32(0)
					} else {
						if v151 != int32(15) {
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 136, 4)))
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4)))
							v160 = m.T0[v159].(func(*base.Module, int32) int32)(m, v157)
							mBase = m.M
							v161 = m.ExcPending
							if v161 != 0 {
								return int32(0)
							} else {
								if v160&int32(32) != 0 {
									v164 = int32(18767636)
								} else {
									v164 = int32(18767576)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 136, 4))) = v164
								v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))))
								v168 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v168)
								v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v171 | int64(4194304)
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v178 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v48+int32(136), l1, v177)
								mBase = m.M
								v179 = m.ExcPending
								if v179 != 0 {
									v180 = int32(m.ExcTag)
									v181 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v48
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v167)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v171
									{
										m.ExcTag = uint32(v180)
										m.ExcVals[0] = uint64(v181)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v167)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v171
									if v178 != 0 {
										v382 = v168
										m.G0 = v48 + int32(288)
										if v382 != 0 {
											v425 = v24
											return v425
										} else {
											v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
											v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
											v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
											v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
											mBase = m.M
											v393 = m.ExcPending
											if v393 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
												if v392 == int32(0) {
													v425 = v24
													return v425
												} else {
													v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
													mBase = m.M
													v401 = m.ExcPending
													if v401 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
														v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
														v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
														v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
														v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
														mBase = m.M
														v407 = m.ExcPending
														if v407 != 0 {
															return int32(0)
														} else {
															if v406 == int32(0) {
																v425 = v24
															} else {
																v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																v425 = v27
															}
															return v425
														}
													}
												}
											}
										}
									} else {
										v189 = m.G1
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(372))), 0, 4)))
										v194 = F_thd_alloc(m, v192, int32(8))
										mBase = m.M
										v195 = m.ExcPending
										if v195 != 0 {
											m.ExcPending = 0
											m.G0 = v48
											F__ZSt9terminatev(m)
											mBase = m.M
											v201 = m.ExcPending
											if v201 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v194 == int32(0) {
												v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = int32(18584248)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4))) = v48 + int32(136)
												v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4))) = v194
												v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
												v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v215
												v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v217 + int32(1)
											}
											v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
											v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
											v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(18767492)
											v227, v227__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v48, int32(8), v227, v227__h)
											v230 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 44, 4))) = v230
											v232 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 8))) = v232
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 34, 1))) = uint8(v230)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 2))) = uint16(v230)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4))) = v230
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 4))) = int32(18519724)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 84, 8))) = v232
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 72, 4))) = v230
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 8))) = v232
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 1))) = uint8(v230)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 56, 4))) = v230
											v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 8))) = v253
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 92, 1))) = uint8(v230)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 112, 4))) = v230
											base.Simd_p_v128_store(m, v48, int32(96), v227, v227__h)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 128, 8))) = v232
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 116, 8))) = v232
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 124, 1))) = uint8(v230)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 80, 4))) = v48 + int32(76)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 76, 4))) = int32(18584248)
											v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 116, 4)))
											if v273 != 0 {
												v274 = int32(1)
												v275 = F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition(m, v273, l1, v48)
												mBase = m.M
												v276 = m.ExcPending
												if v276 != 0 {
													return int32(0)
												} else {
													if v275 != 0 {
														v382 = v274
														m.G0 = v48 + int32(288)
														if v382 != 0 {
															v425 = v24
															return v425
														} else {
															v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
															v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
															v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
															v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
															mBase = m.M
															v393 = m.ExcPending
															if v393 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
																if v392 == int32(0) {
																	v425 = v24
																	return v425
																} else {
																	v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
																	mBase = m.M
																	v401 = m.ExcPending
																	if v401 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
																		v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																		v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
																		v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
																		v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
																		mBase = m.M
																		v407 = m.ExcPending
																		if v407 != 0 {
																			return int32(0)
																		} else {
																			if v406 == int32(0) {
																				v425 = v24
																			} else {
																				v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																				v425 = v27
																			}
																			return v425
																		}
																	}
																}
															}
														}
													} else {
														v277 = m.G1
														v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(372))), 0, 4)))
														v282 = F_thd_alloc(m, v280, int32(8))
														mBase = m.M
														v283 = m.ExcPending
														if v283 != 0 {
															m.ExcPending = 0
															m.G0 = v48
															F__ZSt9terminatev(m)
															mBase = m.M
															v289 = m.ExcPending
															if v289 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v282 != 0 {
																v311 = v48
																v312 = v282
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4))) = v311
																v314 = int32(18584248)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = v314
																v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v312
																v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v319
																v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v321 + int32(1)
																v325 = int32(0)
																v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 276, 4)))
																if v326 == v314 {
																	v334 = v325
																} else {
																	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
																	if v329 == int32(18584248) {
																		v334 = v325
																	} else {
																		v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
																		v334 = v332
																	}
																}
																v335 = m.G1
																v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(372))), 0, 4)))
																v340 = F_thd_alloc(m, v338, int32(8))
																mBase = m.M
																v341 = m.ExcPending
																if v341 != 0 {
																	m.ExcPending = 0
																	m.G0 = v48
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v347 = m.ExcPending
																	if v347 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v340 == int32(0) {
																		v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4))) = int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4))) = v334
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4))) = int32(18584248)
																		v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))) = v340
																		v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																		v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v359
																		v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v361 + int32(1)
																	}
																	v367 = F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE(m, l1, v48+int32(276))
																	mBase = m.M
																	v368 = m.ExcPending
																	if v368 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v367
																		if v367 == int32(0) {
																			v382 = int32(1)
																		} else {
																			v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 116, 4)))
																			v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 4, 4)))
																			v375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 24, 8))) = v375
																			v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																			v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 116, 4)))
																			v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4)))
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 24, 8))) = v375
																			v382 = int32(0)
																		}
																		m.G0 = v48 + int32(288)
																		if v382 != 0 {
																			v425 = v24
																			return v425
																		} else {
																			v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																			v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
																			v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
																			v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
																			mBase = m.M
																			v393 = m.ExcPending
																			if v393 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
																				if v392 == int32(0) {
																					v425 = v24
																					return v425
																				} else {
																					v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
																					mBase = m.M
																					v401 = m.ExcPending
																					if v401 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
																						v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																						v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
																						v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
																						v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
																						mBase = m.M
																						v407 = m.ExcPending
																						if v407 != 0 {
																							return int32(0)
																						} else {
																							if v406 == int32(0) {
																								v425 = v24
																							} else {
																								v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																								v425 = v27
																							}
																							return v425
																						}
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(0)
																v382 = v274
																m.G0 = v48 + int32(288)
																if v382 != 0 {
																	v425 = v24
																	return v425
																} else {
																	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
																	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
																	v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
																	mBase = m.M
																	v393 = m.ExcPending
																	if v393 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
																		if v392 == int32(0) {
																			v425 = v24
																			return v425
																		} else {
																			v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
																			mBase = m.M
																			v401 = m.ExcPending
																			if v401 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
																				v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																				v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
																				v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
																				v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
																				mBase = m.M
																				v407 = m.ExcPending
																				if v407 != 0 {
																					return int32(0)
																				} else {
																					if v406 == int32(0) {
																						v425 = v24
																					} else {
																						v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																						v425 = v27
																					}
																					return v425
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
												v290 = m.G1
												v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(372))), 0, 4)))
												v295 = F_thd_alloc(m, v293, int32(8))
												mBase = m.M
												v296 = m.ExcPending
												if v296 != 0 {
													m.ExcPending = 0
													m.G0 = v48
													F__ZSt9terminatev(m)
													mBase = m.M
													v302 = m.ExcPending
													if v302 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v295 != 0 {
														v311 = v224
														v312 = v295
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4))) = v311
														v314 = int32(18584248)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = v314
														v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v312
														v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
														v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v319
														v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v321 + int32(1)
														v325 = int32(0)
														v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 276, 4)))
														if v326 == v314 {
															v334 = v325
														} else {
															v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
															if v329 == int32(18584248) {
																v334 = v325
															} else {
																v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
																v334 = v332
															}
														}
														v335 = m.G1
														v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(372))), 0, 4)))
														v340 = F_thd_alloc(m, v338, int32(8))
														mBase = m.M
														v341 = m.ExcPending
														if v341 != 0 {
															m.ExcPending = 0
															m.G0 = v48
															F__ZSt9terminatev(m)
															mBase = m.M
															v347 = m.ExcPending
															if v347 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v340 == int32(0) {
																v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4))) = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4))) = v334
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4))) = int32(18584248)
																v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))) = v340
																v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v359
																v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v361 + int32(1)
															}
															v367 = F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE(m, l1, v48+int32(276))
															mBase = m.M
															v368 = m.ExcPending
															if v368 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v367
																if v367 == int32(0) {
																	v382 = int32(1)
																} else {
																	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 116, 4)))
																	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 4, 4)))
																	v375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 24, 8))) = v375
																	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 116, 4)))
																	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4)))
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 24, 8))) = v375
																	v382 = int32(0)
																}
																m.G0 = v48 + int32(288)
																if v382 != 0 {
																	v425 = v24
																	return v425
																} else {
																	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
																	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
																	v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
																	mBase = m.M
																	v393 = m.ExcPending
																	if v393 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
																		if v392 == int32(0) {
																			v425 = v24
																			return v425
																		} else {
																			v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
																			mBase = m.M
																			v401 = m.ExcPending
																			if v401 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
																				v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																				v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
																				v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
																				v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
																				mBase = m.M
																				v407 = m.ExcPending
																				if v407 != 0 {
																					return int32(0)
																				} else {
																					if v406 == int32(0) {
																						v425 = v24
																					} else {
																						v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																						v425 = v27
																					}
																					return v425
																				}
																			}
																		}
																	}
																}
															}
														}
													} else {
														v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = int32(0)
														v382 = int32(1)
														m.G0 = v48 + int32(288)
														if v382 != 0 {
															v425 = v24
															return v425
														} else {
															v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
															v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
															v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
															v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
															mBase = m.M
															v393 = m.ExcPending
															if v393 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
																if v392 == int32(0) {
																	v425 = v24
																	return v425
																} else {
																	v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
																	mBase = m.M
																	v401 = m.ExcPending
																	if v401 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
																		v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																		v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
																		v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
																		v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
																		mBase = m.M
																		v407 = m.ExcPending
																		if v407 != 0 {
																			return int32(0)
																		} else {
																			if v406 == int32(0) {
																				v425 = v24
																			} else {
																				v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																				v425 = v27
																			}
																			return v425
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
						} else {
							v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))))
							v168 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v168)
							v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v171 | int64(4194304)
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v178 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v48+int32(136), l1, v177)
							mBase = m.M
							v179 = m.ExcPending
							if v179 != 0 {
								v180 = int32(m.ExcTag)
								v181 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v48
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v167)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v171
								{
									m.ExcTag = uint32(v180)
									m.ExcVals[0] = uint64(v181)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v167)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v171
								if v178 != 0 {
									v382 = v168
									m.G0 = v48 + int32(288)
									if v382 != 0 {
										v425 = v24
										return v425
									} else {
										v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
										v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
										v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
										v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
										mBase = m.M
										v393 = m.ExcPending
										if v393 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
											if v392 == int32(0) {
												v425 = v24
												return v425
											} else {
												v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
												mBase = m.M
												v401 = m.ExcPending
												if v401 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
													v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
													v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
													v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
													v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
													mBase = m.M
													v407 = m.ExcPending
													if v407 != 0 {
														return int32(0)
													} else {
														if v406 == int32(0) {
															v425 = v24
														} else {
															v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
															v425 = v27
														}
														return v425
													}
												}
											}
										}
									}
								} else {
									v189 = m.G1
									v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(372))), 0, 4)))
									v194 = F_thd_alloc(m, v192, int32(8))
									mBase = m.M
									v195 = m.ExcPending
									if v195 != 0 {
										m.ExcPending = 0
										m.G0 = v48
										F__ZSt9terminatev(m)
										mBase = m.M
										v201 = m.ExcPending
										if v201 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v194 == int32(0) {
											v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = int32(18584248)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4))) = v48 + int32(136)
											v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4))) = v194
											v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
											v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v215
											v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v217 + int32(1)
										}
										v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
										v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(18767492)
										v227, v227__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v48, int32(8), v227, v227__h)
										v230 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 44, 4))) = v230
										v232 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 8))) = v232
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 34, 1))) = uint8(v230)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 2))) = uint16(v230)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4))) = v230
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 4))) = int32(18519724)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 84, 8))) = v232
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 72, 4))) = v230
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 8))) = v232
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 1))) = uint8(v230)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 56, 4))) = v230
										v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 8))) = v253
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 92, 1))) = uint8(v230)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 112, 4))) = v230
										base.Simd_p_v128_store(m, v48, int32(96), v227, v227__h)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 128, 8))) = v232
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 116, 8))) = v232
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 124, 1))) = uint8(v230)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 80, 4))) = v48 + int32(76)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 76, 4))) = int32(18584248)
										v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 116, 4)))
										if v273 != 0 {
											v274 = int32(1)
											v275 = F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition(m, v273, l1, v48)
											mBase = m.M
											v276 = m.ExcPending
											if v276 != 0 {
												return int32(0)
											} else {
												if v275 != 0 {
													v382 = v274
													m.G0 = v48 + int32(288)
													if v382 != 0 {
														v425 = v24
														return v425
													} else {
														v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
														v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
														v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
														v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
														mBase = m.M
														v393 = m.ExcPending
														if v393 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
															if v392 == int32(0) {
																v425 = v24
																return v425
															} else {
																v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
																mBase = m.M
																v401 = m.ExcPending
																if v401 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
																	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
																	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
																	v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
																	mBase = m.M
																	v407 = m.ExcPending
																	if v407 != 0 {
																		return int32(0)
																	} else {
																		if v406 == int32(0) {
																			v425 = v24
																		} else {
																			v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																			v425 = v27
																		}
																		return v425
																	}
																}
															}
														}
													}
												} else {
													v277 = m.G1
													v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(372))), 0, 4)))
													v282 = F_thd_alloc(m, v280, int32(8))
													mBase = m.M
													v283 = m.ExcPending
													if v283 != 0 {
														m.ExcPending = 0
														m.G0 = v48
														F__ZSt9terminatev(m)
														mBase = m.M
														v289 = m.ExcPending
														if v289 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v282 != 0 {
															v311 = v48
															v312 = v282
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4))) = v311
															v314 = int32(18584248)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = v314
															v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v312
															v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
															v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v319
															v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v321 + int32(1)
															v325 = int32(0)
															v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 276, 4)))
															if v326 == v314 {
																v334 = v325
															} else {
																v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
																if v329 == int32(18584248) {
																	v334 = v325
																} else {
																	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
																	v334 = v332
																}
															}
															v335 = m.G1
															v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(372))), 0, 4)))
															v340 = F_thd_alloc(m, v338, int32(8))
															mBase = m.M
															v341 = m.ExcPending
															if v341 != 0 {
																m.ExcPending = 0
																m.G0 = v48
																F__ZSt9terminatev(m)
																mBase = m.M
																v347 = m.ExcPending
																if v347 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v340 == int32(0) {
																	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4))) = int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4))) = v334
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4))) = int32(18584248)
																	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))) = v340
																	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
																	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v359
																	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v361 + int32(1)
																}
																v367 = F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE(m, l1, v48+int32(276))
																mBase = m.M
																v368 = m.ExcPending
																if v368 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v367
																	if v367 == int32(0) {
																		v382 = int32(1)
																	} else {
																		v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 116, 4)))
																		v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 4, 4)))
																		v375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 24, 8))) = v375
																		v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																		v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 116, 4)))
																		v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 24, 8))) = v375
																		v382 = int32(0)
																	}
																	m.G0 = v48 + int32(288)
																	if v382 != 0 {
																		v425 = v24
																		return v425
																	} else {
																		v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																		v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
																		v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
																		v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
																		mBase = m.M
																		v393 = m.ExcPending
																		if v393 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
																			if v392 == int32(0) {
																				v425 = v24
																				return v425
																			} else {
																				v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
																				mBase = m.M
																				v401 = m.ExcPending
																				if v401 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
																					v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																					v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
																					v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
																					v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
																					mBase = m.M
																					v407 = m.ExcPending
																					if v407 != 0 {
																						return int32(0)
																					} else {
																						if v406 == int32(0) {
																							v425 = v24
																						} else {
																							v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																							v425 = v27
																						}
																						return v425
																					}
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(0)
															v382 = v274
															m.G0 = v48 + int32(288)
															if v382 != 0 {
																v425 = v24
																return v425
															} else {
																v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
																v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
																v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
																mBase = m.M
																v393 = m.ExcPending
																if v393 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
																	if v392 == int32(0) {
																		v425 = v24
																		return v425
																	} else {
																		v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
																		mBase = m.M
																		v401 = m.ExcPending
																		if v401 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
																			v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																			v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
																			v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
																			v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
																			mBase = m.M
																			v407 = m.ExcPending
																			if v407 != 0 {
																				return int32(0)
																			} else {
																				if v406 == int32(0) {
																					v425 = v24
																				} else {
																					v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																					v425 = v27
																				}
																				return v425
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
											v290 = m.G1
											v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(372))), 0, 4)))
											v295 = F_thd_alloc(m, v293, int32(8))
											mBase = m.M
											v296 = m.ExcPending
											if v296 != 0 {
												m.ExcPending = 0
												m.G0 = v48
												F__ZSt9terminatev(m)
												mBase = m.M
												v302 = m.ExcPending
												if v302 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v295 != 0 {
													v311 = v224
													v312 = v295
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4))) = v311
													v314 = int32(18584248)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = v314
													v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v312
													v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
													v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v319
													v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v321 + int32(1)
													v325 = int32(0)
													v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 276, 4)))
													if v326 == v314 {
														v334 = v325
													} else {
														v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
														if v329 == int32(18584248) {
															v334 = v325
														} else {
															v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
															v334 = v332
														}
													}
													v335 = m.G1
													v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(372))), 0, 4)))
													v340 = F_thd_alloc(m, v338, int32(8))
													mBase = m.M
													v341 = m.ExcPending
													if v341 != 0 {
														m.ExcPending = 0
														m.G0 = v48
														F__ZSt9terminatev(m)
														mBase = m.M
														v347 = m.ExcPending
														if v347 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v340 == int32(0) {
															v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4))) = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4))) = v334
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4))) = int32(18584248)
															v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))) = v340
															v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
															v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4))) = v359
															v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 284, 4))) = v361 + int32(1)
														}
														v367 = F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE(m, l1, v48+int32(276))
														mBase = m.M
														v368 = m.ExcPending
														if v368 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v367
															if v367 == int32(0) {
																v382 = int32(1)
															} else {
																v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 116, 4)))
																v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 4, 4)))
																v375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 24, 8))) = v375
																v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 116, 4)))
																v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 24, 8))) = v375
																v382 = int32(0)
															}
															m.G0 = v48 + int32(288)
															if v382 != 0 {
																v425 = v24
																return v425
															} else {
																v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
																v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
																v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
																mBase = m.M
																v393 = m.ExcPending
																if v393 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
																	if v392 == int32(0) {
																		v425 = v24
																		return v425
																	} else {
																		v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
																		mBase = m.M
																		v401 = m.ExcPending
																		if v401 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
																			v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																			v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
																			v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
																			v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
																			mBase = m.M
																			v407 = m.ExcPending
																			if v407 != 0 {
																				return int32(0)
																			} else {
																				if v406 == int32(0) {
																					v425 = v24
																				} else {
																					v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																					v425 = v27
																				}
																				return v425
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = int32(0)
													v382 = int32(1)
													m.G0 = v48 + int32(288)
													if v382 != 0 {
														v425 = v24
														return v425
													} else {
														v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
														v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 116, 4)))
														v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
														v392 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v391)
														mBase = m.M
														v393 = m.ExcPending
														if v393 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v392
															if v392 == int32(0) {
																v425 = v24
																return v425
															} else {
																v400 = F___dynamic_cast(m, v392, int32(16884552), int32(16263628), int32(-2))
																mBase = m.M
																v401 = m.ExcPending
																if v401 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v400
																	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
																	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 116, 4)))
																	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
																	v406 = F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m, l0, l1, v405)
																	mBase = m.M
																	v407 = m.ExcPending
																	if v407 != 0 {
																		return int32(0)
																	} else {
																		if v406 == int32(0) {
																			v425 = v24
																		} else {
																			v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v406
																			v425 = v27
																		}
																		return v425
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
				} else {
					v425 = v27
					return v425
				}
			}
		}
	}
}
func F__ZN17Field_assoc_arrayD0Ev(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F__ZN17Field_assoc_arrayD2Ev(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZN17Field_new_decimal13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v10 = F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m, l0, l1, v6+int32(12))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if v10 != 0 {
			m.G0 = v6 + int32(16)
			return v10
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
			if v14 != int32(1) {
				m.G0 = v6 + int32(16)
				return v10
			} else {
				F__ZNK5Field8set_noteEji(m, l0)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					m.G0 = v6 + int32(16)
					return v10
				}
			}
		}
	}
}
