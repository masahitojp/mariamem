package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Field_decimal5resetEv(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN13Field_decimal5storeEPKcmPK15charset_info_st(m, l0, int32(8824529), int32(1), int32(18519724))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F__ZN13Field_longstr13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(112)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 8))) = int64(360777252864)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v6 + int32(26)
	v21 = int32(0)
	v24 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, l1, v6+int32(4), v21, v21, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		v33 = int32(m.ExcTag)
		v34 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))))
		if v37 == int32(1) {
			v40 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))) = uint8(v40)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
			F_my_free(m, v42)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v33)
					m.ExcVals[0] = uint64(v34)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v33)
				m.ExcVals[0] = uint64(v34)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
		v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v26, v27, v28)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			v33 = int32(m.ExcTag)
			v34 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))))
			if v37 == int32(1) {
				v40 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))) = uint8(v40)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
				F_my_free(m, v42)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v33)
						m.ExcVals[0] = uint64(v34)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v33)
					m.ExcVals[0] = uint64(v34)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))))
			if v54 == int32(1) {
				v57 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 1))) = uint8(v57)
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
				F_my_free(m, v59)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v6 + int32(112)
					return v31
				}
			} else {
				m.G0 = v6 + int32(112)
				return v31
			}
		}
	}
}
func F__ZN13Field_longstr15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	F__ZN5Field15make_send_fieldEP10Send_field(m, l0, l1)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		if v5 != 0 {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
			if l1 != 0 {
				v10 = l1 + int32(4)
			} else {
				v10 = int32(0)
			}
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 376, 4)))
			v13 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v6, v10)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN13Field_newdate20get_equal_const_itemEP3THDRKN12Value_source7ContextEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v94 int64
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v224, v224__h uint64
	_, _ = v224, v224__h
	var v228, v228__h uint64
	_, _ = v228, v228__h
	var v231 int64
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v263, v263__h uint64
	_, _ = v263, v263__h
	var v267, v267__h uint64
	_, _ = v267, v267__h
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v379, v379__h uint64
	_, _ = v379, v379__h
	var v381, v381__h uint64
	_, _ = v381, v381__h
	var v384 int32
	_ = v384
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	switch v12 {
	case 0:
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l3)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v15)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if int32(1)<<(uint(v21)%32)&int32(5248) != 0 {
					v30 = base.B2i32(base.Ui32(v21) <= base.Ui32(int32(12)))
				} else {
					v30 = int32(0)
				}
				if v30 != 0 {
					v484 = l3
					m.G0 = v10 + int32(80)
					return v484
				} else {
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
					if v35&int32(4) != 0 {
						v38 = int32(64)
					} else {
						v38 = int32(32)
					}
					F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v10+int32(40), l1, l3, v38|int32(33554433))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v43 = int32(0)
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
						switch v44 {
						case 0:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4))) = int32(1)
							v48, v48__h = base.Simd_p_v128_load(m, v10, int32(52))
							if base.Simd_p_v128_any_true(v48, v48__h) == int32(0) {
								v224, v224__h, v228, v228__h = base.Simd_p_fx1016(m, v10)
								v231 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = v231
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = v231
								v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v237 = F_alloc_root(m, v235, int32(120))
								mBase = m.M
								v238 = m.ExcPending
								if v238 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v244 = m.ExcPending
									if v244 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v237 == int32(0) {
										v484 = v237
									} else {
										v247 = F__ZN4ItemC2EP3THD(m, v237, l1)
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 12, 4))) = int32(18519836)
										v252 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 8, 2))) = uint16(v252)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 80, 4))) = int32(16286680)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4))) = int32(16285804)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 116, 4))) = v252
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 4, 4))) = int32(10)
										v263, v263__h, v267, v267__h = base.Simd_p_fx609(m, v10, v247)
										v272 = v247 + int32(84)
										v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 84, 4)))
										v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 88, 4)))
										if v273|v274 != 0 {
											v279 = int32(1)
										} else {
											v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 92, 4)))
											v279 = base.B2i32(v276 != int32(0))
										}
										v282 = v10 + int32(76)
										v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4)))
										if v286 == int32(2) {
										} else {
											if v279 != 0 {
												v293 = int32(2)
												v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
												if v294 == int32(0) {
													v340 = v293
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
												} else {
													v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 4)))
													if v297 == int32(0) {
														v340 = v293
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
													} else {
														v301 = int32(2)
														v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 28, 1))))
														if v302 != 0 {
															v340 = v301
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
														} else {
															v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
															if v307 == int32(0) {
															} else {
																v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 4)))
																v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+int32(18548351))), 0, 1))))
																if base.Ui32(v310) <= base.Ui32(v313) {
																} else {
																	if v307 != int32(2) {
																		v340 = v301
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																	} else {
																		v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
																		if v317&int32(3) != 0 {
																			v340 = v301
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																		} else {
																			v321 = base.I32_rem_u_s(v317, int32(100))
																			if v321 == int32(0) {
																				v325 = base.I32_rem_u_s(v317, int32(400))
																				if v310 != int32(29) {
																					v340 = v301
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																				} else {
																					if v317 == int32(0) {
																						v340 = v301
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																					} else {
																						if v325 != 0 {
																							v340 = v301
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																						} else {
																						}
																					}
																				}
																			} else {
																				if v310 != int32(29) {
																					v340 = v301
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																				} else {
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
												v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
												v340 = v336 | int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 80, 4))) = int32(16060448)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4))) = int32(16059572)
										v357 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 68, 2))))
										v359 = v357 & int32(65534)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 68, 2))) = uint16(v359)
										v484 = v237
									}
									m.G0 = v10 + int32(80)
									return v484
								}
							} else {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v54 = F_alloc_root(m, v52, int32(120))
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v54 == int32(0) {
										v484 = v43
									} else {
										v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
										v364 = F__ZN4ItemC2EP3THD(m, v54, l1)
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 12, 4))) = int32(18519836)
										if v363 != 0 {
											v371 = int32(6)
										} else {
											v371 = int32(0)
										}
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 8, 2))) = uint16(v371)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4))) = int32(16287744)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 80, 4))) = int32(16288620)
										v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
										v379, v379__h = base.Simd_p_v128_load_rng(m, v10, int32(56), int32(40), int32(32))
										v381, v381__h = base.Simd_p_v128_load_nc(m, v10, int32(40))
										if v363 != 0 {
											v384 = int32(26)
										} else {
											v384 = int32(19)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 4, 4))) = v384
										base.Simd_p_v128_store(m, v364, int32(84), v381, v381__h)
										base.Simd_p_v128_store(m, v364, int32(100), v379, v379__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 116, 4))) = v377
										v393 = v364 + int32(84)
										v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 84, 4)))
										v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 88, 4)))
										if v394|v395 != 0 {
											v400 = int32(1)
										} else {
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 92, 4)))
											v400 = base.B2i32(v397 != int32(0))
										}
										v403 = v10 + int32(8)
										v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 32, 4)))
										if v407 == int32(2) {
										} else {
											if v400 != 0 {
												v414 = int32(2)
												v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 4, 4)))
												if v415 == int32(0) {
													v461 = v414
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
												} else {
													v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 8, 4)))
													if v418 == int32(0) {
														v461 = v414
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
													} else {
														v422 = int32(2)
														v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 28, 1))))
														if v423 != 0 {
															v461 = v422
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
														} else {
															v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 4, 4)))
															if v428 == int32(0) {
															} else {
																v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 8, 4)))
																v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428+int32(18548351))), 0, 1))))
																if base.Ui32(v431) <= base.Ui32(v434) {
																} else {
																	if v428 != int32(2) {
																		v461 = v422
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																	} else {
																		v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
																		if v438&int32(3) != 0 {
																			v461 = v422
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																		} else {
																			v442 = base.I32_rem_u_s(v438, int32(100))
																			if v442 == int32(0) {
																				v446 = base.I32_rem_u_s(v438, int32(400))
																				if v431 != int32(29) {
																					v461 = v422
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																				} else {
																					if v438 == int32(0) {
																						v461 = v422
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																					} else {
																						if v446 != 0 {
																							v461 = v422
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																						} else {
																						}
																					}
																				}
																			} else {
																				if v431 != int32(29) {
																					v461 = v422
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																				} else {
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
												v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
												v461 = v457 | int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 80, 4))) = int32(16059472)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4))) = int32(16058596)
										v478 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 68, 2))))
										v480 = v478 & int32(65534)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 68, 2))) = uint16(v480)
										v484 = v364
									}
									m.G0 = v10 + int32(80)
									return v484
								}
							}
						case 1:
							v48, v48__h = base.Simd_p_v128_load(m, v10, int32(52))
							if base.Simd_p_v128_any_true(v48, v48__h) == int32(0) {
								v224, v224__h, v228, v228__h = base.Simd_p_fx1016(m, v10)
								v231 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = v231
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = v231
								v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v237 = F_alloc_root(m, v235, int32(120))
								mBase = m.M
								v238 = m.ExcPending
								if v238 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v244 = m.ExcPending
									if v244 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v237 == int32(0) {
										v484 = v237
									} else {
										v247 = F__ZN4ItemC2EP3THD(m, v237, l1)
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 12, 4))) = int32(18519836)
										v252 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 8, 2))) = uint16(v252)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 80, 4))) = int32(16286680)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4))) = int32(16285804)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 116, 4))) = v252
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 4, 4))) = int32(10)
										v263, v263__h, v267, v267__h = base.Simd_p_fx609(m, v10, v247)
										v272 = v247 + int32(84)
										v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 84, 4)))
										v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 88, 4)))
										if v273|v274 != 0 {
											v279 = int32(1)
										} else {
											v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 92, 4)))
											v279 = base.B2i32(v276 != int32(0))
										}
										v282 = v10 + int32(76)
										v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4)))
										if v286 == int32(2) {
										} else {
											if v279 != 0 {
												v293 = int32(2)
												v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
												if v294 == int32(0) {
													v340 = v293
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
												} else {
													v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 4)))
													if v297 == int32(0) {
														v340 = v293
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
													} else {
														v301 = int32(2)
														v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 28, 1))))
														if v302 != 0 {
															v340 = v301
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
														} else {
															v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
															if v307 == int32(0) {
															} else {
																v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 4)))
																v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+int32(18548351))), 0, 1))))
																if base.Ui32(v310) <= base.Ui32(v313) {
																} else {
																	if v307 != int32(2) {
																		v340 = v301
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																	} else {
																		v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
																		if v317&int32(3) != 0 {
																			v340 = v301
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																		} else {
																			v321 = base.I32_rem_u_s(v317, int32(100))
																			if v321 == int32(0) {
																				v325 = base.I32_rem_u_s(v317, int32(400))
																				if v310 != int32(29) {
																					v340 = v301
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																				} else {
																					if v317 == int32(0) {
																						v340 = v301
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																					} else {
																						if v325 != 0 {
																							v340 = v301
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																						} else {
																						}
																					}
																				}
																			} else {
																				if v310 != int32(29) {
																					v340 = v301
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
																				} else {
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
												v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
												v340 = v336 | int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v340
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 80, 4))) = int32(16060448)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4))) = int32(16059572)
										v357 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 68, 2))))
										v359 = v357 & int32(65534)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 68, 2))) = uint16(v359)
										v484 = v237
									}
									m.G0 = v10 + int32(80)
									return v484
								}
							} else {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v54 = F_alloc_root(m, v52, int32(120))
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v54 == int32(0) {
										v484 = v43
									} else {
										v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
										v364 = F__ZN4ItemC2EP3THD(m, v54, l1)
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 12, 4))) = int32(18519836)
										if v363 != 0 {
											v371 = int32(6)
										} else {
											v371 = int32(0)
										}
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 8, 2))) = uint16(v371)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4))) = int32(16287744)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 80, 4))) = int32(16288620)
										v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
										v379, v379__h = base.Simd_p_v128_load_rng(m, v10, int32(56), int32(40), int32(32))
										v381, v381__h = base.Simd_p_v128_load_nc(m, v10, int32(40))
										if v363 != 0 {
											v384 = int32(26)
										} else {
											v384 = int32(19)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 4, 4))) = v384
										base.Simd_p_v128_store(m, v364, int32(84), v381, v381__h)
										base.Simd_p_v128_store(m, v364, int32(100), v379, v379__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 116, 4))) = v377
										v393 = v364 + int32(84)
										v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 84, 4)))
										v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 88, 4)))
										if v394|v395 != 0 {
											v400 = int32(1)
										} else {
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 92, 4)))
											v400 = base.B2i32(v397 != int32(0))
										}
										v403 = v10 + int32(8)
										v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 32, 4)))
										if v407 == int32(2) {
										} else {
											if v400 != 0 {
												v414 = int32(2)
												v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 4, 4)))
												if v415 == int32(0) {
													v461 = v414
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
												} else {
													v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 8, 4)))
													if v418 == int32(0) {
														v461 = v414
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
													} else {
														v422 = int32(2)
														v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 28, 1))))
														if v423 != 0 {
															v461 = v422
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
														} else {
															v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 4, 4)))
															if v428 == int32(0) {
															} else {
																v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 8, 4)))
																v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428+int32(18548351))), 0, 1))))
																if base.Ui32(v431) <= base.Ui32(v434) {
																} else {
																	if v428 != int32(2) {
																		v461 = v422
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																	} else {
																		v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
																		if v438&int32(3) != 0 {
																			v461 = v422
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																		} else {
																			v442 = base.I32_rem_u_s(v438, int32(100))
																			if v442 == int32(0) {
																				v446 = base.I32_rem_u_s(v438, int32(400))
																				if v431 != int32(29) {
																					v461 = v422
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																				} else {
																					if v438 == int32(0) {
																						v461 = v422
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																					} else {
																						if v446 != 0 {
																							v461 = v422
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																						} else {
																						}
																					}
																				}
																			} else {
																				if v431 != int32(29) {
																					v461 = v422
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
																				} else {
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
												v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
												v461 = v457 | int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 80, 4))) = int32(16059472)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4))) = int32(16058596)
										v478 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 68, 2))))
										v480 = v478 & int32(65534)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 68, 2))) = uint16(v480)
										v484 = v364
									}
									m.G0 = v10 + int32(80)
									return v484
								}
							}
						default:
							v484 = v43
							m.G0 = v10 + int32(80)
							return v484
						}
					}
				}
			}
		}
	case 1:
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 92, 4)))
		v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l3)
		mBase = m.M
		v65 = m.ExcPending
		if v65 != 0 {
			return int32(0)
		} else {
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 28, 4)))
			v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v64)
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				return int32(0)
			} else {
				if v68 == int32(10) {
					v484 = l3
					m.G0 = v10 + int32(80)
					return v484
				} else {
					v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
					if v76&int32(4) != 0 {
						v79 = int32(64)
					} else {
						v79 = int32(32)
					}
					F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v10+int32(40), l1, l3, v79)
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return int32(0)
					} else {
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
						switch v83 {
						case 0:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4))) = int32(1)
							v87, v87__h, v91, v91__h = base.Simd_p_fx1016(m, v10)
							v94 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = v94
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = v94
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v100 = F_alloc_root(m, v98, int32(120))
							mBase = m.M
							v101 = m.ExcPending
							if v101 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v100 == int32(0) {
									v484 = v100
								} else {
									v110 = F__ZN4ItemC2EP3THD(m, v100, l1)
									mBase = m.M
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4))) = int32(18519836)
									v115 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 2))) = uint16(v115)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 80, 4))) = int32(16286680)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(16285804)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 116, 4))) = v115
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4))) = int32(10)
									v126, v126__h, v130, v130__h = base.Simd_p_fx609(m, v10, v110)
									v135 = v110 + int32(84)
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 84, 4)))
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 88, 4)))
									if v136|v137 != 0 {
										v142 = int32(1)
									} else {
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 92, 4)))
										v142 = base.B2i32(v139 != int32(0))
									}
									v145 = v10 + int32(76)
									v146 = int32(0)
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 32, 4)))
									if v149 == int32(2) {
										v211 = v146
									} else {
										if v142 != 0 {
											v156 = int32(2)
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
											if v157 == int32(0) {
												v203 = v156
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
												v211 = int32(1)
											} else {
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
												if v160 == int32(0) {
													v203 = v156
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
													v211 = int32(1)
												} else {
													v164 = int32(2)
													v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 28, 1))))
													if v165 != 0 {
														v203 = v164
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
														v211 = int32(1)
													} else {
														v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
														if v170 == int32(0) {
															v211 = v146
														} else {
															v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
															v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(18548351))), 0, 1))))
															if base.Ui32(v173) <= base.Ui32(v176) {
																v211 = v146
															} else {
																if v170 != int32(2) {
																	v203 = v164
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																	v211 = int32(1)
																} else {
																	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
																	if v180&int32(3) != 0 {
																		v203 = v164
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																		v211 = int32(1)
																	} else {
																		v184 = base.I32_rem_u_s(v180, int32(100))
																		if v184 == int32(0) {
																			v188 = base.I32_rem_u_s(v180, int32(400))
																			if v173 != int32(29) {
																				v203 = v164
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																				v211 = int32(1)
																			} else {
																				if v180 == int32(0) {
																					v203 = v164
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																					v211 = int32(1)
																				} else {
																					if v188 != 0 {
																						v203 = v164
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																						v211 = int32(1)
																					} else {
																						v211 = v146
																					}
																				}
																			}
																		} else {
																			if v173 != int32(29) {
																				v203 = v164
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																				v211 = int32(1)
																			} else {
																				v211 = v146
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
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
											v203 = v199 | int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
											v211 = int32(1)
										}
									}
									v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 68, 2))))
									v221 = v216&int32(65534) | base.B2i32(v211 != int32(0))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 68, 2))) = uint16(v221)
									v484 = v100
								}
								m.G0 = v10 + int32(80)
								return v484
							}
						case 1:
							v87, v87__h, v91, v91__h = base.Simd_p_fx1016(m, v10)
							v94 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = v94
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = v94
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v100 = F_alloc_root(m, v98, int32(120))
							mBase = m.M
							v101 = m.ExcPending
							if v101 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v100 == int32(0) {
									v484 = v100
								} else {
									v110 = F__ZN4ItemC2EP3THD(m, v100, l1)
									mBase = m.M
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4))) = int32(18519836)
									v115 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 2))) = uint16(v115)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 80, 4))) = int32(16286680)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(16285804)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 116, 4))) = v115
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4))) = int32(10)
									v126, v126__h, v130, v130__h = base.Simd_p_fx609(m, v10, v110)
									v135 = v110 + int32(84)
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 84, 4)))
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 88, 4)))
									if v136|v137 != 0 {
										v142 = int32(1)
									} else {
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 92, 4)))
										v142 = base.B2i32(v139 != int32(0))
									}
									v145 = v10 + int32(76)
									v146 = int32(0)
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 32, 4)))
									if v149 == int32(2) {
										v211 = v146
									} else {
										if v142 != 0 {
											v156 = int32(2)
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
											if v157 == int32(0) {
												v203 = v156
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
												v211 = int32(1)
											} else {
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
												if v160 == int32(0) {
													v203 = v156
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
													v211 = int32(1)
												} else {
													v164 = int32(2)
													v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 28, 1))))
													if v165 != 0 {
														v203 = v164
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
														v211 = int32(1)
													} else {
														v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
														if v170 == int32(0) {
															v211 = v146
														} else {
															v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
															v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(18548351))), 0, 1))))
															if base.Ui32(v173) <= base.Ui32(v176) {
																v211 = v146
															} else {
																if v170 != int32(2) {
																	v203 = v164
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																	v211 = int32(1)
																} else {
																	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
																	if v180&int32(3) != 0 {
																		v203 = v164
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																		v211 = int32(1)
																	} else {
																		v184 = base.I32_rem_u_s(v180, int32(100))
																		if v184 == int32(0) {
																			v188 = base.I32_rem_u_s(v180, int32(400))
																			if v173 != int32(29) {
																				v203 = v164
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																				v211 = int32(1)
																			} else {
																				if v180 == int32(0) {
																					v203 = v164
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																					v211 = int32(1)
																				} else {
																					if v188 != 0 {
																						v203 = v164
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																						v211 = int32(1)
																					} else {
																						v211 = v146
																					}
																				}
																			}
																		} else {
																			if v173 != int32(29) {
																				v203 = v164
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
																				v211 = int32(1)
																			} else {
																				v211 = v146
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
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
											v203 = v199 | int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v203
											v211 = int32(1)
										}
									}
									v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 68, 2))))
									v221 = v216&int32(65534) | base.B2i32(v211 != int32(0))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 68, 2))) = uint16(v221)
									v484 = v100
								}
								m.G0 = v10 + int32(80)
								return v484
							}
						default:
							v484 = int32(0)
							m.G0 = v10 + int32(80)
							return v484
						}
					}
				}
			}
		}
	default:
		v484 = l3
		m.G0 = v10 + int32(80)
		return v484
	}
}
func F__ZN13field_decimal11get_max_argEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v5 = int32(0)
	v8 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, l0+int32(440), l1, v5, v5, int32(48))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return l1
	}
}
func F__ZN13field_decimal11get_min_argEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v5 = int32(0)
	v8 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, l0+int32(384), l1, v5, v5, int32(48))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return l1
	}
}
