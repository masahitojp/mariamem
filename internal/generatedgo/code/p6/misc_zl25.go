package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL25check_max_delayed_threadsP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	v5 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v6 == int32(2) {
		v15 = v5
	} else {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		if v9 == int64(0) {
			v15 = v5
		} else {
			v13 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27403212, 0, 4))))
			v15 = base.B2i32(v9 != v13)
		}
	}
	return v15
}
func F__ZL25dict_sys_tables_rec_checkPKh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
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
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 2))))
	if v11&int32(65031) != int32(5120) {
		v104 = int32(8661565)
		m.G0 = v6 + int32(16)
		return v104
	} else {
		v19 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, int32(0), v6+int32(12))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = int32(8737142)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
			if base.Ui32(v24+int32(1)) < base.Ui32(int32(2)) {
				v104 = v23
				m.G0 = v6 + int32(16)
				return v104
			} else {
				v32 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, int32(1), v6+int32(12))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
					switch v34 + int32(1) {
					case 0, 7:
						v40 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, int32(2), v6+int32(12))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
							switch v42 + int32(1) {
							case 0, 8:
								v48 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, int32(3), v6+int32(12))
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
									if v50 != int32(8) {
										v104 = v23
										m.G0 = v6 + int32(16)
										return v104
									} else {
										v56 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, int32(4), v6+int32(12))
										mBase = m.M
										v57 = m.ExcPending
										if v57 != 0 {
											return int32(0)
										} else {
											v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
											if v58 != int32(4) {
												v104 = v23
												m.G0 = v6 + int32(16)
												return v104
											} else {
												v64 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, int32(5), v6+int32(12))
												mBase = m.M
												v65 = m.ExcPending
												if v65 != 0 {
													return int32(0)
												} else {
													v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
													if v66 != int32(4) {
														v104 = v23
														m.G0 = v6 + int32(16)
														return v104
													} else {
														v72 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, int32(6), v6+int32(12))
														mBase = m.M
														v73 = m.ExcPending
														if v73 != 0 {
															return int32(0)
														} else {
															v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
															if v74 != int32(8) {
																v104 = v23
																m.G0 = v6 + int32(16)
																return v104
															} else {
																v80 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, int32(7), v6+int32(12))
																mBase = m.M
																v81 = m.ExcPending
																if v81 != 0 {
																	return int32(0)
																} else {
																	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
																	if v82 != int32(4) {
																		v104 = v23
																		m.G0 = v6 + int32(16)
																		return v104
																	} else {
																		v88 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, int32(8), v6+int32(12))
																		mBase = m.M
																		v89 = m.ExcPending
																		if v89 != 0 {
																			return int32(0)
																		} else {
																			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
																			if v90 != int32(-1) {
																				v104 = v23
																				m.G0 = v6 + int32(16)
																				return v104
																			} else {
																				v96 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l0, int32(9), v6+int32(12))
																				mBase = m.M
																				v97 = m.ExcPending
																				if v97 != 0 {
																					return int32(0)
																				} else {
																					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
																					if v100 != int32(4) {
																						v103 = int32(8737142)
																					} else {
																						v103 = int32(0)
																					}
																					v104 = v103
																					m.G0 = v6 + int32(16)
																					return v104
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
							default:
								v104 = v23
								m.G0 = v6 + int32(16)
								return v104
							}
						}
					default:
						v104 = v23
						m.G0 = v6 + int32(16)
						return v104
					}
				}
			}
		}
	}
}
func F__ZL25get_schema_period_recordsP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v7 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	if v11 == v7 {
		v39 = v7
		return v39
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 776, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 808, 4)))
		if v16 == int32(0) {
			if v15 != 0 {
				v24 = F__ZL26store_schema_period_recordP3THDP10TABLE_LISTP5TABLEPK25st_mysql_const_lex_stringS7_RKN11TABLE_SHARE13period_info_tE(m, l0, l1, l2, l4, l5, v14+int32(780))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					if v24 != 0 {
						v39 = int32(1)
						return v39
					} else {
						v28 = int32(0)
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 808, 4)))
						if v30 == v28 {
							v39 = v28
							return v39
						} else {
							v34 = v29
							v37 = F__ZL26store_schema_period_recordP3THDP10TABLE_LISTP5TABLEPK25st_mysql_const_lex_stringS7_RKN11TABLE_SHARE13period_info_tE(m, l0, l1, l2, l4, l5, v34+int32(804))
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								v39 = v37
								return v39
							}
						}
					}
				}
			} else {
				v39 = v7
				return v39
			}
		} else {
			if v15 == int32(0) {
				v34 = v14
				v37 = F__ZL26store_schema_period_recordP3THDP10TABLE_LISTP5TABLEPK25st_mysql_const_lex_stringS7_RKN11TABLE_SHARE13period_info_tE(m, l0, l1, l2, l4, l5, v34+int32(804))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v39 = v37
					return v39
				}
			} else {
				v24 = F__ZL26store_schema_period_recordP3THDP10TABLE_LISTP5TABLEPK25st_mysql_const_lex_stringS7_RKN11TABLE_SHARE13period_info_tE(m, l0, l1, l2, l4, l5, v14+int32(780))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					if v24 != 0 {
						v39 = int32(1)
						return v39
					} else {
						v28 = int32(0)
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 808, 4)))
						if v30 == v28 {
							v39 = v28
							return v39
						} else {
							v34 = v29
							v37 = F__ZL26store_schema_period_recordP3THDP10TABLE_LISTP5TABLEPK25st_mysql_const_lex_stringS7_RKN11TABLE_SHARE13period_info_tE(m, l0, l1, l2, l4, l5, v34+int32(804))
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								v39 = v37
								return v39
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL25i_s_sys_tables_fill_tableP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v43 int32
	_ = v43
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v251 int32
	_ = v251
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
	var v259 int64
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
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
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int64
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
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
	var v353 int32
	_ = v353
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v385 int64
	_ = v385
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v425 int32
	_ = v425
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v490 int32
	_ = v490
	var v491 int64
	_ = v491
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(848)
	m.G0 = v14
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))))
	if v17 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(848)
	return v501
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v20
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682909), v14+int32(16))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v31 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 776, 8))) = v31
	v33, v33__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(760), v33, v33__h)
	base.Simd_p_v128_store(m, v14, int32(744), v33, v33__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 792, 8))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 784, 8))) = int64(34359738368)
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 800, 4))) = v43
	base.Simd_p_v128_store(m, v14, int32(808), v33, v33__h)
	base.Simd_p_v128_store(m, v14, int32(824), v33, v33__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 840, 4))) = v43
	goto L8
L5:
	;
	return int32(0)
L6:
	;
	v501 = v4
	goto L1
L7:
	;
	v501 = v367
	goto L1
L8:
	;
	goto L11
L10:
	;
	v490 = int32(m.ExcTag)
	v491 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN5mtr_tD2Ev(m, v481)
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L5
	} else {
		goto L158
	}
L11:
	;
	v54 = v14 + int32(24)
	v55 = F__Z10thd_to_trxPK3THD(m, l0)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 688, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4))) = v78
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 2))) = uint16(v78)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v78
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 712, 4))) = v78
	v95 = v14 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 176, 4))) = v95
	v98 = v14 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 168, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 164, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 172, 4))) = v95
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 6, 1))))
	v104 = v102 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 6, 1))) = uint8(v104)
	goto L16
L13:
	;
	v481 = l2
	goto L10
L14:
	;
	v57 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 688, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4))) = v57
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = v55
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4))) = v14 + int32(56)
	v71 = v14 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 176, 4))) = v71
	v74 = v14 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 168, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 164, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 172, 4))) = v71
	goto L15
L15:
	;
	goto L12
L16:
	;
	goto L17
L17:
	;
	v108 = int32(0)
	v112 = base.AtomicRmwCmpxchg32(m, int32(18741824), v108, v108, int32(2147483647))
	goto L21
L18:
	;
	if v112 != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	goto L18
L21:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741872, 0, 4)))
	v123 = F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m, v14+int32(744), v54, v122)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v129 = v123
	goto L29
L29:
	;
	if v129 != 0 {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	v477 = F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m, v14+int32(744), v54)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L157
	}
L32:
	;
	v425 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 688, 4))) = v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4))) = v425
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 2))) = uint16(v425)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v425
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))) = v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 712, 4))) = v425
	v442 = v14 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 176, 4))) = v442
	v445 = v14 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 168, 4))) = v445
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 164, 4))) = v445
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 172, 4))) = v442
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 6, 1))))
	v451 = v449 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 6, 1))) = uint8(v451)
	goto L147
L33:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v413 == int32(0) {
		goto L32
	} else {
		goto L145
	}
L34:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 836, 4)))
	if v374 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L35:
	;
	if v168 != 0 {
		goto L82
	} else {
		goto L83
	}
L36:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129-int32(6))), 0, 1))))
	if v138&int32(32) != 0 {
		goto L31
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	F__ZN5mtr_t6commitEv(m, v54)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L65
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(0)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 792, 4)))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143-int32(3))), 0, 1))))
	if v146&int32(1) != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	F__ZN5mtr_t6commitEv(m, v54)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L48
	}
L41:
	;
	v166 = F__Z19dict_load_table_lowP5mtr_tbPKhPP12dict_table_t(m, v54, int32(0), v129, v14+int32(20))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L47
	}
L42:
	;
	v151 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143-int32(7))), 0, 1))))
	if int32(0) <= v151 {
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143-int32(8))), 0, 1))))
	if v157&int32(192) == int32(0) {
		goto L41
	} else {
		goto L46
	}
L45:
	;
	v168 = int32(8779283)
	goto L40
L46:
	;
	v168 = int32(8779283)
	goto L40
L47:
	;
	v168 = v166
	goto L40
L48:
	;
	goto L49
L49:
	;
	v171 = int32(18741824)
	goto L53
L52:
	;
	goto L35
L53:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v183 = int32(1)
	v187 = v182 & int32(2147483647)
	if v187 != v183 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v194 != 0 {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	v190 = v182 - v183
	goto L57
L56:
	;
	v190 = int32(0)
	goto L57
L57:
	;
	if v187 != int32(2147483647) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v194 = v190
	goto L60
L59:
	;
	v194 = int32(0)
	goto L60
L60:
	;
	v196 = base.AtomicRmwCmpxchg32(m, v171, int32(0), v182, v194)
	if v196 != v182 {
		goto L53
	} else {
		goto L61
	}
L61:
	;
	goto L54
L62:
	;
	goto L52
L63:
	;
	v198 = int32(0)
	if base.B2i32(v181 == v198)&base.B2i32(v198 <= v182) != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	F___wasilibc_futex_wake_wasix(m, v171, v187)
	mBase = m.M
	goto L62
L65:
	;
	goto L66
L66:
	;
	v210 = int32(18741824)
	goto L70
L69:
	;
	v367 = int32(0)
	goto L34
L70:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v222 = int32(1)
	v226 = v221 & int32(2147483647)
	if v226 != v222 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v233 != 0 {
		goto L79
	} else {
		goto L80
	}
L72:
	;
	v229 = v221 - v222
	goto L74
L73:
	;
	v229 = int32(0)
	goto L74
L74:
	;
	if v226 != int32(2147483647) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v233 = v229
	goto L77
L76:
	;
	v233 = int32(0)
	goto L77
L77:
	;
	v235 = base.AtomicRmwCmpxchg32(m, v210, int32(0), v221, v233)
	if v235 != v221 {
		goto L70
	} else {
		goto L78
	}
L78:
	;
	goto L71
L79:
	;
	goto L69
L80:
	;
	v237 = int32(0)
	if base.B2i32(v220 == v237)&base.B2i32(v237 <= v221) != 0 {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	F___wasilibc_futex_wake_wasix(m, v210, v226)
	mBase = m.M
	goto L79
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v168
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8519084), v14)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v252 == int32(0) {
		goto L32
	} else {
		goto L86
	}
L85:
	;
	goto L33
L86:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 36, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 116, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 8)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 72, 4)))
	v263 = m.T0[v262].(func(*base.Module, int32, int64, int32) int32)(m, v258, v259, int32(1))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L88
	}
L87:
	;
	v360 = F_thd_kill_level(m, l0)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L129
	}
L88:
	;
	if v263 != 0 {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 4, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 12, 4)))
	if v267 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 8, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 36, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 68, 4)))
	v296 = m.T0[v295].(func(*base.Module, int32, float64) int32)(m, v289, base.F64_convert_i32_u(v290&int32(16383)))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L100
	}
L91:
	;
	if v266 == int32(0) {
		goto L90
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	if v266 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 102, 1))))
	v274 = v272 | v273
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v274)
	goto L90
L95:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 102, 1))))
	v280 = v276 & (v277 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v280)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v282 = F_strlen(m, v267)
	mBase = m.M
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 48, 4)))
	v287 = m.T0[v286].(func(*base.Module, int32, int32, int32, int32) int32)(m, v265, v267, v282, v284)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L98
	}
L98:
	;
	if v287 != 0 {
		goto L87
	} else {
		goto L99
	}
L99:
	;
	goto L90
L100:
	;
	if v296 != 0 {
		goto L87
	} else {
		goto L101
	}
L101:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 12, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 40, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 68, 4)))
	v307 = m.T0[v306].(func(*base.Module, int32, float64) int32)(m, v298, base.F64_convert_i32_u(int32(base.Ui32(v299)>>(uint(int32(10))%32))&int32(1023)))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L102
	}
L102:
	;
	if v307 != 0 {
		goto L87
	} else {
		goto L103
	}
L103:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 16, 4)))
	v310 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 32, 4))))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 72, 4)))
	v314 = m.T0[v313].(func(*base.Module, int32, int64, int32) int32)(m, v309, v310, int32(1))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L104
	}
L104:
	;
	if v314 != 0 {
		goto L87
	} else {
		goto L105
	}
L105:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 20, 4)))
	v320 = v255 & int32(30)
	if v320 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v321 = int32(8678857)
	goto L108
L107:
	;
	v321 = int32(8699523)
	goto L108
L108:
	;
	if v255&int32(32) != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v325 = v321
	goto L111
L110:
	;
	v325 = int32(8456247)
	goto L111
L111:
	;
	if v255&int32(1) != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v329 = v325
	goto L114
L113:
	;
	v329 = int32(8449179)
	goto L114
L114:
	;
	v330 = F__ZL18field_store_stringP5FieldPKc(m, v316, v329)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L115
	}
L115:
	;
	if v330 != 0 {
		goto L87
	} else {
		goto L116
	}
L116:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 24, 4)))
	if v320 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v338 = int32(512) << (uint(int32(base.Ui32(v320)>>(uint(int32(1))%32))) % 32)
	goto L119
L118:
	;
	v338 = int32(0)
	goto L119
L119:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 72, 4)))
	v343 = m.T0[v342].(func(*base.Module, int32, int64, int32) int32)(m, v332, base.I64_extend_i32_u(v338), int32(1))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L120
	}
L120:
	;
	if v343 != 0 {
		goto L87
	} else {
		goto L121
	}
L121:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 28, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 32, 4)))
	if v348 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v349 = int32(8641985)
	goto L124
L123:
	;
	v349 = int32(8572283)
	goto L124
L124:
	;
	v350 = F__ZL18field_store_stringP5FieldPKc(m, v345, v349)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L125
	}
L125:
	;
	if v350 != 0 {
		goto L87
	} else {
		goto L126
	}
L126:
	;
	v352 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v256)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L127
	}
L127:
	;
	if v352 == int32(0) {
		goto L33
	} else {
		goto L128
	}
L128:
	;
	goto L87
L129:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	F__Z19dict_mem_table_freeP12dict_table_t(m, v362)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L130
	}
L130:
	;
	v367 = base.B2i32(v360 == int32(0))
	goto L34
L131:
	;
	v390 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589032), int32(0), 4)))))
	if v390 != 0 {
		goto L136
	} else {
		goto L137
	}
L132:
	;
	F_dlfree(m, v374)
	mBase = m.M
	goto L131
L133:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v378 == int32(0) {
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v382 = F_malloc_usable_size(m, v374)
	mBase = m.M
	v385 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v382))
	goto L132
L135:
	;
	F__ZN5mtr_tD2Ev(m, v54)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L144
	}
L136:
	;
	v392 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v394 = int32(0)
	v395 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589032), int32(0), 4)))))
	if v395 == v394 {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	goto L138
L138:
	;
	goto L135
L139:
	;
	v403 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	goto L138
L140:
	;
	goto L142
L142:
	;
	goto L143
L143:
	;
	v401 = F_pthread_cond_signal(m, int32(27589076))
	mBase = m.M
	goto L139
L144:
	;
	goto L7
L145:
	;
	F__Z19dict_mem_table_freeP12dict_table_t(m, v413)
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L146
	}
L146:
	;
	goto L32
L147:
	;
	goto L148
L148:
	;
	v455 = int32(0)
	v459 = base.AtomicRmwCmpxchg32(m, int32(18741824), v455, v455, int32(2147483647))
	if v459 != 0 {
		goto L152
	} else {
		goto L153
	}
L149:
	;
	if v460 == int32(0) {
		goto L31
	} else {
		goto L155
	}
L151:
	;
	goto L149
L152:
	;
	v460 = int32(10)
	goto L154
L153:
	;
	v460 = v455
	goto L154
L154:
	;
	goto L151
L155:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		v481 = v54
		goto L10
	} else {
		goto L156
	}
L156:
	;
	goto L31
L157:
	;
	v129 = v477
	goto L29
L158:
	;
	{
		m.ExcTag = uint32(v490)
		m.ExcVals[0] = uint64(v491)
		m.ExcPending = 1
	}
	goto L5
}
func F__ZL25innodb_monitor_set_optionPK14monitor_info_t12mon_option_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v40 int64
	_ = v40
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int64
	_ = v136
	var v137 int64
	_ = v137
	var v142 int64
	_ = v142
	var v143 int64
	_ = v143
	var v145 int64
	_ = v145
	var v148 int64
	_ = v148
	var v149 int64
	_ = v149
	var v154 int64
	_ = v154
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v163 int32
	_ = v163
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v171 int64
	_ = v171
	var v176 int64
	_ = v176
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v189 int64
	_ = v189
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v195 int64
	_ = v195
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238, v238__h uint64
	_, _ = v238, v238__h
	var v241, v241__h uint64
	_, _ = v241, v241__h
	var v244, v244__h uint64
	_, _ = v244, v244__h
	var v247 int64
	_ = v247
	var v266 int32
	_ = v266
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v9&int32(16) == int32(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		switch l1 - int32(2) {
		case 0:
			if v9&int32(2) != 0 {
				F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t(m, v14, int32(2))
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return
				} else {
					v88 = base.AtomicRmwAnd32(m, int32(base.Ui32(v14)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), base.I32_rotl(int32(-2), v14))
					v92 = v14*int32(96) + int32(27550640)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 88, 4))) = int32(2)
					v98 = m.G0
					v100 = v98 - int32(16)
					m.G0 = v100
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 8))) = int64(0)
					v105 = int64(1000000000)
					v108 = F___wasi_clock_time_get(m, int32(0), v105, v100+int32(8))
					mBase = m.M
					v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 8)))
					v111 = base.I64_div_u_s(v109, v105)
					m.G0 = v100 + int32(16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 8))) = v111
					return
				}
			} else {
				v88 = base.AtomicRmwAnd32(m, int32(base.Ui32(v14)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), base.I32_rotl(int32(-2), v14))
				v92 = v14*int32(96) + int32(27550640)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 88, 4))) = int32(2)
				v98 = m.G0
				v100 = v98 - int32(16)
				m.G0 = v100
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 8))) = int64(0)
				v105 = int64(1000000000)
				v108 = F___wasi_clock_time_get(m, int32(0), v105, v100+int32(8))
				mBase = m.M
				v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 8)))
				v111 = base.I64_div_u_s(v109, v105)
				m.G0 = v100 + int32(16)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 8))) = v111
				return
			}
		case 1:
			v120 = int32(base.Ui32(v14)>>(uint(int32(3))%32)) & int32(536870908)
			v121 = int32(27569456)
			v122 = v120 + v121
			v124 = int32(1) << (uint(v14) % 32)
			v126 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v120, int32(27569456), 4)))))
			v127 = v124 & v126
			if v127 != 0 {
				v131 = base.AtomicRmwAnd32(m, v122, int32(0), v124^int32(-1))
			} else {
			}
			v133 = v14 * int32(96)
			v135 = v133 + int32(27550640)
			v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 27550672, 8)))
			v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 27550696, 8)))
			if v137 != int64(-9223372036854775807-1) {
				if v136 == int64(-9223372036854775807-1) {
				} else {
					v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 8)))
					v143 = v142 + v136
					if v143 <= v137 {
					} else {
						v145 = v143
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 56, 8))) = v145
					}
				}
			} else {
				v145 = v136
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 56, 8))) = v145
			}
			v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 40, 8)))
			v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 64, 8)))
			if v149 != int64(9223372036854775807) {
				if v148 == int64(9223372036854775807) {
				} else {
					v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 8)))
					v155 = v154 + v148
					if v149 <= v155 {
					} else {
						v157 = v155
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 64, 8))) = v157
					}
				}
			} else {
				v157 = v148
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 64, 8))) = v157
			}
			v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14*int32(24))), 18634748, 1))))
			if v163&int32(8) == int32(0) {
				v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 24, 8)))
				v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 8)))
				v171 = v168 + v169
			} else {
				v171 = int64(0)
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 40, 8))) = int64(9223372036854775807)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 32, 8))) = int64(-9223372036854775807 - 1)
			v176 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 24, 8))) = v176
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 8))) = v171
			v182 = m.G0
			v184 = v182 - int32(16)
			m.G0 = v184
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 8))) = v176
			v189 = int64(1000000000)
			v192 = F___wasi_clock_time_get(m, int32(0), v189, v184+int32(8))
			mBase = m.M
			v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 8)))
			v195 = base.I64_div_u_s(v193, v189)
			m.G0 = v184 + int32(16)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 8))) = v195
			if v127 != 0 {
				v202 = base.AtomicRmwOr32(m, v122, int32(0), v124)
			} else {
			}
			return
		case 2:
			v203 = m.G0
			v205 = v203 - int32(16)
			m.G0 = v205
			v212 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(base.Ui32(v14)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), 4)))))
			if int32(base.Ui32(v212)>>(uint(v14)%32))&int32(1) != 0 {
				if int32(196) <= v14 {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8739486), int32(8703740), int32(1080))
					mBase = m.M
					v222 = m.ExcPending
					if v222 != 0 {
						m.ExcPending = 0
						m.G0 = v205
						F__ZSt9terminatev(m)
						mBase = m.M
						v235 = m.ExcPending
						if v235 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14*int32(24))), 18634736, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v225
					F__Z17sql_print_warningPKcz(m, int32(8828057), v205)
					mBase = m.M
					v229 = m.ExcPending
					if v229 != 0 {
						m.ExcPending = 0
						m.G0 = v205
						F__ZSt9terminatev(m)
						mBase = m.M
						v235 = m.ExcPending
						if v235 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v205 + int32(16)
						return
					}
				}
			} else {
				v237 = v14 * int32(96)
				v238, v238__h = 0x8000000000000000, 0x7fffffffffffffff
				base.Simd_p_v128_store(m, v237, int32(27550696), v238, v238__h)
				v241, v241__h = 0x7fffffffffffffff, 0x0
				base.Simd_p_v128_store(m, v237, int32(27550680), v241, v241__h)
				v244, v244__h = 0x0, 0x8000000000000000
				base.Simd_p_v128_store(m, v237, int32(27550664), v244, v244__h)
				v247 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 27550720, 8))) = v247
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 27550640, 8))) = v247
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 27550648, 8))) = v247
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 27550656, 8))) = v247
				m.G0 = v205 + int32(16)
				return
			}
		default:
			v24 = base.AtomicRmwOr32(m, int32(base.Ui32(v14)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), int32(1)<<(uint(v14)%32))
			v28 = v14*int32(96) + int32(27550640)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 88, 4)))
			if v29 != 0 {
			} else {
				v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8)))
				if v30 != int64(0) {
				} else {
					v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8)))
					if v33 != int64(0) {
					} else {
						v36 = int64(9223372036854775807)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 8))) = v36
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8))) = v36
						v40 = int64(-9223372036854775807 - 1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 56, 8))) = v40
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 8))) = v40
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 88, 4))) = int32(1)
			v49 = m.G0
			v51 = v49 - int32(16)
			m.G0 = v51
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 8))) = int64(0)
			v56 = int64(1000000000)
			v59 = F___wasi_clock_time_get(m, int32(0), v56, v51+int32(8))
			mBase = m.M
			v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 8)))
			v62 = base.I64_div_u_s(v60, v56)
			m.G0 = v51 + int32(16)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v62
			v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
			if v68&int32(2) == int32(0) {
				return
			} else {
				F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t(m, v14, int32(1))
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8890033), int32(8706166), int32(18265))
		mBase = m.M
		v266 = m.ExcPending
		if v266 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL25plugin_prepare_for_backupP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 296, 4)))
	if v7 != 0 {
		m.T0[v7].(func(*base.Module))(m)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZL25unpack_vcol_info_from_frmP3THDP5TABLEP6StringPP19Virtual_column_infoPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v26 int64
	_ = v26
	var v53 int64
	_ = v53
	var v71 int32
	_ = v71
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v233 int32
	_ = v233
	var v234 int64
	_ = v234
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	v6 = int32(0)
	v12, v12__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 - int32(5136)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4984, 4))) = int32(18769668)
	base.Simd_p_v128_store(m, v17, int32(4992), v12, v12__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5028, 4))) = v6
	v26 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5020, 8))) = v26
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5018, 1))) = uint8(v6)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5016, 2))) = uint16(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5012, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5008, 4))) = int32(18521900)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5068, 8))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5056, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5048, 8))) = v26
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5044, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5040, 4))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5076, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5096, 4))) = v6
	base.Simd_p_v128_store(m, v17, int32(5080), v12, v12__h)
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5032, 8))) = v53
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5133, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5124, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5064, 4))) = v17 + int32(5060)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5060, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5116, 4))) = v6
	base.Simd_p_v128_store(m, v17, int32(5100), v12, v12__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4912, 8))) = v26
	v71 = v17 + int32(4920)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 48, 4))) = v6
	base.Simd_p_v128_store(m, v71, int32(32), v12, v12__h)
	base.Simd_p_v128_store(m, v71, int32(16), v12, v12__h)
	base.Simd_p_v128_store(m, v71, v6, v12, v12__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4972, 8))) = int64(12884901889)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v87 = v17 + int32(4912)
	v88 = F__ZN3LEXC2Ev(m, v17)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		v233 = int32(m.ExcTag)
		v234 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v17
		F__ZN10Yacc_stateD2Ev(m, v87)
		mBase = m.M
		v240 = m.ExcPending
		if v240 != 0 {
		} else {
			{
				m.ExcTag = uint32(v233)
				m.ExcVals[0] = uint64(v234)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		if v91 != 0 {
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if base.Ui32(v90) < base.Ui32(v92) {
				v101 = v91
				v104 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v90)), 0, 1))) = uint8(v104)
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v112 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v17+int32(4796), l0, v110, v111)
				mBase = m.M
				v113 = m.ExcPending
				if v113 != 0 {
					v212 = int32(m.ExcTag)
					v213 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v17
					v216 = F__ZN3LEXD2Ev(m, v88)
					mBase = m.M
					v217 = m.ExcPending
					if v217 != 0 {
					} else {
						{
							m.ExcTag = uint32(v212)
							m.ExcVals[0] = uint64(v213)
							m.ExcPending = 1
						}
					}
					v233 = int32(m.ExcTag)
					v234 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v17
					F__ZN10Yacc_stateD2Ev(m, v87)
					mBase = m.M
					v240 = m.ExcPending
					if v240 != 0 {
					} else {
						{
							m.ExcTag = uint32(v233)
							m.ExcVals[0] = uint64(v234)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v114 = int32(0)
					if v112 != 0 {
						v189 = v114
						F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
						mBase = m.M
						v197 = m.ExcPending
						if v197 != 0 {
							v212 = int32(m.ExcTag)
							v213 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							v216 = F__ZN3LEXD2Ev(m, v88)
							mBase = m.M
							v217 = m.ExcPending
							if v217 != 0 {
							} else {
								{
									m.ExcTag = uint32(v212)
									m.ExcVals[0] = uint64(v213)
									m.ExcPending = 1
								}
							}
							v233 = int32(m.ExcTag)
							v234 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							F__ZN10Yacc_stateD2Ev(m, v87)
							mBase = m.M
							v240 = m.ExcPending
							if v240 != 0 {
							} else {
								{
									m.ExcTag = uint32(v233)
									m.ExcVals[0] = uint64(v234)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v242 = F__ZN3LEXD2Ev(m, v88)
							mBase = m.M
							v243 = m.ExcPending
							if v243 != 0 {
								return int32(0)
							} else {
								F__ZN10Yacc_stateD2Ev(m, v87)
								mBase = m.M
								v245 = m.ExcPending
								if v245 != 0 {
									return int32(0)
								} else {
									m.G0 = v17 + int32(5136)
									return v189
								}
							}
						}
					} else {
						v115 = F__Z26init_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v88)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							v212 = int32(m.ExcTag)
							v213 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							v216 = F__ZN3LEXD2Ev(m, v88)
							mBase = m.M
							v217 = m.ExcPending
							if v217 != 0 {
							} else {
								{
									m.ExcTag = uint32(v212)
									m.ExcVals[0] = uint64(v213)
									m.ExcPending = 1
								}
							}
							v233 = int32(m.ExcTag)
							v234 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							F__ZN10Yacc_stateD2Ev(m, v87)
							mBase = m.M
							v240 = m.ExcPending
							if v240 != 0 {
							} else {
								{
									m.ExcTag = uint32(v233)
									m.ExcVals[0] = uint64(v234)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							if v115 != 0 {
								v189 = v114
								F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									v212 = int32(m.ExcTag)
									v213 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v17
									v216 = F__ZN3LEXD2Ev(m, v88)
									mBase = m.M
									v217 = m.ExcPending
									if v217 != 0 {
									} else {
										{
											m.ExcTag = uint32(v212)
											m.ExcVals[0] = uint64(v213)
											m.ExcPending = 1
										}
									}
									v233 = int32(m.ExcTag)
									v234 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v17
									F__ZN10Yacc_stateD2Ev(m, v87)
									mBase = m.M
									v240 = m.ExcPending
									if v240 != 0 {
									} else {
										{
											m.ExcTag = uint32(v233)
											m.ExcVals[0] = uint64(v234)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v242 = F__ZN3LEXD2Ev(m, v88)
									mBase = m.M
									v243 = m.ExcPending
									if v243 != 0 {
										return int32(0)
									} else {
										F__ZN10Yacc_stateD2Ev(m, v87)
										mBase = m.M
										v245 = m.ExcPending
										if v245 != 0 {
											return int32(0)
										} else {
											m.G0 = v17 + int32(5136)
											return v189
										}
									}
								}
							} else {
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4058, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4058, 4))) = v117 | int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 3104, 4))) = v17 + int32(4984)
								v127 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, l0, v17+int32(4796), int32(0))
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									v212 = int32(m.ExcTag)
									v213 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v17
									v216 = F__ZN3LEXD2Ev(m, v88)
									mBase = m.M
									v217 = m.ExcPending
									if v217 != 0 {
									} else {
										{
											m.ExcTag = uint32(v212)
											m.ExcVals[0] = uint64(v213)
											m.ExcPending = 1
										}
									}
									v233 = int32(m.ExcTag)
									v234 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v17
									F__ZN10Yacc_stateD2Ev(m, v87)
									mBase = m.M
									v240 = m.ExcPending
									if v240 != 0 {
									} else {
										{
											m.ExcTag = uint32(v233)
											m.ExcVals[0] = uint64(v234)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									if v127 != 0 {
										v189 = v114
										F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											v212 = int32(m.ExcTag)
											v213 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v17
											v216 = F__ZN3LEXD2Ev(m, v88)
											mBase = m.M
											v217 = m.ExcPending
											if v217 != 0 {
											} else {
												{
													m.ExcTag = uint32(v212)
													m.ExcVals[0] = uint64(v213)
													m.ExcPending = 1
												}
											}
											v233 = int32(m.ExcTag)
											v234 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v17
											F__ZN10Yacc_stateD2Ev(m, v87)
											mBase = m.M
											v240 = m.ExcPending
											if v240 != 0 {
											} else {
												{
													m.ExcTag = uint32(v233)
													m.ExcVals[0] = uint64(v234)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v242 = F__ZN3LEXD2Ev(m, v88)
											mBase = m.M
											v243 = m.ExcPending
											if v243 != 0 {
												return int32(0)
											} else {
												F__ZN10Yacc_stateD2Ev(m, v87)
												mBase = m.M
												v245 = m.ExcPending
												if v245 != 0 {
													return int32(0)
												} else {
													m.G0 = v17 + int32(5136)
													return v189
												}
											}
										}
									} else {
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2320, 4)))
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 324, 4)))
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
										if v131 != 0 {
											v134 = v131
											for {
												v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
												if v146 != 0 {
													v134 = v146
													continue
												} else {
													break
												}
												break
											}
											v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4))) = v147
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v131
										} else {
										}
										v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4))) = v165
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
										v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 8))) = v168
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
										v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 9, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 9, 1))) = uint8(v171)
										v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
										v174 = F__ZN19Virtual_column_info18fix_and_check_exprEP3THDP5TABLE(m, v173, l0, l1)
										mBase = m.M
										v175 = m.ExcPending
										if v175 != 0 {
											v212 = int32(m.ExcTag)
											v213 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v17
											v216 = F__ZN3LEXD2Ev(m, v88)
											mBase = m.M
											v217 = m.ExcPending
											if v217 != 0 {
											} else {
												{
													m.ExcTag = uint32(v212)
													m.ExcVals[0] = uint64(v213)
													m.ExcPending = 1
												}
											}
											v233 = int32(m.ExcTag)
											v234 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v17
											F__ZN10Yacc_stateD2Ev(m, v87)
											mBase = m.M
											v240 = m.ExcPending
											if v240 != 0 {
											} else {
												{
													m.ExcTag = uint32(v233)
													m.ExcVals[0] = uint64(v234)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											if v174 == int32(0) {
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v178
												v189 = v178
											} else {
												v180 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v180)
												v189 = v114
											}
											F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												v212 = int32(m.ExcTag)
												v213 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v17
												v216 = F__ZN3LEXD2Ev(m, v88)
												mBase = m.M
												v217 = m.ExcPending
												if v217 != 0 {
												} else {
													{
														m.ExcTag = uint32(v212)
														m.ExcVals[0] = uint64(v213)
														m.ExcPending = 1
													}
												}
												v233 = int32(m.ExcTag)
												v234 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v17
												F__ZN10Yacc_stateD2Ev(m, v87)
												mBase = m.M
												v240 = m.ExcPending
												if v240 != 0 {
												} else {
													{
														m.ExcTag = uint32(v233)
														m.ExcVals[0] = uint64(v234)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v242 = F__ZN3LEXD2Ev(m, v88)
												mBase = m.M
												v243 = m.ExcPending
												if v243 != 0 {
													return int32(0)
												} else {
													F__ZN10Yacc_stateD2Ev(m, v87)
													mBase = m.M
													v245 = m.ExcPending
													if v245 != 0 {
														return int32(0)
													} else {
														m.G0 = v17 + int32(5136)
														return v189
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
				v95 = l2 + int32(4)
				v98 = F__ZN13Binary_string11realloc_rawEm(m, v95, v90+int32(1))
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					v212 = int32(m.ExcTag)
					v213 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v17
					v216 = F__ZN3LEXD2Ev(m, v88)
					mBase = m.M
					v217 = m.ExcPending
					if v217 != 0 {
					} else {
						{
							m.ExcTag = uint32(v212)
							m.ExcVals[0] = uint64(v213)
							m.ExcPending = 1
						}
					}
					v233 = int32(m.ExcTag)
					v234 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v17
					F__ZN10Yacc_stateD2Ev(m, v87)
					mBase = m.M
					v240 = m.ExcPending
					if v240 != 0 {
					} else {
						{
							m.ExcTag = uint32(v233)
							m.ExcVals[0] = uint64(v234)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v98 != 0 {
					} else {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
						v101 = v100
						v104 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v90)), 0, 1))) = uint8(v104)
					}
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v112 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v17+int32(4796), l0, v110, v111)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						v212 = int32(m.ExcTag)
						v213 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v17
						v216 = F__ZN3LEXD2Ev(m, v88)
						mBase = m.M
						v217 = m.ExcPending
						if v217 != 0 {
						} else {
							{
								m.ExcTag = uint32(v212)
								m.ExcVals[0] = uint64(v213)
								m.ExcPending = 1
							}
						}
						v233 = int32(m.ExcTag)
						v234 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v17
						F__ZN10Yacc_stateD2Ev(m, v87)
						mBase = m.M
						v240 = m.ExcPending
						if v240 != 0 {
						} else {
							{
								m.ExcTag = uint32(v233)
								m.ExcVals[0] = uint64(v234)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v114 = int32(0)
						if v112 != 0 {
							v189 = v114
							F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
							mBase = m.M
							v197 = m.ExcPending
							if v197 != 0 {
								v212 = int32(m.ExcTag)
								v213 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v17
								v216 = F__ZN3LEXD2Ev(m, v88)
								mBase = m.M
								v217 = m.ExcPending
								if v217 != 0 {
								} else {
									{
										m.ExcTag = uint32(v212)
										m.ExcVals[0] = uint64(v213)
										m.ExcPending = 1
									}
								}
								v233 = int32(m.ExcTag)
								v234 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v17
								F__ZN10Yacc_stateD2Ev(m, v87)
								mBase = m.M
								v240 = m.ExcPending
								if v240 != 0 {
								} else {
									{
										m.ExcTag = uint32(v233)
										m.ExcVals[0] = uint64(v234)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v242 = F__ZN3LEXD2Ev(m, v88)
								mBase = m.M
								v243 = m.ExcPending
								if v243 != 0 {
									return int32(0)
								} else {
									F__ZN10Yacc_stateD2Ev(m, v87)
									mBase = m.M
									v245 = m.ExcPending
									if v245 != 0 {
										return int32(0)
									} else {
										m.G0 = v17 + int32(5136)
										return v189
									}
								}
							}
						} else {
							v115 = F__Z26init_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v88)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
								v212 = int32(m.ExcTag)
								v213 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v17
								v216 = F__ZN3LEXD2Ev(m, v88)
								mBase = m.M
								v217 = m.ExcPending
								if v217 != 0 {
								} else {
									{
										m.ExcTag = uint32(v212)
										m.ExcVals[0] = uint64(v213)
										m.ExcPending = 1
									}
								}
								v233 = int32(m.ExcTag)
								v234 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v17
								F__ZN10Yacc_stateD2Ev(m, v87)
								mBase = m.M
								v240 = m.ExcPending
								if v240 != 0 {
								} else {
									{
										m.ExcTag = uint32(v233)
										m.ExcVals[0] = uint64(v234)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v115 != 0 {
									v189 = v114
									F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										v212 = int32(m.ExcTag)
										v213 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v17
										v216 = F__ZN3LEXD2Ev(m, v88)
										mBase = m.M
										v217 = m.ExcPending
										if v217 != 0 {
										} else {
											{
												m.ExcTag = uint32(v212)
												m.ExcVals[0] = uint64(v213)
												m.ExcPending = 1
											}
										}
										v233 = int32(m.ExcTag)
										v234 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v17
										F__ZN10Yacc_stateD2Ev(m, v87)
										mBase = m.M
										v240 = m.ExcPending
										if v240 != 0 {
										} else {
											{
												m.ExcTag = uint32(v233)
												m.ExcVals[0] = uint64(v234)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v242 = F__ZN3LEXD2Ev(m, v88)
										mBase = m.M
										v243 = m.ExcPending
										if v243 != 0 {
											return int32(0)
										} else {
											F__ZN10Yacc_stateD2Ev(m, v87)
											mBase = m.M
											v245 = m.ExcPending
											if v245 != 0 {
												return int32(0)
											} else {
												m.G0 = v17 + int32(5136)
												return v189
											}
										}
									}
								} else {
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4058, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4058, 4))) = v117 | int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 3104, 4))) = v17 + int32(4984)
									v127 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, l0, v17+int32(4796), int32(0))
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										v212 = int32(m.ExcTag)
										v213 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v17
										v216 = F__ZN3LEXD2Ev(m, v88)
										mBase = m.M
										v217 = m.ExcPending
										if v217 != 0 {
										} else {
											{
												m.ExcTag = uint32(v212)
												m.ExcVals[0] = uint64(v213)
												m.ExcPending = 1
											}
										}
										v233 = int32(m.ExcTag)
										v234 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v17
										F__ZN10Yacc_stateD2Ev(m, v87)
										mBase = m.M
										v240 = m.ExcPending
										if v240 != 0 {
										} else {
											{
												m.ExcTag = uint32(v233)
												m.ExcVals[0] = uint64(v234)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										if v127 != 0 {
											v189 = v114
											F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												v212 = int32(m.ExcTag)
												v213 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v17
												v216 = F__ZN3LEXD2Ev(m, v88)
												mBase = m.M
												v217 = m.ExcPending
												if v217 != 0 {
												} else {
													{
														m.ExcTag = uint32(v212)
														m.ExcVals[0] = uint64(v213)
														m.ExcPending = 1
													}
												}
												v233 = int32(m.ExcTag)
												v234 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v17
												F__ZN10Yacc_stateD2Ev(m, v87)
												mBase = m.M
												v240 = m.ExcPending
												if v240 != 0 {
												} else {
													{
														m.ExcTag = uint32(v233)
														m.ExcVals[0] = uint64(v234)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v242 = F__ZN3LEXD2Ev(m, v88)
												mBase = m.M
												v243 = m.ExcPending
												if v243 != 0 {
													return int32(0)
												} else {
													F__ZN10Yacc_stateD2Ev(m, v87)
													mBase = m.M
													v245 = m.ExcPending
													if v245 != 0 {
														return int32(0)
													} else {
														m.G0 = v17 + int32(5136)
														return v189
													}
												}
											}
										} else {
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2320, 4)))
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 324, 4)))
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
											if v131 != 0 {
												v134 = v131
												for {
													v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
													if v146 != 0 {
														v134 = v146
														continue
													} else {
														break
													}
													break
												}
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4))) = v147
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v131
											} else {
											}
											v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4))) = v165
											v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
											v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 8))) = v168
											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
											v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 9, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 9, 1))) = uint8(v171)
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
											v174 = F__ZN19Virtual_column_info18fix_and_check_exprEP3THDP5TABLE(m, v173, l0, l1)
											mBase = m.M
											v175 = m.ExcPending
											if v175 != 0 {
												v212 = int32(m.ExcTag)
												v213 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v17
												v216 = F__ZN3LEXD2Ev(m, v88)
												mBase = m.M
												v217 = m.ExcPending
												if v217 != 0 {
												} else {
													{
														m.ExcTag = uint32(v212)
														m.ExcVals[0] = uint64(v213)
														m.ExcPending = 1
													}
												}
												v233 = int32(m.ExcTag)
												v234 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v17
												F__ZN10Yacc_stateD2Ev(m, v87)
												mBase = m.M
												v240 = m.ExcPending
												if v240 != 0 {
												} else {
													{
														m.ExcTag = uint32(v233)
														m.ExcVals[0] = uint64(v234)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												if v174 == int32(0) {
													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v178
													v189 = v178
												} else {
													v180 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v180)
													v189 = v114
												}
												F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
												mBase = m.M
												v197 = m.ExcPending
												if v197 != 0 {
													v212 = int32(m.ExcTag)
													v213 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v17
													v216 = F__ZN3LEXD2Ev(m, v88)
													mBase = m.M
													v217 = m.ExcPending
													if v217 != 0 {
													} else {
														{
															m.ExcTag = uint32(v212)
															m.ExcVals[0] = uint64(v213)
															m.ExcPending = 1
														}
													}
													v233 = int32(m.ExcTag)
													v234 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v17
													F__ZN10Yacc_stateD2Ev(m, v87)
													mBase = m.M
													v240 = m.ExcPending
													if v240 != 0 {
													} else {
														{
															m.ExcTag = uint32(v233)
															m.ExcVals[0] = uint64(v234)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v242 = F__ZN3LEXD2Ev(m, v88)
													mBase = m.M
													v243 = m.ExcPending
													if v243 != 0 {
														return int32(0)
													} else {
														F__ZN10Yacc_stateD2Ev(m, v87)
														mBase = m.M
														v245 = m.ExcPending
														if v245 != 0 {
															return int32(0)
														} else {
															m.G0 = v17 + int32(5136)
															return v189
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
			v95 = l2 + int32(4)
			v98 = F__ZN13Binary_string11realloc_rawEm(m, v95, v90+int32(1))
			mBase = m.M
			v99 = m.ExcPending
			if v99 != 0 {
				v212 = int32(m.ExcTag)
				v213 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v17
				v216 = F__ZN3LEXD2Ev(m, v88)
				mBase = m.M
				v217 = m.ExcPending
				if v217 != 0 {
				} else {
					{
						m.ExcTag = uint32(v212)
						m.ExcVals[0] = uint64(v213)
						m.ExcPending = 1
					}
				}
				v233 = int32(m.ExcTag)
				v234 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v17
				F__ZN10Yacc_stateD2Ev(m, v87)
				mBase = m.M
				v240 = m.ExcPending
				if v240 != 0 {
				} else {
					{
						m.ExcTag = uint32(v233)
						m.ExcVals[0] = uint64(v234)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				if v98 != 0 {
				} else {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
					v101 = v100
					v104 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v90)), 0, 1))) = uint8(v104)
				}
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v112 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v17+int32(4796), l0, v110, v111)
				mBase = m.M
				v113 = m.ExcPending
				if v113 != 0 {
					v212 = int32(m.ExcTag)
					v213 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v17
					v216 = F__ZN3LEXD2Ev(m, v88)
					mBase = m.M
					v217 = m.ExcPending
					if v217 != 0 {
					} else {
						{
							m.ExcTag = uint32(v212)
							m.ExcVals[0] = uint64(v213)
							m.ExcPending = 1
						}
					}
					v233 = int32(m.ExcTag)
					v234 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v17
					F__ZN10Yacc_stateD2Ev(m, v87)
					mBase = m.M
					v240 = m.ExcPending
					if v240 != 0 {
					} else {
						{
							m.ExcTag = uint32(v233)
							m.ExcVals[0] = uint64(v234)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v114 = int32(0)
					if v112 != 0 {
						v189 = v114
						F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
						mBase = m.M
						v197 = m.ExcPending
						if v197 != 0 {
							v212 = int32(m.ExcTag)
							v213 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							v216 = F__ZN3LEXD2Ev(m, v88)
							mBase = m.M
							v217 = m.ExcPending
							if v217 != 0 {
							} else {
								{
									m.ExcTag = uint32(v212)
									m.ExcVals[0] = uint64(v213)
									m.ExcPending = 1
								}
							}
							v233 = int32(m.ExcTag)
							v234 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							F__ZN10Yacc_stateD2Ev(m, v87)
							mBase = m.M
							v240 = m.ExcPending
							if v240 != 0 {
							} else {
								{
									m.ExcTag = uint32(v233)
									m.ExcVals[0] = uint64(v234)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v242 = F__ZN3LEXD2Ev(m, v88)
							mBase = m.M
							v243 = m.ExcPending
							if v243 != 0 {
								return int32(0)
							} else {
								F__ZN10Yacc_stateD2Ev(m, v87)
								mBase = m.M
								v245 = m.ExcPending
								if v245 != 0 {
									return int32(0)
								} else {
									m.G0 = v17 + int32(5136)
									return v189
								}
							}
						}
					} else {
						v115 = F__Z26init_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v88)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							v212 = int32(m.ExcTag)
							v213 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							v216 = F__ZN3LEXD2Ev(m, v88)
							mBase = m.M
							v217 = m.ExcPending
							if v217 != 0 {
							} else {
								{
									m.ExcTag = uint32(v212)
									m.ExcVals[0] = uint64(v213)
									m.ExcPending = 1
								}
							}
							v233 = int32(m.ExcTag)
							v234 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v17
							F__ZN10Yacc_stateD2Ev(m, v87)
							mBase = m.M
							v240 = m.ExcPending
							if v240 != 0 {
							} else {
								{
									m.ExcTag = uint32(v233)
									m.ExcVals[0] = uint64(v234)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							if v115 != 0 {
								v189 = v114
								F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									v212 = int32(m.ExcTag)
									v213 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v17
									v216 = F__ZN3LEXD2Ev(m, v88)
									mBase = m.M
									v217 = m.ExcPending
									if v217 != 0 {
									} else {
										{
											m.ExcTag = uint32(v212)
											m.ExcVals[0] = uint64(v213)
											m.ExcPending = 1
										}
									}
									v233 = int32(m.ExcTag)
									v234 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v17
									F__ZN10Yacc_stateD2Ev(m, v87)
									mBase = m.M
									v240 = m.ExcPending
									if v240 != 0 {
									} else {
										{
											m.ExcTag = uint32(v233)
											m.ExcVals[0] = uint64(v234)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v242 = F__ZN3LEXD2Ev(m, v88)
									mBase = m.M
									v243 = m.ExcPending
									if v243 != 0 {
										return int32(0)
									} else {
										F__ZN10Yacc_stateD2Ev(m, v87)
										mBase = m.M
										v245 = m.ExcPending
										if v245 != 0 {
											return int32(0)
										} else {
											m.G0 = v17 + int32(5136)
											return v189
										}
									}
								}
							} else {
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4058, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4058, 4))) = v117 | int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 3104, 4))) = v17 + int32(4984)
								v127 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, l0, v17+int32(4796), int32(0))
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									v212 = int32(m.ExcTag)
									v213 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v17
									v216 = F__ZN3LEXD2Ev(m, v88)
									mBase = m.M
									v217 = m.ExcPending
									if v217 != 0 {
									} else {
										{
											m.ExcTag = uint32(v212)
											m.ExcVals[0] = uint64(v213)
											m.ExcPending = 1
										}
									}
									v233 = int32(m.ExcTag)
									v234 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v17
									F__ZN10Yacc_stateD2Ev(m, v87)
									mBase = m.M
									v240 = m.ExcPending
									if v240 != 0 {
									} else {
										{
											m.ExcTag = uint32(v233)
											m.ExcVals[0] = uint64(v234)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									if v127 != 0 {
										v189 = v114
										F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											v212 = int32(m.ExcTag)
											v213 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v17
											v216 = F__ZN3LEXD2Ev(m, v88)
											mBase = m.M
											v217 = m.ExcPending
											if v217 != 0 {
											} else {
												{
													m.ExcTag = uint32(v212)
													m.ExcVals[0] = uint64(v213)
													m.ExcPending = 1
												}
											}
											v233 = int32(m.ExcTag)
											v234 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v17
											F__ZN10Yacc_stateD2Ev(m, v87)
											mBase = m.M
											v240 = m.ExcPending
											if v240 != 0 {
											} else {
												{
													m.ExcTag = uint32(v233)
													m.ExcVals[0] = uint64(v234)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v242 = F__ZN3LEXD2Ev(m, v88)
											mBase = m.M
											v243 = m.ExcPending
											if v243 != 0 {
												return int32(0)
											} else {
												F__ZN10Yacc_stateD2Ev(m, v87)
												mBase = m.M
												v245 = m.ExcPending
												if v245 != 0 {
													return int32(0)
												} else {
													m.G0 = v17 + int32(5136)
													return v189
												}
											}
										}
									} else {
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2320, 4)))
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 324, 4)))
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
										if v131 != 0 {
											v134 = v131
											for {
												v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
												if v146 != 0 {
													v134 = v146
													continue
												} else {
													break
												}
												break
											}
											v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4))) = v147
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v131
										} else {
										}
										v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4))) = v165
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
										v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 8))) = v168
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
										v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 9, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 9, 1))) = uint8(v171)
										v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
										v174 = F__ZN19Virtual_column_info18fix_and_check_exprEP3THDP5TABLE(m, v173, l0, l1)
										mBase = m.M
										v175 = m.ExcPending
										if v175 != 0 {
											v212 = int32(m.ExcTag)
											v213 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v17
											v216 = F__ZN3LEXD2Ev(m, v88)
											mBase = m.M
											v217 = m.ExcPending
											if v217 != 0 {
											} else {
												{
													m.ExcTag = uint32(v212)
													m.ExcVals[0] = uint64(v213)
													m.ExcPending = 1
												}
											}
											v233 = int32(m.ExcTag)
											v234 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v17
											F__ZN10Yacc_stateD2Ev(m, v87)
											mBase = m.M
											v240 = m.ExcPending
											if v240 != 0 {
											} else {
												{
													m.ExcTag = uint32(v233)
													m.ExcVals[0] = uint64(v234)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											if v174 == int32(0) {
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5080, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v178
												v189 = v178
											} else {
												v180 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v180)
												v189 = v114
											}
											F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m, l0, l1, v85)
											mBase = m.M
											v197 = m.ExcPending
											if v197 != 0 {
												v212 = int32(m.ExcTag)
												v213 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v17
												v216 = F__ZN3LEXD2Ev(m, v88)
												mBase = m.M
												v217 = m.ExcPending
												if v217 != 0 {
												} else {
													{
														m.ExcTag = uint32(v212)
														m.ExcVals[0] = uint64(v213)
														m.ExcPending = 1
													}
												}
												v233 = int32(m.ExcTag)
												v234 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v17
												F__ZN10Yacc_stateD2Ev(m, v87)
												mBase = m.M
												v240 = m.ExcPending
												if v240 != 0 {
												} else {
													{
														m.ExcTag = uint32(v233)
														m.ExcVals[0] = uint64(v234)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v242 = F__ZN3LEXD2Ev(m, v88)
												mBase = m.M
												v243 = m.ExcPending
												if v243 != 0 {
													return int32(0)
												} else {
													F__ZN10Yacc_stateD2Ev(m, v87)
													mBase = m.M
													v245 = m.ExcPending
													if v245 != 0 {
														return int32(0)
													} else {
														m.G0 = v17 + int32(5136)
														return v189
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
func F__ZL25update_maria_group_commitP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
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
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	switch v5 - int32(1) {
	case 0:
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395597, 0, 1))) = uint8(v8)
	case 1:
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395604, 0, 1))) = uint8(v11)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001500, 0, 4)))
		if v15 == int32(0) {
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545225, 0, 1))))
			if v19 != 0 {
				F_ma_service_thread_control_end(m, int32(18545220))
				mBase = m.M
			} else {
			}
		}
	default:
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v22
	F_translog_sync(m)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return
	} else {
		switch v22 - int32(1) {
		case 0:
			v28 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395597, 0, 1))) = uint8(v28)
			return
		case 1:
			v31 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395604, 0, 1))) = uint8(v31)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001500, 0, 4)))
			if v35 == int32(0) {
				return
			} else {
				F_translog_soft_sync_start(m)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					return
				}
			}
		default:
			return
		}
	}
}
func F__ZL25walk_items_for_table_listM4ItemFbPvES0_hR4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v25 = v16
	goto L2
L1:
	;
	m.G0 = v14 + int32(32)
	return v81
L2:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v28 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v81 = int32(0)
	goto L1
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 56, 4)))
	if v29 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	goto L3
L7:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 4)))
	if v48 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = l0
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 408, 4)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = v36
	v40 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32) int32)(m, v29, v14+int32(16), l2, l3)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v40 == int32(0) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v81 = int32(1)
	goto L1
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = l0
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v51
	v53 = m.G0
	v55 = v53 - int32(16)
	m.G0 = v55
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 8))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8))) = v60
	v65 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32) int32)(m, v57, v55, l2, l3)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L9
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 600, 4)))
	if v74 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	m.G0 = v55 + int32(16)
	if v65 != 0 {
		v81 = v65
		goto L1
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v75 = F__ZL25walk_items_for_table_listM4ItemFbPvES0_hR4ListI10TABLE_LISTE(m, l0, l1, l2, l3, v74)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L9
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v25 = v78
	goto L2
L20:
	;
	if v75 != 0 {
		v81 = v75
		goto L1
	} else {
		goto L21
	}
L21:
	;
	goto L19
}
