package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11ha_innobase15statistics_initEP12dict_table_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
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
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v15 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
	if base.B2i32(l2 == v4)&(v15&int32(1)) != 0 {
		v270 = v4
		m.G0 = v10 + int32(16)
		return v270
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
		if base.Ui32(int32(5)) <= base.Ui32(v20) {
			F__Z22dict_stats_empty_tableP12dict_table_t(m, l1)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v270 = v4
				m.G0 = v10 + int32(16)
				return v270
			}
		} else {
			if v15&int32(2) != 0 {
				v39 = int32(1)
			} else {
				v32 = int32(0)
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744924, 0, 1))))
				v39 = base.B2i32(v15&int32(4) == v32) & base.B2i32(v35 != v32)
			}
			if v39 == int32(0) {
				v263 = v4
				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
				v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
				mBase = m.M
				v268 = m.ExcPending
				if v268 != 0 {
					return int32(0)
				} else {
					v270 = v263
					m.G0 = v10 + int32(16)
					return v270
				}
			} else {
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
				if v43 != 0 {
					v263 = v4
					v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
					v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
					v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
					mBase = m.M
					v268 = m.ExcPending
					if v268 != 0 {
						return int32(0)
					} else {
						v270 = v263
						m.G0 = v10 + int32(16)
						return v270
					}
				} else {
					v44 = F__Z35dict_stats_persistent_storage_checkb(m)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						switch v44 + int32(1) {
						case 0:
							v263 = int32(47)
							v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
							v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
							v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
							mBase = m.M
							v268 = m.ExcPending
							if v268 != 0 {
								return int32(0)
							} else {
								v270 = v263
								m.G0 = v10 + int32(16)
								return v270
							}
						case 1:
							if l2 != 0 {
								v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
								v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4)))
								v213 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, v212, l1)
								mBase = m.M
								v214 = m.ExcPending
								if v214 != 0 {
									return int32(0)
								} else {
									v216 = v213
									if v216 == int32(0) {
										v270 = v216
										m.G0 = v10 + int32(16)
										return v270
									} else {
										if v216 == int32(54) {
											v270 = v216
											m.G0 = v10 + int32(16)
											return v270
										} else {
											if l2 == int32(0) {
												v263 = v216
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
												v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
												v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
												mBase = m.M
												v268 = m.ExcPending
												if v268 != 0 {
													return int32(0)
												} else {
													v270 = v263
													m.G0 = v10 + int32(16)
													return v270
												}
											} else {
												v225 = v216
												v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
												if v227 != 0 {
													v263 = v225
													v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
													v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
													v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
													mBase = m.M
													v268 = m.ExcPending
													if v268 != 0 {
														return int32(0)
													} else {
														v270 = v263
														m.G0 = v10 + int32(16)
														return v270
													}
												} else {
													v228 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
													v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
													if v231 != 0 {
														v263 = v225
														v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
														v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
														v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
														mBase = m.M
														v268 = m.ExcPending
														if v268 != 0 {
															return int32(0)
														} else {
															v270 = v263
															m.G0 = v10 + int32(16)
															return v270
														}
													} else {
														v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
														v233 = int32(47)
														v234 = F___strchrnul(m, v232, v233)
														mBase = m.M
														v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
														if v236 == v233 {
															v240 = v234
														} else {
															v240 = int32(0)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
														if l2 != 0 {
															v244 = int32(8556629)
														} else {
															v244 = int32(8592799)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
														if v240 != 0 {
															v249 = v240 + int32(1)
														} else {
															v249 = int32(0)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
														if v240 != 0 {
															v253 = v240 - v232
														} else {
															v253 = int32(0)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
														F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
														mBase = m.M
														v257 = m.ExcPending
														if v257 != 0 {
															return int32(0)
														} else {
															v263 = int32(47)
															v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
															v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
															v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
															mBase = m.M
															v268 = m.ExcPending
															if v268 != 0 {
																return int32(0)
															} else {
																v270 = v263
																m.G0 = v10 + int32(16)
																return v270
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v48 = m.G0
								v50 = v48 - int32(448)
								m.G0 = v50
								F__Z22dict_stats_empty_tableP12dict_table_t(m, l1)
								mBase = m.M
								v53 = m.ExcPending
								if v53 != 0 {
									return int32(0)
								} else {
									v54 = m.G1
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(372))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))) = int32(0)
									v60, v60__h = 0x0, 0x0
									v61 = int32(8)
									base.Simd_p_v128_store(m, v50, v61, v60, v60__h)
									v66 = F__ZN10dict_stats4openEP3THD(m, v50+v61, v57)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										return int32(0)
									} else {
										if v66 == int32(0) {
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
											F__Z12dict_fs2utf8PKcPcmS1_m(m, v70, v50+int32(240), v50+int32(32))
											mBase = m.M
											v76 = m.ExcPending
											if v76 != 0 {
												return int32(0)
											} else {
												v77 = F__Z16pars_info_createv(m)
												mBase = m.M
												v78 = m.ExcPending
												if v78 != 0 {
													return int32(0)
												} else {
													F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v77, int32(8637216), v50+int32(240))
													mBase = m.M
													v83 = m.ExcPending
													if v83 != 0 {
														return int32(0)
													} else {
														F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v77, int32(8637301), v50+int32(32))
														mBase = m.M
														v88 = m.ExcPending
														if v88 != 0 {
															return int32(0)
														} else {
															F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v77, int32(8540337), int32(12426), l1)
															mBase = m.M
															v92 = m.ExcPending
															if v92 != 0 {
																return int32(0)
															} else {
																v93 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 444, 1))) = uint8(v93)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 440, 4))) = l1
																F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v77, int32(8540314), int32(12427), v50+int32(440))
																mBase = m.M
																v101 = m.ExcPending
																if v101 != 0 {
																	return int32(0)
																} else {
																	v104 = int32(0)
																	v108 = base.AtomicRmwCmpxchg32(m, int32(18741824), v104, v104, int32(2147483647))
																	if v108 != 0 {
																		F__ZN10dict_sys_t9lock_waitEv(m)
																		mBase = m.M
																		v114 = m.ExcPending
																		if v114 != 0 {
																			return int32(0)
																		} else {
																			v116 = F__Z8pars_sqlP11pars_info_tPKc(m, v77, int32(8804891))
																			mBase = m.M
																			v117 = m.ExcPending
																			if v117 != 0 {
																				return int32(0)
																			} else {
																				v118 = int32(18741824)
																				for {
																					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
																					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
																					v130 = int32(1)
																					v134 = v129 & int32(2147483647)
																					if v134 != v130 {
																						v137 = v129 - v130
																					} else {
																						v137 = int32(0)
																					}
																					if v134 != int32(2147483647) {
																						v141 = v137
																					} else {
																						v141 = int32(0)
																					}
																					v143 = base.AtomicRmwCmpxchg32(m, v118, int32(0), v129, v141)
																					if v143 != v129 {
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				if v141 != 0 {
																				} else {
																					v145 = int32(0)
																					if base.B2i32(v128 == v145)&base.B2i32(v145 <= v129) != 0 {
																					} else {
																						F___wasilibc_futex_wake_wasix(m, v118, v134)
																						mBase = m.M
																					}
																				}
																				v154 = F__Z10trx_createv(m)
																				mBase = m.M
																				v155 = m.ExcPending
																				if v155 != 0 {
																					return int32(0)
																				} else {
																					v156 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1508, 4))) = v156
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 40, 4))) = v154
																					F__Z22trx_start_internal_lowP5trx_tb(m, v154, v156)
																					mBase = m.M
																					v161 = m.ExcPending
																					if v161 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 76, 4))) = int32(0)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 44, 4))) = int32(1)
																						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 56, 4)))
																						if v166 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 44, 4))) = int32(1)
																							v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 52, 4))) = v169
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 48, 4))) = v166
																						} else {
																						}
																						F__Z15que_run_threadsP9que_thr_t(m, v166)
																						mBase = m.M
																						v173 = m.ExcPending
																						if v173 != 0 {
																							return int32(0)
																						} else {
																							F__Z14que_graph_freeP10que_fork_t(m, v116)
																							mBase = m.M
																							v175 = m.ExcPending
																							if v175 != 0 {
																								return int32(0)
																							} else {
																								F__Z20trx_commit_for_mysqlP5trx_t(m, v154)
																								mBase = m.M
																								v177 = m.ExcPending
																								if v177 != 0 {
																									return int32(0)
																								} else {
																									v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 444, 1))))
																									if v179 == int32(1) {
																										v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1496, 4)))
																										v183 = v182
																									} else {
																										v183 = int32(47)
																									}
																									F__ZN5trx_t4freeEv(m, v154)
																									mBase = m.M
																									v185 = m.ExcPending
																									if v185 != 0 {
																										return int32(0)
																									} else {
																										F__ZN10dict_stats5closeEv(m, v50+int32(8))
																										mBase = m.M
																										v189 = m.ExcPending
																										if v189 != 0 {
																											return int32(0)
																										} else {
																											v191 = v183
																											m.G0 = v50 + int32(448)
																											if v191 != int32(47) {
																												v216 = v191
																												if v216 == int32(0) {
																													v270 = v216
																													m.G0 = v10 + int32(16)
																													return v270
																												} else {
																													if v216 == int32(54) {
																														v270 = v216
																														m.G0 = v10 + int32(16)
																														return v270
																													} else {
																														if l2 == int32(0) {
																															v263 = v216
																															v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																															v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																															v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																															mBase = m.M
																															v268 = m.ExcPending
																															if v268 != 0 {
																																return int32(0)
																															} else {
																																v270 = v263
																																m.G0 = v10 + int32(16)
																																return v270
																															}
																														} else {
																															v225 = v216
																															v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
																															if v227 != 0 {
																																v263 = v225
																																v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																mBase = m.M
																																v268 = m.ExcPending
																																if v268 != 0 {
																																	return int32(0)
																																} else {
																																	v270 = v263
																																	m.G0 = v10 + int32(16)
																																	return v270
																																}
																															} else {
																																v228 = int32(1)
																																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
																																v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
																																if v231 != 0 {
																																	v263 = v225
																																	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																	v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																	mBase = m.M
																																	v268 = m.ExcPending
																																	if v268 != 0 {
																																		return int32(0)
																																	} else {
																																		v270 = v263
																																		m.G0 = v10 + int32(16)
																																		return v270
																																	}
																																} else {
																																	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
																																	v233 = int32(47)
																																	v234 = F___strchrnul(m, v232, v233)
																																	mBase = m.M
																																	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
																																	if v236 == v233 {
																																		v240 = v234
																																	} else {
																																		v240 = int32(0)
																																	}
																																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
																																	if l2 != 0 {
																																		v244 = int32(8556629)
																																	} else {
																																		v244 = int32(8592799)
																																	}
																																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
																																	if v240 != 0 {
																																		v249 = v240 + int32(1)
																																	} else {
																																		v249 = int32(0)
																																	}
																																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
																																	if v240 != 0 {
																																		v253 = v240 - v232
																																	} else {
																																		v253 = int32(0)
																																	}
																																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
																																	F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
																																	mBase = m.M
																																	v257 = m.ExcPending
																																	if v257 != 0 {
																																		return int32(0)
																																	} else {
																																		v263 = int32(47)
																																		v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																		v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																		v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																		mBase = m.M
																																		v268 = m.ExcPending
																																		if v268 != 0 {
																																			return int32(0)
																																		} else {
																																			v270 = v263
																																			m.G0 = v10 + int32(16)
																																			return v270
																																		}
																																	}
																																}
																															}
																														}
																													}
																												}
																											} else {
																												v198 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
																												if v198&int32(8) != 0 {
																													v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																													v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4)))
																													v213 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, v212, l1)
																													mBase = m.M
																													v214 = m.ExcPending
																													if v214 != 0 {
																														return int32(0)
																													} else {
																														v216 = v213
																														if v216 == int32(0) {
																															v270 = v216
																															m.G0 = v10 + int32(16)
																															return v270
																														} else {
																															if v216 == int32(54) {
																																v270 = v216
																																m.G0 = v10 + int32(16)
																																return v270
																															} else {
																																if l2 == int32(0) {
																																	v263 = v216
																																	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																	v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																	mBase = m.M
																																	v268 = m.ExcPending
																																	if v268 != 0 {
																																		return int32(0)
																																	} else {
																																		v270 = v263
																																		m.G0 = v10 + int32(16)
																																		return v270
																																	}
																																} else {
																																	v225 = v216
																																	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
																																	if v227 != 0 {
																																		v263 = v225
																																		v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																		v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																		v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																		mBase = m.M
																																		v268 = m.ExcPending
																																		if v268 != 0 {
																																			return int32(0)
																																		} else {
																																			v270 = v263
																																			m.G0 = v10 + int32(16)
																																			return v270
																																		}
																																	} else {
																																		v228 = int32(1)
																																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
																																		v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
																																		if v231 != 0 {
																																			v263 = v225
																																			v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																			v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																			v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																			mBase = m.M
																																			v268 = m.ExcPending
																																			if v268 != 0 {
																																				return int32(0)
																																			} else {
																																				v270 = v263
																																				m.G0 = v10 + int32(16)
																																				return v270
																																			}
																																		} else {
																																			v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
																																			v233 = int32(47)
																																			v234 = F___strchrnul(m, v232, v233)
																																			mBase = m.M
																																			v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
																																			if v236 == v233 {
																																				v240 = v234
																																			} else {
																																				v240 = int32(0)
																																			}
																																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
																																			if l2 != 0 {
																																				v244 = int32(8556629)
																																			} else {
																																				v244 = int32(8592799)
																																			}
																																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
																																			if v240 != 0 {
																																				v249 = v240 + int32(1)
																																			} else {
																																				v249 = int32(0)
																																			}
																																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
																																			if v240 != 0 {
																																				v253 = v240 - v232
																																			} else {
																																				v253 = int32(0)
																																			}
																																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
																																			F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
																																			mBase = m.M
																																			v257 = m.ExcPending
																																			if v257 != 0 {
																																				return int32(0)
																																			} else {
																																				v263 = int32(47)
																																				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																				v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																				v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																				mBase = m.M
																																				v268 = m.ExcPending
																																				if v268 != 0 {
																																					return int32(0)
																																				} else {
																																					v270 = v263
																																					m.G0 = v10 + int32(16)
																																					return v270
																																				}
																																			}
																																		}
																																	}
																																}
																															}
																														}
																													}
																												} else {
																													v201 = int32(47)
																													if v198&int32(16) != 0 {
																														v263 = v201
																														v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																														v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																														v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																														mBase = m.M
																														v268 = m.ExcPending
																														if v268 != 0 {
																															return int32(0)
																														} else {
																															v270 = v263
																															m.G0 = v10 + int32(16)
																															return v270
																														}
																													} else {
																														v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744932, 0, 1))))
																														if v205 == int32(0) {
																															v263 = v201
																															v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																															v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																															v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																															mBase = m.M
																															v268 = m.ExcPending
																															if v268 != 0 {
																																return int32(0)
																															} else {
																																v270 = v263
																																m.G0 = v10 + int32(16)
																																return v270
																															}
																														} else {
																															v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																															v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4)))
																															v213 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, v212, l1)
																															mBase = m.M
																															v214 = m.ExcPending
																															if v214 != 0 {
																																return int32(0)
																															} else {
																																v216 = v213
																																if v216 == int32(0) {
																																	v270 = v216
																																	m.G0 = v10 + int32(16)
																																	return v270
																																} else {
																																	if v216 == int32(54) {
																																		v270 = v216
																																		m.G0 = v10 + int32(16)
																																		return v270
																																	} else {
																																		if l2 == int32(0) {
																																			v263 = v216
																																			v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																			v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																			v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																			mBase = m.M
																																			v268 = m.ExcPending
																																			if v268 != 0 {
																																				return int32(0)
																																			} else {
																																				v270 = v263
																																				m.G0 = v10 + int32(16)
																																				return v270
																																			}
																																		} else {
																																			v225 = v216
																																			v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
																																			if v227 != 0 {
																																				v263 = v225
																																				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																				v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																				v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																				mBase = m.M
																																				v268 = m.ExcPending
																																				if v268 != 0 {
																																					return int32(0)
																																				} else {
																																					v270 = v263
																																					m.G0 = v10 + int32(16)
																																					return v270
																																				}
																																			} else {
																																				v228 = int32(1)
																																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
																																				v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
																																				if v231 != 0 {
																																					v263 = v225
																																					v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																					v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																					v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																					mBase = m.M
																																					v268 = m.ExcPending
																																					if v268 != 0 {
																																						return int32(0)
																																					} else {
																																						v270 = v263
																																						m.G0 = v10 + int32(16)
																																						return v270
																																					}
																																				} else {
																																					v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
																																					v233 = int32(47)
																																					v234 = F___strchrnul(m, v232, v233)
																																					mBase = m.M
																																					v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
																																					if v236 == v233 {
																																						v240 = v234
																																					} else {
																																						v240 = int32(0)
																																					}
																																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
																																					if l2 != 0 {
																																						v244 = int32(8556629)
																																					} else {
																																						v244 = int32(8592799)
																																					}
																																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
																																					if v240 != 0 {
																																						v249 = v240 + int32(1)
																																					} else {
																																						v249 = int32(0)
																																					}
																																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
																																					if v240 != 0 {
																																						v253 = v240 - v232
																																					} else {
																																						v253 = int32(0)
																																					}
																																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
																																					F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
																																					mBase = m.M
																																					v257 = m.ExcPending
																																					if v257 != 0 {
																																						return int32(0)
																																					} else {
																																						v263 = int32(47)
																																						v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																						v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																						v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																						mBase = m.M
																																						v268 = m.ExcPending
																																						if v268 != 0 {
																																							return int32(0)
																																						} else {
																																							v270 = v263
																																							m.G0 = v10 + int32(16)
																																							return v270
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
																	} else {
																		v116 = F__Z8pars_sqlP11pars_info_tPKc(m, v77, int32(8804891))
																		mBase = m.M
																		v117 = m.ExcPending
																		if v117 != 0 {
																			return int32(0)
																		} else {
																			v118 = int32(18741824)
																			for {
																				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
																				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
																				v130 = int32(1)
																				v134 = v129 & int32(2147483647)
																				if v134 != v130 {
																					v137 = v129 - v130
																				} else {
																					v137 = int32(0)
																				}
																				if v134 != int32(2147483647) {
																					v141 = v137
																				} else {
																					v141 = int32(0)
																				}
																				v143 = base.AtomicRmwCmpxchg32(m, v118, int32(0), v129, v141)
																				if v143 != v129 {
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			if v141 != 0 {
																			} else {
																				v145 = int32(0)
																				if base.B2i32(v128 == v145)&base.B2i32(v145 <= v129) != 0 {
																				} else {
																					F___wasilibc_futex_wake_wasix(m, v118, v134)
																					mBase = m.M
																				}
																			}
																			v154 = F__Z10trx_createv(m)
																			mBase = m.M
																			v155 = m.ExcPending
																			if v155 != 0 {
																				return int32(0)
																			} else {
																				v156 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1508, 4))) = v156
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 40, 4))) = v154
																				F__Z22trx_start_internal_lowP5trx_tb(m, v154, v156)
																				mBase = m.M
																				v161 = m.ExcPending
																				if v161 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 76, 4))) = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 44, 4))) = int32(1)
																					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 56, 4)))
																					if v166 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 44, 4))) = int32(1)
																						v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 52, 4))) = v169
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 48, 4))) = v166
																					} else {
																					}
																					F__Z15que_run_threadsP9que_thr_t(m, v166)
																					mBase = m.M
																					v173 = m.ExcPending
																					if v173 != 0 {
																						return int32(0)
																					} else {
																						F__Z14que_graph_freeP10que_fork_t(m, v116)
																						mBase = m.M
																						v175 = m.ExcPending
																						if v175 != 0 {
																							return int32(0)
																						} else {
																							F__Z20trx_commit_for_mysqlP5trx_t(m, v154)
																							mBase = m.M
																							v177 = m.ExcPending
																							if v177 != 0 {
																								return int32(0)
																							} else {
																								v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 444, 1))))
																								if v179 == int32(1) {
																									v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1496, 4)))
																									v183 = v182
																								} else {
																									v183 = int32(47)
																								}
																								F__ZN5trx_t4freeEv(m, v154)
																								mBase = m.M
																								v185 = m.ExcPending
																								if v185 != 0 {
																									return int32(0)
																								} else {
																									F__ZN10dict_stats5closeEv(m, v50+int32(8))
																									mBase = m.M
																									v189 = m.ExcPending
																									if v189 != 0 {
																										return int32(0)
																									} else {
																										v191 = v183
																										m.G0 = v50 + int32(448)
																										if v191 != int32(47) {
																											v216 = v191
																											if v216 == int32(0) {
																												v270 = v216
																												m.G0 = v10 + int32(16)
																												return v270
																											} else {
																												if v216 == int32(54) {
																													v270 = v216
																													m.G0 = v10 + int32(16)
																													return v270
																												} else {
																													if l2 == int32(0) {
																														v263 = v216
																														v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																														v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																														v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																														mBase = m.M
																														v268 = m.ExcPending
																														if v268 != 0 {
																															return int32(0)
																														} else {
																															v270 = v263
																															m.G0 = v10 + int32(16)
																															return v270
																														}
																													} else {
																														v225 = v216
																														v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
																														if v227 != 0 {
																															v263 = v225
																															v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																															v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																															v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																															mBase = m.M
																															v268 = m.ExcPending
																															if v268 != 0 {
																																return int32(0)
																															} else {
																																v270 = v263
																																m.G0 = v10 + int32(16)
																																return v270
																															}
																														} else {
																															v228 = int32(1)
																															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
																															v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
																															if v231 != 0 {
																																v263 = v225
																																v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																mBase = m.M
																																v268 = m.ExcPending
																																if v268 != 0 {
																																	return int32(0)
																																} else {
																																	v270 = v263
																																	m.G0 = v10 + int32(16)
																																	return v270
																																}
																															} else {
																																v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
																																v233 = int32(47)
																																v234 = F___strchrnul(m, v232, v233)
																																mBase = m.M
																																v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
																																if v236 == v233 {
																																	v240 = v234
																																} else {
																																	v240 = int32(0)
																																}
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
																																if l2 != 0 {
																																	v244 = int32(8556629)
																																} else {
																																	v244 = int32(8592799)
																																}
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
																																if v240 != 0 {
																																	v249 = v240 + int32(1)
																																} else {
																																	v249 = int32(0)
																																}
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
																																if v240 != 0 {
																																	v253 = v240 - v232
																																} else {
																																	v253 = int32(0)
																																}
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
																																F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
																																mBase = m.M
																																v257 = m.ExcPending
																																if v257 != 0 {
																																	return int32(0)
																																} else {
																																	v263 = int32(47)
																																	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																	v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																	mBase = m.M
																																	v268 = m.ExcPending
																																	if v268 != 0 {
																																		return int32(0)
																																	} else {
																																		v270 = v263
																																		m.G0 = v10 + int32(16)
																																		return v270
																																	}
																																}
																															}
																														}
																													}
																												}
																											}
																										} else {
																											v198 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
																											if v198&int32(8) != 0 {
																												v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																												v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4)))
																												v213 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, v212, l1)
																												mBase = m.M
																												v214 = m.ExcPending
																												if v214 != 0 {
																													return int32(0)
																												} else {
																													v216 = v213
																													if v216 == int32(0) {
																														v270 = v216
																														m.G0 = v10 + int32(16)
																														return v270
																													} else {
																														if v216 == int32(54) {
																															v270 = v216
																															m.G0 = v10 + int32(16)
																															return v270
																														} else {
																															if l2 == int32(0) {
																																v263 = v216
																																v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																mBase = m.M
																																v268 = m.ExcPending
																																if v268 != 0 {
																																	return int32(0)
																																} else {
																																	v270 = v263
																																	m.G0 = v10 + int32(16)
																																	return v270
																																}
																															} else {
																																v225 = v216
																																v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
																																if v227 != 0 {
																																	v263 = v225
																																	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																	v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																	mBase = m.M
																																	v268 = m.ExcPending
																																	if v268 != 0 {
																																		return int32(0)
																																	} else {
																																		v270 = v263
																																		m.G0 = v10 + int32(16)
																																		return v270
																																	}
																																} else {
																																	v228 = int32(1)
																																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
																																	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
																																	if v231 != 0 {
																																		v263 = v225
																																		v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																		v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																		v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																		mBase = m.M
																																		v268 = m.ExcPending
																																		if v268 != 0 {
																																			return int32(0)
																																		} else {
																																			v270 = v263
																																			m.G0 = v10 + int32(16)
																																			return v270
																																		}
																																	} else {
																																		v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
																																		v233 = int32(47)
																																		v234 = F___strchrnul(m, v232, v233)
																																		mBase = m.M
																																		v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
																																		if v236 == v233 {
																																			v240 = v234
																																		} else {
																																			v240 = int32(0)
																																		}
																																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
																																		if l2 != 0 {
																																			v244 = int32(8556629)
																																		} else {
																																			v244 = int32(8592799)
																																		}
																																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
																																		if v240 != 0 {
																																			v249 = v240 + int32(1)
																																		} else {
																																			v249 = int32(0)
																																		}
																																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
																																		if v240 != 0 {
																																			v253 = v240 - v232
																																		} else {
																																			v253 = int32(0)
																																		}
																																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
																																		F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
																																		mBase = m.M
																																		v257 = m.ExcPending
																																		if v257 != 0 {
																																			return int32(0)
																																		} else {
																																			v263 = int32(47)
																																			v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																			v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																			v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																			mBase = m.M
																																			v268 = m.ExcPending
																																			if v268 != 0 {
																																				return int32(0)
																																			} else {
																																				v270 = v263
																																				m.G0 = v10 + int32(16)
																																				return v270
																																			}
																																		}
																																	}
																																}
																															}
																														}
																													}
																												}
																											} else {
																												v201 = int32(47)
																												if v198&int32(16) != 0 {
																													v263 = v201
																													v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																													v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																													v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																													mBase = m.M
																													v268 = m.ExcPending
																													if v268 != 0 {
																														return int32(0)
																													} else {
																														v270 = v263
																														m.G0 = v10 + int32(16)
																														return v270
																													}
																												} else {
																													v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744932, 0, 1))))
																													if v205 == int32(0) {
																														v263 = v201
																														v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																														v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																														v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																														mBase = m.M
																														v268 = m.ExcPending
																														if v268 != 0 {
																															return int32(0)
																														} else {
																															v270 = v263
																															m.G0 = v10 + int32(16)
																															return v270
																														}
																													} else {
																														v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																														v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4)))
																														v213 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, v212, l1)
																														mBase = m.M
																														v214 = m.ExcPending
																														if v214 != 0 {
																															return int32(0)
																														} else {
																															v216 = v213
																															if v216 == int32(0) {
																																v270 = v216
																																m.G0 = v10 + int32(16)
																																return v270
																															} else {
																																if v216 == int32(54) {
																																	v270 = v216
																																	m.G0 = v10 + int32(16)
																																	return v270
																																} else {
																																	if l2 == int32(0) {
																																		v263 = v216
																																		v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																		v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																		v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																		mBase = m.M
																																		v268 = m.ExcPending
																																		if v268 != 0 {
																																			return int32(0)
																																		} else {
																																			v270 = v263
																																			m.G0 = v10 + int32(16)
																																			return v270
																																		}
																																	} else {
																																		v225 = v216
																																		v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
																																		if v227 != 0 {
																																			v263 = v225
																																			v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																			v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																			v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																			mBase = m.M
																																			v268 = m.ExcPending
																																			if v268 != 0 {
																																				return int32(0)
																																			} else {
																																				v270 = v263
																																				m.G0 = v10 + int32(16)
																																				return v270
																																			}
																																		} else {
																																			v228 = int32(1)
																																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
																																			v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
																																			if v231 != 0 {
																																				v263 = v225
																																				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																				v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																				v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																				mBase = m.M
																																				v268 = m.ExcPending
																																				if v268 != 0 {
																																					return int32(0)
																																				} else {
																																					v270 = v263
																																					m.G0 = v10 + int32(16)
																																					return v270
																																				}
																																			} else {
																																				v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
																																				v233 = int32(47)
																																				v234 = F___strchrnul(m, v232, v233)
																																				mBase = m.M
																																				v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
																																				if v236 == v233 {
																																					v240 = v234
																																				} else {
																																					v240 = int32(0)
																																				}
																																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
																																				if l2 != 0 {
																																					v244 = int32(8556629)
																																				} else {
																																					v244 = int32(8592799)
																																				}
																																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
																																				if v240 != 0 {
																																					v249 = v240 + int32(1)
																																				} else {
																																					v249 = int32(0)
																																				}
																																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
																																				if v240 != 0 {
																																					v253 = v240 - v232
																																				} else {
																																					v253 = int32(0)
																																				}
																																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
																																				F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
																																				mBase = m.M
																																				v257 = m.ExcPending
																																				if v257 != 0 {
																																					return int32(0)
																																				} else {
																																					v263 = int32(47)
																																					v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																																					v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																																					v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																																					mBase = m.M
																																					v268 = m.ExcPending
																																					if v268 != 0 {
																																						return int32(0)
																																					} else {
																																						v270 = v263
																																						m.G0 = v10 + int32(16)
																																						return v270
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
																}
															}
														}
													}
												}
											}
										} else {
											v191 = int32(47)
											m.G0 = v50 + int32(448)
											if v191 != int32(47) {
												v216 = v191
												if v216 == int32(0) {
													v270 = v216
													m.G0 = v10 + int32(16)
													return v270
												} else {
													if v216 == int32(54) {
														v270 = v216
														m.G0 = v10 + int32(16)
														return v270
													} else {
														if l2 == int32(0) {
															v263 = v216
															v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
															v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
															v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
															mBase = m.M
															v268 = m.ExcPending
															if v268 != 0 {
																return int32(0)
															} else {
																v270 = v263
																m.G0 = v10 + int32(16)
																return v270
															}
														} else {
															v225 = v216
															v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
															if v227 != 0 {
																v263 = v225
																v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																mBase = m.M
																v268 = m.ExcPending
																if v268 != 0 {
																	return int32(0)
																} else {
																	v270 = v263
																	m.G0 = v10 + int32(16)
																	return v270
																}
															} else {
																v228 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
																v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
																if v231 != 0 {
																	v263 = v225
																	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																	v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																	mBase = m.M
																	v268 = m.ExcPending
																	if v268 != 0 {
																		return int32(0)
																	} else {
																		v270 = v263
																		m.G0 = v10 + int32(16)
																		return v270
																	}
																} else {
																	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
																	v233 = int32(47)
																	v234 = F___strchrnul(m, v232, v233)
																	mBase = m.M
																	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
																	if v236 == v233 {
																		v240 = v234
																	} else {
																		v240 = int32(0)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
																	if l2 != 0 {
																		v244 = int32(8556629)
																	} else {
																		v244 = int32(8592799)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
																	if v240 != 0 {
																		v249 = v240 + int32(1)
																	} else {
																		v249 = int32(0)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
																	if v240 != 0 {
																		v253 = v240 - v232
																	} else {
																		v253 = int32(0)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
																	F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
																	mBase = m.M
																	v257 = m.ExcPending
																	if v257 != 0 {
																		return int32(0)
																	} else {
																		v263 = int32(47)
																		v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																		v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																		v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																		mBase = m.M
																		v268 = m.ExcPending
																		if v268 != 0 {
																			return int32(0)
																		} else {
																			v270 = v263
																			m.G0 = v10 + int32(16)
																			return v270
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v198 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
												if v198&int32(8) != 0 {
													v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
													v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4)))
													v213 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, v212, l1)
													mBase = m.M
													v214 = m.ExcPending
													if v214 != 0 {
														return int32(0)
													} else {
														v216 = v213
														if v216 == int32(0) {
															v270 = v216
															m.G0 = v10 + int32(16)
															return v270
														} else {
															if v216 == int32(54) {
																v270 = v216
																m.G0 = v10 + int32(16)
																return v270
															} else {
																if l2 == int32(0) {
																	v263 = v216
																	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																	v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																	mBase = m.M
																	v268 = m.ExcPending
																	if v268 != 0 {
																		return int32(0)
																	} else {
																		v270 = v263
																		m.G0 = v10 + int32(16)
																		return v270
																	}
																} else {
																	v225 = v216
																	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
																	if v227 != 0 {
																		v263 = v225
																		v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																		v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																		v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																		mBase = m.M
																		v268 = m.ExcPending
																		if v268 != 0 {
																			return int32(0)
																		} else {
																			v270 = v263
																			m.G0 = v10 + int32(16)
																			return v270
																		}
																	} else {
																		v228 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
																		v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
																		if v231 != 0 {
																			v263 = v225
																			v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																			v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																			v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																			mBase = m.M
																			v268 = m.ExcPending
																			if v268 != 0 {
																				return int32(0)
																			} else {
																				v270 = v263
																				m.G0 = v10 + int32(16)
																				return v270
																			}
																		} else {
																			v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
																			v233 = int32(47)
																			v234 = F___strchrnul(m, v232, v233)
																			mBase = m.M
																			v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
																			if v236 == v233 {
																				v240 = v234
																			} else {
																				v240 = int32(0)
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
																			if l2 != 0 {
																				v244 = int32(8556629)
																			} else {
																				v244 = int32(8592799)
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
																			if v240 != 0 {
																				v249 = v240 + int32(1)
																			} else {
																				v249 = int32(0)
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
																			if v240 != 0 {
																				v253 = v240 - v232
																			} else {
																				v253 = int32(0)
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
																			F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
																			mBase = m.M
																			v257 = m.ExcPending
																			if v257 != 0 {
																				return int32(0)
																			} else {
																				v263 = int32(47)
																				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																				v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																				v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																				mBase = m.M
																				v268 = m.ExcPending
																				if v268 != 0 {
																					return int32(0)
																				} else {
																					v270 = v263
																					m.G0 = v10 + int32(16)
																					return v270
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v201 = int32(47)
													if v198&int32(16) != 0 {
														v263 = v201
														v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
														v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
														v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
														mBase = m.M
														v268 = m.ExcPending
														if v268 != 0 {
															return int32(0)
														} else {
															v270 = v263
															m.G0 = v10 + int32(16)
															return v270
														}
													} else {
														v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744932, 0, 1))))
														if v205 == int32(0) {
															v263 = v201
															v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
															v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
															v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
															mBase = m.M
															v268 = m.ExcPending
															if v268 != 0 {
																return int32(0)
															} else {
																v270 = v263
																m.G0 = v10 + int32(16)
																return v270
															}
														} else {
															v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
															v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 12, 4)))
															v213 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, v212, l1)
															mBase = m.M
															v214 = m.ExcPending
															if v214 != 0 {
																return int32(0)
															} else {
																v216 = v213
																if v216 == int32(0) {
																	v270 = v216
																	m.G0 = v10 + int32(16)
																	return v270
																} else {
																	if v216 == int32(54) {
																		v270 = v216
																		m.G0 = v10 + int32(16)
																		return v270
																	} else {
																		if l2 == int32(0) {
																			v263 = v216
																			v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																			v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																			v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																			mBase = m.M
																			v268 = m.ExcPending
																			if v268 != 0 {
																				return int32(0)
																			} else {
																				v270 = v263
																				m.G0 = v10 + int32(16)
																				return v270
																			}
																		} else {
																			v225 = v216
																			v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
																			if v227 != 0 {
																				v263 = v225
																				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																				v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																				v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																				mBase = m.M
																				v268 = m.ExcPending
																				if v268 != 0 {
																					return int32(0)
																				} else {
																					v270 = v263
																					m.G0 = v10 + int32(16)
																					return v270
																				}
																			} else {
																				v228 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
																				v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
																				if v231 != 0 {
																					v263 = v225
																					v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																					v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																					v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																					mBase = m.M
																					v268 = m.ExcPending
																					if v268 != 0 {
																						return int32(0)
																					} else {
																						v270 = v263
																						m.G0 = v10 + int32(16)
																						return v270
																					}
																				} else {
																					v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
																					v233 = int32(47)
																					v234 = F___strchrnul(m, v232, v233)
																					mBase = m.M
																					v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
																					if v236 == v233 {
																						v240 = v234
																					} else {
																						v240 = int32(0)
																					}
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
																					if l2 != 0 {
																						v244 = int32(8556629)
																					} else {
																						v244 = int32(8592799)
																					}
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
																					if v240 != 0 {
																						v249 = v240 + int32(1)
																					} else {
																						v249 = int32(0)
																					}
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
																					if v240 != 0 {
																						v253 = v240 - v232
																					} else {
																						v253 = int32(0)
																					}
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
																					F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
																					mBase = m.M
																					v257 = m.ExcPending
																					if v257 != 0 {
																						return int32(0)
																					} else {
																						v263 = int32(47)
																						v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
																						v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
																						v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
																						mBase = m.M
																						v268 = m.ExcPending
																						if v268 != 0 {
																							return int32(0)
																						} else {
																							v270 = v263
																							m.G0 = v10 + int32(16)
																							return v270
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
						case 2:
							v225 = v4
							v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))))
							if v227 != 0 {
								v263 = v225
								v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
								v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
								v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
								mBase = m.M
								v268 = m.ExcPending
								if v268 != 0 {
									return int32(0)
								} else {
									v270 = v263
									m.G0 = v10 + int32(16)
									return v270
								}
							} else {
								v228 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 1))) = uint8(v228)
								v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
								if v231 != 0 {
									v263 = v225
									v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
									v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
									v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
									mBase = m.M
									v268 = m.ExcPending
									if v268 != 0 {
										return int32(0)
									} else {
										v270 = v263
										m.G0 = v10 + int32(16)
										return v270
									}
								} else {
									v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
									v233 = int32(47)
									v234 = F___strchrnul(m, v232, v233)
									mBase = m.M
									v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
									if v236 == v233 {
										v240 = v234
									} else {
										v240 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v232
									if l2 != 0 {
										v244 = int32(8556629)
									} else {
										v244 = int32(8592799)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v244
									if v240 != 0 {
										v249 = v240 + int32(1)
									} else {
										v249 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v249
									if v240 != 0 {
										v253 = v240 - v232
									} else {
										v253 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v253
									F__Z17sql_print_warningPKcz(m, int32(8854534), v10)
									mBase = m.M
									v257 = m.ExcPending
									if v257 != 0 {
										return int32(0)
									} else {
										v263 = int32(47)
										v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
										v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
										v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
										mBase = m.M
										v268 = m.ExcPending
										if v268 != 0 {
											return int32(0)
										} else {
											v270 = v263
											m.G0 = v10 + int32(16)
											return v270
										}
									}
								}
							}
						default:
							v263 = v4
							v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
							v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
							v267 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, v266, l1)
							mBase = m.M
							v268 = m.ExcPending
							if v268 != 0 {
								return int32(0)
							} else {
								v270 = v263
								m.G0 = v10 + int32(16)
								return v270
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN11ha_innobase19inplace_alter_tableEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int64
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213, v213__h uint64
	_, _ = v213, v213__h
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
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
	var v342 int32
	_ = v342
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
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v396 int64
	_ = v396
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v435 int64
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v473 int64
	_ = v473
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v506 int64
	_ = v506
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v523 int64
	_ = v523
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v535 int64
	_ = v535
	var v537 int32
	_ = v537
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v620 int32
	_ = v620
	var v623, v623__h uint64
	_, _ = v623, v623__h
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v650 int64
	_ = v650
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v707 int32
	_ = v707
	v4 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(80)
	m.G0 = v17
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	if v19&int64(14678108716139648) == int64(0) {
		v707 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(80)
	return v707
L2:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v24&int32(16) != 0 {
		v707 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v19&int64(-8884003719849449761) != int64(128) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 68, 4)))
	if v49 != 0 {
		v707 = v4
		goto L1
	} else {
		goto L10
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 105, 2))))
	if v32&int32(2176) != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 176, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v36 != v38 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	if v40 != v41 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 8)))
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 8)))
	if v43 == v44 {
		v707 = v4
		goto L1
	} else {
		goto L9
	}
L9:
	;
	goto L4
L10:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 152, 4)))
	if v50 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v50 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L13
L13:
	;
	v65 = F__ZnwmRKSt9nothrow_t(m, int32(1), int32(16489012))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	goto L13
L15:
	;
	F_dlfree(m, v50)
	mBase = m.M
	goto L14
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v54 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v58 = F_malloc_usable_size(m, v50)
	mBase = m.M
	v61 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v58))
	goto L15
L18:
	;
	return int32(0)
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 152, 4))) = v65
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 38, 1))))
	if v72&int32(128) != 0 {
		v707 = v4
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	if v75 == v76 {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 4)))
	if v330 != v331 {
		v337 = l1
		goto L108
	} else {
		goto L109
	}
L22:
	;
	if v196 != 0 {
		goto L84
	} else {
		goto L85
	}
L23:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 128, 4)))
	if v201 == int32(0) {
		v325 = v4
		v327 = v4
		v329 = v4
		goto L21
	} else {
		goto L59
	}
L24:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 38, 1))))
	if v78&int32(2) == int32(0) {
		goto L23
	} else {
		goto L27
	}
L25:
	;
	v166 = int32(1)
	goto L26
L26:
	;
	if v166 == int32(0) {
		goto L23
	} else {
		goto L46
	}
L27:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(116))), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if v91 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v166 = v164
	goto L26
L29:
	;
	v164 = int32(0)
	goto L28
L30:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 64, 4)))
	if v95 == int32(18586424) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
	v102 = int32(base.Ui32(v98)>>(uint(int32(10))%32)) & int32(1023)
	if v102 == int32(0) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 52, 4)))
	v108 = v85
	goto L33
L33:
	;
	v119 = v95
	goto L35
L34:
	;
	goto L29
L35:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16, 8)))
	v127 = v102
	v128 = v105 + int32(4)
	goto L38
L36:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	if v144 != 0 {
		v108 = v108 + int32(4)
		goto L33
	} else {
		goto L45
	}
L37:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v141 != int32(18586424) {
		v119 = v141
		goto L35
	} else {
		goto L44
	}
L38:
	;
	v134 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1, 2))))
	if base.Ui64(v125) <= base.Ui64(v134) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v164 = int32(1)
	goto L28
L40:
	;
	v139 = v127 - int32(1)
	if v139 != 0 {
		v127 = v139
		v128 = v128 + int32(20)
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	goto L37
L44:
	;
	goto L36
L45:
	;
	goto L34
L46:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 44, 4)))
	if v169&int32(1072693248) == int32(0) {
		goto L23
	} else {
		goto L47
	}
L47:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 392, 4)))
	v177 = F__ZnwmRKSt9nothrow_t(m, int32(56), int32(16489012))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L18
	} else {
		goto L48
	}
L48:
	;
	if v177 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 32, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 24, 8))) = int64(0)
	v183, v183__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v177, int32(8), v183, v183__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 48, 8))) = int64(-1)
	goto L51
L50:
	;
	goto L51
L51:
	;
	goto L52
L52:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	v190 = v188 + int32(280)
	v192 = int32(0)
	v196 = base.AtomicRmwCmpxchg32(m, v190, v192, v192, int32(2147483647))
	goto L56
L55:
	;
	goto L22
L56:
	;
	goto L58
L58:
	;
	goto L55
L59:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 140, 4)))
	if v204 != 0 {
		v325 = v4
		v327 = v4
		v329 = v4
		goto L21
	} else {
		goto L60
	}
L60:
	;
	v207 = F__ZnwmRKSt9nothrow_t(m, int32(56), int32(16489012))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L18
	} else {
		goto L61
	}
L61:
	;
	if v207 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 32, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 24, 8))) = int64(0)
	v213, v213__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v207, int32(8), v213, v213__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 48, 8))) = int64(-1)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 52, 4)))
	v220 = F__ZL14mem_heap_allocP16mem_block_info_tm(m, v218, int32(12))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L18
	} else {
		goto L65
	}
L65:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = v222
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4))) = v224
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4))) = v226
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	F__ZN12dict_table_t16stats_mutex_lockEv(m, v228)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L18
	} else {
		goto L66
	}
L66:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	F__Z22innobase_build_v_templPK5TABLEPK12dict_table_tP17dict_vcol_templ_tPK16dict_add_v_col_t(m, l1, v231, v207, v220)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L18
	} else {
		goto L67
	}
L67:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 392, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 392, 4))) = v207
	goto L68
L68:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	v239 = v237 + int32(280)
	goto L72
L71:
	;
	v325 = v207
	v327 = v220
	v329 = v235
	goto L21
L72:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v251 = int32(1)
	v255 = v250 & int32(2147483647)
	if v255 != v251 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	if v262 != 0 {
		goto L81
	} else {
		goto L82
	}
L74:
	;
	v258 = v250 - v251
	goto L76
L75:
	;
	v258 = int32(0)
	goto L76
L76:
	;
	if v255 != int32(2147483647) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v262 = v258
	goto L79
L78:
	;
	v262 = int32(0)
	goto L79
L79:
	;
	v264 = base.AtomicRmwCmpxchg32(m, v239, int32(0), v250, v262)
	if v264 != v250 {
		goto L72
	} else {
		goto L80
	}
L80:
	;
	goto L73
L81:
	;
	goto L71
L82:
	;
	v266 = int32(0)
	if base.B2i32(v249 == v266)&base.B2i32(v266 <= v250) != 0 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	F___wasilibc_futex_wake_wasix(m, v239, v255)
	mBase = m.M
	goto L81
L84:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v190)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L18
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v277 = int32(0)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	F__Z22innobase_build_v_templPK5TABLEPK12dict_table_tP17dict_vcol_templ_tPK16dict_add_v_col_t(m, l1, v278, v177, v277)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L18
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 392, 4))) = v177
	goto L89
L89:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	v286 = v284 + int32(280)
	goto L93
L90:
	;
	if v76 == v75 {
		goto L105
	} else {
		goto L106
	}
L92:
	;
	goto L90
L93:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	v298 = int32(1)
	v302 = v297 & int32(2147483647)
	if v302 != v298 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v309 != 0 {
		goto L102
	} else {
		goto L103
	}
L95:
	;
	v305 = v297 - v298
	goto L97
L96:
	;
	v305 = int32(0)
	goto L97
L97:
	;
	if v302 != int32(2147483647) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v309 = v305
	goto L100
L99:
	;
	v309 = int32(0)
	goto L100
L100:
	;
	v311 = base.AtomicRmwCmpxchg32(m, v286, int32(0), v297, v309)
	if v311 != v297 {
		goto L93
	} else {
		goto L101
	}
L101:
	;
	goto L94
L102:
	;
	goto L92
L103:
	;
	v313 = int32(0)
	if base.B2i32(v296 == v313)&base.B2i32(v313 <= v297) != 0 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	F___wasilibc_futex_wake_wasix(m, v286, v302)
	mBase = m.M
	goto L102
L105:
	;
	v324 = v174
	goto L107
L106:
	;
	v324 = int32(0)
	goto L107
L107:
	;
	v325 = v177
	v327 = v277
	v329 = v324
	goto L21
L108:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 12, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 4, 4)))
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 1))))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 84, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 72, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 80, 4)))
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 124, 1))))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 152, 4)))
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 200, 1))))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 216, 4)))
	if v356 != 0 {
		goto L112
	} else {
		goto L113
	}
L109:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 140, 4)))
	if v333 == int32(0) {
		v337 = l1
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v337 = v336
	goto L108
L111:
	;
	v376 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27619032), int32(0), 4))), uint32(v376))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619040, 0, 4))) = v376
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4))) = v376
	if v325 != 0 {
		goto L120
	} else {
		goto L121
	}
L112:
	;
	v357 = v48 + int32(208)
	goto L114
L113:
	;
	v357 = int32(0)
	goto L114
L114:
	;
	v358 = F__Z23row_merge_build_indexesP5trx_tP12dict_table_tS2_bPP12dict_index_tPKmmP5TABLEPK8dtuple_tS7_mR13ib_sequence_tbP16ut_stage_alter_tPK16dict_add_v_col_tS9_bPKNSt3__23mapIjP10dict_col_tNSK_4lessIjEENSK_9allocatorINSK_4pairIKjSN_EEEEEE(m, v339, v340, v330, v341, v342, v343, v344, l1, v345, v346, v347, v48+int32(88), v350, v351, v327, v337, v352, v357)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L18
	} else {
		goto L115
	}
L115:
	;
	if v358 != 0 {
		v374 = v358
		goto L111
	} else {
		goto L116
	}
L116:
	;
	v360 = int32(0)
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 1))))
	if v361 != int32(1) {
		v374 = v360
		goto L111
	} else {
		goto L117
	}
L117:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 4)))
	if v364 == v365 {
		v374 = v360
		goto L111
	} else {
		goto L118
	}
L118:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 152, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	v371 = F__Z19row_log_table_applyP9que_thr_tP12dict_table_tP5TABLEP16ut_stage_alter_tS2_(m, v368, v370, l1, v364)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L18
	} else {
		goto L119
	}
L119:
	;
	v374 = v371
	goto L111
L120:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 40, 4)))
	if v385 != 0 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	goto L122
L122:
	;
	switch v374 - int32(52) {
	case 0:
		goto L172
	case 1, 2, 3, 5, 6, 7, 8, 9, 10:
		goto L170
	case 4:
		goto L173
	case 11:
		goto L171
	default:
		goto L174
	}
L123:
	;
	if v385 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L124:
	;
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 40, 4))) = int32(0)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4)))
	if v400 != 0 {
		goto L130
	} else {
		goto L131
	}
L126:
	;
	goto L125
L127:
	;
	F_dlfree(m, v385)
	mBase = m.M
	goto L126
L128:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v389 == int32(0) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v393 = F_malloc_usable_size(m, v385)
	mBase = m.M
	v396 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v393))
	goto L127
L130:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	if v401 != int32(0)-v403 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	goto L132
L132:
	;
	v491 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 35, 1))))
	if v491 < int32(0) {
		goto L150
	} else {
		goto L151
	}
L133:
	;
	v406 = int32(0)
	v414 = v406
	v415 = v401
	v416 = v406
	v417 = v403
	goto L136
L134:
	;
	v462 = v400
	goto L135
L135:
	;
	if v462 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L136:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v414)), 0, 4)))
	if v424 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4)))
	v462 = v447
	goto L135
L138:
	;
	if v424 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L139:
	;
	v439 = v415
	v440 = v417
	goto L140
L140:
	;
	v444 = v416 + int32(1)
	if base.Ui32(v444) < base.Ui32(v439+v440) {
		v414 = v414 + int32(4)
		v415 = v439
		v416 = v444
		v417 = v440
		goto L136
	} else {
		goto L145
	}
L141:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v439 = v438
	v440 = v437
	goto L140
L142:
	;
	F_dlfree(m, v424)
	mBase = m.M
	goto L141
L143:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v428 == int32(0) {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	v432 = F_malloc_usable_size(m, v424)
	mBase = m.M
	v435 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v432))
	goto L142
L145:
	;
	goto L137
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4))) = int32(0)
	goto L132
L147:
	;
	F_dlfree(m, v462)
	mBase = m.M
	goto L146
L148:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v466 == int32(0) {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v470 = F_malloc_usable_size(m, v462)
	mBase = m.M
	v473 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v470))
	goto L147
L150:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 32, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 24, 4)))
	if v495 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L151:
	;
	goto L152
L152:
	;
	v508 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 23, 1))))
	if v508 < int32(0) {
		goto L157
	} else {
		goto L158
	}
L153:
	;
	goto L152
L154:
	;
	F_dlfree(m, v495)
	mBase = m.M
	goto L153
L155:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v499 == int32(0) {
		goto L154
	} else {
		goto L156
	}
L156:
	;
	v503 = F_malloc_usable_size(m, v495)
	mBase = m.M
	v506 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v503))
	goto L154
L157:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 20, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 12, 4)))
	if v512 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L158:
	;
	goto L159
L159:
	;
	if v325 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L160:
	;
	goto L159
L161:
	;
	F_dlfree(m, v512)
	mBase = m.M
	goto L160
L162:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v516 == int32(0) {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	v520 = F_malloc_usable_size(m, v512)
	mBase = m.M
	v523 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v520))
	goto L161
L164:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 392, 4))) = v329
	goto L122
L165:
	;
	F_dlfree(m, v325)
	mBase = m.M
	goto L164
L166:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v528 == int32(0) {
		goto L165
	} else {
		goto L167
	}
L167:
	;
	v532 = F_malloc_usable_size(m, v325)
	mBase = m.M
	v535 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v532))
	goto L165
L168:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 12, 4)))
	v697 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 1500, 4))) = v697
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 1496, 4))) = v697
	v707 = int32(1)
	goto L1
L169:
	;
	v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 1))))
	if v678 != int32(1) {
		goto L168
	} else {
		goto L207
	}
L170:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 352, 4)))
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 4, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 36, 4)))
	F__Z15my_error_innodb7dberr_tPKcm(m, v374, v670, v673&int32(16383))
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L18
	} else {
		goto L206
	}
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4))) = int32(18521900)
	v623, v623__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(60), v623, v623__h)
	v626 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 2))) = uint16(v626)
	goto L192
L172:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 12, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 1504, 4)))
	if v599 == int32(-1) {
		v613 = int32(8721105)
		goto L186
	} else {
		goto L187
	}
L173:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 12, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 1504, 4)))
	if v576 == int32(-1) {
		v590 = int32(8721105)
		goto L180
	} else {
		goto L181
	}
L174:
	;
	switch v374 {
	case 0:
		v707 = int32(0)
		goto L1
	default:
		goto L170
	case 17:
		goto L175
	}
L175:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 12, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 1504, 4)))
	if v559 == int32(-1) {
		v570 = int32(0)
		goto L176
	} else {
		goto L177
	}
L176:
	;
	F__Z18print_keydup_errorP5TABLEP6st_keym(m, l1, v570)
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L18
	} else {
		goto L179
	}
L177:
	;
	v562 = int32(0)
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
	if v563 == v562 {
		v570 = v562
		goto L176
	} else {
		goto L178
	}
L178:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v570 = v566 + v559*int32(120)
	goto L176
L179:
	;
	goto L168
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v590
	F_my_error(m, int32(1799), int32(0), v17)
	mBase = m.M
	v595 = m.ExcPending
	if v595 != 0 {
		goto L18
	} else {
		goto L185
	}
L181:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
	if v579 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 4, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 92, 4)))
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 12, 4)))
	v590 = v584
	goto L180
L183:
	;
	goto L184
L184:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585+v576*int32(120))), 56, 4)))
	v590 = v589
	goto L180
L185:
	;
	goto L168
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v613
	F_my_error(m, int32(1712), int32(0), v17+int32(16))
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L18
	} else {
		goto L191
	}
L187:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
	if v602 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 4, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 92, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 12, 4)))
	v613 = v607
	goto L186
L189:
	;
	goto L190
L190:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608+v599*int32(120))), 56, 4)))
	v613 = v612
	goto L186
L191:
	;
	goto L168
L192:
	;
	v631 = F__ZN11ha_innobase17get_error_messageEiP6String(m, l0, int32(192), v17+int32(56))
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v649 = int32(m.ExcTag)
	v650 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 1))))
	if v653 == int32(1) {
		goto L198
	} else {
		goto L199
	}
L195:
	;
	v635 = F__ZN13Binary_string5c_ptrEv(m, v17+int32(60))
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L194
	} else {
		goto L196
	}
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = int32(16880260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v635
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = int32(192)
	F_my_error(m, int32(1296), int32(0), v17+int32(32))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L194
	} else {
		goto L197
	}
L197:
	;
	goto L169
L198:
	;
	v656 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 1))) = uint8(v656)
	goto L201
L199:
	;
	goto L200
L200:
	;
	{
		m.ExcTag = uint32(v649)
		m.ExcVals[0] = uint64(v650)
		m.ExcPending = 1
	}
	goto L18
L201:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	F_my_free(m, v658)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	goto L200
L203:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L18
	} else {
		goto L205
	}
L204:
	;
	goto L202
L205:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L206:
	;
	goto L168
L207:
	;
	v681 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 1))) = uint8(v681)
	goto L208
L208:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	F_my_free(m, v683)
	mBase = m.M
	v685 = m.ExcPending
	if v685 != 0 {
		goto L210
	} else {
		goto L211
	}
L209:
	;
	goto L168
L210:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v691 = m.ExcPending
	if v691 != 0 {
		goto L18
	} else {
		goto L212
	}
L211:
	;
	goto L209
L212:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11ha_innobase21multi_range_read_initEP15st_range_seq_ifPvjjP17st_handler_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v9 = F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer(m, l0+int32(1240), l0, l1, l2, l3, l4, l5)
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZN11ha_innobase24was_semi_consistent_readEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 112, 4)))
	return base.B2i32(v3 == int32(2))
}
func F__ZN11ha_innobase26register_query_cache_tableEP3THDPKcjPPFcS1_S3_jPyES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(12647)
	v11 = F__ZL41innobase_query_caching_of_table_permittedP3THDPKcjPy(m, l1, l2, l3, l5)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11
	}
}
func F__ZN11ha_innobase4openEPKcij(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v121, v121__h uint64
	_, _ = v121, v121__h
	var v124 int32
	_ = v124
	var v126 int64
	_ = v126
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int64
	_ = v152
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v203, v203__h uint64
	_, _ = v203, v203__h
	var v208 int64
	_ = v208
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242, v242__h uint64
	_, _ = v242, v242__h
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v266 int64
	_ = v266
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v299 int32
	_ = v299
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int64
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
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
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v614 int32
	_ = v614
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v667 int64
	_ = v667
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v683 int64
	_ = v683
	var v687 int32
	_ = v687
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v709 int64
	_ = v709
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v821 int32
	_ = v821
	var v828 int32
	_ = v828
	var v832 int32
	_ = v832
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v881 int64
	_ = v881
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v905 int32
	_ = v905
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v933 int32
	_ = v933
	var v935 int64
	_ = v935
	var v937 int64
	_ = v937
	var v940 int64
	_ = v940
	var v946 int32
	_ = v946
	var v951 int32
	_ = v951
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v984 int32
	_ = v984
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1018 int32
	_ = v1018
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1028 int32
	_ = v1028
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1046, v1046__h uint64
	_, _ = v1046, v1046__h
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1075 int32
	_ = v1075
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1083 int32
	_ = v1083
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1110 int32
	_ = v1110
	var v1117 int32
	_ = v1117
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1152 int32
	_ = v1152
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1162 int32
	_ = v1162
	var v1166 int32
	_ = v1166
	var v1170 int32
	_ = v1170
	var v1174 int32
	_ = v1174
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1215 int32
	_ = v1215
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1238 int32
	_ = v1238
	var v1259 int32
	_ = v1259
	var v1266 int32
	_ = v1266
	var v1271 int32
	_ = v1271
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1286 int64
	_ = v1286
	var v1294 int32
	_ = v1294
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1322 int32
	_ = v1322
	var v1337 int32
	_ = v1337
	var v1343 int32
	_ = v1343
	var v1368 int32
	_ = v1368
	var v1424 int32
	_ = v1424
	var v1437 int32
	_ = v1437
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1444 int32
	_ = v1444
	var v1445 int32
	_ = v1445
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1453 int32
	_ = v1453
	var v1460 int32
	_ = v1460
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1468 int32
	_ = v1468
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1480 int32
	_ = v1480
	var v1495 int32
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1499 int32
	_ = v1499
	var v1500 int32
	_ = v1500
	var v1501 int32
	_ = v1501
	var v1502 int32
	_ = v1502
	var v1503 int32
	_ = v1503
	var v1505 int32
	_ = v1505
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1510 int32
	_ = v1510
	var v1516 int32
	_ = v1516
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1522 int32
	_ = v1522
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1540 int32
	_ = v1540
	var v1544 int32
	_ = v1544
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1557 int32
	_ = v1557
	var v1560 int32
	_ = v1560
	var v1563 int32
	_ = v1563
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1578 int32
	_ = v1578
	var v1600 int32
	_ = v1600
	var v1602 int32
	_ = v1602
	var v1603 int32
	_ = v1603
	var v1606 int32
	_ = v1606
	var v1611 int32
	_ = v1611
	var v1614 int32
	_ = v1614
	var v1615 int32
	_ = v1615
	var v1618 int32
	_ = v1618
	var v1622 int32
	_ = v1622
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1634 int32
	_ = v1634
	var v1639 int32
	_ = v1639
	var v1640 int32
	_ = v1640
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1654 int32
	_ = v1654
	var v1658 int32
	_ = v1658
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1664 int32
	_ = v1664
	var v1667 int32
	_ = v1667
	var v1670 int32
	_ = v1670
	var v1672 int32
	_ = v1672
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1704 int32
	_ = v1704
	var v1713 int32
	_ = v1713
	var v1725 int32
	_ = v1725
	var v1727 int32
	_ = v1727
	var v1734 int32
	_ = v1734
	var v1740 int32
	_ = v1740
	var v1742 int32
	_ = v1742
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1752 int32
	_ = v1752
	var v1753 int32
	_ = v1753
	var v1759 int32
	_ = v1759
	var v1771 int32
	_ = v1771
	var v1778 int32
	_ = v1778
	var v1790 int32
	_ = v1790
	var v1795 int32
	_ = v1795
	var v1801 int32
	_ = v1801
	var v1803 int32
	_ = v1803
	var v1808 int32
	_ = v1808
	var v1812 int32
	_ = v1812
	var v1816 int32
	_ = v1816
	var v1822 int32
	_ = v1822
	var v1825 int32
	_ = v1825
	var v1834 int32
	_ = v1834
	var v1835 int32
	_ = v1835
	var v1838 int32
	_ = v1838
	var v1841 int32
	_ = v1841
	var v1844 int32
	_ = v1844
	var v1850 int32
	_ = v1850
	var v1862 int32
	_ = v1862
	var v1868 int32
	_ = v1868
	var v1875 int32
	_ = v1875
	var v1880 int32
	_ = v1880
	var v1887 int32
	_ = v1887
	var v1890 int32
	_ = v1890
	var v1891 int32
	_ = v1891
	var v1894 int32
	_ = v1894
	var v1895 int32
	_ = v1895
	var v1898 int32
	_ = v1898
	var v1899 int32
	_ = v1899
	var v1903 int32
	_ = v1903
	var v1906 int32
	_ = v1906
	var v1908 int32
	_ = v1908
	var v1909 int32
	_ = v1909
	var v1918 int32
	_ = v1918
	var v1921 int32
	_ = v1921
	var v1926 int32
	_ = v1926
	var v1928 int32
	_ = v1928
	var v1931 int32
	_ = v1931
	var v1933 int32
	_ = v1933
	var v1961 int32
	_ = v1961
	var v1963 int32
	_ = v1963
	var v1964 int32
	_ = v1964
	var v1971 int32
	_ = v1971
	var v1975 int32
	_ = v1975
	var v1981 int32
	_ = v1981
	var v1989 int32
	_ = v1989
	var v1999 int32
	_ = v1999
	var v2003 int32
	_ = v2003
	var v2004 int32
	_ = v2004
	var v2007 int32
	_ = v2007
	var v2011 int64
	_ = v2011
	var v2015 int32
	_ = v2015
	var v2019 int32
	_ = v2019
	var v2020 int32
	_ = v2020
	var v2021 int32
	_ = v2021
	var v2022 int32
	_ = v2022
	var v2031 int32
	_ = v2031
	var v2033 int64
	_ = v2033
	var v2034 int32
	_ = v2034
	var v2042 int32
	_ = v2042
	var v2044 int64
	_ = v2044
	var v2045 int32
	_ = v2045
	var v2046 int64
	_ = v2046
	var v2047 int32
	_ = v2047
	var v2050 int64
	_ = v2050
	var v2052 int64
	_ = v2052
	var v2058 int64
	_ = v2058
	var v2063 int32
	_ = v2063
	var v2086 int32
	_ = v2086
	var v2087 int32
	_ = v2087
	var v2088 int32
	_ = v2088
	var v2092 int32
	_ = v2092
	var v2093 int32
	_ = v2093
	var v2097 int32
	_ = v2097
	var v2098 int32
	_ = v2098
	var v2110 int32
	_ = v2110
	var v2111 int32
	_ = v2111
	var v2114 int32
	_ = v2114
	var v2117 int32
	_ = v2117
	var v2118 int32
	_ = v2118
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2125 int32
	_ = v2125
	var v2127 int32
	_ = v2127
	var v2130 int32
	_ = v2130
	var v2131 int32
	_ = v2131
	var v2132 int32
	_ = v2132
	var v2138 int32
	_ = v2138
	var v2141 int32
	_ = v2141
	var v2142 int32
	_ = v2142
	var v2143 int32
	_ = v2143
	var v2147 int32
	_ = v2147
	var v2149 int32
	_ = v2149
	var v2150 int32
	_ = v2150
	var v2158 int32
	_ = v2158
	var v2159 int32
	_ = v2159
	var v2160 int32
	_ = v2160
	var v2162 int32
	_ = v2162
	var v2163 int32
	_ = v2163
	var v2164 int32
	_ = v2164
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2169 int32
	_ = v2169
	var v2170 int32
	_ = v2170
	var v2174 int32
	_ = v2174
	var v2175 int32
	_ = v2175
	var v2196 int32
	_ = v2196
	var v2198 int32
	_ = v2198
	var v2200 int32
	_ = v2200
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2203 int32
	_ = v2203
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2209 int32
	_ = v2209
	var v2210 int32
	_ = v2210
	var v2214 int32
	_ = v2214
	var v2216 int32
	_ = v2216
	var v2220 int32
	_ = v2220
	var v2221 int32
	_ = v2221
	var v2229 int32
	_ = v2229
	v20 = m.G0
	v22 = v20 - int32(1168)
	m.G0 = v22
	v27 = F__Z20normalize_table_namePcmPKc(m, v22+int32(128), int32(512), l1)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v31 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1621, 1))) = uint8(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 8))) = int64(0)
	v40 = F_strchr(m, v22+int32(128), int32(35))
	mBase = m.M
	if v40 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v58 != 0 {
		goto L15
	} else {
		goto L16
	}
L4:
	;
	v41 = v40
	goto L7
L5:
	;
	goto L6
L6:
	;
	v57 = int32(0)
	goto L3
L7:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	if v42|int32(32) != int32(112) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v53 = F_strchr(m, v41+int32(1), int32(35))
	mBase = m.M
	if v53 != 0 {
		v41 = v53
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))))
	if v47 != int32(35) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v57 = v41
	goto L3
L12:
	;
	goto L8
L13:
	;
	v67 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v22+int32(128), int32(0), int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L1
	} else {
		goto L19
	}
L14:
	;
	goto L13
L15:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4)))
	if v59 != 0 {
		v62 = v59
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v61 = F__current_thd(m)
	mBase = m.M
	v62 = v61
	goto L14
L18:
	;
	goto L17
L19:
	;
	if v57 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	m.G0 = v22 + int32(1168)
	return v2229
L21:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v794 = int32(588)
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 596, 4)))
	if v797 != 0 {
		goto L265
	} else {
		goto L266
	}
L22:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 48, 4)))
	goto L32
L23:
	;
	if v67 != 0 {
		v786 = v67
		goto L21
	} else {
		goto L31
	}
L24:
	;
	if v67 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v72 != int32(1) {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v78 = v22 + int32(128)
	v81 = F_strlen(m, v78)
	mBase = m.M
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 104, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 36, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v76, v78, v81, v22+int32(640), int32(511))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v90 = v22 + int32(640)
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v90)), 0, 1))) = uint8(v92)
	v98 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v90, v92, int32(1))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	if v98 == int32(0) {
		goto L22
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4))) = v22 + int32(128)
	F__Z17sql_print_warningPKcz(m, int32(8936726), v22+int32(112))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v786 = v98
	goto L21
L31:
	;
	goto L22
L32:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(3528))), 1, 1))))
	if v114&int32(1) != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 860, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 856, 4))) = int32(8777533)
	v121, v121__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v22, int32(864), v121, v121__h)
	v124 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 880, 1))) = uint8(v124)
	v126 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 884, 8))) = v126
	base.Simd_p_v128_store(m, v22, int32(892), v121, v121__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 944, 8))) = v126
	v133 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 912, 4))) = v133
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 916, 8))) = v126
	base.Simd_p_v128_store(m, v22, int32(924), v121, v121__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 940, 1))) = uint8(v124)
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 908, 1))))
	v144 = v142 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 908, 1))) = uint8(v144)
	v147 = v22 + int32(640)
	v148 = m.G0
	v150 = v148 - int32(144)
	m.G0 = v150
	v152 = int64(-4294967296)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 48, 8))) = v152
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 40, 8))) = v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 32, 4))) = v133
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 28, 2))) = uint16(v124)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 80, 4))) = v124
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 72, 8))) = v126
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 56, 8))) = int64(4294967295)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 24, 4))) = int32(16859520)
	goto L39
L34:
	;
	goto L35
L35:
	;
	if v57 != 0 {
		goto L261
	} else {
		goto L262
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 24, 4))) = int32(16859464)
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 48, 4)))
	if v698 != 0 {
		goto L243
	} else {
		goto L244
	}
L37:
	;
	v694 = int32(1816)
	goto L36
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 144, 4))) = v687
	v694 = int32(0)
	goto L36
L39:
	;
	v169 = v22 + int32(128)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v173 = base.I32_div_u_s(int32(1048576), v172)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618848, 0, 4)))
	v178 = F__ZL22fil_tablespace_iteratePKcmR16AbstractCallbackS0_(m, v169, v173, v150+int32(24), v177)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v666 = int32(m.ExcTag)
	v667 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 24, 4))) = int32(16859464)
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 48, 4)))
	if v672 != 0 {
		goto L236
	} else {
		goto L237
	}
L42:
	;
	if v178 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618848, 0, 4)))
	v182 = int32(1)
	v184 = F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m, v181, v169, v182, v182)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v196 = int32(0)
	base.MemoryFill(m, v147, v196, int32(216))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 220, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 216, 4))) = int32(8777533)
	v203, v203__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v147, int32(224), v203, v203__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 240, 1))) = uint8(v196)
	v208 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 244, 8))) = v208
	base.Simd_p_v128_store(m, v147, int32(252), v203, v203__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 268, 1))) = uint8(v196)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 276, 8))) = v208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 272, 4))) = int32(-1)
	base.Simd_p_v128_store(m, v147, int32(284), v203, v203__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 300, 1))) = uint8(v196)
	base.Simd_p_v128_store(m, v147, int32(304), v203, v203__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 317, 8))) = v208
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 144, 4))) = v229
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618848, 0, 4)))
	v236 = F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m, v232, v169, int32(3), base.B2i32(v232 != v196))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L41
	} else {
		goto L53
	}
L46:
	;
	if v184 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v694 = int32(3015)
	goto L36
L48:
	;
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 4))) = v184
	F__Z15sql_print_errorPKcz(m, int32(8948819), v150+int32(16))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L41
	} else {
		goto L50
	}
L50:
	;
	v694 = int32(1816)
	goto L36
L51:
	;
	v551 = v150 + int32(88)
	v552 = int32(0)
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 48, 4)))
	if v557 == v552 {
		goto L186
	} else {
		goto L187
	}
L52:
	;
	if v268&int32(32) == int32(0) {
		v548 = int32(5)
		goto L51
	} else {
		goto L181
	}
L53:
	;
	if v236 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v238 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 96, 4))) = v238
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 88, 8))) = int64(0)
	v242, v242__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v150, int32(104), v242, v242__h)
	base.Simd_p_v128_store(m, v150, int32(120), v242, v242__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 136, 4))) = v238
	v250 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 140, 1))) = uint8(v250)
	goto L58
L55:
	;
	goto L56
L56:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 144, 4)))
	if v533 != int32(-1) {
		v694 = int32(0)
		goto L36
	} else {
		goto L180
	}
L57:
	;
	v431 = v150 + int32(88)
	v432 = int32(0)
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 48, 4)))
	if v437 == v432 {
		goto L135
	} else {
		goto L136
	}
L58:
	;
	v254 = F__ZL28row_import_read_cfg_internalPKcP3THDR10row_import(m, v236, v62, v150+int32(88))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v323 = int32(m.ExcTag)
	v324 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v150
	v328 = v150 + int32(88)
	v329 = int32(0)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 48, 4)))
	if v334 == v329 {
		goto L89
	} else {
		goto L90
	}
L61:
	;
	if v236 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v254 != 0 {
		goto L57
	} else {
		goto L66
	}
L63:
	;
	F_dlfree(m, v236)
	mBase = m.M
	goto L62
L64:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v259 == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v263 = F_malloc_usable_size(m, v236)
	mBase = m.M
	v266 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v263))
	goto L63
L66:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 116, 4)))
	if v268&int32(1) == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L60
	} else {
		goto L87
	}
L68:
	;
	v273 = int32(4)
	v275 = v268 & int32(-66)
	if v275 == int32(0) {
		v548 = v273
		goto L51
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v283 = int32(base.Ui32(v268)>>(uint(int32(1))%32)) & int32(15)
	if v283 != 0 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	if v275 == int32(12288) {
		v548 = v273
		goto L51
	} else {
		goto L72
	}
L72:
	;
	goto L67
L73:
	;
	if v268&int32(32) == int32(0) {
		goto L67
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v299 = int32(base.Ui32(v268)>>(uint(int32(8))%32)) & int32(15)
	if base.Ui32(int32(9)) <= base.Ui32(v299-int32(1)) {
		goto L80
	} else {
		goto L81
	}
L76:
	;
	if base.Ui32(int32(5)) < base.Ui32(v283) {
		goto L67
	} else {
		goto L77
	}
L77:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(v291) < base.Ui32(v283) {
		goto L67
	} else {
		goto L78
	}
L78:
	;
	if base.Ui32(int32(14)) < base.Ui32(v291) {
		goto L67
	} else {
		goto L79
	}
L79:
	;
	goto L75
L80:
	;
	if v299 != 0 {
		goto L67
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	if v268&int32(128) == int32(0) {
		goto L67
	} else {
		goto L85
	}
L83:
	;
	if v268&int32(128) != 0 {
		goto L67
	} else {
		goto L84
	}
L84:
	;
	goto L52
L85:
	;
	if v283 == int32(0) {
		goto L52
	} else {
		goto L86
	}
L86:
	;
	goto L67
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	{
		m.ExcTag = uint32(v323)
		m.ExcVals[0] = uint64(v324)
		m.ExcPending = 1
	}
	goto L41
L89:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 40, 4)))
	if v391 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L90:
	;
	v338 = v334
	v341 = v329
	goto L91
L91:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 44, 4)))
	if base.Ui32(v343) <= base.Ui32(v341) {
		goto L89
	} else {
		goto L93
	}
L92:
	;
	goto L89
L93:
	;
	v346 = v341 * int32(72)
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v346)), 8, 4)))
	if v348 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	F___wrap_free(m, v348)
	mBase = m.M
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 48, 4)))
	v351 = v350
	goto L96
L95:
	;
	v351 = v338
	goto L96
L96:
	;
	v352 = v351 + v346
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 44, 4)))
	if v353 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 40, 4)))
	if v354 != 0 {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v378 = v351
	goto L99
L99:
	;
	if v378 != 0 {
		v338 = v378
		v341 = v341 + int32(1)
		goto L91
	} else {
		goto L109
	}
L100:
	;
	v358 = v353 + int32(4)
	v359 = v354
	goto L103
L101:
	;
	goto L102
L102:
	;
	F___wrap_free(m, v353)
	mBase = m.M
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 48, 4)))
	v378 = v376
	goto L99
L103:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	if v363 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	goto L102
L105:
	;
	F___wrap_free(m, v363)
	mBase = m.M
	goto L107
L106:
	;
	goto L107
L107:
	;
	v368 = v359 - int32(1)
	if v368 != 0 {
		v358 = v358 + int32(12)
		v359 = v368
		goto L103
	} else {
		goto L108
	}
L108:
	;
	goto L104
L109:
	;
	goto L92
L110:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 36, 4)))
	if v419 != 0 {
		goto L119
	} else {
		goto L120
	}
L111:
	;
	v397 = int32(0)
	v398 = v391
	v399 = int32(-1)
	goto L112
L112:
	;
	v403 = v399 + int32(1)
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 32, 4)))
	if base.Ui32(v404) <= base.Ui32(v403) {
		goto L110
	} else {
		goto L114
	}
L113:
	;
	goto L110
L114:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+v398)), 0, 4)))
	if v407 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	F___wrap_free(m, v407)
	mBase = m.M
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 40, 4)))
	v410 = v409
	goto L117
L116:
	;
	v410 = v398
	goto L117
L117:
	;
	if v410 != 0 {
		v397 = v397 + int32(4)
		v398 = v410
		v399 = v403
		goto L112
	} else {
		goto L118
	}
L118:
	;
	goto L113
L119:
	;
	F___wrap_free(m, v419)
	mBase = m.M
	goto L121
L120:
	;
	goto L121
L121:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 48, 4)))
	if v421 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	F___wrap_free(m, v421)
	mBase = m.M
	goto L124
L123:
	;
	goto L124
L124:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 40, 4)))
	if v423 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	F___wrap_free(m, v423)
	mBase = m.M
	goto L127
L126:
	;
	goto L127
L127:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 4)))
	if v425 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	F___wrap_free(m, v425)
	mBase = m.M
	goto L130
L129:
	;
	goto L130
L130:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4)))
	if v427 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	F___wrap_free(m, v427)
	mBase = m.M
	goto L133
L132:
	;
	goto L133
L133:
	;
	goto L88
L134:
	;
	goto L56
L135:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 40, 4)))
	if v494 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L136:
	;
	v441 = v437
	v444 = v432
	goto L137
L137:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 44, 4)))
	if base.Ui32(v446) <= base.Ui32(v444) {
		goto L135
	} else {
		goto L139
	}
L138:
	;
	goto L135
L139:
	;
	v449 = v444 * int32(72)
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v449)), 8, 4)))
	if v451 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	F___wrap_free(m, v451)
	mBase = m.M
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 48, 4)))
	v454 = v453
	goto L142
L141:
	;
	v454 = v441
	goto L142
L142:
	;
	v455 = v454 + v449
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 44, 4)))
	if v456 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 40, 4)))
	if v457 != 0 {
		goto L146
	} else {
		goto L147
	}
L144:
	;
	v481 = v454
	goto L145
L145:
	;
	if v481 != 0 {
		v441 = v481
		v444 = v444 + int32(1)
		goto L137
	} else {
		goto L155
	}
L146:
	;
	v461 = v456 + int32(4)
	v462 = v457
	goto L149
L147:
	;
	goto L148
L148:
	;
	F___wrap_free(m, v456)
	mBase = m.M
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 48, 4)))
	v481 = v479
	goto L145
L149:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4)))
	if v466 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	goto L148
L151:
	;
	F___wrap_free(m, v466)
	mBase = m.M
	goto L153
L152:
	;
	goto L153
L153:
	;
	v471 = v462 - int32(1)
	if v471 != 0 {
		v461 = v461 + int32(12)
		v462 = v471
		goto L149
	} else {
		goto L154
	}
L154:
	;
	goto L150
L155:
	;
	goto L138
L156:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 36, 4)))
	if v522 != 0 {
		goto L165
	} else {
		goto L166
	}
L157:
	;
	v500 = int32(0)
	v501 = v494
	v502 = int32(-1)
	goto L158
L158:
	;
	v506 = v502 + int32(1)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 32, 4)))
	if base.Ui32(v507) <= base.Ui32(v506) {
		goto L156
	} else {
		goto L160
	}
L159:
	;
	goto L156
L160:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v501)), 0, 4)))
	if v510 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	F___wrap_free(m, v510)
	mBase = m.M
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 40, 4)))
	v513 = v512
	goto L163
L162:
	;
	v513 = v501
	goto L163
L163:
	;
	if v513 != 0 {
		v500 = v500 + int32(4)
		v501 = v513
		v502 = v506
		goto L158
	} else {
		goto L164
	}
L164:
	;
	goto L159
L165:
	;
	F___wrap_free(m, v522)
	mBase = m.M
	goto L167
L166:
	;
	goto L167
L167:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 48, 4)))
	if v524 != 0 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	F___wrap_free(m, v524)
	mBase = m.M
	goto L170
L169:
	;
	goto L170
L170:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 40, 4)))
	if v526 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	F___wrap_free(m, v526)
	mBase = m.M
	goto L173
L172:
	;
	goto L173
L173:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 8, 4)))
	if v528 != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	F___wrap_free(m, v528)
	mBase = m.M
	goto L176
L175:
	;
	goto L176
L176:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 4, 4)))
	if v530 != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	F___wrap_free(m, v530)
	mBase = m.M
	goto L179
L178:
	;
	goto L179
L179:
	;
	goto L134
L180:
	;
	v687 = int32(2)
	goto L38
L181:
	;
	if v268&int32(30) != 0 {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v546 = int32(3)
	goto L184
L183:
	;
	v546 = int32(2)
	goto L184
L184:
	;
	v548 = v546
	goto L51
L185:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 144, 4)))
	if v652 == v548 {
		v687 = v548
		goto L38
	} else {
		goto L231
	}
L186:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 40, 4)))
	if v614 == int32(0) {
		goto L207
	} else {
		goto L208
	}
L187:
	;
	v561 = v557
	v564 = v552
	goto L188
L188:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 44, 4)))
	if base.Ui32(v566) <= base.Ui32(v564) {
		goto L186
	} else {
		goto L190
	}
L189:
	;
	goto L186
L190:
	;
	v569 = v564 * int32(72)
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561+v569)), 8, 4)))
	if v571 != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	F___wrap_free(m, v571)
	mBase = m.M
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 48, 4)))
	v574 = v573
	goto L193
L192:
	;
	v574 = v561
	goto L193
L193:
	;
	v575 = v574 + v569
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 44, 4)))
	if v576 != 0 {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 40, 4)))
	if v577 != 0 {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	v601 = v574
	goto L196
L196:
	;
	if v601 != 0 {
		v561 = v601
		v564 = v564 + int32(1)
		goto L188
	} else {
		goto L206
	}
L197:
	;
	v581 = v576 + int32(4)
	v582 = v577
	goto L200
L198:
	;
	goto L199
L199:
	;
	F___wrap_free(m, v576)
	mBase = m.M
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 48, 4)))
	v601 = v599
	goto L196
L200:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 4)))
	if v586 != 0 {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	goto L199
L202:
	;
	F___wrap_free(m, v586)
	mBase = m.M
	goto L204
L203:
	;
	goto L204
L204:
	;
	v591 = v582 - int32(1)
	if v591 != 0 {
		v581 = v581 + int32(12)
		v582 = v591
		goto L200
	} else {
		goto L205
	}
L205:
	;
	goto L201
L206:
	;
	goto L189
L207:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 36, 4)))
	if v642 != 0 {
		goto L216
	} else {
		goto L217
	}
L208:
	;
	v620 = int32(0)
	v621 = v614
	v622 = int32(-1)
	goto L209
L209:
	;
	v626 = v622 + int32(1)
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 32, 4)))
	if base.Ui32(v627) <= base.Ui32(v626) {
		goto L207
	} else {
		goto L211
	}
L210:
	;
	goto L207
L211:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620+v621)), 0, 4)))
	if v630 != 0 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	F___wrap_free(m, v630)
	mBase = m.M
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 40, 4)))
	v633 = v632
	goto L214
L213:
	;
	v633 = v621
	goto L214
L214:
	;
	if v633 != 0 {
		v620 = v620 + int32(4)
		v621 = v633
		v622 = v626
		goto L209
	} else {
		goto L215
	}
L215:
	;
	goto L210
L216:
	;
	F___wrap_free(m, v642)
	mBase = m.M
	goto L218
L217:
	;
	goto L218
L218:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 48, 4)))
	if v644 != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	F___wrap_free(m, v644)
	mBase = m.M
	goto L221
L220:
	;
	goto L221
L221:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 40, 4)))
	if v646 != 0 {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	F___wrap_free(m, v646)
	mBase = m.M
	goto L224
L223:
	;
	goto L224
L224:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 8, 4)))
	if v648 != 0 {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	F___wrap_free(m, v648)
	mBase = m.M
	goto L227
L226:
	;
	goto L227
L227:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 4, 4)))
	if v650 != 0 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	F___wrap_free(m, v650)
	mBase = m.M
	goto L230
L229:
	;
	goto L230
L230:
	;
	goto L185
L231:
	;
	switch v548 - int32(2) {
	case 0, 3:
		goto L233
	default:
		goto L232
	}
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = v169
	F__Z15sql_print_errorPKcz(m, int32(8948910), v150)
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L41
	} else {
		goto L235
	}
L233:
	;
	if v652 == int32(-1) {
		v687 = v548
		goto L38
	} else {
		goto L234
	}
L234:
	;
	goto L232
L235:
	;
	goto L37
L236:
	;
	if v672 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L237:
	;
	goto L238
L238:
	;
	{
		m.ExcTag = uint32(v666)
		m.ExcVals[0] = uint64(v667)
		m.ExcPending = 1
	}
	goto L1
L239:
	;
	goto L238
L240:
	;
	F_dlfree(m, v672)
	mBase = m.M
	goto L239
L241:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v676 == int32(0) {
		goto L240
	} else {
		goto L242
	}
L242:
	;
	v680 = F_malloc_usable_size(m, v672)
	mBase = m.M
	v683 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v680))
	goto L240
L243:
	;
	if v698 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L244:
	;
	goto L245
L245:
	;
	m.G0 = v150 + int32(144)
	if v694 != 0 {
		v2229 = v694
		goto L20
	} else {
		goto L250
	}
L246:
	;
	goto L245
L247:
	;
	F_dlfree(m, v698)
	mBase = m.M
	goto L246
L248:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v702 == int32(0) {
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v706 = F_malloc_usable_size(m, v698)
	mBase = m.M
	v709 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v706))
	goto L247
L250:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 816, 4))) = v714
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v723 = F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t(m, l0, v22+int32(128), v718, v22+int32(640), int32(1), int32(0))
	mBase = m.M
	v724 = m.ExcPending
	if v724 != 0 {
		goto L1
	} else {
		goto L251
	}
L251:
	;
	v725 = int32(0)
	v727 = m.G0
	v729 = v727 - int32(528)
	m.G0 = v729
	v732 = v22 + int32(128)
	v735 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v732, v725, int32(1))
	mBase = m.M
	v736 = m.ExcPending
	if v736 != 0 {
		goto L1
	} else {
		goto L252
	}
L252:
	;
	if base.B2i32(v57 != v725) == int32(0) {
		v772 = v735
		goto L253
	} else {
		goto L254
	}
L253:
	;
	m.G0 = v729 + int32(528)
	v786 = v772
	goto L21
L254:
	;
	if v735 != 0 {
		v772 = v735
		goto L253
	} else {
		goto L255
	}
L255:
	;
	v739 = int32(0)
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v741 != int32(1) {
		v772 = v739
		goto L253
	} else {
		goto L256
	}
L256:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v746 = F_strlen(m, v732)
	mBase = m.M
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 104, 4)))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 36, 4)))
	v752 = m.T0[v751].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v745, v732, v746, v729+int32(16), int32(511))
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		goto L1
	} else {
		goto L257
	}
L257:
	;
	v755 = v729 + int32(16)
	v757 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752+v755)), 0, 1))) = uint8(v757)
	v763 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v755, v757, int32(1))
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L1
	} else {
		goto L258
	}
L258:
	;
	if v763 == int32(0) {
		v772 = v739
		goto L253
	} else {
		goto L259
	}
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4))) = v732
	F__Z17sql_print_warningPKcz(m, int32(8936726), v729)
	mBase = m.M
	v770 = m.ExcPending
	if v770 != 0 {
		goto L1
	} else {
		goto L260
	}
L260:
	;
	v772 = v763
	goto L253
L261:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v22 + int32(128)
	F__Z15sql_print_errorPKcz(m, int32(8948968), v22)
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L1
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v782 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 4))) = int32(44)
	v2229 = int32(155)
	goto L20
L264:
	;
	goto L263
L265:
	;
	v798 = int32(592)
	goto L267
L266:
	;
	v798 = v794
	goto L267
L267:
	;
	v799 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 712, 1))))
	if base.Ui32(int32(11)) <= base.Ui32(v799) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v802 = v794
	goto L270
L269:
	;
	v802 = v798
	goto L270
L270:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+v802)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 124, 4))) = v804
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786+int32(40))), 0, 4)))
	v811 = int32(1023)
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786+int32(44))), 0, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 36, 4)))
	v828 = int32(base.Ui32(v808)>>(uint(int32(10))%32))&v811 + int32(base.Ui32(v815)>>(uint(int32(20))%32))&v811 + v821<<(uint(int32(16))%32)>>(uint(int32(31))%32) - int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4))) = v828
	if v804 != v828 {
		goto L272
	} else {
		goto L273
	}
L271:
	;
	v2208 = F__ZN2ib4warnD2Ev(m, v838)
	mBase = m.M
	v2209 = m.ExcPending
	if v2209 != 0 {
		goto L1
	} else {
		goto L628
	}
L272:
	;
	v832 = v22 + int32(640)
	base.MemoryFill(m, v832, int32(0), int32(140))
	v838 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v832)
	mBase = m.M
	v839 = m.ExcPending
	if v839 != 0 {
		goto L1
	} else {
		goto L275
	}
L273:
	;
	goto L274
L274:
	;
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4)))
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 572, 4)))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 668, 4)))
	v892 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v786, int32(216), 4)))))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 36, 4)))
	v896 = int32(0)
	v898 = int32(12288)
	if base.B2i32(v893&int32(16384) == v896)&base.B2i32(v893&v898 != v898) == v896 {
		goto L288
	} else {
		goto L289
	}
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1164, 4))) = int32(8925465)
	goto L276
L276:
	;
	v844 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v838, v22+int32(1164))
	mBase = m.M
	v845 = m.ExcPending
	if v845 != 0 {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v880 = int32(m.ExcTag)
	v881 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	v884 = F__ZN2ib4warnD2Ev(m, v838)
	mBase = m.M
	v885 = m.ExcPending
	if v885 != 0 {
		goto L1
	} else {
		goto L286
	}
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1164, 4))) = v22 + int32(128)
	v851 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v844, v22+int32(1164))
	mBase = m.M
	v852 = m.ExcPending
	if v852 != 0 {
		goto L278
	} else {
		goto L280
	}
L280:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1164, 4))) = int32(8918597)
	v857 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v851, v22+int32(1164))
	mBase = m.M
	v858 = m.ExcPending
	if v858 != 0 {
		goto L278
	} else {
		goto L281
	}
L281:
	;
	v861 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v857, v22+int32(120))
	mBase = m.M
	v862 = m.ExcPending
	if v862 != 0 {
		goto L278
	} else {
		goto L282
	}
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1164, 4))) = int32(8917792)
	v867 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v861, v22+int32(1164))
	mBase = m.M
	v868 = m.ExcPending
	if v868 != 0 {
		goto L278
	} else {
		goto L283
	}
L283:
	;
	v871 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v867, v22+int32(124))
	mBase = m.M
	v872 = m.ExcPending
	if v872 != 0 {
		goto L278
	} else {
		goto L284
	}
L284:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1164, 4))) = int32(8846756)
	v877 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v871, v22+int32(1164))
	mBase = m.M
	v878 = m.ExcPending
	if v878 != 0 {
		goto L278
	} else {
		goto L285
	}
L285:
	;
	goto L271
L286:
	;
	{
		m.ExcTag = uint32(v880)
		m.ExcVals[0] = uint64(v881)
		m.ExcPending = 1
	}
	goto L1
L287:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 228, 4))) = v924
	v927 = int32(0)
	v928 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
	if v928&int32(4) == v927 {
		goto L291
	} else {
		goto L292
	}
L288:
	;
	v905 = int32(21)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v786, int32(216), 4))), uint32(v905))
	v924 = int32(1)
	goto L287
L289:
	;
	goto L290
L290:
	;
	v920 = v889<<(uint(int32(3))%32)&int32(24) | (v892&int32(1) | int32(base.Ui32(v890)>>(uint(int32(11))%32))&int32(6))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v786, int32(216), 4))), uint32(v920))
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 568, 4)))
	v924 = v923
	goto L287
L291:
	;
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 36, 4)))
	if v946&int32(8912896) != int32(8388608) {
		goto L294
	} else {
		goto L295
	}
L292:
	;
	v933 = int32(27550856)
	v935 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27550856, 0, 8)))
	v937 = v935 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27550856, 0, 8))) = v937
	v940 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27550864, 0, 8)))
	if v935 < v940 {
		goto L291
	} else {
		goto L293
	}
L293:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27550864, 0, 8))) = v937
	goto L291
L294:
	;
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v999)), 0, 4)))
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 424, 4)))
	v1002 = F__Z19row_create_prebuiltP12dict_table_tm(m, v786, v1001)
	mBase = m.M
	v1003 = m.ExcPending
	if v1003 != 0 {
		goto L1
	} else {
		goto L306
	}
L295:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 28, 4)))
	if v951 == int32(0) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4))) = v22 + int32(128)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v62, int32(1), int32(1812), v22+int32(96))
	mBase = m.M
	v962 = m.ExcPending
	if v962 != 0 {
		goto L1
	} else {
		goto L299
	}
L297:
	;
	goto L298
L298:
	;
	v963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 10463, 1))))
	if v963 != 0 {
		goto L294
	} else {
		goto L300
	}
L299:
	;
	goto L298
L300:
	;
	v964 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 0, 4))) = int32(44)
	v967 = int32(194)
	if v951 == int32(0) {
		v994 = v967
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v997 = base.AtomicRmwSub32(m, v786, int32(352), int32(1))
	v2229 = v994
	goto L20
L302:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 132, 4)))
	if v970 == int32(0) {
		v994 = v967
		goto L301
	} else {
		goto L303
	}
L303:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 96, 4)))
	if v973 == int32(2) {
		v994 = v967
		goto L301
	} else {
		goto L304
	}
L304:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 352, 4)))
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 52, 4)))
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 4, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4))) = v980
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = v979
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = v977
	v984 = int32(192)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v62, int32(1), v984, int32(8850570), v22+int32(80))
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		goto L1
	} else {
		goto L305
	}
L305:
	;
	v994 = v984
	goto L301
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4))) = v1002
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 0, 4)))
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1006)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 36, 4))) = v1007
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 252, 4))) = v1010
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 0, 4)))
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 684, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4))) = v1013
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1608, 4))) = v1013
	v1018 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786+int32(46))), 0, 2))))
	if v1018&int32(16368) != 0 {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	goto L310
L308:
	;
	goto L309
L309:
	;
	v1094 = int32(0)
	v1096 = m.G0
	v1098 = v1096 - int32(32)
	m.G0 = v1098
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 4)))
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 644, 4)))
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 88, 4)))
	if base.Ui32(v1102) <= base.Ui32(v1103) {
		goto L346
	} else {
		goto L347
	}
L310:
	;
	v1022 = v786 + int32(280)
	v1024 = int32(0)
	v1028 = base.AtomicRmwCmpxchg32(m, v1022, v1024, v1024, int32(2147483647))
	goto L314
L311:
	;
	if v1028 != 0 {
		goto L317
	} else {
		goto L318
	}
L313:
	;
	goto L311
L314:
	;
	goto L316
L316:
	;
	goto L313
L317:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v1022)
	mBase = m.M
	v1034 = m.ExcPending
	if v1034 != 0 {
		goto L1
	} else {
		goto L320
	}
L318:
	;
	goto L319
L319:
	;
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 392, 4)))
	if v1035 == int32(0) {
		goto L321
	} else {
		goto L322
	}
L320:
	;
	goto L319
L321:
	;
	v1040 = F__ZnwmRKSt9nothrow_t(m, int32(56), int32(16489012))
	mBase = m.M
	v1041 = m.ExcPending
	if v1041 != 0 {
		goto L1
	} else {
		goto L324
	}
L322:
	;
	goto L323
L323:
	;
	goto L329
L324:
	;
	if v1040 != 0 {
		goto L325
	} else {
		goto L326
	}
L325:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 32, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 24, 8))) = int64(0)
	v1046, v1046__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1040, int32(8), v1046, v1046__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 48, 8))) = int64(-1)
	goto L327
L326:
	;
	goto L327
L327:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 392, 4))) = v1040
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F__Z22innobase_build_v_templPK5TABLEPK12dict_table_tP17dict_vcol_templ_tPK16dict_add_v_col_t(m, v1052, v786, v1040, int32(0))
	mBase = m.M
	v1055 = m.ExcPending
	if v1055 != 0 {
		goto L1
	} else {
		goto L328
	}
L328:
	;
	goto L323
L329:
	;
	goto L333
L330:
	;
	goto L309
L332:
	;
	goto L330
L333:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 4, 4)))
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 4)))
	v1068 = int32(1)
	v1072 = v1067 & int32(2147483647)
	if v1072 != v1068 {
		goto L335
	} else {
		goto L336
	}
L334:
	;
	if v1079 != 0 {
		goto L342
	} else {
		goto L343
	}
L335:
	;
	v1075 = v1067 - v1068
	goto L337
L336:
	;
	v1075 = int32(0)
	goto L337
L337:
	;
	if v1072 != int32(2147483647) {
		goto L338
	} else {
		goto L339
	}
L338:
	;
	v1079 = v1075
	goto L340
L339:
	;
	v1079 = int32(0)
	goto L340
L340:
	;
	v1081 = base.AtomicRmwCmpxchg32(m, v1022, int32(0), v1067, v1079)
	if v1081 != v1067 {
		goto L333
	} else {
		goto L341
	}
L341:
	;
	goto L334
L342:
	;
	goto L332
L343:
	;
	v1083 = int32(0)
	if base.B2i32(v1066 == v1083)&base.B2i32(v1083 <= v1067) != 0 {
		goto L342
	} else {
		goto L344
	}
L344:
	;
	F___wasilibc_futex_wake_wasix(m, v1022, v1072)
	mBase = m.M
	goto L342
L345:
	;
	m.G0 = v1098 + int32(32)
	if v1424 == int32(0) {
		goto L408
	} else {
		goto L409
	}
L346:
	;
	goto L350
L347:
	;
	goto L348
L348:
	;
	v1424 = int32(0)
	goto L345
L349:
	;
	goto L348
L350:
	;
	v1110 = v1094
	v1117 = v1094
	goto L354
L351:
	;
	goto L349
L352:
	;
	m.ExcPending = 0
	m.G0 = v1098
	F__ZSt9terminatev(m)
	mBase = m.M
	v1368 = m.ExcPending
	if v1368 != 0 {
		goto L1
	} else {
		goto L407
	}
L353:
	;
	v1337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322+v1117*int32(120))), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 16, 4))) = v1337
	F__Z15sql_print_errorPKcz(m, int32(8860687), v1098+int32(16))
	mBase = m.M
	v1343 = m.ExcPending
	if v1343 != 0 {
		goto L352
	} else {
		goto L406
	}
L354:
	;
	if base.Ui32(v1102) <= base.Ui32(v1117) {
		v1424 = int32(1)
		goto L345
	} else {
		goto L356
	}
L355:
	;
	v1313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 112, 4)))
	v1322 = v1314
	goto L353
L356:
	;
	v1127 = v1117 * int32(120)
	v1128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128)), 112, 4)))
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127+v1129)), 56, 4)))
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 92, 4)))
	if v1132 != 0 {
		goto L358
	} else {
		goto L359
	}
L357:
	;
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 112, 4)))
	v1149 = v1148 + v1127
	if v1146 == int32(0) {
		goto L367
	} else {
		goto L368
	}
L358:
	;
	v1133 = v1132
	goto L361
L359:
	;
	goto L360
L360:
	;
	v1146 = int32(0)
	goto L357
L361:
	;
	v1135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 37, 1))))
	if v1135&int32(16) != 0 {
		goto L363
	} else {
		goto L364
	}
L362:
	;
	goto L360
L363:
	;
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 60, 4)))
	if v1140 != 0 {
		v1133 = v1140
		goto L361
	} else {
		goto L366
	}
L364:
	;
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 12, 4)))
	v1139 = F_strcmp(m, v1138, v1131)
	mBase = m.M
	if v1139 != 0 {
		goto L363
	} else {
		goto L365
	}
L365:
	;
	v1146 = v1133
	goto L357
L366:
	;
	goto L362
L367:
	;
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 0, 4))) = v1152
	F__Z15sql_print_errorPKcz(m, int32(8828693), v1098)
	mBase = m.M
	v1156 = m.ExcPending
	if v1156 != 0 {
		goto L352
	} else {
		goto L370
	}
L368:
	;
	goto L369
L369:
	;
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 16, 4)))
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 28, 4)))
	if v1157 != v1158&int32(1023) {
		v1322 = v1148
		goto L353
	} else {
		goto L371
	}
L370:
	;
	goto L349
L371:
	;
	if v1157 != 0 {
		goto L373
	} else {
		goto L374
	}
L372:
	;
	goto L355
L373:
	;
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 72, 4)))
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 40, 4)))
	v1170 = v1162
	v1174 = v1166
	goto L376
L374:
	;
	goto L375
L375:
	;
	v1259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 24, 1))))
	if v1259&int32(128) != 0 {
		goto L397
	} else {
		goto L398
	}
L376:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 0, 4)))
	v1187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1186)), 4, 1))))
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 4)))
	v1191 = F__Z33get_innobase_type_from_mysql_typePjPK5Field(m, v1098+int32(28), v1190)
	mBase = m.M
	v1192 = m.ExcPending
	if v1192 != 0 {
		goto L352
	} else {
		goto L378
	}
L377:
	;
	goto L375
L378:
	;
	if v1187 == int32(8) {
		goto L372
	} else {
		goto L379
	}
L379:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 4)))
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 0, 4)))
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 244, 4)))
	v1198 = m.T0[v1197].(func(*base.Module, int32) int32)(m, v1195)
	mBase = m.M
	v1199 = m.ExcPending
	if v1199 != 0 {
		goto L352
	} else {
		goto L382
	}
L380:
	;
	v1219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174+int32(10))), 0, 1))))
	v1222 = int32(1)
	v1224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 24, 2))))
	if int32(base.Ui32(v1219)>>(uint(int32(6))%32))&v1222 != int32(base.Ui32(v1224)>>(uint(int32(7))%32))&v1222 {
		goto L372
	} else {
		goto L390
	}
L381:
	;
	v1215 = int32(3)
	goto L380
L382:
	;
	if v1198 != int32(247) {
		goto L383
	} else {
		goto L384
	}
L383:
	;
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 4)))
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 0, 4)))
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1203)), 244, 4)))
	v1205 = m.T0[v1204].(func(*base.Module, int32) int32)(m, v1202)
	mBase = m.M
	v1206 = m.ExcPending
	if v1206 != 0 {
		goto L352
	} else {
		goto L386
	}
L384:
	;
	goto L385
L385:
	;
	if v1187 != int32(3) {
		v1215 = v1191
		goto L380
	} else {
		goto L389
	}
L386:
	;
	if v1205 != int32(248) {
		v1215 = v1191
		goto L380
	} else {
		goto L387
	}
L387:
	;
	if v1187 == int32(3) {
		goto L381
	} else {
		goto L388
	}
L388:
	;
	v1215 = v1191
	goto L380
L389:
	;
	goto L381
L390:
	;
	if v1187 != v1215 {
		goto L391
	} else {
		goto L392
	}
L391:
	;
	if v1215 != int32(14) {
		goto L372
	} else {
		goto L394
	}
L392:
	;
	goto L393
L393:
	;
	v1238 = v1170 + int32(28)
	if v1238 != v1162+v1157*int32(28) {
		v1170 = v1238
		v1174 = v1174 + int32(12)
		goto L376
	} else {
		goto L396
	}
L394:
	;
	if v1187 != int32(5) {
		goto L372
	} else {
		goto L395
	}
L395:
	;
	goto L393
L396:
	;
	goto L377
L397:
	;
	v1266 = int32(-1)
	v1271 = v1146
	goto L400
L398:
	;
	v1294 = v1110
	goto L399
L399:
	;
	v1110 = v1294
	v1117 = v1117 + int32(1)
	goto L354
L400:
	;
	v1283 = v1266 + int32(1)
	v1284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 56, 4)))
	if v1284 != 0 {
		v1266 = v1283
		v1271 = v1284
		goto L400
	} else {
		goto L402
	}
L401:
	;
	if base.Ui32(v1283) < base.Ui32(v1110) {
		goto L403
	} else {
		goto L404
	}
L402:
	;
	goto L401
L403:
	;
	v1286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1600, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1600, 8))) = v1286 | int64(68719476736)
	goto L405
L404:
	;
	goto L405
L405:
	;
	v1294 = v1283
	goto L399
L406:
	;
	goto L351
L407:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L408:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4))) = l1
	F__Z15sql_print_errorPKcz(m, int32(8510985), v22-int32(-64))
	mBase = m.M
	v1437 = m.ExcPending
	if v1437 != 0 {
		goto L1
	} else {
		goto L411
	}
L409:
	;
	goto L410
L410:
	;
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1438)), 16, 4)))
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 92, 4)))
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1444)), 24, 4)))
	v1449 = base.B2i32(v1445&int32(16320) == int32(64))
	if v1445&int32(16320) == int32(64) {
		goto L412
	} else {
		goto L413
	}
L411:
	;
	goto L410
L412:
	;
	v1450 = int32(2)
	goto L414
L413:
	;
	v1450 = int32(0)
	goto L414
L414:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1438)), 16, 4))) = v1439&int32(-3) | v1450
	v1453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1608, 4)))
	if v1449 == int32(0) {
		goto L417
	} else {
		goto L418
	}
L415:
	;
	v1600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v1600
	v1602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 4, 4)))
	if v1603 == int32(0) {
		goto L457
	} else {
		goto L458
	}
L416:
	;
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 112, 4)))
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574+v1453*int32(120))), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v1578
	goto L415
L417:
	;
	if base.Ui32(v1453) < base.Ui32(int32(64)) {
		goto L416
	} else {
		goto L420
	}
L418:
	;
	goto L419
L419:
	;
	if v1453 != int32(64) {
		goto L451
	} else {
		goto L452
	}
L420:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 80, 4))) = int32(1)
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb(m, v62, v786, v1460, int32(0))
	mBase = m.M
	v1463 = m.ExcPending
	if v1463 != 0 {
		goto L1
	} else {
		goto L421
	}
L421:
	;
	v1464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1464)), 112, 4)))
	if v1465 != 0 {
		goto L422
	} else {
		goto L423
	}
L422:
	;
	v1466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 12, 4)))
	v1468 = v1466
	goto L424
L423:
	;
	v1468 = int32(0)
	goto L424
L424:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v1468
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1464)), 0, 4)))
	v1471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470)), 644, 4)))
	if v1471 == int32(0) {
		goto L415
	} else {
		goto L425
	}
L425:
	;
	v1477 = int32(56)
	v1478 = int32(0)
	v1480 = v1464
	goto L426
L426:
	;
	v1495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1495)), 4, 4)))
	if v1478 != int32(64) {
		goto L431
	} else {
		goto L432
	}
L427:
	;
	goto L415
L428:
	;
	v1537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1536)), 24, 1))))
	if v1537&int32(64) != 0 {
		goto L447
	} else {
		goto L448
	}
L429:
	;
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1496)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4))) = v1526
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 4))) = v1525
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4))) = v1478
	F__Z15sql_print_errorPKcz(m, int32(8511056), v22+int32(48))
	mBase = m.M
	v1534 = m.ExcPending
	if v1534 != 0 {
		goto L1
	} else {
		goto L446
	}
L430:
	;
	v1522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1500)), 0, 4)))
	v1525 = v1522
	goto L429
L431:
	;
	v1499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 112, 4)))
	v1500 = v1499 + v1477
	v1501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1500)), 0, 4)))
	v1502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1496)), 92, 4)))
	if v1502 != 0 {
		goto L435
	} else {
		goto L436
	}
L432:
	;
	goto L433
L433:
	;
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1496)), 92, 4)))
	if v1520 != 0 {
		v1535 = v1480
		v1536 = v1520
		goto L428
	} else {
		goto L445
	}
L434:
	;
	if v1516 == int32(0) {
		goto L430
	} else {
		goto L444
	}
L435:
	;
	v1503 = v1502
	goto L438
L436:
	;
	goto L437
L437:
	;
	v1516 = int32(0)
	goto L434
L438:
	;
	v1505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503)), 37, 1))))
	if v1505&int32(16) != 0 {
		goto L440
	} else {
		goto L441
	}
L439:
	;
	goto L437
L440:
	;
	v1510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503)), 60, 4)))
	if v1510 != 0 {
		v1503 = v1510
		goto L438
	} else {
		goto L443
	}
L441:
	;
	v1508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503)), 12, 4)))
	v1509 = F_strcmp(m, v1508, v1501)
	mBase = m.M
	if v1509 != 0 {
		goto L440
	} else {
		goto L442
	}
L442:
	;
	v1516 = v1503
	goto L434
L443:
	;
	goto L439
L444:
	;
	v1519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1535 = v1519
	v1536 = v1516
	goto L428
L445:
	;
	v1525 = int32(8761110)
	goto L429
L446:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L447:
	;
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1535)), 112, 4)))
	v1544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540+v1477-int32(44))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v1544
	goto L449
L448:
	;
	goto L449
L449:
	;
	v1549 = v1478 + int32(1)
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1535)), 0, 4)))
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1550)), 644, 4)))
	if base.Ui32(v1549) < base.Ui32(v1551) {
		v1477 = v1477 + int32(120)
		v1478 = v1549
		v1480 = v1535
		goto L426
	} else {
		goto L450
	}
L450:
	;
	goto L427
L451:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 80, 4))) = int32(2)
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb(m, v62, v786, v1557, int32(0))
	mBase = m.M
	v1560 = m.ExcPending
	if v1560 != 0 {
		goto L1
	} else {
		goto L454
	}
L452:
	;
	goto L453
L453:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(6)
	v1563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if v1563 == int32(64) {
		goto L415
	} else {
		goto L455
	}
L454:
	;
	goto L453
L455:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v1563
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = l1
	F__Z17sql_print_warningPKcz(m, int32(8860530), v22+int32(32))
	mBase = m.M
	v1572 = m.ExcPending
	if v1572 != 0 {
		goto L1
	} else {
		goto L456
	}
L456:
	;
	goto L415
L457:
	;
	v2086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v2087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2086)), 0, 4)))
	v2088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2087)), 644, 4)))
	if v2088 != 0 {
		goto L597
	} else {
		goto L598
	}
L458:
	;
	v1606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 36, 4)))
	if v1606&int32(16384) != 0 {
		goto L457
	} else {
		goto L459
	}
L459:
	;
	if v1606&int32(8388608) != 0 {
		goto L457
	} else {
		goto L460
	}
L460:
	;
	v1611 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 48, 2))))
	if v1611&int32(1023) != 0 {
		goto L457
	} else {
		goto L461
	}
L461:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 132, 4)))
	if v1615 == int32(0) {
		goto L457
	} else {
		goto L462
	}
L462:
	;
	v1618 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1615)), 100, 2))))
	if v1618 == int32(0) {
		goto L464
	} else {
		goto L465
	}
L463:
	;
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 0, 4)))
	goto L483
L464:
	;
	v1713 = int32(0)
	goto L463
L465:
	;
	goto L466
L466:
	;
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1615)), 12, 4)))
	v1623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 116, 4)))
	v1624 = int32(0)
	if v1618 != int32(1) {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	v1634 = v1623
	v1639 = v1624
	v1640 = v1624
	goto L470
L468:
	;
	v1683 = v1624
	v1684 = v1624
	goto L469
L469:
	;
	v1698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1623+v1684<<(uint(int32(2))%32))), 0, 4)))
	v1699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1698)), 124, 4)))
	if v1699 != 0 {
		goto L480
	} else {
		goto L481
	}
L470:
	;
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1634)), 0, 4)))
	v1653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 124, 4)))
	if v1653 != 0 {
		goto L472
	} else {
		goto L473
	}
L471:
	;
	if v1618&int32(1) == int32(0) {
		v1713 = v1670
		goto L463
	} else {
		goto L479
	}
L472:
	;
	v1654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1653)), 4, 4)))
	v1658 = base.B2i32(v1654 == int32(1))
	goto L474
L473:
	;
	v1658 = int32(1)
	goto L474
L474:
	;
	v1662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1634+int32(4))), 0, 4)))
	v1663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 124, 4)))
	if v1663 != 0 {
		goto L475
	} else {
		goto L476
	}
L475:
	;
	v1664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1663)), 4, 4)))
	v1667 = base.B2i32(v1664 == int32(1))
	goto L477
L476:
	;
	v1667 = int32(1)
	goto L477
L477:
	;
	v1670 = v1667 + (v1658 + v1639)
	v1672 = v1640 + int32(2)
	if v1618&int32(65534) != v1672 {
		v1634 = v1634 + int32(8)
		v1639 = v1670
		v1640 = v1672
		goto L470
	} else {
		goto L478
	}
L478:
	;
	goto L471
L479:
	;
	v1683 = v1670
	v1684 = v1672
	goto L469
L480:
	;
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1699)), 4, 4)))
	v1704 = base.B2i32(v1700 == int32(1))
	goto L482
L481:
	;
	v1704 = int32(1)
	goto L482
L482:
	;
	v1713 = v1704 + v1683
	goto L463
L483:
	;
	v1727 = v1603 + int32(256)
	v1734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 0, 1))))
	if v1734&int32(15) == int32(0) {
		goto L487
	} else {
		goto L488
	}
L484:
	;
	if v1875 != 0 {
		goto L533
	} else {
		goto L534
	}
L486:
	;
	goto L484
L487:
	;
	v1740 = int32(10)
	v1742 = base.AtomicRmwCmpxchg32(m, v1727, int32(4), int32(0), v1740)
	v1875 = v1742 & v1740
	goto L486
L488:
	;
	goto L489
L489:
	;
	v1745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 0, 4)))
	v1746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 4, 4)))
	v1748 = v1746 & int32(1073741823)
	v1749 = m.G1
	v1752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1749+int32(4))), 0, 4)))
	v1753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 20, 4)))
	if v1748 != v1753 {
		goto L494
	} else {
		goto L495
	}
L490:
	;
	v1875 = v1868
	goto L486
L491:
	;
	v1868 = v1862
	goto L490
L492:
	;
	v1838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 16, 4))) = v1838
	v1841 = v1752 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 12, 4))) = v1841
	v1844 = v1603 + int32(272)
	if v1838 != v1841 {
		goto L529
	} else {
		goto L530
	}
L493:
	;
	v1825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 8, 4)))
	if v1825 == int32(0) {
		v1835 = v1822
		goto L492
	} else {
		goto L525
	}
L494:
	;
	v1778 = int32(56)
	if v1748 == int32(1073741822) {
		v1862 = v1778
		goto L491
	} else {
		goto L501
	}
L495:
	;
	if v1745&int32(8) == int32(0) {
		goto L496
	} else {
		goto L497
	}
L496:
	;
	if v1745&int32(3) != int32(1) {
		goto L494
	} else {
		goto L499
	}
L497:
	;
	v1759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 20, 4)))
	if int32(0) <= v1759 {
		goto L496
	} else {
		goto L498
	}
L498:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 20, 4))) = int32(0)
	v1822 = v1746 & int32(1073741824)
	goto L493
L499:
	;
	v1771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v1771) {
		v1862 = int32(6)
		goto L491
	} else {
		goto L500
	}
L500:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 20, 4))) = v1771 + int32(1)
	v1868 = int32(0)
	goto L490
L501:
	;
	if v1748 == int32(0) {
		goto L503
	} else {
		goto L504
	}
L502:
	;
	if v1745&int32(128) != 0 {
		goto L508
	} else {
		goto L509
	}
L503:
	;
	if v1746 == int32(0) {
		goto L502
	} else {
		goto L506
	}
L504:
	;
	goto L505
L505:
	;
	v1868 = int32(10)
	goto L490
L506:
	;
	if v1745&int32(4) != 0 {
		goto L502
	} else {
		goto L507
	}
L507:
	;
	goto L505
L508:
	;
	v1790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 76, 4)))
	if v1790 == int32(0) {
		goto L511
	} else {
		goto L512
	}
L509:
	;
	v1803 = v1753
	goto L510
L510:
	;
	v1808 = base.AtomicRmwCmpxchg32(m, v1727, int32(4), v1746, v1803|v1746&int32(1073741824))
	if v1746 != v1808 {
		goto L517
	} else {
		goto L518
	}
L511:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 76, 4))) = int32(-12)
	goto L513
L512:
	;
	goto L513
L513:
	;
	v1795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 80, 4))) = v1603 + int32(272)
	if v1795 != 0 {
		goto L514
	} else {
		goto L515
	}
L514:
	;
	v1801 = v1753 | int32(-2147483648)
	goto L516
L515:
	;
	v1801 = v1753
	goto L516
L516:
	;
	v1803 = v1801
	goto L510
L517:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 80, 4))) = int32(0)
	v1812 = int32(12)
	if v1745&v1812 == v1812 {
		goto L520
	} else {
		goto L521
	}
L518:
	;
	goto L519
L519:
	;
	if v1745&int32(8) == int32(0) {
		v1835 = v1746
		goto L492
	} else {
		goto L524
	}
L520:
	;
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 8, 4)))
	if v1816 != 0 {
		v1862 = v1778
		goto L491
	} else {
		goto L523
	}
L521:
	;
	goto L522
L522:
	;
	v1868 = int32(10)
	goto L490
L523:
	;
	goto L522
L524:
	;
	v1822 = v1746
	goto L493
L525:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 80, 4))) = int32(0)
	if v1745&int32(4) != 0 {
		goto L526
	} else {
		goto L527
	}
L526:
	;
	v1834 = int32(56)
	goto L528
L527:
	;
	v1834 = int32(10)
	goto L528
L528:
	;
	v1868 = v1834
	goto L490
L529:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1838-int32(4))), 0, 4))) = v1844
	goto L531
L530:
	;
	goto L531
L531:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 72, 4))) = v1844
	v1850 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 80, 4))) = v1850
	if v1835 == v1850 {
		v1862 = v1850
		goto L491
	} else {
		goto L532
	}
L532:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 20, 4))) = int32(0)
	v1862 = int32(62)
	goto L491
L533:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v1727)
	mBase = m.M
	v1880 = m.ExcPending
	if v1880 != 0 {
		goto L1
	} else {
		goto L536
	}
L534:
	;
	goto L535
L535:
	;
	v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 92, 4)))
	goto L539
L536:
	;
	goto L535
L537:
	;
	v2003 = (v1999 + int32(1)) & int32(1023)
	v2004 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 48, 2))))
	v2007 = v2003 | v2004&int32(64512)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 48, 2))) = uint16(v2007)
	if v2003 == int32(0) {
		goto L568
	} else {
		goto L569
	}
L539:
	;
	goto L540
L540:
	;
	v1890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 16, 4)))
	v1891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1890)), 52, 4)))
	v1894 = v1891 + v1713*int32(20)
	v1895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 24, 1))))
	if v1895&int32(64) != 0 {
		goto L542
	} else {
		goto L543
	}
L541:
	;
	v1999 = v1989
	goto L537
L542:
	;
	v1898 = int32(-1)
	v1899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 28, 4)))
	v1903 = int32(base.Ui32(v1899)>>(uint(int32(20))%32)) & int32(1023)
	if v1903 == int32(0) {
		v1989 = v1898
		goto L541
	} else {
		goto L545
	}
L543:
	;
	goto L544
L544:
	;
	v1928 = int32(-1)
	v1931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887+int32(32))), 0, 4)))
	v1933 = v1931 & int32(1023)
	if v1933 == int32(0) {
		v1989 = v1928
		goto L541
	} else {
		goto L552
	}
L545:
	;
	v1906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 40, 4)))
	v1908 = v1906
	v1909 = int32(0)
	goto L546
L546:
	;
	v1918 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908+int32(8))), 0, 2))))
	if v1918&int32(4095) != 0 {
		goto L548
	} else {
		goto L549
	}
L547:
	;
	v1989 = v1898
	goto L541
L548:
	;
	v1926 = v1909 + int32(1)
	if v1903 != v1926 {
		v1908 = v1908 + int32(12)
		v1909 = v1926
		goto L546
	} else {
		goto L551
	}
L549:
	;
	v1921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 0, 4)))
	if v1921 != v1894 {
		goto L548
	} else {
		goto L550
	}
L550:
	;
	v1999 = v1909
	goto L537
L551:
	;
	goto L547
L552:
	;
	goto L554
L554:
	;
	goto L555
L555:
	;
	v1961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 40, 4)))
	v1963 = v1961
	v1964 = int32(0)
	goto L562
L562:
	;
	v1971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1963)), 0, 4)))
	if v1894 != v1971 {
		goto L564
	} else {
		goto L565
	}
L563:
	;
	v1989 = v1928
	goto L541
L564:
	;
	v1981 = v1964 + int32(1)
	if v1933 != v1981 {
		v1963 = v1963 + int32(12)
		v1964 = v1981
		goto L562
	} else {
		goto L567
	}
L565:
	;
	v1975 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1963+int32(8))), 0, 2))))
	if v1975&int32(4095) != 0 {
		goto L564
	} else {
		goto L566
	}
L566:
	;
	v1999 = v1964
	goto L537
L567:
	;
	goto L563
L568:
	;
	goto L594
L569:
	;
	v2011 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 320, 8)))
	if v2011 != int64(0) {
		goto L568
	} else {
		goto L570
	}
L570:
	;
	v2015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if base.Ui32(int32(4)) < base.Ui32(v2015) {
		goto L568
	} else {
		goto L571
	}
L571:
	;
	v2019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1615)), 0, 4)))
	v2020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2019)), 216, 4)))
	v2021 = m.T0[v2020].(func(*base.Module, int32) int32)(m, v1615)
	mBase = m.M
	v2022 = m.ExcPending
	if v2022 != 0 {
		goto L1
	} else {
		goto L588
	}
L572:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 320, 8))) = v2058
	goto L568
L573:
	;
	v2058 = int64(-1)
	goto L572
L574:
	;
	v2052 = v2050 + int64(1)
	if v2052 != int64(0) {
		v2058 = v2052
		goto L572
	} else {
		goto L593
	}
L575:
	;
	v2045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1725)), 420, 4)))
	v2046 = F__Z30btr_read_autoinc_with_fallbackPK12dict_table_tjmy(m, v1603, v1713, v2045, v2044)
	mBase = m.M
	v2047 = m.ExcPending
	if v2047 != 0 {
		goto L1
	} else {
		goto L591
	}
L576:
	;
	v2044 = int64(127)
	goto L575
L577:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706166), int32(5674))
	mBase = m.M
	v2042 = m.ExcPending
	if v2042 != 0 {
		goto L1
	} else {
		goto L590
	}
L578:
	;
	v2044 = int64(9007199254740992)
	goto L575
L579:
	;
	v2044 = int64(16777216)
	goto L575
L580:
	;
	v2044 = int64(9223372036854775807)
	goto L575
L581:
	;
	v2031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1725)), 420, 4)))
	v2033 = F__Z30btr_read_autoinc_with_fallbackPK12dict_table_tjmy(m, v1603, v1713, v2031, int64(-1))
	mBase = m.M
	v2034 = m.ExcPending
	if v2034 != 0 {
		goto L1
	} else {
		goto L589
	}
L582:
	;
	v2044 = int64(2147483647)
	goto L575
L583:
	;
	v2044 = int64(4294967295)
	goto L575
L584:
	;
	v2044 = int64(8388607)
	goto L575
L585:
	;
	v2044 = int64(16777215)
	goto L575
L586:
	;
	v2044 = int64(32767)
	goto L575
L587:
	;
	v2044 = int64(65535)
	goto L575
L588:
	;
	switch v2021 - int32(2) {
	case 0:
		v2044 = int64(255)
		goto L575
	case 1:
		goto L586
	case 2:
		goto L582
	case 3:
		goto L579
	case 4:
		goto L578
	default:
		goto L577
	case 6:
		goto L587
	case 7:
		goto L583
	case 8:
		goto L580
	case 9:
		goto L581
	case 10:
		goto L584
	case 11:
		goto L585
	case 12:
		goto L576
	}
L589:
	;
	v2050 = v2033
	goto L574
L590:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L591:
	;
	if base.Ui64(v2044) < base.Ui64(v2046) {
		goto L573
	} else {
		goto L592
	}
L592:
	;
	v2050 = v2046
	goto L574
L593:
	;
	goto L573
L594:
	;
	v2063 = F___pthread_mutex_unlock(m, v1727)
	mBase = m.M
	goto L595
L595:
	;
	goto L457
L597:
	;
	v2092 = int32(0)
	v2093 = int32(68)
	v2097 = v2086
	v2098 = v2087
	goto L600
L598:
	;
	goto L599
L599:
	;
	v2196 = int32(0)
	v2198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755692, 0, 4)))
	v2200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755700, 0, 4)))
	v2201 = m.T0[v2200].(func(*base.Module, int32, int32) int32)(m, v62, v2198)
	mBase = m.M
	v2202 = m.ExcPending
	if v2202 != 0 {
		goto L1
	} else {
		goto L625
	}
L600:
	;
	v2110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2097)), 112, 4)))
	v2111 = v2110 + v2093
	v2114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2111-int32(67))), 0, 1))))
	if v2114&int32(64) != 0 {
		goto L602
	} else {
		goto L603
	}
L601:
	;
	goto L599
L602:
	;
	v2117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v2118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2117)), 4, 4)))
	if v2092 != int32(64) {
		goto L608
	} else {
		goto L609
	}
L603:
	;
	v2169 = v2097
	v2170 = v2098
	goto L604
L604:
	;
	v2174 = v2092 + int32(1)
	v2175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2170)), 644, 4)))
	if base.Ui32(v2174) < base.Ui32(v2175) {
		v2092 = v2174
		v2093 = v2093 + int32(120)
		v2097 = v2169
		v2098 = v2170
		goto L600
	} else {
		goto L624
	}
L605:
	;
	v2162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2093+v2159)), 0, 4)))
	v2163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2162)), 8, 4)))
	v2164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2163)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2160)), 44, 4))) = v2164
	v2166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v2167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 0, 4)))
	v2169 = v2166
	v2170 = v2167
	goto L604
L606:
	;
	v2150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2118)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v2150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v2149
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v2092
	F__Z15sql_print_errorPKcz(m, int32(8511056), v22+int32(16))
	mBase = m.M
	v2158 = m.ExcPending
	if v2158 != 0 {
		goto L1
	} else {
		goto L623
	}
L607:
	;
	v2147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2111-int32(12))), 0, 4)))
	v2149 = v2147
	goto L606
L608:
	;
	v2123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2111-int32(12))), 0, 4)))
	v2124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2118)), 92, 4)))
	if v2124 != 0 {
		goto L612
	} else {
		goto L613
	}
L609:
	;
	goto L610
L610:
	;
	v2143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2118)), 92, 4)))
	if v2143 != 0 {
		v2159 = v2110
		v2160 = v2143
		goto L605
	} else {
		goto L622
	}
L611:
	;
	if v2138 == int32(0) {
		goto L607
	} else {
		goto L621
	}
L612:
	;
	v2125 = v2124
	goto L615
L613:
	;
	goto L614
L614:
	;
	v2138 = int32(0)
	goto L611
L615:
	;
	v2127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2125)), 37, 1))))
	if v2127&int32(16) != 0 {
		goto L617
	} else {
		goto L618
	}
L616:
	;
	goto L614
L617:
	;
	v2132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2125)), 60, 4)))
	if v2132 != 0 {
		v2125 = v2132
		goto L615
	} else {
		goto L620
	}
L618:
	;
	v2130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2125)), 12, 4)))
	v2131 = F_strcmp(m, v2130, v2123)
	mBase = m.M
	if v2131 != 0 {
		goto L617
	} else {
		goto L619
	}
L619:
	;
	v2138 = v2125
	goto L611
L620:
	;
	goto L616
L621:
	;
	v2141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v2142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2141)), 112, 4)))
	v2159 = v2142
	v2160 = v2138
	goto L605
L622:
	;
	v2149 = int32(8761110)
	goto L606
L623:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L624:
	;
	goto L601
L625:
	;
	v2203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2201)), 0, 1))))
	if v2203 != 0 {
		v2229 = v2196
		goto L20
	} else {
		goto L626
	}
L626:
	;
	v2206 = F__ZN11ha_innobase8info_lowEjb(m, l0, int32(282), int32(0))
	mBase = m.M
	v2207 = m.ExcPending
	if v2207 != 0 {
		goto L1
	} else {
		goto L627
	}
L627:
	;
	v2229 = v2196
	goto L20
L628:
	;
	v2210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 36, 4))) = v2210 | int32(8388608)
	v2214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 48, 2))))
	v2216 = v2214 | int32(2048)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 48, 2))) = uint16(v2216)
	v2220 = base.AtomicRmwSub32(m, v786, int32(352), int32(1))
	v2221 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2221)), 0, 4))) = int32(44)
	v2229 = int32(145)
	goto L20
}
func F__ZN11ha_innobase7analyzeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v8 = F__ZN11ha_innobase8info_lowEjb(m, l0, int32(28), int32(1))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v12 = int32(-2)
		} else {
			v12 = int32(0)
		}
		return v12
	}
}
func F__ZN11ha_innobase7ft_initEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
		if v6 != 0 {
			v9 = v6
		} else {
			v8 = F__current_thd(m)
			mBase = m.M
			v9 = v8
		}
	} else {
		v8 = F__current_thd(m)
		mBase = m.M
		v9 = v8
	}
	v10 = F__ZL16check_trx_existsP3THD(m, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v15 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v10, int32(112), 4)))))
		switch v15 {
		case 0:
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1594, 1))) = uint8(v16)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
			if v19 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(0)
			} else {
			}
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1621, 1))) = uint8(v22)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 1))))
			if v26&int32(2) != 0 {
				v30 = int32(64)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1608, 4)))
				v30 = v29
			}
			v31 = F__ZN11ha_innobase19change_active_indexEj(m, l0, v30)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				if v31 != 0 {
					v33 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1621, 1))) = uint8(v33)
				} else {
				}
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 112, 4))) = int32(0)
				v38 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1612, 1))) = uint8(v38)
				v40 = v31
				return v40
			}
		default:
			v40 = int32(200)
			return v40
		case 2:
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
			if v19 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(0)
			} else {
			}
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1621, 1))) = uint8(v22)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 1))))
			if v26&int32(2) != 0 {
				v30 = int32(64)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1608, 4)))
				v30 = v29
			}
			v31 = F__ZN11ha_innobase19change_active_indexEj(m, l0, v30)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				if v31 != 0 {
					v33 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1621, 1))) = uint8(v33)
				} else {
				}
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 112, 4))) = int32(0)
				v38 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1612, 1))) = uint8(v38)
				v40 = v31
				return v40
			}
		}
	}
}
func F__ZN11ha_sequence11print_errorEim(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 352, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 344, 4)))
	switch l1 - int32(195) {
	case 0:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v12
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v13
		F_my_error(m, int32(4085), l2, v9)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			m.G0 = v9 + int32(48)
			return
		}
	case 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v12
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v13
		F_my_error(m, int32(4084), l2, v9+int32(16))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			m.G0 = v9 + int32(48)
			return
		}
	default:
		if l1 == int32(131) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v12
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v13
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(8784691)
			F_my_error(m, int32(1031), int32(0), v9+int32(32))
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return
			} else {
				m.G0 = v9 + int32(48)
				return
			}
		} else {
			if l1 != int32(4093) {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 4)))
				m.T0[v49].(func(*base.Module, int32, int32, int32))(m, v47, l1, l2)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return
				} else {
					m.G0 = v9 + int32(48)
					return
				}
			} else {
				v21 = int32(0)
				F_my_error(m, int32(4093), v21, v21)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return
				} else {
					m.G0 = v9 + int32(48)
					return
				}
			}
		}
	}
}
func F__ZN11ha_sequence8positionEPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 316, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, v3, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZN11ha_sequence8rnd_initEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 640, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, v3, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN11ha_sequence9write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int64
	_ = v21
	var v27 int64
	_ = v27
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v74 int64
	_ = v74
	var v79 int64
	_ = v79
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int64
	_ = v89
	var v90 int32
	_ = v90
	var v94 int64
	_ = v94
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v108 int64
	_ = v108
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v113 int64
	_ = v113
	var v117 int64
	_ = v117
	var v123 int64
	_ = v123
	var v129 int32
	_ = v129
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
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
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
	var v258 int32
	_ = v258
	var v261 int64
	_ = v261
	var v262 int64
	_ = v262
	var v266 int64
	_ = v266
	var v271 int64
	_ = v271
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int64
	_ = v281
	var v282 int32
	_ = v282
	var v286 int64
	_ = v286
	var v292 int64
	_ = v292
	var v293 int64
	_ = v293
	var v295 int64
	_ = v295
	var v300 int64
	_ = v300
	var v302 int64
	_ = v302
	var v303 int64
	_ = v303
	var v305 int64
	_ = v305
	var v309 int64
	_ = v309
	var v315 int64
	_ = v315
	var v321 int32
	_ = v321
	var v324 int64
	_ = v324
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int64
	_ = v367
	var v368 int64
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v450 int32
	_ = v450
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(160)
	m.G0 = v11
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 140, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 8))) = int64(34359738368)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 1))) = uint8(v3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 1))) = uint8(v3)
	v21 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 8))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 8))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8))) = int64(1000)
	v27 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 8))) = v27
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8))) = v27
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = int64(9223372036854775806)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = v27
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1209, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 1))) = uint8(v43)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 164, 4)))
	if v46 != int32(3) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(160)
	return v450
L2:
	;
	switch v46 - int32(1) {
	case 0:
		goto L6
	case 1:
		goto L5
	default:
		v450 = int32(131)
		goto L1
	}
L3:
	;
	goto L4
L4:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 1))))
	if v143 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L5:
	;
	F__ZN19sequence_definition11read_fieldsEP5TABLE(m, v11, v41)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L7
	} else {
		goto L9
	}
L6:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 648, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32) int32)(m, v52, l1)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v450 = v55
	goto L1
L9:
	;
	v63 = F__ZN19sequence_definition16check_and_adjustEP3THDbb(m, v11, v42, int32(0), int32(1))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v63 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v450 = int32(195)
	goto L1
L12:
	;
	goto L13
L13:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	base.MemoryCopy(m, v66, v11, int32(160))
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8)))
	v70 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 152, 8))) = v69
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 144, 8))) = v74
	if v74 == v70 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v129 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 160, 1))) = uint8(v129)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 648, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32, int32) int32)(m, v131, l1)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L7
	} else {
		goto L32
	}
L15:
	;
	v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27403172, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 144, 8))) = v79
	if v79 != int64(1) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403176, 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403172, 0, 4)))
	v87 = base.I32_rem_u_s(v84, v86)
	v89 = base.I64_extend_i32_u(v87)
	goto L20
L19:
	;
	v89 = v70
	goto L20
L20:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 140, 1))))
	if v90 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 152, 8))) = v123
	goto L17
L22:
	;
	v123 = v117 + int64(1)
	goto L21
L23:
	;
	v94 = base.I64_rem_s(v69, v79)
	v100 = base.I64_rem_s(v79+v89-(v94+v94>>(uint(int64(63))%64)&v79), v79)
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 8)))
	if v101 < v69 {
		v117 = v101
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v108 = base.I64_rem_u_s(v69, v79)
	v110 = base.I64_rem_s(v79+v89-v108, v79)
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 8)))
	if base.Ui64(v111) < base.Ui64(v69) {
		v117 = v111
		goto L22
	} else {
		goto L29
	}
L26:
	;
	v103 = v69 + v100
	if v101 < v103 {
		v117 = v101
		goto L22
	} else {
		goto L27
	}
L27:
	;
	if v101-v100 < v69 {
		v117 = v101
		goto L22
	} else {
		goto L28
	}
L28:
	;
	v123 = v103
	goto L21
L29:
	;
	v113 = v69 + v110
	if base.Ui64(v111) < base.Ui64(v113) {
		v117 = v111
		goto L22
	} else {
		goto L30
	}
L30:
	;
	if base.Ui64(v69) <= base.Ui64(v111-v110) {
		v123 = v113
		goto L21
	} else {
		goto L31
	}
L31:
	;
	v117 = v111
	goto L22
L32:
	;
	if v134 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 164, 4))) = int32(3)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v141 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 1))) = uint8(v141)
	v450 = v134
	goto L1
L36:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 9936, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 32, 4))) = v147 | int32(16)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 552, 4)))
	if v153 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 656, 4)))
	v252 = m.T0[v251].(func(*base.Module, int32, int32) int32)(m, v249, l1)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L7
	} else {
		goto L76
	}
L39:
	;
	v164 = v151
	goto L41
L40:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 664, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2128, 4)))
	v160 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, v42+int32(296), v156, int32(9), base.F64_convert_i32_u(v158))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L7
	} else {
		goto L42
	}
L41:
	;
	F__ZN19sequence_definition11read_fieldsEP5TABLE(m, v11, v164)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L7
	} else {
		goto L46
	}
L42:
	;
	if v160 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v450 = int32(1205)
	goto L1
L44:
	;
	goto L45
L45:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v164 = v163
	goto L41
L46:
	;
	v169 = F__ZN19sequence_definition16check_and_adjustEP3THDbb(m, v11, v42, int32(0), int32(1))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L7
	} else {
		goto L47
	}
L47:
	;
	if v169 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v450 = int32(195)
	goto L1
L49:
	;
	goto L50
L50:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v175 = v173 + int32(168)
	v178 = F___pthread_rwlock_trywrlock(m, v175)
	mBase = m.M
	if v178 != int32(10) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4)))
	v245 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 1248, 1))) = uint8(v245)
	goto L38
L52:
	;
	goto L51
L53:
	;
	v183 = int32(-100)
	goto L54
L54:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	if v185 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v198 = F___pthread_rwlock_trywrlock(m, v175)
	mBase = m.M
	if v198 != int32(10) {
		goto L52
	} else {
		goto L62
	}
L56:
	;
	goto L55
L57:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	if v188 != 0 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v189 = base.AtomicFence(m)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	if v190 == int32(0) {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	if v193 != 0 {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v194 = base.AtomicFence(m)
	v196 = v183 + int32(2)
	if v196 != 0 {
		v183 = v196
		goto L54
	} else {
		goto L61
	}
L61:
	;
	goto L56
L62:
	;
	goto L63
L63:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	if v204 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L52
L65:
	;
	v238 = F___pthread_rwlock_trywrlock(m, v175)
	mBase = m.M
	if v238 == int32(10) {
		goto L63
	} else {
		goto L75
	}
L66:
	;
	goto L67
L67:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	v214 = base.AtomicRmwCmpxchg32(m, v175, int32(4), v210, v210+int32(1))
	if v210 != v214 {
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v217 = v204 | int32(-2147483648)
	v219 = base.AtomicRmwCmpxchg32(m, v175, int32(0), v204, v217)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 4)))
	v221 = F___timedwait(m, v175, v217)
	mBase = m.M
	goto L70
L69:
	;
	goto L68
L70:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	v229 = base.AtomicRmwCmpxchg32(m, v175, int32(4), v225, v225-int32(1))
	if v225 != v229 {
		goto L70
	} else {
		goto L72
	}
L71:
	;
	if v221 == int32(0) {
		goto L65
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	if v221 != int32(27) {
		goto L52
	} else {
		goto L74
	}
L74:
	;
	goto L65
L75:
	;
	goto L64
L76:
	;
	if v252 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	if v143 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v400 = v252
	goto L79
L79:
	;
	v404 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 1))) = uint8(v404)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 160, 1))) = uint8(v404)
	if v143 != 0 {
		v450 = v400
		goto L1
	} else {
		goto L128
	}
L80:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	base.MemoryCopy(m, v258, v11, int32(160))
	v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 8)))
	v262 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 152, 8))) = v261
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 144, 8))) = v266
	if v266 == v262 {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	goto L82
L82:
	;
	v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 8))) = v324 + int64(1)
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 1))))
	if v329 != int32(1) {
		v399 = int32(0)
		goto L101
	} else {
		goto L102
	}
L83:
	;
	v321 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 160, 1))) = uint8(v321)
	goto L82
L84:
	;
	v271 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27403172, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 144, 8))) = v271
	if v271 != int64(1) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	goto L83
L87:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403176, 0, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403172, 0, 4)))
	v279 = base.I32_rem_u_s(v276, v278)
	v281 = base.I64_extend_i32_u(v279)
	goto L89
L88:
	;
	v281 = v262
	goto L89
L89:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 140, 1))))
	if v282 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 152, 8))) = v315
	goto L86
L91:
	;
	v315 = v309 + int64(1)
	goto L90
L92:
	;
	v286 = base.I64_rem_s(v261, v271)
	v292 = base.I64_rem_s(v271+v281-(v286+v286>>(uint(int64(63))%64)&v271), v271)
	v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 16, 8)))
	if v293 < v261 {
		v309 = v293
		goto L91
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v300 = base.I64_rem_u_s(v261, v271)
	v302 = base.I64_rem_s(v271+v281-v300, v271)
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 16, 8)))
	if base.Ui64(v303) < base.Ui64(v261) {
		v309 = v303
		goto L91
	} else {
		goto L98
	}
L95:
	;
	v295 = v261 + v292
	if v293 < v295 {
		v309 = v293
		goto L91
	} else {
		goto L96
	}
L96:
	;
	if v293-v292 < v261 {
		v309 = v293
		goto L91
	} else {
		goto L97
	}
L97:
	;
	v315 = v295
	goto L90
L98:
	;
	v305 = v261 + v302
	if base.Ui64(v303) < base.Ui64(v305) {
		v309 = v303
		goto L91
	} else {
		goto L99
	}
L99:
	;
	if base.Ui64(v261) <= base.Ui64(v303-v302) {
		v315 = v305
		goto L90
	} else {
		goto L100
	}
L100:
	;
	v309 = v303
	goto L91
L101:
	;
	v400 = v399
	goto L79
L102:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1210, 1))))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 32, 4)))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 9624, 1))))
	if v335 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v342 = F__ZN3THD21binlog_setup_trx_dataEv(m, v334)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L7
	} else {
		goto L107
	}
L104:
	;
	v336 = F__ZN3THD23binlog_write_table_mapsEv(m, v334)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L7
	} else {
		goto L105
	}
L105:
	;
	if v336 == int32(0) {
		goto L103
	} else {
		goto L106
	}
L106:
	;
	v399 = int32(161)
	goto L101
L107:
	;
	if v342 == int32(0) {
		v399 = int32(128)
		goto L101
	} else {
		goto L108
	}
L108:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 1904, 4)))
	v353 = int32(1)
	v354 = (int32(base.Ui32(v349)>>(uint(int32(25))%32)) | v332) & v353
	if v354 != 0 {
		v381 = v353
		goto L110
	} else {
		goto L111
	}
L109:
	;
	if v384 != 0 {
		goto L121
	} else {
		goto L122
	}
L110:
	;
	v384 = v381
	goto L109
L111:
	;
	v358 = F_thd_get_ha_data(m, v334, int32(27471048))
	mBase = m.M
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 9620, 4)))
	if v359 == int32(2) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v384 = int32(0)
	goto L109
L113:
	;
	goto L114
L114:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 2455, 1))))
	if v363 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v384 = int32(0)
	goto L109
L116:
	;
	goto L117
L117:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 496, 4)))
	if v365 != 0 {
		v381 = v353
		goto L110
	} else {
		goto L118
	}
L118:
	;
	v367 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 528, 4))))
	v368 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 272, 8)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 312, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 304, 4)))
	if v367 == v368+base.I64_extend_i32_s(v369-v370) {
		v381 = int32(0)
		goto L110
	} else {
		goto L119
	}
L119:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 500, 1))))
	v381 = base.B2i32(v375&int32(10) != int32(0))
	goto L110
L120:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 2324, 4)))
	v392 = m.T0[int32(3203)].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v334, v333, int32(27466696), v342+v387, v354, v389, int32(0), l1)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L7
	} else {
		goto L124
	}
L121:
	;
	v387 = int32(272)
	goto L123
L122:
	;
	v387 = int32(8)
	goto L123
L123:
	;
	goto L120
L124:
	;
	if v392 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v394 = int32(161)
	goto L127
L126:
	;
	v394 = int32(0)
	goto L127
L127:
	;
	v399 = v394
	goto L101
L128:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4)))
	v412 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 1248, 1))) = uint8(v412)
	v415 = v409 + int32(168)
	goto L130
L129:
	;
	v450 = v400
	goto L1
L130:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 4, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	v427 = int32(1)
	v431 = v426 & int32(2147483647)
	if v431 != v427 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	if v438 != 0 {
		goto L139
	} else {
		goto L140
	}
L132:
	;
	v434 = v426 - v427
	goto L134
L133:
	;
	v434 = int32(0)
	goto L134
L134:
	;
	if v431 != int32(2147483647) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v438 = v434
	goto L137
L136:
	;
	v438 = int32(0)
	goto L137
L137:
	;
	v440 = base.AtomicRmwCmpxchg32(m, v415, int32(0), v426, v438)
	if v440 != v426 {
		goto L130
	} else {
		goto L138
	}
L138:
	;
	goto L131
L139:
	;
	goto L129
L140:
	;
	v442 = int32(0)
	if base.B2i32(v425 == v442)&base.B2i32(v442 <= v426) != 0 {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	F___wasilibc_futex_wake_wasix(m, v415, v431)
	mBase = m.M
	goto L139
}
