package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z21convert_error_messagePcmPK15charset_info_stPKcmS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	if l1 == int32(18521900) {
		v13 = v10
	} else {
		v13 = l1
	}
	if l1 != 0 {
		v14 = v13
	} else {
		v14 = v10
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 104, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	v19 = F_my_convert_using_func(m, l0, int32(511), v14, v16, l2, l3, l4, v18, l5)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		v22 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+l0)), 0, 1))) = uint8(v22)
		return
	}
}
func F__Z21fil_delete_tablespacej(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = int32(-1)
	v11 = F__ZN11fil_space_t4dropEjP13pfs_os_file_t(m, l0, v5+int32(12))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			F__ZL18fil_space_free_lowP11fil_space_t(m, v11)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
				m.G0 = v5 + int32(16)
				return v23
			}
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
			m.G0 = v5 + int32(16)
			return v23
		}
	}
}
func F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, l0, l1, int32(8787882), int32(6), int32(1795), int32(8))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v9 | int32(32768)
		return
	}
}
func F__Z21fts_lock_index_tablesP5trx_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v18 int64
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(704)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 664, 4))) = v3
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 692, 4))) = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 672, 8))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8818811)
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 680, 8))) = v18
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, v3)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		v27 = F__ZL14fts_lock_tableP5trx_tPKc(m, l0, v8)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v27 != 0 {
				v74 = v27
				m.G0 = v8 + int32(704)
				return v74
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8817093)
				F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(0))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v36 = F__ZL14fts_lock_tableP5trx_tPKc(m, l0, v8)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						if v36 != 0 {
							v74 = v36
							m.G0 = v8 + int32(704)
							return v74
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8815328)
							F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(0))
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								v45 = F__ZL14fts_lock_tableP5trx_tPKc(m, l0, v8)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return int32(0)
								} else {
									if v45 != 0 {
										v74 = v45
										m.G0 = v8 + int32(704)
										return v74
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8813927)
										F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(0))
										mBase = m.M
										v53 = m.ExcPending
										if v53 != 0 {
											return int32(0)
										} else {
											v54 = F__ZL14fts_lock_tableP5trx_tPKc(m, l0, v8)
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												return int32(0)
											} else {
												if v54 != 0 {
													v74 = v54
													m.G0 = v8 + int32(704)
													return v74
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8813235)
													F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(0))
													mBase = m.M
													v62 = m.ExcPending
													if v62 != 0 {
														return int32(0)
													} else {
														v63 = F__ZL14fts_lock_tableP5trx_tPKc(m, l0, v8)
														mBase = m.M
														v64 = m.ExcPending
														if v64 != 0 {
															return int32(0)
														} else {
															if v63 != 0 {
																v74 = v63
																m.G0 = v8 + int32(704)
																return v74
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = int32(8810937)
																F__Z18fts_get_table_namePK11fts_table_tPcb(m, v8+int32(664), v8, int32(0))
																mBase = m.M
																v71 = m.ExcPending
																if v71 != 0 {
																	return int32(0)
																} else {
																	v72 = F__ZL14fts_lock_tableP5trx_tPKc(m, l0, v8)
																	mBase = m.M
																	v73 = m.ExcPending
																	if v73 != 0 {
																		return int32(0)
																	} else {
																		v74 = v72
																		m.G0 = v8 + int32(704)
																		return v74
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
func F__Z21innobase_next_autoincyyyyy(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v53 int64
	_ = v53
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	if l1 != int64(0) {
		if l2 == int64(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824319), int32(8706166), int32(2517))
			v68 = m.ExcPending
			if v68 != 0 {
				return int64(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if l4 == int64(0) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824569), int32(8706166), int32(2518))
				v73 = m.ExcPending
				if v73 != 0 {
					return int64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(base.I32_wrap_i64(base.I64_clz(l2))+base.I32_wrap_i64(base.I64_clz(l1))) < base.Ui32(int32(63)) {
					v53 = int64(-1)
				} else {
					v22 = int64(base.Ui64(l2)>>(uint(int64(1))%64)) * l1
					if v22 < int64(0) {
						v53 = int64(-1)
					} else {
						v25 = int64(1)
						v26 = v22 << (uint(v25) % 64)
						if base.I32_wrap_i64(l2&v25) != 0 {
							v30 = l1 + v26
							if base.Ui64(v30) < base.Ui64(v26) {
								v53 = int64(-1)
							} else {
								v32 = v30
								if base.Ui64(l4) < base.Ui64(l0) {
									v53 = int64(-1)
								} else {
									if base.Ui64(l3) <= base.Ui64(l2) {
										v36 = l3
									} else {
										v36 = int64(0)
									}
									if base.Ui64(v36) < base.Ui64(l0) {
										v40 = l0 - v36
									} else {
										v40 = v36 - l0
									}
									v41 = base.I64_rem_u_s(v40, l2)
									v42 = v40 - v41
									v43 = v42 + v36
									if base.Ui64(v43) < base.Ui64(v42) {
										v53 = int64(-1)
									} else {
										v45 = v43 + v32
										if base.Ui64(v43) <= base.Ui64(v45) {
											v53 = v45
										} else {
											v53 = int64(-1)
										}
									}
								}
							}
						} else {
							v32 = v26
							if base.Ui64(l4) < base.Ui64(l0) {
								v53 = int64(-1)
							} else {
								if base.Ui64(l3) <= base.Ui64(l2) {
									v36 = l3
								} else {
									v36 = int64(0)
								}
								if base.Ui64(v36) < base.Ui64(l0) {
									v40 = l0 - v36
								} else {
									v40 = v36 - l0
								}
								v41 = base.I64_rem_u_s(v40, l2)
								v42 = v40 - v41
								v43 = v42 + v36
								if base.Ui64(v43) < base.Ui64(v42) {
									v53 = int64(-1)
								} else {
									v45 = v43 + v32
									if base.Ui64(v43) <= base.Ui64(v45) {
										v53 = v45
									} else {
										v53 = int64(-1)
									}
								}
							}
						}
					}
				}
				return v53
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824641), int32(8706166), int32(2516))
		v63 = m.ExcPending
		if v63 != 0 {
			return int64(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__Z21innobase_row_to_mysqlP5TABLEPK12dict_table_tPK8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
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
	var v86 int32
	_ = v86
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
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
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
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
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
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	v4 = int32(0)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 588, 4)))
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = v4
	v32 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v377 != 0 {
		goto L64
	} else {
		goto L65
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v31<<(uint(int32(2))%32))), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 192, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 124, 4)))
	if v46 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v358 = v31 + int32(1)
	if v358 != v19 {
		v31 = v358
		v32 = v352
		goto L4
	} else {
		goto L63
	}
L9:
	;
	v56 = (v31 - v32) * int32(20)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v58 = v56 + v57
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 1))))
	if v59&int32(1) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v49 == int32(1) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v352 = v32 + int32(1)
	goto L8
L12:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v75 != 0 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	if v64 != int32(-1) {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v68 == int32(0) {
		v352 = v32
		goto L8
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 102, 1))))
	v73 = v71 | v72
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v73)
	v352 = v32
	goto L8
L18:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 102, 1))))
	v80 = v76 & (v77 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v80)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	v83 = v82
	goto L20
L19:
	;
	v83 = v64
	goto L20
L20:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 152, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	v91 = v56 + v84
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 1))))
	if base.Ui32(int32(14)) < base.Ui32(v92) {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1, 1))))
	if v331&int32(2) != 0 {
		v352 = v32
		goto L8
	} else {
		goto L62
	}
L23:
	;
	v200 = (v191 - v85) & int32(7)
	if v200 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L24:
	;
	v184 = v86
	v191 = v105
	goto L23
L25:
	;
	base.MemoryCopy(m, v178, v86, v83)
	v352 = v32
	goto L8
L26:
	;
	if v83 == int32(0) {
		v352 = v32
		goto L8
	} else {
		goto L50
	}
L27:
	;
	v96 = int32(1) << (uint(v92) % 32)
	if v96&int32(4114) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v168 == int32(0) {
		v352 = v32
		goto L8
	} else {
		goto L49
	}
L29:
	;
	if v96&int32(16416) != 0 {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 192, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L6
	} else {
		goto L41
	}
L32:
	;
	if v92 != int32(6) {
		goto L26
	} else {
		goto L33
	}
L33:
	;
	v105 = v83 + v85
	if v83 == int32(0) {
		goto L22
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(v83) < base.Ui32(int32(16)) {
		goto L24
	} else {
		goto L35
	}
L35:
	;
	if base.B2i32(base.Ui32(v86) < base.Ui32(v105))&base.B2i32(base.Ui32(v85) < base.Ui32(v86+v83)) != 0 {
		goto L24
	} else {
		goto L36
	}
L36:
	;
	v117 = v83 & int32(-16)
	v124 = v86
	v127 = v105 - int32(16)
	v129 = v117
	goto L37
L37:
	;
	v137 = int32(0)
	base.Simd_p_fx196(m, v124, v127, 0x0, 0x0)
	v143 = int32(16)
	v148 = v129 - v143
	if v148 != 0 {
		v124 = v124 + v143
		v127 = v127 - v143
		v129 = v148
		goto L37
	} else {
		goto L39
	}
L38:
	;
	if v83 == v117 {
		goto L22
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v184 = v86 + v117
	v191 = v105 - v117
	goto L23
L41:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 240, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L6
	} else {
		goto L42
	}
L42:
	;
	if v156 == int32(15) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 228, 4)))
	v162 = m.T0[v161].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L6
	} else {
		goto L46
	}
L44:
	;
	v167 = v85
	goto L45
L45:
	;
	if v83 != 0 {
		v178 = v167
		goto L25
	} else {
		goto L48
	}
L46:
	;
	v165 = F__Z28row_mysql_store_true_var_lenPhmm(m, v85, v83, v89-v162)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L6
	} else {
		goto L47
	}
L47:
	;
	v167 = v165
	goto L45
L48:
	;
	v352 = v32
	goto L8
L49:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 102, 1))))
	v173 = v171 | v172
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v173)
	v352 = v32
	goto L8
L50:
	;
	v178 = v85
	goto L25
L51:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v85-v191) {
		goto L22
	} else {
		goto L58
	}
L52:
	;
	v231 = v184
	v232 = v191
	goto L51
L53:
	;
	goto L54
L54:
	;
	v206 = v184
	v207 = v191
	v210 = v200
	goto L55
L55:
	;
	v220 = int32(1)
	v221 = v207 - v220
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))) = uint8(v222)
	v225 = v206 + v220
	v227 = v210 - v220
	if v227 != 0 {
		v206 = v225
		v207 = v221
		v210 = v227
		goto L55
	} else {
		goto L57
	}
L56:
	;
	v231 = v225
	v232 = v221
	goto L51
L57:
	;
	goto L56
L58:
	;
	v251 = v231
	v252 = v232
	goto L59
L59:
	;
	v265 = int32(1)
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-v265)), 0, 1))) = uint8(v267)
	v269 = int32(2)
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v265)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-v269)), 0, 1))) = uint8(v273)
	v275 = int32(3)
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v269)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-v275)), 0, 1))) = uint8(v279)
	v281 = int32(4)
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v275)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-v281)), 0, 1))) = uint8(v285)
	v287 = int32(5)
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v281)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-v287)), 0, 1))) = uint8(v291)
	v293 = int32(6)
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v287)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-v293)), 0, 1))) = uint8(v297)
	v299 = int32(7)
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v293)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252-v299)), 0, 1))) = uint8(v303)
	v305 = int32(8)
	v306 = v252 - v305
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v299)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v309)
	if v306 != v85 {
		v251 = v251 + v305
		v252 = v306
		goto L59
	} else {
		goto L61
	}
L60:
	;
	goto L22
L61:
	;
	goto L60
L62:
	;
	v335 = v105 - int32(1)
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
	v338 = v336 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))) = uint8(v338)
	v352 = v32
	goto L8
L63:
	;
	goto L5
L64:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v379 + int32(312)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v385 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l0, v383, int32(0))
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L6
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	return
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v378
	goto L66
}
func F__Z21log_tmp_block_encryptPKhmPhyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int64
	_ = v14
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	v7 = m.G0
	v9 = v7 - int32(176)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 8))) = l3
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27550128, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 8))) = v14
	if l4 != 0 {
		v23 = int32(3)
	} else {
		v23 = int32(2)
	}
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550084, 0, 4)))
	v26 = F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_1(m, l0, l1, l2, v9+int32(168), int32(27550104), v9+int32(144), v23, v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v26
		if v26 != 0 {
			base.MemoryFill(m, v9, int32(0), int32(140))
			v35 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v9)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				if l4 != 0 {
					v39 = int32(8546686)
				} else {
					v39 = int32(8546721)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = v39
				v43 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v35, v9+int32(172))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					v56 = int32(m.ExcTag)
					v57 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZN2ib5errorD2Ev(m, v35)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
					} else {
						{
							m.ExcTag = uint32(v56)
							m.ExcVals[0] = uint64(v57)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = int32(8929417)
					v49 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v43, v9+int32(172))
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v56 = int32(m.ExcTag)
						v57 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN2ib5errorD2Ev(m, v35)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
						} else {
							{
								m.ExcTag = uint32(v56)
								m.ExcVals[0] = uint64(v57)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v53 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v49, v9+int32(140))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							v56 = int32(m.ExcTag)
							v57 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZN2ib5errorD2Ev(m, v35)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
							} else {
								{
									m.ExcTag = uint32(v56)
									m.ExcVals[0] = uint64(v57)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							F__ZN2ib5errorD2Ev(m, v35)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4)))
								v68 = base.B2i32(v65 == int32(0))
								m.G0 = v9 + int32(176)
								return v68
							}
						}
					}
				}
			}
		} else {
			v68 = int32(1)
			m.G0 = v9 + int32(176)
			return v68
		}
	}
}
func F__Z21make_default_log_namePPcPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	v5 = m.G0
	v7 = v5 - int32(528)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400528, 0, 4)))
	v13 = F_fn_format(m, v7, v10, int32(8953159), l1, int32(2))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		if l2 != 0 {
			v15 = F_my_once_strdup(m, v7)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				v23 = v15
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23
				m.G0 = v7 + int32(528)
				return
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			F_my_free(m, v17)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				v21 = F_my_strdup(m, v7, int32(16))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					v23 = v21
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23
					m.G0 = v7 + int32(528)
					return
				}
			}
		}
	}
}
func F__Z21page_cur_move_to_nextP10page_cur_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	v2 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9-int32(2))), 0, 2))))
	v13 = int32(8)
	v19 = (v12<<(uint(v13)%32) | int32(base.Ui32(v12)>>(uint(v13)%32))) & int32(65535)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v25 = (v2 - v23) & v9
	v26 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 42, 1))))
	if v26 < v2 {
		if v12 == int32(0) {
			v54 = v2
		} else {
			v36 = (v23 - int32(1)) & (v19 + v9)
			v37 = int32(112)
			if base.Ui32(v36) < base.Ui32(v37) {
				v54 = v2
			} else {
				v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(40))), 0, 2))))
				v44 = int32(8)
				if base.Ui32(v36) <= base.Ui32((v43<<(uint(v44)%32)|int32(base.Ui32(v43)>>(uint(v44)%32)))&int32(65535)) {
					v52 = v36 + v25
				} else {
					v52 = int32(0)
				}
				v54 = v52
			}
		}
	} else {
		v36 = v19
		v37 = int32(116)
		if base.Ui32(v36) < base.Ui32(v37) {
			v54 = v2
		} else {
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(40))), 0, 2))))
			v44 = int32(8)
			if base.Ui32(v36) <= base.Ui32((v43<<(uint(v44)%32)|int32(base.Ui32(v43)>>(uint(v44)%32)))&int32(65535)) {
				v52 = v36 + v25
			} else {
				v52 = int32(0)
			}
			v54 = v52
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v54
	return v54
}
func F__Z21thd_lock_wait_timeoutP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755724, 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755744, 0, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, l0, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__Z21trx_recover_for_mysqlP5xid_tj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 148, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 4))) = l0
	v13 = F__Z11current_trxv(m)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		v32 = l0
		v34 = int32(m.ExcTag)
		v35 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
		if v38 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v38
			if v38 == int32(0) {
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v43 == int32(0) {
				} else {
					v47 = F_malloc_usable_size(m, v38)
					mBase = m.M
					v50 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v47))
				}
			}
			F_dlfree(m, v38)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v34)
			m.ExcVals[0] = uint64(v35)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v19 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18673076), int32(0), 4)))))
		v25 = F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_(m, v7+int32(4), v19+int32(32), int32(12567), v7+int32(144))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			v32 = l0
			v34 = int32(m.ExcTag)
			v35 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			if v38 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v38
				if v38 == int32(0) {
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v43 == int32(0) {
					} else {
						v47 = F_malloc_usable_size(m, v38)
						mBase = m.M
						v50 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v47))
					}
				}
				F_dlfree(m, v38)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v34)
				m.ExcVals[0] = uint64(v35)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			v30 = F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_(m, int32(18672960), v13, int32(12566), v25)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				v32 = v25
				v34 = int32(m.ExcTag)
				v35 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				if v38 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v38
					if v38 == int32(0) {
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v43 == int32(0) {
						} else {
							v47 = F_malloc_usable_size(m, v38)
							mBase = m.M
							v50 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v47))
						}
					}
					F_dlfree(m, v38)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v34)
					m.ExcVals[0] = uint64(v35)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				if v55 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v55
					if v55 == int32(0) {
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v60 == int32(0) {
						} else {
							v64 = F_malloc_usable_size(m, v55)
							mBase = m.M
							v67 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v64))
						}
					}
					F_dlfree(m, v55)
					mBase = m.M
				} else {
				}
				v69 = int32(0)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
				if v70 == v69 {
					v113 = v69
					m.G0 = v7 + int32(160)
					if base.Ui32(l1) < base.Ui32(v113) {
						v119 = l1
					} else {
						v119 = v113
					}
					return v119
				} else {
					base.MemoryFill(m, v7+int32(4), int32(0), int32(140))
					v80 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v7+int32(4))
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						v92 = v69
						v94 = int32(m.ExcTag)
						v95 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZN2ib4infoD2Ev(m, v92)
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
						} else {
							{
								m.ExcTag = uint32(v94)
								m.ExcVals[0] = uint64(v95)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v84 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v80, v7+int32(152))
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							v92 = v80
							v94 = int32(m.ExcTag)
							v95 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZN2ib4infoD2Ev(m, v92)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
							} else {
								{
									m.ExcTag = uint32(v94)
									m.ExcVals[0] = uint64(v95)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8410420)
							v90 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v84, v7+int32(156))
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								v92 = v80
								v94 = int32(m.ExcTag)
								v95 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								F__ZN2ib4infoD2Ev(m, v92)
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
								} else {
									{
										m.ExcTag = uint32(v94)
										m.ExcVals[0] = uint64(v95)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								F__ZN2ib4infoD2Ev(m, v80)
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return int32(0)
								} else {
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
									if base.Ui32(l1) < base.Ui32(v103) {
										v113 = v103
										m.G0 = v7 + int32(160)
										if base.Ui32(l1) < base.Ui32(v113) {
											v119 = l1
										} else {
											v119 = v113
										}
										return v119
									} else {
										v106 = F__Z11current_trxv(m)
										mBase = m.M
										v107 = m.ExcPending
										if v107 != 0 {
											return int32(0)
										} else {
											v110 = F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_(m, int32(18672960), v106, int32(12568), int32(0))
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return int32(0)
											} else {
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
												v113 = v112
												m.G0 = v7 + int32(160)
												if base.Ui32(l1) < base.Ui32(v113) {
													v119 = l1
												} else {
													v119 = v113
												}
												return v119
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
