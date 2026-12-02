package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z26dict_stats_save_index_statP12dict_index_txPKcyPyS2_P5trx_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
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
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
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
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	v10 = m.G0
	v12 = v10 - int32(560)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = l2
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F__Z12dict_fs2utf8PKcPcmS1_m(m, v16, v12+int32(352), v12+int32(144))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		v25 = F__Z16pars_info_createv(m)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v25, int32(8637197), v12+int32(352))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v25, int32(8637282), v12+int32(144))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v25, int32(8637041), v38)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v25, int32(8622118), base.I32_wrap_i64(l1))
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v25, int32(8637085), l2)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v25, int32(8616699), l3)
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									if l4 != 0 {
										v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v25, int32(8611487), v52)
										mBase = m.M
										v54 = m.ExcPending
										if v54 != 0 {
											return int32(0)
										} else {
											F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v25, int32(8547861), l5)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return int32(0)
											} else {
												v66 = F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m, v25, int32(8805641), l6)
												mBase = m.M
												v67 = m.ExcPending
												if v67 != 0 {
													return int32(0)
												} else {
													if v66 == int32(0) {
														m.G0 = v12 + int32(560)
														return v66
													} else {
														v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27584728, 0, 1))))
														if v71 != 0 {
															m.G0 = v12 + int32(560)
															return v66
														} else {
															v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
															v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 248, 1))))
															if v73 != 0 {
																m.G0 = v12 + int32(560)
																return v66
															} else {
																v74 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 248, 1))) = uint8(v74)
																v77 = v12 + int32(4)
																base.MemoryFill(m, v77, int32(0), int32(140))
																v83 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v77)
																mBase = m.M
																v84 = m.ExcPending
																if v84 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = int32(8922135)
																	v89 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v83, v12+int32(556))
																	mBase = m.M
																	v90 = m.ExcPending
																	if v90 != 0 {
																		v126 = int32(m.ExcTag)
																		v127 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v12
																		F__ZN2ib5errorD2Ev(m, v83)
																		mBase = m.M
																		v131 = m.ExcPending
																		if v131 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v126)
																				m.ExcVals[0] = uint64(v127)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																		v94 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v89, v91+int32(12))
																		mBase = m.M
																		v95 = m.ExcPending
																		if v95 != 0 {
																			v126 = int32(m.ExcTag)
																			v127 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v12
																			F__ZN2ib5errorD2Ev(m, v83)
																			mBase = m.M
																			v131 = m.ExcPending
																			if v131 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v126)
																					m.ExcVals[0] = uint64(v127)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = int32(8916072)
																			v100 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v94, v12+int32(556))
																			mBase = m.M
																			v101 = m.ExcPending
																			if v101 != 0 {
																				v126 = int32(m.ExcTag)
																				v127 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v12
																				F__ZN2ib5errorD2Ev(m, v83)
																				mBase = m.M
																				v131 = m.ExcPending
																				if v131 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v126)
																						m.ExcVals[0] = uint64(v127)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				v104 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v100, l0+int32(12))
																				mBase = m.M
																				v105 = m.ExcPending
																				if v105 != 0 {
																					v126 = int32(m.ExcTag)
																					v127 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v12
																					F__ZN2ib5errorD2Ev(m, v83)
																					mBase = m.M
																					v131 = m.ExcPending
																					if v131 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v126)
																							m.ExcVals[0] = uint64(v127)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = int32(8912213)
																					v110 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v104, v12+int32(556))
																					mBase = m.M
																					v111 = m.ExcPending
																					if v111 != 0 {
																						v126 = int32(m.ExcTag)
																						v127 = int64(m.ExcVals[0])
																						m.ExcPending = 0
																						m.G0 = v12
																						F__ZN2ib5errorD2Ev(m, v83)
																						mBase = m.M
																						v131 = m.ExcPending
																						if v131 != 0 {
																						} else {
																							{
																								m.ExcTag = uint32(v126)
																								m.ExcVals[0] = uint64(v127)
																								m.ExcPending = 1
																							}
																						}
																						return int32(0)
																					} else {
																						v114 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v110, v12+int32(552))
																						mBase = m.M
																						v115 = m.ExcPending
																						if v115 != 0 {
																							v126 = int32(m.ExcTag)
																							v127 = int64(m.ExcVals[0])
																							m.ExcPending = 0
																							m.G0 = v12
																							F__ZN2ib5errorD2Ev(m, v83)
																							mBase = m.M
																							v131 = m.ExcPending
																							if v131 != 0 {
																							} else {
																								{
																									m.ExcTag = uint32(v126)
																									m.ExcVals[0] = uint64(v127)
																									m.ExcPending = 1
																								}
																							}
																							return int32(0)
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = int32(8928217)
																							v120 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v114, v12+int32(556))
																							mBase = m.M
																							v121 = m.ExcPending
																							if v121 != 0 {
																								v126 = int32(m.ExcTag)
																								v127 = int64(m.ExcVals[0])
																								m.ExcPending = 0
																								m.G0 = v12
																								F__ZN2ib5errorD2Ev(m, v83)
																								mBase = m.M
																								v131 = m.ExcPending
																								if v131 != 0 {
																								} else {
																									{
																										m.ExcTag = uint32(v126)
																										m.ExcVals[0] = uint64(v127)
																										m.ExcPending = 1
																									}
																								}
																								return int32(0)
																							} else {
																								v122 = F__ZN2ib6loggerlsE7dberr_t(m, v120, v66)
																								mBase = m.M
																								v123 = m.ExcPending
																								if v123 != 0 {
																									v126 = int32(m.ExcTag)
																									v127 = int64(m.ExcVals[0])
																									m.ExcPending = 0
																									m.G0 = v12
																									F__ZN2ib5errorD2Ev(m, v83)
																									mBase = m.M
																									v131 = m.ExcPending
																									if v131 != 0 {
																									} else {
																										{
																											m.ExcTag = uint32(v126)
																											m.ExcVals[0] = uint64(v127)
																											m.ExcPending = 1
																										}
																									}
																									return int32(0)
																								} else {
																									F__ZN2ib5errorD2Ev(m, v83)
																									mBase = m.M
																									v134 = m.ExcPending
																									if v134 != 0 {
																										return int32(0)
																									} else {
																										m.G0 = v12 + int32(560)
																										return v66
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
										v56 = int32(0)
										F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m, v25, int32(8611487), v56, int32(-1), int32(3), v56)
										mBase = m.M
										v61 = m.ExcPending
										if v61 != 0 {
											return int32(0)
										} else {
											F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v25, int32(8547861), l5)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return int32(0)
											} else {
												v66 = F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m, v25, int32(8805641), l6)
												mBase = m.M
												v67 = m.ExcPending
												if v67 != 0 {
													return int32(0)
												} else {
													if v66 == int32(0) {
														m.G0 = v12 + int32(560)
														return v66
													} else {
														v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27584728, 0, 1))))
														if v71 != 0 {
															m.G0 = v12 + int32(560)
															return v66
														} else {
															v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
															v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 248, 1))))
															if v73 != 0 {
																m.G0 = v12 + int32(560)
																return v66
															} else {
																v74 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 248, 1))) = uint8(v74)
																v77 = v12 + int32(4)
																base.MemoryFill(m, v77, int32(0), int32(140))
																v83 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v77)
																mBase = m.M
																v84 = m.ExcPending
																if v84 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = int32(8922135)
																	v89 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v83, v12+int32(556))
																	mBase = m.M
																	v90 = m.ExcPending
																	if v90 != 0 {
																		v126 = int32(m.ExcTag)
																		v127 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v12
																		F__ZN2ib5errorD2Ev(m, v83)
																		mBase = m.M
																		v131 = m.ExcPending
																		if v131 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v126)
																				m.ExcVals[0] = uint64(v127)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																		v94 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v89, v91+int32(12))
																		mBase = m.M
																		v95 = m.ExcPending
																		if v95 != 0 {
																			v126 = int32(m.ExcTag)
																			v127 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v12
																			F__ZN2ib5errorD2Ev(m, v83)
																			mBase = m.M
																			v131 = m.ExcPending
																			if v131 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v126)
																					m.ExcVals[0] = uint64(v127)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = int32(8916072)
																			v100 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v94, v12+int32(556))
																			mBase = m.M
																			v101 = m.ExcPending
																			if v101 != 0 {
																				v126 = int32(m.ExcTag)
																				v127 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v12
																				F__ZN2ib5errorD2Ev(m, v83)
																				mBase = m.M
																				v131 = m.ExcPending
																				if v131 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v126)
																						m.ExcVals[0] = uint64(v127)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				v104 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v100, l0+int32(12))
																				mBase = m.M
																				v105 = m.ExcPending
																				if v105 != 0 {
																					v126 = int32(m.ExcTag)
																					v127 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v12
																					F__ZN2ib5errorD2Ev(m, v83)
																					mBase = m.M
																					v131 = m.ExcPending
																					if v131 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v126)
																							m.ExcVals[0] = uint64(v127)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = int32(8912213)
																					v110 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v104, v12+int32(556))
																					mBase = m.M
																					v111 = m.ExcPending
																					if v111 != 0 {
																						v126 = int32(m.ExcTag)
																						v127 = int64(m.ExcVals[0])
																						m.ExcPending = 0
																						m.G0 = v12
																						F__ZN2ib5errorD2Ev(m, v83)
																						mBase = m.M
																						v131 = m.ExcPending
																						if v131 != 0 {
																						} else {
																							{
																								m.ExcTag = uint32(v126)
																								m.ExcVals[0] = uint64(v127)
																								m.ExcPending = 1
																							}
																						}
																						return int32(0)
																					} else {
																						v114 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v110, v12+int32(552))
																						mBase = m.M
																						v115 = m.ExcPending
																						if v115 != 0 {
																							v126 = int32(m.ExcTag)
																							v127 = int64(m.ExcVals[0])
																							m.ExcPending = 0
																							m.G0 = v12
																							F__ZN2ib5errorD2Ev(m, v83)
																							mBase = m.M
																							v131 = m.ExcPending
																							if v131 != 0 {
																							} else {
																								{
																									m.ExcTag = uint32(v126)
																									m.ExcVals[0] = uint64(v127)
																									m.ExcPending = 1
																								}
																							}
																							return int32(0)
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = int32(8928217)
																							v120 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v114, v12+int32(556))
																							mBase = m.M
																							v121 = m.ExcPending
																							if v121 != 0 {
																								v126 = int32(m.ExcTag)
																								v127 = int64(m.ExcVals[0])
																								m.ExcPending = 0
																								m.G0 = v12
																								F__ZN2ib5errorD2Ev(m, v83)
																								mBase = m.M
																								v131 = m.ExcPending
																								if v131 != 0 {
																								} else {
																									{
																										m.ExcTag = uint32(v126)
																										m.ExcVals[0] = uint64(v127)
																										m.ExcPending = 1
																									}
																								}
																								return int32(0)
																							} else {
																								v122 = F__ZN2ib6loggerlsE7dberr_t(m, v120, v66)
																								mBase = m.M
																								v123 = m.ExcPending
																								if v123 != 0 {
																									v126 = int32(m.ExcTag)
																									v127 = int64(m.ExcVals[0])
																									m.ExcPending = 0
																									m.G0 = v12
																									F__ZN2ib5errorD2Ev(m, v83)
																									mBase = m.M
																									v131 = m.ExcPending
																									if v131 != 0 {
																									} else {
																										{
																											m.ExcTag = uint32(v126)
																											m.ExcVals[0] = uint64(v127)
																											m.ExcPending = 1
																										}
																									}
																									return int32(0)
																								} else {
																									F__ZN2ib5errorD2Ev(m, v83)
																									mBase = m.M
																									v134 = m.ExcPending
																									if v134 != 0 {
																										return int32(0)
																									} else {
																										m.G0 = v12 + int32(560)
																										return v66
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
func F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	v10 = m.G0
	v12 = v10 - int32(416)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	goto L3
L1:
	;
	goto L12
L2:
	;
	goto L1
L3:
	;
	v19 = v12 + int32(16)
	v20 = l1
	v21 = int32(192)
	goto L6
L5:
	;
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v37)
	v39 = v28
	goto L2
L6:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v23)
	if v23 == int32(0) {
		v39 = v19
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v27 = int32(1)
	v28 = v19 + v27
	v32 = v21 - v27
	if v32 != 0 {
		v19 = v28
		v20 = v20 + v27
		v21 = v32
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	if v14 != 0 {
		goto L22
	} else {
		goto L23
	}
L11:
	;
	goto L10
L12:
	;
	v47 = v39 + int32(1)
	v48 = l2
	v49 = int32(192)
	goto L15
L14:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))) = uint8(v65)
	v67 = v56
	goto L11
L15:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v51)
	if v51 == int32(0) {
		v67 = v47
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	v55 = int32(1)
	v56 = v47 + v55
	v60 = v49 - v55
	if v60 != 0 {
		v47 = v56
		v48 = v48 + v55
		v49 = v60
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	m.G0 = v12 + int32(416)
	return v291
L20:
	;
	if l3 != 0 {
		goto L88
	} else {
		goto L89
	}
L21:
	;
	v129 = int32(1099)
	v133 = int32(8951523)
	v136 = F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type(m, l0+int32(296), int32(0), v133, v133, int32(10))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L41
	} else {
		goto L42
	}
L22:
	;
	v73 = v67 - v12 - int32(15)
	v78 = v14
	goto L25
L23:
	;
	goto L24
L24:
	;
	v279 = int32(1100)
	goto L20
L25:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 340, 4)))
	if v73 == v84 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 336, 4)))
	v89 = int32(0)
	if v73 == v89 {
		v113 = v89
		goto L31
	} else {
		goto L32
	}
L28:
	;
	goto L29
L29:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4)))
	if v118 != 0 {
		v78 = v118
		goto L25
	} else {
		goto L40
	}
L30:
	;
	if v113 == int32(0) {
		goto L21
	} else {
		goto L39
	}
L31:
	;
	goto L30
L32:
	;
	v94 = v86
	v95 = v12 + int32(16)
	v96 = v73
	goto L33
L33:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v100 == v101 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v113 = v100 - v101
	goto L31
L35:
	;
	v103 = int32(1)
	v108 = v96 - v103
	if v108 != 0 {
		v94 = v94 + v103
		v95 = v95 + v103
		v96 = v108
		goto L33
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	goto L34
L38:
	;
	v113 = v89
	goto L31
L39:
	;
	goto L29
L40:
	;
	goto L26
L41:
	;
	return int32(0)
L42:
	;
	if v136 == int32(0) {
		v279 = v129
		goto L20
	} else {
		goto L43
	}
L43:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 664, 4)))
	if v142 == int32(0) {
		v291 = v78
		goto L19
	} else {
		goto L44
	}
L44:
	;
	v151 = v78
	v152 = v142
	goto L45
L45:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 36, 4)))
	if int32(1)<<(uint(v156)%32)&int32(928) != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v291 = v229
	goto L19
L47:
	;
	v164 = base.B2i32(base.Ui32(v156) <= base.Ui32(int32(9)))
	goto L49
L48:
	;
	v164 = int32(0)
	goto L49
L49:
	;
	if v164 != 0 {
		v291 = v151
		goto L19
	} else {
		goto L50
	}
L50:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4)))
	goto L53
L51:
	;
	goto L62
L52:
	;
	goto L51
L53:
	;
	v170 = v12 + int32(16)
	v171 = l1
	v172 = int32(192)
	goto L56
L55:
	;
	v188 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v188)
	v190 = v179
	goto L52
L56:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v174)
	if v174 == int32(0) {
		v190 = v170
		goto L52
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	v178 = int32(1)
	v179 = v170 + v178
	v183 = v172 - v178
	if v183 != 0 {
		v170 = v179
		v171 = v171 + v178
		v172 = v183
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	if v165 == int32(0) {
		v279 = v129
		goto L20
	} else {
		goto L69
	}
L61:
	;
	goto L60
L62:
	;
	v198 = v190 + int32(1)
	v199 = l2
	v200 = int32(192)
	goto L65
L64:
	;
	v216 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))) = uint8(v216)
	v218 = v207
	goto L61
L65:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v202)
	if v202 == int32(0) {
		v218 = v198
		goto L61
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	v206 = int32(1)
	v207 = v198 + v206
	v211 = v200 - v206
	if v211 != 0 {
		v198 = v207
		v199 = v199 + v206
		v200 = v211
		goto L65
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	v224 = int32(-15) - v12 + v218
	v229 = v165
	goto L70
L70:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 340, 4)))
	if v224 == v235 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 664, 4)))
	if v270 != 0 {
		v151 = v229
		v152 = v270
		goto L45
	} else {
		goto L87
	}
L72:
	;
	goto L71
L73:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 336, 4)))
	v240 = int32(0)
	if v224 == v240 {
		v264 = v240
		goto L77
	} else {
		goto L78
	}
L74:
	;
	goto L75
L75:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 4)))
	if v269 != 0 {
		v229 = v269
		goto L70
	} else {
		goto L86
	}
L76:
	;
	if v264 == int32(0) {
		goto L72
	} else {
		goto L85
	}
L77:
	;
	goto L76
L78:
	;
	v245 = v237
	v246 = v12 + int32(16)
	v247 = v224
	goto L79
L79:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
	if v251 == v252 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v264 = v251 - v252
	goto L77
L81:
	;
	v254 = int32(1)
	v259 = v247 - v254
	if v259 != 0 {
		v245 = v245 + v254
		v246 = v246 + v254
		v247 = v259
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
	v264 = v240
	goto L77
L85:
	;
	goto L75
L86:
	;
	v279 = v129
	goto L20
L87:
	;
	goto L46
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v279
	v291 = int32(0)
	goto L19
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
	v283 = int32(0)
	F_my_error(m, v279, v283, v12)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L41
	} else {
		goto L91
	}
L91:
	;
	v291 = v283
	goto L19
}
func F__Z26fix_list_after_tbl_changesP13st_select_lexP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32) {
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
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = v6
	v9 = v5
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
	if v11 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4)))
	m.T0[v16].(func(*base.Module, int32, int32, int32, int32))(m, v11, l0, v8+int32(56), int32(1))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 600, 4)))
	if v19 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	return
L10:
	;
	goto L8
L11:
	;
	F__Z26fix_list_after_tbl_changesP13st_select_lexP4ListI10TABLE_LISTE(m, l0, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 != 0 {
		v8 = v23
		v9 = v22
		goto L4
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	goto L5
}
func F__Z26get_next_partition_id_listP17st_partition_iter(m *base.Module, l0 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v4) <= base.Ui32(v3) {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		if v6 == int32(1) {
			v9 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v9)
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 356, 4)))
			return v12
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
			if v14 == int32(1) {
				v17 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v17)
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 360, 4)))
				return v20
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v22
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v24)
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v26)
				return int32(-1)
			}
		}
	} else {
		v30 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v3 + v30
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 384, 1))))
		if v34 == v30 {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 220, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 48, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v38*v3*int32(20)+int32(12))), 0, 4)))
			return v45
		} else {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 220, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v3<<(uint(int32(4))%32)+int32(8))), 0, 4)))
			return v53
		}
	}
}
func F__Z26my_time_packed_from_binaryPKhj(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v26 int64
	_ = v26
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v61 int64
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v98 int32
	_ = v98
	var v104 int64
	_ = v104
	var v114 int64
	_ = v114
	var v125 int64
	_ = v125
	if base.Ui32(l1) <= base.Ui32(int32(6)) {
		v9 = int32(1) << (uint(l1) % 32)
		if v9&int32(6) != 0 {
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			v40 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
			v43 = base.B2i32(int32(0) <= v35<<(uint(int32(24))%32)) & base.B2i32(v40 != int64(0))
			if v43 != 0 {
				v44 = int64(-8388607)
			} else {
				v44 = int64(-8388608)
			}
			v45 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
			v46 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
			if v43 != 0 {
				v61 = v40 | int64(1152921504606846720)
			} else {
				v61 = v40
			}
			return (v44+(v45|v46<<(uint(int64(8))%64)|base.I64_extend_i32_u(v35)&int64(255)<<(uint(int64(16))%64)))<<(uint(int64(24))%64) + v61*int64(10000)
		} else {
			if v9&int32(24) != 0 {
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
				v72 = v68 | v69<<(uint(int32(8))%32)
				v73 = int32(0)
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				v80 = base.B2i32(v72 != v73) & base.B2i32(v73 <= v75<<(uint(int32(24))%32))
				if v80 != 0 {
					v81 = int64(-8388607)
				} else {
					v81 = int64(-8388608)
				}
				v82 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
				v83 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
				if v80 != 0 {
					v98 = v72 | int32(1073676288)
				} else {
					v98 = v72
				}
				return (v81+(v82|v83<<(uint(int64(8))%64)|base.I64_extend_i32_u(v75)&int64(255)<<(uint(int64(16))%64)))<<(uint(int64(24))%64) + base.I64_extend_i32_s(v98*int32(100))
			} else {
				if int32(1)<<(uint(l1)%32)&int32(96) != 0 {
					v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
					v114 = int64(8)
					v125 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 2))))
					return v104<<(uint(int64(40))%64)&int64(280375465082880) | v104<<(uint(int64(24))%64)&int64(1095216660480) | (v104<<(uint(v114)%64)&int64(4278190080) | int64(base.Ui64(v104)>>(uint(v114)%64))&int64(16711680) | (v125<<(uint(v114)%64)&int64(65280) | int64(base.Ui64(v125<<(uint(int64(48))%64))>>(uint(int64(56))%64)))) - int64(140737488355328)
				} else {
					v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
					v22 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
					v26 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
					return v19<<(uint(int64(32))%64) | v22<<(uint(int64(24))%64) | v26<<(uint(int64(40))%64) - int64(140737488355328)
				}
			}
		}
	} else {
		v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
		v22 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
		v26 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		return v19<<(uint(int64(32))%64) | v22<<(uint(int64(24))%64) | v26<<(uint(int64(40))%64) - int64(140737488355328)
	}
}
func F__Z26page_delete_rec_list_startPhP11buf_block_tP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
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
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	v12 = m.G0
	v14 = v12 - int32(640)
	m.G0 = v14
	v16 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 2))) = uint16(v16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v22 = int32(65535)
	v24 = (v21 + v22) & l0
	switch v24&v22 - int32(99) {
	case 0, 2:
		goto L1
	default:
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(640)
	return
L2:
	;
	if v24&int32(65531) == int32(112) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	F__Z17page_create_emptyP11buf_block_tP12dict_index_tP5mtr_t(m, l1, l2, l3)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 624, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 636, 4))) = l1
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 42, 1))))
	if int32(0) <= v40 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	return
L7:
	;
	goto L1
L8:
	;
	v43 = int32(101)
	goto L10
L9:
	;
	v43 = int32(99)
	goto L10
L10:
	;
	v44 = v37 + v43
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-int32(2))), 0, 2))))
	v48 = int32(8)
	v54 = (v47<<(uint(v48)%32) | int32(base.Ui32(v47)>>(uint(v48)%32))) & int32(65535)
	v56 = int32(0)
	v57 = v56 - v21
	v58 = v44 & v57
	v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 42, 1))))
	if v59 < v56 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v47 == int32(0) {
		goto L1
	} else {
		goto L14
	}
L12:
	;
	v69 = v54
	v70 = int32(116)
	goto L13
L13:
	;
	if base.Ui32(v69) < base.Ui32(v70) {
		goto L1
	} else {
		goto L15
	}
L14:
	;
	v69 = (v21 - int32(1)) & (v54 + v44)
	v70 = int32(112)
	goto L13
L15:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(40))), 0, 2))))
	v75 = int32(8)
	if base.Ui32((v74<<(uint(v75)%32)|int32(base.Ui32(v74)>>(uint(v75)%32)))&int32(65535)) < base.Ui32(v69) {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v83 = v69 + v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 628, 4))) = v83
	v85 = int32(0)
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0&v57)), 64, 2))))
	if v87 == v85 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v95 = int32(base.Ui32(v90)>>(uint(int32(20))%32)) & int32(1023)
	goto L19
L18:
	;
	v95 = v85
	goto L19
L19:
	;
	if l0 == v83 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v100 = v83
	v104 = v14 + int32(16)
	goto L21
L21:
	;
	v115 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v100, l2, v104, v95, int32(-1), v14+int32(12))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L6
	} else {
		goto L23
	}
L22:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v121 == int32(0) {
		goto L1
	} else {
		goto L26
	}
L23:
	;
	F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m, v14+int32(624), v115, l3)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 628, 4)))
	if v119 != l0 {
		v100 = v119
		v104 = v115
		goto L21
	} else {
		goto L25
	}
L25:
	;
	goto L22
L26:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
	if v124 == int32(0) {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v128 = v124
	goto L28
L28:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v121, v128)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L6
	} else {
		goto L30
	}
L29:
	;
	goto L1
L30:
	;
	if v138 != 0 {
		v128 = v138
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
}
func F__Z26read_statistics_for_tablesP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v19 int64
	_ = v19
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v61 int32
	_ = v61
	var v65 int64
	_ = v65
	var v77 int32
	_ = v77
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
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
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v316 int32
	_ = v316
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v384 int32
	_ = v384
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v439 int32
	_ = v439
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v655 int32
	_ = v655
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v715 int32
	_ = v715
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int64
	_ = v760
	var v766 int32
	_ = v766
	var v770 int32
	_ = v770
	var v773 int64
	_ = v773
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v789 int32
	_ = v789
	var v798 int32
	_ = v798
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v813, v813__h uint64
	_, _ = v813, v813__h
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v904 int32
	_ = v904
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v960 int32
	_ = v960
	var v1001 int32
	_ = v1001
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1045 int32
	_ = v1045
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1122 int64
	_ = v1122
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1191 int32
	_ = v1191
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1235 int32
	_ = v1235
	var v1277 int32
	_ = v1277
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1291 int32
	_ = v1291
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1295 int64
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1312 int32
	_ = v1312
	var v1314 int32
	_ = v1314
	var v1321 int64
	_ = v1321
	var v1329 int32
	_ = v1329
	var v1330 int32
	_ = v1330
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1345 int32
	_ = v1345
	var v1347 int32
	_ = v1347
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1383 int32
	_ = v1383
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1411 int32
	_ = v1411
	var v1414 int32
	_ = v1414
	var v1416 int32
	_ = v1416
	var v1420 int32
	_ = v1420
	var v1423 int32
	_ = v1423
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1431 int32
	_ = v1431
	var v1434 int32
	_ = v1434
	var v1437 int32
	_ = v1437
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1442 int32
	_ = v1442
	var v1444 int32
	_ = v1444
	var v1447 int32
	_ = v1447
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1452 int32
	_ = v1452
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1457 int32
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1461 int32
	_ = v1461
	var v1470 int32
	_ = v1470
	var v1477 int32
	_ = v1477
	var v1488 int32
	_ = v1488
	var v1512 int32
	_ = v1512
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1519 int32
	_ = v1519
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1527 int32
	_ = v1527
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1545 int32
	_ = v1545
	var v1548 int32
	_ = v1548
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1557 int32
	_ = v1557
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1562 int32
	_ = v1562
	var v1563 int32
	_ = v1563
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1568 int64
	_ = v1568
	var v1569 int32
	_ = v1569
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1578 int32
	_ = v1578
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1587 int32
	_ = v1587
	var v1589 int32
	_ = v1589
	var v1590 int32
	_ = v1590
	var v1591 int32
	_ = v1591
	var v1592 int32
	_ = v1592
	var v1593 int32
	_ = v1593
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1598 int64
	_ = v1598
	var v1599 int32
	_ = v1599
	var v1601 int32
	_ = v1601
	var v1602 int32
	_ = v1602
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1614 int32
	_ = v1614
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1617 int32
	_ = v1617
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1625 int32
	_ = v1625
	var v1626 float64
	_ = v1626
	var v1627 int32
	_ = v1627
	var v1634 int32
	_ = v1634
	var v1635 int32
	_ = v1635
	var v1636 float64
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1646 float64
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1654 int32
	_ = v1654
	var v1655 int32
	_ = v1655
	var v1656 int64
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1659 int32
	_ = v1659
	var v1663 int32
	_ = v1663
	var v1671 int32
	_ = v1671
	var v1681 int32
	_ = v1681
	var v1684 int32
	_ = v1684
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1687 int32
	_ = v1687
	var v1688 int32
	_ = v1688
	var v1691 int32
	_ = v1691
	var v1693 int32
	_ = v1693
	var v1694 int32
	_ = v1694
	var v1700 int32
	_ = v1700
	var v1704 int32
	_ = v1704
	var v1708 int32
	_ = v1708
	var v1709 int32
	_ = v1709
	var v1715 int32
	_ = v1715
	var v1720 int32
	_ = v1720
	var v1723 int32
	_ = v1723
	var v1725, v1725__h uint64
	_, _ = v1725, v1725__h
	var v1734 int32
	_ = v1734
	var v1735 int32
	_ = v1735
	var v1736 int32
	_ = v1736
	var v1737 int32
	_ = v1737
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1756 int32
	_ = v1756
	var v1757 int64
	_ = v1757
	var v1760 int32
	_ = v1760
	var v1763 int32
	_ = v1763
	var v1765 int32
	_ = v1765
	var v1767 int32
	_ = v1767
	var v1773 int32
	_ = v1773
	var v1778 int32
	_ = v1778
	var v1779 int64
	_ = v1779
	var v1782 int32
	_ = v1782
	var v1785 int32
	_ = v1785
	var v1787 int32
	_ = v1787
	var v1789 int32
	_ = v1789
	var v1795 int32
	_ = v1795
	var v1797 int32
	_ = v1797
	var v1800 int32
	_ = v1800
	var v1802 int32
	_ = v1802
	var v1804 int32
	_ = v1804
	var v1810 int32
	_ = v1810
	var v1811 int32
	_ = v1811
	var v1813 int32
	_ = v1813
	var v1814 int32
	_ = v1814
	var v1816 int32
	_ = v1816
	var v1817 int32
	_ = v1817
	var v1823 int32
	_ = v1823
	var v1824 int32
	_ = v1824
	var v1827 int32
	_ = v1827
	var v1829 int32
	_ = v1829
	var v1831 int32
	_ = v1831
	var v1837 int32
	_ = v1837
	var v1843 int32
	_ = v1843
	var v1895 int32
	_ = v1895
	var v1899 int32
	_ = v1899
	var v1902 int32
	_ = v1902
	var v1904 int32
	_ = v1904
	var v1907 int32
	_ = v1907
	var v1915 int32
	_ = v1915
	var v1918 int32
	_ = v1918
	var v1920 int32
	_ = v1920
	var v1923 int32
	_ = v1923
	var v1925 int32
	_ = v1925
	var v1932 int64
	_ = v1932
	var v1940 int32
	_ = v1940
	var v1941 int32
	_ = v1941
	var v1943 int32
	_ = v1943
	var v1944 int32
	_ = v1944
	var v1946 int32
	_ = v1946
	var v1947 int32
	_ = v1947
	var v1949 int32
	_ = v1949
	var v1950 int32
	_ = v1950
	var v1952 int32
	_ = v1952
	var v1953 int32
	_ = v1953
	var v1957 int32
	_ = v1957
	var v1958 int32
	_ = v1958
	var v1964 int32
	_ = v1964
	var v1966 int32
	_ = v1966
	var v1998 int32
	_ = v1998
	var v1999 int32
	_ = v1999
	var v2005 int32
	_ = v2005
	var v2010 int32
	_ = v2010
	var v2040 int32
	_ = v2040
	var v2041 int32
	_ = v2041
	var v2042 int32
	_ = v2042
	var v2043 int32
	_ = v2043
	var v2045 int32
	_ = v2045
	var v2046 int32
	_ = v2046
	var v2047 int32
	_ = v2047
	var v2048 int32
	_ = v2048
	var v2049 int32
	_ = v2049
	var v2050 int32
	_ = v2050
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2053 int32
	_ = v2053
	var v2055 int32
	_ = v2055
	var v2056 int32
	_ = v2056
	var v2057 int32
	_ = v2057
	var v2058 int32
	_ = v2058
	var v2059 int32
	_ = v2059
	var v2060 int32
	_ = v2060
	var v2061 int32
	_ = v2061
	var v2062 int32
	_ = v2062
	var v2064 int32
	_ = v2064
	var v2065 int32
	_ = v2065
	var v2066 int32
	_ = v2066
	var v2067 int32
	_ = v2067
	var v2068 int32
	_ = v2068
	var v2070 int32
	_ = v2070
	var v2071 int32
	_ = v2071
	var v2073 int32
	_ = v2073
	var v2076 int32
	_ = v2076
	var v2077 int32
	_ = v2077
	var v2078 int32
	_ = v2078
	var v2079 int32
	_ = v2079
	var v2080 int32
	_ = v2080
	var v2082 int32
	_ = v2082
	var v2083 int32
	_ = v2083
	var v2086 int32
	_ = v2086
	var v2087 int32
	_ = v2087
	var v2088 int32
	_ = v2088
	var v2089 int32
	_ = v2089
	var v2091 int32
	_ = v2091
	var v2092 int32
	_ = v2092
	var v2093 int64
	_ = v2093
	var v2094 int32
	_ = v2094
	var v2095 int32
	_ = v2095
	var v2096 int32
	_ = v2096
	var v2097 int32
	_ = v2097
	var v2098 int32
	_ = v2098
	var v2099 int32
	_ = v2099
	var v2101 int32
	_ = v2101
	var v2102 int32
	_ = v2102
	var v2103 int32
	_ = v2103
	var v2106 int32
	_ = v2106
	var v2107 int32
	_ = v2107
	var v2108 float64
	_ = v2108
	var v2109 int32
	_ = v2109
	var v2115 int64
	_ = v2115
	var v2116 int32
	_ = v2116
	var v2117 int32
	_ = v2117
	var v2129 int32
	_ = v2129
	var v2133 int32
	_ = v2133
	var v2135 int32
	_ = v2135
	var v2136 int32
	_ = v2136
	var v2139 int32
	_ = v2139
	var v2140 int32
	_ = v2140
	var v2141 int32
	_ = v2141
	var v2142 int64
	_ = v2142
	var v2150 int64
	_ = v2150
	var v2151 int64
	_ = v2151
	var v2152 int32
	_ = v2152
	var v2153 int32
	_ = v2153
	var v2157 int32
	_ = v2157
	var v2161 int32
	_ = v2161
	var v2162 int32
	_ = v2162
	var v2163 int32
	_ = v2163
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2177 int32
	_ = v2177
	var v2180 int32
	_ = v2180
	var v2218 int32
	_ = v2218
	var v2220 int32
	_ = v2220
	var v2252 int32
	_ = v2252
	var v2254 float64
	_ = v2254
	var v2255 int32
	_ = v2255
	var v2258 int32
	_ = v2258
	var v2261 int64
	_ = v2261
	var v2264 float64
	_ = v2264
	var v2267 float64
	_ = v2267
	var v2268 float64
	_ = v2268
	var v2271 int64
	_ = v2271
	var v2278 float64
	_ = v2278
	var v2284 int32
	_ = v2284
	var v2285 int32
	_ = v2285
	var v2286 int32
	_ = v2286
	var v2292 int32
	_ = v2292
	var v2296 int64
	_ = v2296
	var v2298 float64
	_ = v2298
	var v2314 int32
	_ = v2314
	var v2345 int32
	_ = v2345
	var v2356 int32
	_ = v2356
	var v2399 int32
	_ = v2399
	var v2403 int32
	_ = v2403
	var v2433 float64
	_ = v2433
	var v2434 int32
	_ = v2434
	var v2435 int32
	_ = v2435
	var v2436 int64
	_ = v2436
	var v2439 float64
	_ = v2439
	var v2442 int32
	_ = v2442
	var v2447 float64
	_ = v2447
	var v2453 float64
	_ = v2453
	var v2461 int32
	_ = v2461
	var v2532 int32
	_ = v2532
	var v2542 int32
	_ = v2542
	var v2543 int64
	_ = v2543
	var v2561 int32
	_ = v2561
	var v2576 int32
	_ = v2576
	var v2586 int32
	_ = v2586
	var v2589 int32
	_ = v2589
	var v2591 int32
	_ = v2591
	var v2592 int32
	_ = v2592
	var v2593 int32
	_ = v2593
	var v2596 int32
	_ = v2596
	var v2598 int32
	_ = v2598
	var v2600 int32
	_ = v2600
	var v2602 int32
	_ = v2602
	var v2604 int32
	_ = v2604
	var v2608 int32
	_ = v2608
	var v2609 int32
	_ = v2609
	var v2610 int32
	_ = v2610
	var v2614 int32
	_ = v2614
	var v2618 int32
	_ = v2618
	var v2621 int64
	_ = v2621
	var v2624 int32
	_ = v2624
	var v2628 int32
	_ = v2628
	var v2629 int32
	_ = v2629
	var v2630 int32
	_ = v2630
	var v2631 int32
	_ = v2631
	var v2632 int32
	_ = v2632
	var v2633 int32
	_ = v2633
	var v2637 int32
	_ = v2637
	var v2642 int32
	_ = v2642
	var v2643 int32
	_ = v2643
	var v2682 int32
	_ = v2682
	var v2684 int32
	_ = v2684
	var v2692 int32
	_ = v2692
	var v2723 int32
	_ = v2723
	var v2724 int32
	_ = v2724
	var v2727 int32
	_ = v2727
	var v2732 int32
	_ = v2732
	var v2733 int32
	_ = v2733
	var v2734 int32
	_ = v2734
	var v2769 int32
	_ = v2769
	var v2810 int32
	_ = v2810
	var v2811 int32
	_ = v2811
	var v2818 int32
	_ = v2818
	var v2822 int32
	_ = v2822
	var v2825 int64
	_ = v2825
	var v2865 int32
	_ = v2865
	var v2894 int32
	_ = v2894
	var v2904 int32
	_ = v2904
	var v2908 int32
	_ = v2908
	var v2928 int32
	_ = v2928
	var v2944 int32
	_ = v2944
	var v2948 int32
	_ = v2948
	var v2968 int32
	_ = v2968
	var v2983 int32
	_ = v2983
	var v2984 int64
	_ = v2984
	var v2988 int32
	_ = v2988
	var v2990 int32
	_ = v2990
	var v2992 int32
	_ = v2992
	var v2997 int32
	_ = v2997
	var v3003 int32
	_ = v3003
	var v3007 int32
	_ = v3007
	v4 = int32(0)
	v19 = int64(0)
	v39 = m.G0
	v41 = v39 - int32(9664)
	m.G0 = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3000, 8))) = v19
	v45, v45__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v41, int32(2984), v45, v45__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3168, 4))) = v4
	base.Simd_p_v128_store(m, v41, int32(2500), v45, v45__h)
	base.Simd_p_v128_store(m, v41, int32(2516), v45, v45__h)
	base.Simd_p_v128_store(m, v41, int32(2860), v45, v45__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3180, 4))) = v4
	v61 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3160, 4))) = v61
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3748, 8))) = v19
	v65 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3740, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3732, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3700, 8))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3692, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3684, 8))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3252, 4))) = v4
	v77 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3236, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3172, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3164, 4))) = v41 + int32(3160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3176, 4))) = v41 + int32(3172)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4304, 8))) = v19
	base.Simd_p_v128_store(m, v41, int32(4288), v45, v45__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4472, 4))) = v4
	base.Simd_p_v128_store(m, v41, int32(3804), v45, v45__h)
	base.Simd_p_v128_store(m, v41, int32(3820), v45, v45__h)
	base.Simd_p_v128_store(m, v41, int32(4164), v45, v45__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4464, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4468, 4))) = v41 + int32(4464)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4484, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5052, 8))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5044, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5036, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5004, 8))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4996, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4988, 8))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4556, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4540, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4480, 4))) = v41 + int32(4476)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4476, 4))) = v61
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5608, 8))) = v19
	base.Simd_p_v128_store(m, v41, int32(5592), v45, v45__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5776, 4))) = v4
	base.Simd_p_v128_store(m, v41, int32(5108), v45, v45__h)
	base.Simd_p_v128_store(m, v41, int32(5124), v45, v45__h)
	base.Simd_p_v128_store(m, v41, int32(5468), v45, v45__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5768, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5772, 4))) = v41 + int32(5768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5788, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 6356, 8))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 6348, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 6340, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 6308, 8))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 6300, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 6292, 8))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5860, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5844, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5784, 4))) = v41 + int32(5780)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 5780, 4))) = v61
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10453, 1))))
	if v175 != 0 {
		v3007 = v41
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v3007 + int32(9664)
	return
L2:
	;
	if l1 == int32(0) {
		v3007 = v41
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2232, 4)))
	if v178 == int32(0) {
		v3007 = v41
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2212, 4)))
	if l2 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v584&int32(1) != 0 {
		v3007 = v41
		goto L1
	} else {
		goto L53
	}
L6:
	;
	v190 = l1
	v197 = v4
	v198 = v4
	goto L9
L7:
	;
	goto L8
L8:
	;
	v521 = l1
	v528 = v4
	v529 = v4
	goto L42
L9:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 481, 1))))
	if v224 != 0 {
		v489 = v197
		v490 = v198
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v584 = v489
	v585 = v490
	goto L5
L11:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4)))
	if v516 != 0 {
		v190 = v516
		v197 = v489
		v198 = v490
		goto L9
	} else {
		goto L41
	}
L12:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 148, 4)))
	if v225 == int32(0) {
		v489 = v197
		v490 = v198
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	if v228 == int32(0) {
		v489 = v197
		v490 = v198
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 752, 4)))
	if v231 != 0 {
		v489 = v197
		v490 = v198
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 552, 4)))
	if v232 != 0 {
		v489 = v197
		v490 = v198
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	switch v233 - int32(2) {
	case 0:
		goto L18
	default:
		v489 = v197
		v490 = v198
		goto L11
	case 2:
		goto L17
	}
L17:
	;
	v489 = int32(1)
	v490 = v198
	goto L11
L18:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 284, 4)))
	if v236 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v489 = v197
	v490 = int32(1)
	goto L11
L20:
	;
	goto L21
L21:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 684, 4)))
	if v236 != v240 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	F__ZN5TABLE31update_engine_independent_statsEv(m, v225)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v439 = v240
	goto L24
L24:
	;
	if base.Ui32(v181) < base.Ui32(int32(4)) {
		v489 = v197
		v490 = v198
		goto L11
	} else {
		goto L39
	}
L25:
	;
	return
L26:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 684, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 40, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 644, 4)))
	if v247 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 112, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 24, 4)))
	v259 = v248
	v262 = v252
	goto L30
L28:
	;
	v316 = v245
	goto L29
L29:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 116, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	if v339 != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(88))), 0, 4))) = v262
	v297 = v259 + int32(120)
	if base.Ui32(v297) < base.Ui32(v248+v247*int32(120)) {
		v259 = v297
		v262 = v262 + int32(8)
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 40, 4)))
	v316 = v299
	goto L29
L32:
	;
	goto L31
L33:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 20, 4)))
	v349 = v339
	v352 = v338 + int32(4)
	v360 = v342
	goto L36
L34:
	;
	goto L35
L35:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 684, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 44, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 530, 1))) = uint8(base.B2i32(v426 != int32(0)))
	v439 = v425
	goto L24
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 116, 4))) = v360
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	if v384 != 0 {
		v349 = v384
		v352 = v352 + int32(4)
		v360 = v360 + int32(40)
		goto L36
	} else {
		goto L38
	}
L37:
	;
	goto L35
L38:
	;
	goto L37
L39:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 48, 1))))
	if v468 != int32(1) {
		v489 = v197
		v490 = v198
		goto L11
	} else {
		goto L40
	}
L40:
	;
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 44, 1))))
	v489 = v197
	v490 = base.B2i32(v471&int32(8) == int32(0)) | v198
	goto L11
L41:
	;
	goto L10
L42:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 481, 1))))
	if v555 != 0 {
		v570 = v528
		v571 = v529
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v584 = v570
	v585 = v571
	goto L5
L44:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 4, 4)))
	if v572 != 0 {
		v521 = v572
		v528 = v570
		v529 = v571
		goto L42
	} else {
		goto L52
	}
L45:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 148, 4)))
	if v556 == int32(0) {
		v570 = v528
		v571 = v529
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4)))
	if v559 == int32(0) {
		v570 = v528
		v571 = v529
		goto L44
	} else {
		goto L47
	}
L47:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 752, 4)))
	if v562 != 0 {
		v570 = v528
		v571 = v529
		goto L44
	} else {
		goto L48
	}
L48:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 552, 4)))
	if v563 != 0 {
		v570 = v528
		v571 = v529
		goto L44
	} else {
		goto L49
	}
L49:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	switch v564 - int32(2) {
	case 0:
		goto L50
	default:
		v570 = v528
		v571 = v529
		goto L44
	case 2:
		goto L51
	}
L50:
	;
	v570 = v528
	v571 = int32(1)
	goto L44
L51:
	;
	v570 = int32(1)
	v571 = v529
	goto L44
L52:
	;
	goto L43
L53:
	;
	if v585&int32(1) == int32(0) {
		v3007 = v41
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v619 = F__ZN15start_new_transC2EP3THD(m, v41+int32(40), l0)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L25
	} else {
		goto L55
	}
L55:
	;
	goto L56
L56:
	;
	v624 = F__ZL16open_stat_tablesP3THDP10TABLE_LISTb(m, l0, v41+int32(2480), int32(0))
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		v2948 = v41
		v2968 = v619
		goto L58
	} else {
		goto L60
	}
L57:
	;
	goto L435
L58:
	;
	v2983 = int32(m.ExcTag)
	v2984 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v2948
	F__ZN15start_new_transD2Ev(m, v2968)
	mBase = m.M
	v2988 = m.ExcPending
	if v2988 != 0 {
		goto L25
	} else {
		goto L434
	}
L59:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v2928)
	mBase = m.M
	v2944 = m.ExcPending
	if v2944 != 0 {
		v2948 = v2908
		v2968 = v2928
		goto L58
	} else {
		goto L433
	}
L60:
	;
	if v624 != 0 {
		v2908 = v41
		v2928 = v619
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v638 = l0
	v639 = l1
	v640 = l2
	v641 = v41
	v655 = v41 + int32(6444)
	v661 = v619
	v662 = v181
	v666 = v4
	v668 = v41 + int32(32)
	v669 = v41 + int32(28)
	v670 = v41 + int32(20)
	v671 = v41 + int32(24)
	v672 = v41 + int32(16)
	goto L62
L62:
	;
	if v639 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v678 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, v638)
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		v2948 = v641
		v2968 = v661
		goto L58
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 481, 1))))
	if v680 != 0 {
		v2894 = v666
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v2908 = v641
	v2928 = v661
	goto L59
L68:
	;
	v2904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 4, 4)))
	v639 = v2904
	v666 = v2894
	goto L62
L69:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 148, 4)))
	if v681 == int32(0) {
		v2894 = v666
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	if v684 == int32(0) {
		v2894 = v666
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 552, 4)))
	if v687 != 0 {
		v2894 = v666
		goto L68
	} else {
		goto L72
	}
L72:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 4)))
	if v688 != int32(2) {
		v2894 = v666
		goto L68
	} else {
		goto L73
	}
L73:
	;
	if v640 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v707 = v684 + int32(204)
	v708 = F___pthread_mutex_lock(m, v707)
	mBase = m.M
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	if v640 != 0 {
		goto L84
	} else {
		goto L85
	}
L75:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 284, 4)))
	if v691 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 684, 4)))
	if v694 != v691 {
		goto L74
	} else {
		goto L77
	}
L77:
	;
	if base.Ui32(v662) < base.Ui32(int32(4)) {
		v2894 = v666
		goto L68
	} else {
		goto L78
	}
L78:
	;
	v698 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 48, 1))))
	if v698 != int32(1) {
		v2894 = v666
		goto L68
	} else {
		goto L79
	}
L79:
	;
	v701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 44, 1))))
	if v701&int32(8) != 0 {
		v2894 = v666
		goto L68
	} else {
		goto L80
	}
L80:
	;
	goto L74
L81:
	;
	v2865 = F___pthread_mutex_unlock(m, v707)
	mBase = m.M
	v2894 = v666
	goto L68
L82:
	;
	if v743 == int32(0) {
		goto L430
	} else {
		goto L431
	}
L83:
	;
	v2586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2561)), 0, 4)))
	if v2586 == int32(0) {
		goto L402
	} else {
		goto L403
	}
L84:
	;
	v743 = F__Znwm(m, int32(52))
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		v2948 = v641
		v2968 = v661
		goto L58
	} else {
		goto L103
	}
L85:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 284, 4)))
	if v710 == int32(0) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v662) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 284, 4)))
	if v715 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	v732 = v710
	goto L89
L89:
	;
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 684, 4)))
	if v732 != v734 {
		goto L98
	} else {
		goto L99
	}
L90:
	;
	if v727&int32(1) != 0 {
		goto L84
	} else {
		goto L97
	}
L91:
	;
	v727 = int32(0)
	goto L90
L92:
	;
	goto L93
L93:
	;
	v720 = v709 + int32(176)
	v721 = F___pthread_mutex_lock(m, v720)
	mBase = m.M
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 284, 4)))
	if v722 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 48, 1))))
	v725 = v723
	goto L96
L95:
	;
	v725 = int32(0)
	goto L96
L96:
	;
	v726 = F___pthread_mutex_unlock(m, v720)
	mBase = m.M
	v727 = v725
	goto L90
L97:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 284, 4)))
	v732 = v731
	goto L89
L98:
	;
	F__ZN5TABLE31update_engine_independent_statsEv(m, v681)
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		v2948 = v641
		v2968 = v661
		goto L58
	} else {
		goto L101
	}
L99:
	;
	v739 = v734
	goto L100
L100:
	;
	if v739 != 0 {
		v2561 = v739
		v2576 = v666
		goto L83
	} else {
		goto L102
	}
L101:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 684, 4)))
	v739 = v738
	goto L100
L102:
	;
	goto L81
L103:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 40, 8))) = int64(0)
	v747 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 0, 4))) = v747
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 48, 1))) = uint8(v747)
	goto L104
L104:
	;
	v751 = int32(0)
	v753 = v743 + int32(4)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v751, v753, int32(4096), v751, v751)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v776 = int32(40)
	v777 = v743 + v776
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6400, 4))) = v778
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 588, 4)))
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 644, 4)))
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 656, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 0, 4))) = int32(0)
	v785 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4))) = v782 << (uint(v785) % 32)
	v789 = v781 << (uint(v785) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 4))) = v789
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 0, 4))) = v641 + int32(9656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4))) = v641 + int32(9660)
	v798 = v780 * v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 12, 4))) = v798
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 4, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 8, 4))) = v641 + int32(9652)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 4))) = v641 + int32(6400)
	v808 = F_multi_alloc_root(m, v753, v641)
	mBase = m.M
	v809 = m.ExcPending
	if v809 != 0 {
		v2948 = v641
		v2968 = v661
		goto L58
	} else {
		goto L112
	}
L106:
	;
	v759 = int32(m.ExcTag)
	v760 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v641
	if v743 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L105
L108:
	;
	{
		m.ExcTag = uint32(v759)
		m.ExcVals[0] = uint64(v760)
		m.ExcPending = 1
	}
	v2948 = v641
	v2968 = v661
	goto L58
L109:
	;
	F_dlfree(m, v743)
	mBase = m.M
	goto L108
L110:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v766 == int32(0) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v770 = F_malloc_usable_size(m, v743)
	mBase = m.M
	v773 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v770))
	goto L109
L112:
	;
	goto L114
L113:
	;
	v2561 = v743
	v2576 = v1101
	goto L83
L114:
	;
	if v808 != 0 {
		goto L120
	} else {
		goto L121
	}
L116:
	;
	v2542 = int32(m.ExcTag)
	v2543 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v641
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 10364, 4))) = v2532
	{
		m.ExcTag = uint32(v2542)
		m.ExcVals[0] = uint64(v2543)
		m.ExcPending = 1
	}
	v2948 = v641
	v2968 = v661
	goto L58
L117:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 3932, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6420, 4))) = v1304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6428, 4))) = v681
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6432, 4))) = v1307
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9620, 4))) = int32(0)
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6424, 4))) = v1312
	v1314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 12, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9612, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6400, 4))) = int32(16836820)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6404, 4))) = v1309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6408, 4))) = v1314
	v1321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 36, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6436, 4))) = v1307 + int32(344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6440, 4))) = v1307 + int32(352)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6412, 8))) = v1321
	v1329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 116, 4)))
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9624, 4))) = v1330
	v1332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 116, 4)))
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9628, 4))) = v1333
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 116, 4)))
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1335)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9632, 4))) = v1336
	v1338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 252, 4)))
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 40, 4)))
	v1340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 20, 4)))
	v1345 = v1340
	v1347 = v1338
	goto L198
L118:
	;
	if v1286&int32(255) == int32(0) {
		goto L194
	} else {
		goto L195
	}
L119:
	;
	v1284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 12, 4)))
	v1285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1284)), 506, 1))))
	v1286 = v1285
	goto L118
L120:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6400, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 0, 8))) = int64(0)
	v813, v813__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v810, int32(8), v813, v813__h)
	base.Simd_p_v128_store(m, v810, int32(24), v813, v813__h)
	if v798 != 0 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	goto L122
L122:
	;
	v1181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1181)), 4, 4)))
	if v1182 != 0 {
		goto L176
	} else {
		goto L177
	}
L123:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9652, 4)))
	base.MemoryFill(m, v819, int32(0), v798)
	goto L125
L124:
	;
	goto L125
L125:
	;
	if v789 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9660, 4)))
	base.MemoryFill(m, v822, int32(0), v789)
	goto L128
L127:
	;
	goto L128
L128:
	;
	v826 = v782 << (uint(int32(2)) % 32)
	if v826 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9656, 4)))
	base.MemoryFill(m, v827, int32(0), v826)
	goto L131
L130:
	;
	goto L131
L131:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6400, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4))) = v830
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 4, 4))) = v832
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9652, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 20, 4))) = v834
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9660, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 24, 4))) = v836
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9656, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 28, 4))) = v838
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 16, 4)))
	if v841 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	if v781 != 0 {
		goto L164
	} else {
		goto L165
	}
L133:
	;
	goto L134
L134:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 640, 4)))
	v844 = v842 << (uint(int32(1)) % 32)
	v845 = F_alloc_root(m, v753, v844)
	mBase = m.M
	v846 = m.ExcPending
	if v846 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 16, 4))) = v845
	if v845 == int32(0) {
		goto L132
	} else {
		goto L138
	}
L136:
	;
	v2948 = v641
	v2968 = v661
	goto L58
L137:
	;
	goto L135
L138:
	;
	if v844 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	base.MemoryFill(m, v845, int32(0), v844)
	goto L141
L140:
	;
	goto L141
L141:
	;
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 252, 4)))
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 0, 4)))
	if v853 == int32(0) {
		goto L132
	} else {
		goto L142
	}
L142:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 20, 4)))
	v862 = v853
	v863 = v852
	v864 = v857
	goto L143
L143:
	;
	goto L145
L144:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 252, 4)))
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 0, 4)))
	if v908 == int32(0) {
		goto L132
	} else {
		goto L153
	}
L145:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 288, 4)))
	v899 = F__ZN5Field5cloneEP11st_mem_rootP5TABLEl(m, v862, v753, int32(0), v845-v897)
	mBase = m.M
	v900 = m.ExcPending
	if v900 != 0 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	if v899 != 0 {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	v2948 = v641
	v2968 = v661
	goto L58
L148:
	;
	goto L146
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 4, 4))) = v899
	goto L151
L150:
	;
	goto L151
L151:
	;
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 4, 4)))
	if v904 != 0 {
		v862 = v904
		v863 = v863 + int32(4)
		v864 = v864 + int32(40)
		goto L143
	} else {
		goto L152
	}
L152:
	;
	goto L144
L153:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 20, 4)))
	v918 = v908
	v919 = v907
	v920 = v913
	goto L154
L154:
	;
	goto L156
L155:
	;
	goto L132
L156:
	;
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 288, 4)))
	v955 = F__ZN5Field5cloneEP11st_mem_rootP5TABLEl(m, v918, v753, int32(0), v845+v842-v953)
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	if v955 != 0 {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	v2948 = v641
	v2968 = v661
	goto L58
L159:
	;
	goto L157
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 8, 4))) = v955
	goto L162
L161:
	;
	goto L162
L162:
	;
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 4, 4)))
	if v960 != 0 {
		v918 = v960
		v919 = v919 + int32(4)
		v920 = v920 + int32(40)
		goto L154
	} else {
		goto L163
	}
L163:
	;
	goto L155
L164:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 260, 4)))
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9656, 4)))
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9660, 4)))
	v1011 = v1001
	v1012 = v1006
	v1013 = v1005
	goto L167
L165:
	;
	goto L166
L166:
	;
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 10364, 4)))
	v1102 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 10364, 4))) = v1102
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 2628, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6420, 4))) = v1105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6428, 4))) = v681
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6432, 4))) = v1108
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9620, 4))) = v1102
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6424, 4))) = v1113
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 12, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9612, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6400, 4))) = int32(16836744)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6404, 4))) = v1110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6408, 4))) = v1115
	v1122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 36, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6436, 4))) = v1108 + int32(344)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6412, 8))) = v1122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6440, 4))) = v1108 + int32(352)
	v1130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 116, 4)))
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1130)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9624, 4))) = v1131
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 116, 4)))
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9628, 4))) = v1134
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 344, 4)))
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 348, 4)))
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 0, 4)))
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 48, 4)))
	v1142 = m.T0[v1141].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1131, v1136, v1137, v1139)
	mBase = m.M
	v1143 = m.ExcPending
	if v1143 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L170
	}
L167:
	;
	v1045 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 4, 1))) = uint8(v1045)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 0, 4))) = v1013
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011+int32(24))), 0, 4)))
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9660, 4)))
	v1053 = v1051 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9660, 4))) = v1053
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9656, 4)))
	v1058 = v1055 + v1050<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9656, 4))) = v1058
	v1061 = v1011 + int32(120)
	if base.Ui32(v1061) < base.Ui32(v1001+v781*int32(120)) {
		v1011 = v1061
		v1012 = v1053
		v1013 = v1058
		goto L167
	} else {
		goto L169
	}
L168:
	;
	goto L166
L169:
	;
	goto L168
L170:
	;
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9628, 4)))
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6440, 4)))
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 0, 4)))
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 4, 4)))
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1144)), 0, 4)))
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 48, 4)))
	v1152 = m.T0[v1151].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1144, v1146, v1147, v1149)
	mBase = m.M
	v1153 = m.ExcPending
	if v1153 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L171
	}
L171:
	;
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 8, 8))) = int64(0)
	v1157 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 1))) = uint8(v1157)
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6408, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9612, 4))) = v1159
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6412, 4)))
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6424, 4)))
	F__Z8key_copyPhPKhPK6st_keyjb(m, v655, v1161, v1162, v1159, int32(0))
	mBase = m.M
	v1165 = m.ExcPending
	if v1165 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L172
	}
L172:
	;
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6404, 4)))
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6412, 4)))
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9620, 4)))
	v1170 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v1166, v1167, v1168, v655, int32(-1))
	mBase = m.M
	v1171 = m.ExcPending
	if v1171 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L173
	}
L173:
	;
	if v1170 != 0 {
		goto L117
	} else {
		goto L174
	}
L174:
	;
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6420, 4)))
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 116, 4)))
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 8, 4)))
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 8, 4)))
	if v1175 == int32(0) {
		goto L119
	} else {
		goto L175
	}
L175:
	;
	v1178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 102, 1))))
	v1179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 0, 1))))
	v1286 = v1178 & v1179
	goto L118
L176:
	;
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1181)), 20, 4)))
	v1191 = v1183
	goto L179
L177:
	;
	goto L178
L178:
	;
	goto L189
L179:
	;
	v1226 = v1191 + int32(32)
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 0, 4)))
	if v1227 != 0 {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	goto L178
L181:
	;
	goto L184
L182:
	;
	goto L183
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 0, 4))) = int32(0)
	v1235 = v1191 + int32(40)
	if base.Ui32(v1235) < base.Ui32(v1183+v1182*int32(40)) {
		v1191 = v1235
		goto L179
	} else {
		goto L188
	}
L184:
	;
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1227)), 0, 4)))
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1228)), 4, 4)))
	m.T0[v1229].(func(*base.Module, int32))(m, v1227)
	mBase = m.M
	v1231 = m.ExcPending
	if v1231 != 0 {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	goto L183
L186:
	;
	v2532 = v666
	goto L116
L187:
	;
	goto L185
L188:
	;
	goto L180
L189:
	;
	F_free_root(m, v753, int32(0))
	mBase = m.M
	v1277 = m.ExcPending
	if v1277 != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	m.ExcPending = 0
	m.G0 = v641
	F__ZSt9terminatev(m)
	mBase = m.M
	v1283 = m.ExcPending
	if v1283 != 0 {
		v2532 = v666
		goto L116
	} else {
		goto L193
	}
L192:
	;
	goto L82
L193:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L194:
	;
	v1291 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 1))) = uint8(v1291)
	v1293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 0, 4)))
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 116, 4)))
	v1295 = m.T0[v1294].(func(*base.Module, int32) int64)(m, v1174)
	mBase = m.M
	v1296 = m.ExcPending
	if v1296 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L197
	}
L195:
	;
	goto L196
L196:
	;
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 44, 4))) = v1298 | int32(1)
	goto L117
L197:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 8, 8))) = v1295
	goto L196
L198:
	;
	v1379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1347)), 0, 4)))
	if v1379 != 0 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	v1915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 5236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6420, 4))) = v1915
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6428, 4))) = v681
	v1918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6432, 4))) = v1918
	v1920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1915)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9620, 4))) = int32(0)
	v1923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1915)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6424, 4))) = v1923
	v1925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1923)), 12, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9612, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6400, 4))) = int32(16836872)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6404, 4))) = v1920
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6408, 4))) = v1925
	v1932 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1915)), 36, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6436, 4))) = v1918 + int32(344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6440, 4))) = v1918 + int32(352)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6412, 8))) = v1932
	v1940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1915)), 116, 4)))
	v1941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1940)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9624, 4))) = v1941
	v1943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1915)), 116, 4)))
	v1944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1943)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9628, 4))) = v1944
	v1946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1915)), 116, 4)))
	v1947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1946)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9632, 4))) = v1947
	v1949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1915)), 116, 4)))
	v1950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1949)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9636, 4))) = v1950
	v1952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 260, 4)))
	v1953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 644, 4)))
	v1957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	v1958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 24, 4)))
	v1964 = v1952
	v1966 = v1958
	goto L340
L200:
	;
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9624, 4)))
	v1381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6436, 4)))
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 0, 4)))
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 4, 4)))
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 0, 4)))
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 48, 4)))
	v1388 = m.T0[v1387].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1380, v1382, v1383, v1385)
	mBase = m.M
	v1389 = m.ExcPending
	if v1389 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	goto L199
L203:
	;
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9628, 4)))
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6440, 4)))
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1391)), 0, 4)))
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1391)), 4, 4)))
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 0, 4)))
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 48, 4)))
	v1398 = m.T0[v1397].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1390, v1392, v1393, v1395)
	mBase = m.M
	v1399 = m.ExcPending
	if v1399 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L204
	}
L204:
	;
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9632, 4)))
	v1401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 24, 4)))
	v1402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 28, 4)))
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1400)), 0, 4)))
	v1406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1405)), 48, 4)))
	v1407 = m.T0[v1406].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1400, v1401, v1402, v1404)
	mBase = m.M
	v1408 = m.ExcPending
	if v1408 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L205
	}
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9636, 4))) = v1379
	v1411 = v641 + int32(6400)
	v1414 = m.G0
	v1416 = v1414 - int32(1600)
	m.G0 = v1416
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = int32(2040)
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 4, 4)))
	if v1420 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v1431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 8, 4)))
	if v1431 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L207:
	;
	v1423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 8, 4)))
	if v1423 == int32(0) {
		goto L206
	} else {
		goto L208
	}
L208:
	;
	v1426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))))
	v1427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 102, 1))))
	v1428 = v1426 | v1427
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1428)
	goto L206
L209:
	;
	v1442 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 32, 4))) = v1442
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 3212, 4))) = v1444
	v1447 = v641 + int32(6444)
	v1448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 12, 4)))
	v1449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 24, 4)))
	F__Z8key_copyPhPKhPK6st_keyjb(m, v1447, v1448, v1449, v1444, v1442)
	mBase = m.M
	v1452 = m.ExcPending
	if v1452 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L212
	}
L210:
	;
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1431)), 8, 4)))
	if v1434 == int32(0) {
		goto L209
	} else {
		goto L211
	}
L211:
	;
	v1437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 1))))
	v1438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1431)), 102, 1))))
	v1439 = v1437 | v1438
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 1))) = uint8(v1439)
	goto L209
L212:
	;
	v1453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 4, 4)))
	v1454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 12, 4)))
	v1455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 3220, 4)))
	v1457 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v1453, v1454, v1455, v1447, int32(-1))
	mBase = m.M
	v1458 = m.ExcPending
	if v1458 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L214
	}
L213:
	;
	m.G0 = v1416 + int32(1600)
	if v1457 == int32(0) {
		goto L334
	} else {
		goto L335
	}
L214:
	;
	if v1457 != 0 {
		goto L213
	} else {
		goto L215
	}
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 808, 4))) = int32(18519724)
	v1461 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 824, 4))) = v1461
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 816, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 828, 2))) = uint16(v1461)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 812, 4))) = v1416 + int32(832)
	v1470 = int32(3)
	v1477 = v1470
	v1488 = v1470
	goto L216
L216:
	;
	if base.Ui32(int32(11)) <= base.Ui32(v1477) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v1512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 828, 1))))
	if v1512 != int32(1) {
		goto L213
	} else {
		goto L221
	}
L219:
	;
	goto L220
L220:
	;
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 20, 4)))
	v1527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1526)), 116, 4)))
	v1531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1527+v1477<<(uint(int32(2))%32))), 0, 4)))
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 8, 4)))
	if v1532 != 0 {
		goto L229
	} else {
		goto L230
	}
L221:
	;
	v1515 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 828, 1))) = uint8(v1515)
	goto L222
L222:
	;
	v1517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 812, 4)))
	F_my_free(m, v1517)
	mBase = m.M
	v1519 = m.ExcPending
	if v1519 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	m.ExcPending = 0
	m.G0 = v1416
	F__ZSt9terminatev(m)
	mBase = m.M
	v1525 = m.ExcPending
	if v1525 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L226
	}
L225:
	;
	goto L213
L226:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L227:
	;
	v1477 = v1477 + int32(1)
	goto L216
L228:
	;
	if v1538&int32(255) != 0 {
		goto L227
	} else {
		goto L232
	}
L229:
	;
	v1533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 102, 1))))
	v1534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1532)), 0, 1))))
	v1538 = v1533 & v1534
	goto L228
L230:
	;
	goto L231
L231:
	;
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 12, 4)))
	v1537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1536)), 506, 1))))
	v1538 = v1537
	goto L228
L232:
	;
	goto L238
L233:
	;
	v1843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = v1843 | int32(1024)
	goto L227
L234:
	;
	v1824 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 28, 1))))
	if v1824 == int32(1) {
		goto L325
	} else {
		goto L326
	}
L235:
	;
	if v1751 != 0 {
		goto L321
	} else {
		goto L322
	}
L236:
	;
	v1811 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 36, 1))) = uint8(v1811)
	goto L233
L237:
	;
	v1797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 28, 1))))
	if v1797 != int32(1) {
		goto L233
	} else {
		goto L314
	}
L238:
	;
	if base.Ui32(v1477) <= base.Ui32(int32(4)) {
		goto L248
	} else {
		goto L249
	}
L240:
	;
	v1778 = int32(m.ExcTag)
	v1779 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1416
	v1782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 828, 1))))
	if v1782 == int32(1) {
		goto L306
	} else {
		goto L307
	}
L241:
	;
	v1663 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 36, 1))) = uint8(v1663)
	if v1488 == int32(3) {
		goto L233
	} else {
		goto L275
	}
L242:
	;
	v1654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 0, 4)))
	v1655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1654)), 116, 4)))
	v1656 = m.T0[v1655].(func(*base.Module, int32) int64)(m, v1531)
	mBase = m.M
	v1657 = m.ExcPending
	if v1657 != 0 {
		goto L240
	} else {
		goto L274
	}
L243:
	;
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 0, 4)))
	v1645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1644)), 112, 4)))
	v1646 = m.T0[v1645].(func(*base.Module, int32) float64)(m, v1531)
	mBase = m.M
	v1647 = m.ExcPending
	if v1647 != 0 {
		goto L240
	} else {
		goto L273
	}
L244:
	;
	v1634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 0, 4)))
	v1635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1634)), 112, 4)))
	v1636 = m.T0[v1635].(func(*base.Module, int32) float64)(m, v1531)
	mBase = m.M
	v1637 = m.ExcPending
	if v1637 != 0 {
		goto L240
	} else {
		goto L272
	}
L245:
	;
	v1624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 0, 4)))
	v1625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1624)), 112, 4)))
	v1626 = m.T0[v1625].(func(*base.Module, int32) float64)(m, v1531)
	mBase = m.M
	v1627 = m.ExcPending
	if v1627 != 0 {
		goto L240
	} else {
		goto L271
	}
L246:
	;
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575)), 0, 4)))
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1620)), 104, 4)))
	v1622 = m.T0[v1621].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1575, v1531, v1416+int32(808), v753)
	mBase = m.M
	v1623 = m.ExcPending
	if v1623 != 0 {
		goto L240
	} else {
		goto L270
	}
L247:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1545)), 0, 4)))
	v1615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 104, 4)))
	v1616 = m.T0[v1615].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1545, v1531, v1416+int32(808), v753)
	mBase = m.M
	v1617 = m.ExcPending
	if v1617 != 0 {
		goto L240
	} else {
		goto L269
	}
L248:
	;
	switch v1477 - int32(3) {
	case 0:
		goto L252
	case 1:
		goto L251
	default:
		goto L227
	}
L249:
	;
	goto L250
L250:
	;
	v1605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = v1605 & base.I32_rotl(int32(-2), v1477)
	switch v1477 - int32(5) {
	case 0:
		goto L245
	case 1:
		goto L244
	case 2:
		goto L243
	default:
		goto L227
	case 4:
		goto L242
	case 5:
		goto L241
	}
L251:
	;
	v1575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 8, 4)))
	if v1575 == int32(0) {
		goto L227
	} else {
		goto L261
	}
L252:
	;
	v1545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 4, 4)))
	if v1545 == int32(0) {
		goto L227
	} else {
		goto L253
	}
L253:
	;
	v1548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = v1548 & int32(-9)
	v1552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1545)), 8, 4)))
	if v1552 != 0 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v1553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1552)), 0, 1))))
	v1554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1545)), 102, 1))))
	v1557 = v1553 & (v1554 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1552)), 0, 1))) = uint8(v1557)
	goto L256
L255:
	;
	goto L256
L256:
	;
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 3236, 4)))
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1559)), 0, 4)))
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1560)), 240, 4)))
	v1562 = m.T0[v1561].(func(*base.Module, int32) int32)(m, v1559)
	mBase = m.M
	v1563 = m.ExcPending
	if v1563 != 0 {
		goto L240
	} else {
		goto L257
	}
L257:
	;
	if v1562 != int32(16) {
		goto L247
	} else {
		goto L258
	}
L258:
	;
	v1566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 0, 4)))
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1566)), 116, 4)))
	v1568 = m.T0[v1567].(func(*base.Module, int32) int64)(m, v1531)
	mBase = m.M
	v1569 = m.ExcPending
	if v1569 != 0 {
		goto L240
	} else {
		goto L259
	}
L259:
	;
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1545)), 0, 4)))
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1571)), 72, 4)))
	v1573 = m.T0[v1572].(func(*base.Module, int32, int64, int32) int32)(m, v1545, v1568, int32(1))
	mBase = m.M
	v1574 = m.ExcPending
	if v1574 != 0 {
		goto L240
	} else {
		goto L260
	}
L260:
	;
	goto L227
L261:
	;
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = v1578 & int32(-17)
	v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575)), 8, 4)))
	if v1582 != 0 {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v1583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 0, 1))))
	v1584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575)), 102, 1))))
	v1587 = v1583 & (v1584 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 0, 1))) = uint8(v1587)
	goto L264
L263:
	;
	goto L264
L264:
	;
	v1589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 3236, 4)))
	v1590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1589)), 0, 4)))
	v1591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 240, 4)))
	v1592 = m.T0[v1591].(func(*base.Module, int32) int32)(m, v1589)
	mBase = m.M
	v1593 = m.ExcPending
	if v1593 != 0 {
		goto L240
	} else {
		goto L265
	}
L265:
	;
	if v1592 != int32(16) {
		goto L246
	} else {
		goto L266
	}
L266:
	;
	v1596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 0, 4)))
	v1597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1596)), 116, 4)))
	v1598 = m.T0[v1597].(func(*base.Module, int32) int64)(m, v1531)
	mBase = m.M
	v1599 = m.ExcPending
	if v1599 != 0 {
		goto L240
	} else {
		goto L267
	}
L267:
	;
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575)), 0, 4)))
	v1602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 72, 4)))
	v1603 = m.T0[v1602].(func(*base.Module, int32, int64, int32) int32)(m, v1575, v1598, int32(1))
	mBase = m.M
	v1604 = m.ExcPending
	if v1604 != 0 {
		goto L240
	} else {
		goto L268
	}
L268:
	;
	goto L227
L269:
	;
	goto L227
L270:
	;
	goto L227
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 12, 4))) = base.I32_trunc_sat_f64_u(base.F64_mul(v1626, float64(100000)))
	v1477 = v1477 + int32(1)
	goto L216
L272:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 16, 8))) = base.I64_trunc_sat_f64_u(base.F64_mul(v1636, float64(100000)))
	v1477 = v1477 + int32(1)
	goto L216
L273:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 24, 8))) = base.I64_trunc_sat_f64_u(base.F64_mul(v1646, float64(100000)))
	v1477 = v1477 + int32(1)
	goto L216
L274:
	;
	v1659 = int32(1)
	v1477 = v1477 + v1659
	v1488 = base.I32_wrap_i64(v1656) - v1659
	goto L216
L275:
	;
	if base.B2i32(base.Ui32(int32(3)) < base.Ui32(v662)) == int32(0) {
		goto L236
	} else {
		goto L276
	}
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 8, 4))) = int32(18519724)
	v1671 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 24, 4))) = v1671
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 16, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 28, 2))) = uint16(v1671)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 12, 4))) = v1416 + int32(32)
	goto L277
L277:
	;
	v1681 = v1416 + int32(8)
	v1684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 0, 4)))
	v1685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684)), 132, 4)))
	v1686 = m.T0[v1685].(func(*base.Module, int32, int32, int32) int32)(m, v1531, v1681, v1681)
	mBase = m.M
	v1687 = m.ExcPending
	if v1687 != 0 {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v1756 = int32(m.ExcTag)
	v1757 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1416
	v1760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 28, 1))))
	if v1760 == int32(1) {
		goto L298
	} else {
		goto L299
	}
L280:
	;
	v1688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686)), 8, 4)))
	if v1688 == int32(0) {
		goto L237
	} else {
		goto L281
	}
L281:
	;
	v1691 = int32(1)
	switch v1488 {
	case 0, 1:
		goto L284
	case 2:
		goto L283
	default:
		v1823 = v1691
		goto L234
	}
L282:
	;
	v1736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 36, 4)))
	v1737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1736)), 0, 4)))
	v1738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 40, 4)))
	v1739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1738)), 0, 4)))
	v1740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 28, 4)))
	v1741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 116, 4)))
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 3236, 4)))
	v1743 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1742)), 100, 2))))
	v1747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741+v1743<<(uint(int32(2))%32))), 0, 4)))
	v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686)), 4, 4)))
	v1749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686)), 8, 4)))
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1735)), 8, 4)))
	v1751 = m.T0[v1750].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v1734, v753, v1737, v1739, v1747, v1748, v1749)
	mBase = m.M
	v1752 = m.ExcPending
	if v1752 != 0 {
		goto L279
	} else {
		goto L297
	}
L283:
	;
	goto L291
L284:
	;
	goto L285
L285:
	;
	v1693 = F_alloc_root(m, v753, int32(16))
	mBase = m.M
	v1694 = m.ExcPending
	if v1694 != 0 {
		goto L287
	} else {
		goto L288
	}
L286:
	;
	if v1693 == int32(0) {
		v1823 = v1691
		goto L234
	} else {
		goto L290
	}
L287:
	;
	m.ExcPending = 0
	m.G0 = v1416
	F__ZSt9terminatev(m)
	mBase = m.M
	v1700 = m.ExcPending
	if v1700 != 0 {
		goto L279
	} else {
		goto L289
	}
L288:
	;
	goto L286
L289:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693)), 4, 4))) = v1488
	v1704 = int32(16835848)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693)), 0, 4))) = v1704
	v1734 = v1693
	v1735 = v1704
	goto L282
L291:
	;
	v1708 = F_alloc_root(m, v753, int32(148))
	mBase = m.M
	v1709 = m.ExcPending
	if v1709 != 0 {
		goto L293
	} else {
		goto L294
	}
L292:
	;
	if v1708 == int32(0) {
		v1823 = v1691
		goto L234
	} else {
		goto L296
	}
L293:
	;
	m.ExcPending = 0
	m.G0 = v1416
	F__ZSt9terminatev(m)
	mBase = m.M
	v1715 = m.ExcPending
	if v1715 != 0 {
		goto L279
	} else {
		goto L295
	}
L294:
	;
	goto L292
L295:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L296:
	;
	v1720 = int32(0)
	base.MemoryFill(m, v1708+int32(4), v1720, int32(144))
	v1723 = int32(17028880)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 0, 4))) = v1723
	v1725, v1725__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1708, int32(8), v1725, v1725__h)
	base.Simd_p_v128_store(m, v1708, int32(24), v1725, v1725__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 40, 4))) = v1720
	v1734 = v1708
	v1735 = v1723
	goto L282
L297:
	;
	goto L235
L298:
	;
	v1763 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 28, 1))) = uint8(v1763)
	goto L301
L299:
	;
	goto L300
L300:
	;
	{
		m.ExcTag = uint32(v1756)
		m.ExcVals[0] = uint64(v1757)
		m.ExcPending = 1
	}
	goto L240
L301:
	;
	v1765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 12, 4)))
	F_my_free(m, v1765)
	mBase = m.M
	v1767 = m.ExcPending
	if v1767 != 0 {
		goto L303
	} else {
		goto L304
	}
L302:
	;
	goto L300
L303:
	;
	m.ExcPending = 0
	m.G0 = v1416
	F__ZSt9terminatev(m)
	mBase = m.M
	v1773 = m.ExcPending
	if v1773 != 0 {
		goto L240
	} else {
		goto L305
	}
L304:
	;
	goto L302
L305:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L306:
	;
	v1785 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 828, 1))) = uint8(v1785)
	goto L309
L307:
	;
	goto L308
L308:
	;
	{
		m.ExcTag = uint32(v1778)
		m.ExcVals[0] = uint64(v1779)
		m.ExcPending = 1
	}
	v2532 = v1101
	goto L116
L309:
	;
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 812, 4)))
	F_my_free(m, v1787)
	mBase = m.M
	v1789 = m.ExcPending
	if v1789 != 0 {
		goto L311
	} else {
		goto L312
	}
L310:
	;
	goto L308
L311:
	;
	m.ExcPending = 0
	m.G0 = v1416
	F__ZSt9terminatev(m)
	mBase = m.M
	v1795 = m.ExcPending
	if v1795 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L313
	}
L312:
	;
	goto L310
L313:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L314:
	;
	v1800 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 28, 1))) = uint8(v1800)
	goto L315
L315:
	;
	v1802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 12, 4)))
	F_my_free(m, v1802)
	mBase = m.M
	v1804 = m.ExcPending
	if v1804 != 0 {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	m.ExcPending = 0
	m.G0 = v1416
	F__ZSt9terminatev(m)
	mBase = m.M
	v1810 = m.ExcPending
	if v1810 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L319
	}
L318:
	;
	goto L233
L319:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L320:
	;
	v1823 = int32(0)
	goto L234
L321:
	;
	v1813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 0, 4)))
	v1814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 4, 4)))
	m.T0[v1814].(func(*base.Module, int32))(m, v1734)
	mBase = m.M
	v1816 = m.ExcPending
	if v1816 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L324
	}
L322:
	;
	goto L323
L323:
	;
	v1817 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 36, 1))) = uint8(v1817)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 32, 4))) = v1734
	goto L320
L324:
	;
	goto L320
L325:
	;
	v1827 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 28, 1))) = uint8(v1827)
	goto L328
L326:
	;
	goto L327
L327:
	;
	if v1823 == int32(0) {
		goto L227
	} else {
		goto L333
	}
L328:
	;
	v1829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416)), 12, 4)))
	F_my_free(m, v1829)
	mBase = m.M
	v1831 = m.ExcPending
	if v1831 != 0 {
		goto L330
	} else {
		goto L331
	}
L329:
	;
	goto L327
L330:
	;
	m.ExcPending = 0
	m.G0 = v1416
	F__ZSt9terminatev(m)
	mBase = m.M
	v1837 = m.ExcPending
	if v1837 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L332
	}
L331:
	;
	goto L329
L332:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L333:
	;
	goto L233
L334:
	;
	v1895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 44, 4))) = v1895 | int32(2)
	goto L336
L335:
	;
	goto L336
L336:
	;
	v1899 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 36, 1))))
	if v1899 != int32(1) {
		goto L337
	} else {
		goto L338
	}
L337:
	;
	v1345 = v1345 + int32(40)
	v1347 = v1347 + int32(4)
	goto L198
L338:
	;
	v1902 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 48, 1))) = uint8(v1902)
	v1904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 32, 4)))
	if v1904 == int32(0) {
		goto L337
	} else {
		goto L339
	}
L339:
	;
	v1907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 44, 4))) = v1907 | int32(8)
	goto L337
L340:
	;
	if base.Ui32(v1964) < base.Ui32(v1952+v1953*int32(120)) {
		goto L344
	} else {
		goto L345
	}
L342:
	;
	v1964 = v1964 + int32(120)
	v1966 = v1966 + int32(8)
	goto L340
L343:
	;
	if base.Ui32(v2356+v2135) <= base.Ui32(v2135) {
		goto L342
	} else {
		goto L391
	}
L344:
	;
	v1998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 24, 4)))
	v1999 = int32(0)
	v2005 = v1999
	v2010 = v1999
	goto L347
L345:
	;
	goto L346
L346:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 10364, 4))) = v1101
	goto L113
L347:
	;
	if base.Ui32(v2005) < base.Ui32(v1998) {
		goto L349
	} else {
		goto L350
	}
L348:
	;
	if v2010&int32(1) != 0 {
		goto L366
	} else {
		goto L367
	}
L349:
	;
	v2040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9624, 4)))
	v2041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6436, 4)))
	v2042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2041)), 0, 4)))
	v2043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2041)), 4, 4)))
	v2045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v2046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2040)), 0, 4)))
	v2047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2046)), 48, 4)))
	v2048 = m.T0[v2047].(func(*base.Module, int32, int32, int32, int32) int32)(m, v2040, v2042, v2043, v2045)
	mBase = m.M
	v2049 = m.ExcPending
	if v2049 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L352
	}
L350:
	;
	goto L351
L351:
	;
	goto L348
L352:
	;
	v2050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9628, 4)))
	v2051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6440, 4)))
	v2052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 0, 4)))
	v2053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 4, 4)))
	v2055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v2056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2050)), 0, 4)))
	v2057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2056)), 48, 4)))
	v2058 = m.T0[v2057].(func(*base.Module, int32, int32, int32, int32) int32)(m, v2050, v2052, v2053, v2055)
	mBase = m.M
	v2059 = m.ExcPending
	if v2059 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L353
	}
L353:
	;
	v2060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9632, 4)))
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 56, 4)))
	v2062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 60, 4)))
	v2064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v2065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2060)), 0, 4)))
	v2066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2065)), 48, 4)))
	v2067 = m.T0[v2066].(func(*base.Module, int32, int32, int32, int32) int32)(m, v2060, v2061, v2062, v2064)
	mBase = m.M
	v2068 = m.ExcPending
	if v2068 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L354
	}
L354:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9640, 4))) = v1964
	v2070 = int32(1)
	v2071 = v2005 + v2070
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9644, 4))) = v2071
	v2073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9636, 4)))
	v2076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2073)), 0, 4)))
	v2077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2076)), 72, 4)))
	v2078 = m.T0[v2077].(func(*base.Module, int32, int64, int32) int32)(m, v2073, base.I64_extend_i32_u(v2071), v2070)
	mBase = m.M
	v2079 = m.ExcPending
	if v2079 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L355
	}
L355:
	;
	v2080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6408, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9612, 4))) = v2080
	v2082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6412, 4)))
	v2083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6424, 4)))
	F__Z8key_copyPhPKhPK6st_keyjb(m, v655, v2082, v2083, v2080, int32(0))
	mBase = m.M
	v2086 = m.ExcPending
	if v2086 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L356
	}
L356:
	;
	v2087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6404, 4)))
	v2088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6412, 4)))
	v2089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9620, 4)))
	v2091 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v2087, v2088, v2089, v655, int32(-1))
	mBase = m.M
	v2092 = m.ExcPending
	if v2092 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L357
	}
L357:
	;
	v2093 = int64(0)
	if v2091 != 0 {
		v2115 = v2093
		goto L358
	} else {
		goto L359
	}
L358:
	;
	v2116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1966)), 0, 4)))
	v2117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 9644, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2116+v2117<<(uint(int32(3))%32)-int32(8))), 0, 8))) = v2115
	v2005 = v2071
	v2010 = v2010 | base.B2i32(v2091 == int32(0))
	goto L347
L359:
	;
	v2094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 6420, 4)))
	v2095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2094)), 116, 4)))
	v2096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2095)), 16, 4)))
	v2097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2096)), 8, 4)))
	if v2097 != 0 {
		goto L361
	} else {
		goto L362
	}
L360:
	;
	if v2103&int32(255) != 0 {
		v2115 = v2093
		goto L358
	} else {
		goto L364
	}
L361:
	;
	v2098 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2096)), 102, 1))))
	v2099 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2097)), 0, 1))))
	v2103 = v2098 & v2099
	goto L360
L362:
	;
	goto L363
L363:
	;
	v2101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2096)), 12, 4)))
	v2102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 506, 1))))
	v2103 = v2102
	goto L360
L364:
	;
	v2106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2096)), 0, 4)))
	v2107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2106)), 112, 4)))
	v2108 = m.T0[v2107].(func(*base.Module, int32) float64)(m, v2096)
	mBase = m.M
	v2109 = m.ExcPending
	if v2109 != 0 {
		v2532 = v1101
		goto L116
	} else {
		goto L365
	}
L365:
	;
	v2115 = base.I64_trunc_sat_f64_u(base.F64_mul(v2108, float64(100000)))
	goto L358
L366:
	;
	v2129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 44, 4))) = v2129 | int32(4)
	v2133 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1966)), 4, 1))) = uint8(v2133)
	goto L368
L367:
	;
	goto L368
L368:
	;
	v2135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 16, 4)))
	v2136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 24, 4)))
	if v2135 == v2136 {
		goto L342
	} else {
		goto L369
	}
L369:
	;
	v2139 = v2135 << (uint(int32(3)) % 32)
	v2140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1966)), 0, 4)))
	v2141 = v2139 + v2140
	v2142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2141)), 0, 8)))
	if base.F64_ne(base.F64_div(base.F64_convert_i64_u(v2142), float64(100000)), float64(0)) != 0 {
		goto L342
	} else {
		goto L370
	}
L370:
	;
	v2150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2141-int32(8))), 0, 8)))
	v2151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 8, 8)))
	v2152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 260, 4)))
	v2153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 684, 4)))
	v2157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2152+v2153*int32(120))), 16, 4)))
	if v2157 == int32(0) {
		goto L371
	} else {
		goto L372
	}
L371:
	;
	v2356 = int32(0)
	goto L343
L372:
	;
	goto L373
L373:
	;
	v2161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 36, 4)))
	v2162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	v2163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2162)), 24, 4)))
	v2166 = v2163 + v2153<<(uint(int32(3))%32)
	v2167 = int32(0)
	v2177 = v2167
	v2180 = v2167
	goto L374
L374:
	;
	if int32(base.Ui32(v2161)>>(uint(v2180)%32))&int32(1) == int32(0) {
		goto L377
	} else {
		goto L378
	}
L375:
	;
	v2356 = v2314
	goto L343
L376:
	;
	v2345 = v2180 + int32(1)
	if v2157 != v2345 {
		v2177 = v2314
		v2180 = v2345
		goto L374
	} else {
		goto L390
	}
L377:
	;
	if base.Ui32(v2177+v2135) <= base.Ui32(v2135) {
		v2314 = v2177
		goto L376
	} else {
		goto L380
	}
L378:
	;
	goto L379
L379:
	;
	v2285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1966)), 0, 4)))
	v2286 = int32(3)
	v2292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 0, 4)))
	v2296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2292+v2180<<(uint(v2286)%32))), 0, 8)))
	v2298 = float64(100000)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2285+v2135<<(uint(v2286)%32)+v2177<<(uint(v2286)%32))), 0, 8))) = base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i64_u(v2296), v2298), v2298))
	v2314 = v2177 + int32(1)
	goto L376
L380:
	;
	v2218 = v2139
	v2220 = v2177
	goto L381
L381:
	;
	v2252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1966)), 0, 4)))
	v2254 = float64(1)
	v2255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 0, 4)))
	v2258 = v2255 + v2180<<(uint(int32(3))%32)
	v2261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2258-int32(8))), 0, 8)))
	v2264 = base.F64_div(base.F64_convert_i64_u(v2261), float64(100000))
	if base.F64_gt(v2264, v2254) != 0 {
		goto L383
	} else {
		goto L384
	}
L382:
	;
	v2314 = v2177
	goto L376
L383:
	;
	v2267 = v2254
	goto L385
L384:
	;
	v2267 = v2264
	goto L385
L385:
	;
	v2268 = float64(100000)
	v2271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2258)), 0, 8)))
	if base.F64_gt(base.F64_div(base.F64_div(base.F64_convert_i64_u(v2271), v2268), v2267), float64(0)) != 0 {
		goto L386
	} else {
		goto L387
	}
L386:
	;
	v2278 = base.F64_mul(v2267, v2268)
	goto L388
L387:
	;
	v2278 = v2268
	goto L388
L388:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2252+v2218)), 0, 8))) = base.I64_trunc_sat_f64_u(v2278)
	v2284 = v2220 - int32(1)
	if v2284 != 0 {
		v2218 = v2218 + int32(8)
		v2220 = v2284
		goto L381
	} else {
		goto L389
	}
L389:
	;
	goto L382
L390:
	;
	goto L375
L391:
	;
	v2399 = v2135 << (uint(int32(3)) % 32)
	v2403 = v2356
	goto L392
L392:
	;
	v2433 = float64(1)
	v2434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1966)), 0, 4)))
	v2435 = v2434 + v2399
	v2436 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2435)), 0, 8)))
	v2439 = base.F64_div(base.F64_convert_i64_u(v2436), float64(100000))
	if base.F64_eq(v2439, float64(0)) != 0 {
		v2453 = v2433
		goto L394
	} else {
		goto L395
	}
L393:
	;
	goto L342
L394:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2435)), 0, 8))) = base.I64_trunc_sat_f64_u(base.F64_mul(v2453, float64(100000)))
	v2461 = v2403 - int32(1)
	if v2461 != 0 {
		v2399 = v2399 + int32(8)
		v2403 = v2461
		goto L392
	} else {
		goto L401
	}
L395:
	;
	v2442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 0, 1))))
	if v2442 != 0 {
		v2453 = v2433
		goto L394
	} else {
		goto L396
	}
L396:
	;
	if base.F64_gt(v2439, float64(1)) == int32(0) {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	v2453 = v2439
	goto L394
L398:
	;
	goto L399
L399:
	;
	v2447 = base.F64_div(v2439, base.F64_div(base.F64_convert_i64_u(v2151), base.F64_div(base.F64_convert_i64_u(v2150), float64(100000))))
	if base.F64_lt(v2447, float64(1)) == int32(0) {
		v2453 = v2447
		goto L394
	} else {
		goto L400
	}
L400:
	;
	v2453 = float64(1)
	goto L394
L401:
	;
	goto L393
L402:
	;
	v2589 = int32(0)
	v2591 = v684 + int32(176)
	v2592 = F___pthread_mutex_lock(m, v2591)
	mBase = m.M
	v2593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 284, 4)))
	if v2593 == v2589 {
		v2602 = v2589
		goto L405
	} else {
		goto L406
	}
L403:
	;
	goto L404
L404:
	;
	v2628 = F___pthread_mutex_unlock(m, v707)
	mBase = m.M
	v2629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 684, 4)))
	v2630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2629)), 40, 4)))
	v2631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	v2632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2631)), 644, 4)))
	if v2632 != 0 {
		goto L417
	} else {
		goto L418
	}
L405:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 284, 4))) = v2561
	v2604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2561)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2561)), 0, 4))) = v2604 + int32(1)
	v2608 = F___pthread_mutex_unlock(m, v2591)
	mBase = m.M
	if v2602 != 0 {
		goto L408
	} else {
		goto L409
	}
L406:
	;
	v2596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2593)), 0, 4)))
	v2598 = v2596 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2593)), 0, 4))) = v2598
	if v2598 != 0 {
		v2602 = v2589
		goto L405
	} else {
		goto L407
	}
L407:
	;
	v2600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 284, 4)))
	v2602 = v2600
	goto L405
L408:
	;
	v2609 = F__ZN19TABLE_STATISTICS_CBD2Ev(m, v2602)
	mBase = m.M
	v2610 = m.ExcPending
	if v2610 != 0 {
		v2948 = v641
		v2968 = v661
		goto L58
	} else {
		goto L411
	}
L409:
	;
	goto L410
L410:
	;
	F__ZN5TABLE31update_engine_independent_statsEv(m, v681)
	mBase = m.M
	v2624 = m.ExcPending
	if v2624 != 0 {
		v2948 = v641
		v2968 = v661
		goto L58
	} else {
		goto L416
	}
L411:
	;
	if v2609 == int32(0) {
		goto L413
	} else {
		goto L414
	}
L412:
	;
	goto L410
L413:
	;
	F_dlfree(m, v2609)
	mBase = m.M
	goto L412
L414:
	;
	v2614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2614 == int32(0) {
		goto L413
	} else {
		goto L415
	}
L415:
	;
	v2618 = F_malloc_usable_size(m, v2609)
	mBase = m.M
	v2621 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2618))
	goto L413
L416:
	;
	goto L404
L417:
	;
	v2633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 112, 4)))
	v2637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2630)), 24, 4)))
	v2642 = v2633
	v2643 = v2637
	goto L420
L418:
	;
	v2692 = v2630
	goto L419
L419:
	;
	v2723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 116, 4)))
	v2724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2723)), 0, 4)))
	if v2724 != 0 {
		goto L423
	} else {
		goto L424
	}
L420:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2642+int32(88))), 0, 4))) = v2643
	v2682 = v2642 + int32(120)
	if base.Ui32(v2682) < base.Ui32(v2633+v2632*int32(120)) {
		v2642 = v2682
		v2643 = v2643 + int32(8)
		goto L420
	} else {
		goto L422
	}
L421:
	;
	v2684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2629)), 40, 4)))
	v2692 = v2684
	goto L419
L422:
	;
	goto L421
L423:
	;
	v2727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2692)), 20, 4)))
	v2732 = v2724
	v2733 = v2723 + int32(4)
	v2734 = v2727
	goto L426
L424:
	;
	goto L425
L425:
	;
	v2810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 684, 4)))
	v2811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2810)), 44, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 530, 1))) = uint8(base.B2i32(v2811 != int32(0)))
	v2894 = v2576
	goto L68
L426:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2732)), 116, 4))) = v2734
	v2769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2733)), 0, 4)))
	if v2769 != 0 {
		v2732 = v2769
		v2733 = v2733 + int32(4)
		v2734 = v2734 + int32(40)
		goto L426
	} else {
		goto L428
	}
L427:
	;
	goto L425
L428:
	;
	goto L427
L429:
	;
	goto L81
L430:
	;
	F_dlfree(m, v743)
	mBase = m.M
	goto L429
L431:
	;
	v2818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2818 == int32(0) {
		goto L430
	} else {
		goto L432
	}
L432:
	;
	v2822 = F_malloc_usable_size(m, v743)
	mBase = m.M
	v2825 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2822))
	goto L430
L433:
	;
	goto L57
L434:
	;
	{
		m.ExcTag = uint32(v2983)
		m.ExcVals[0] = uint64(v2984)
		m.ExcPending = 1
	}
	goto L25
L435:
	;
	v2990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2928)), 2420, 4)))
	if v2990 != 0 {
		goto L438
	} else {
		goto L439
	}
L436:
	;
	v3007 = v2908
	goto L1
L437:
	;
	m.ExcPending = 0
	m.G0 = v2908
	F__ZSt9terminatev(m)
	mBase = m.M
	v3003 = m.ExcPending
	if v3003 != 0 {
		goto L25
	} else {
		goto L443
	}
L438:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v2928)
	mBase = m.M
	v2992 = m.ExcPending
	if v2992 != 0 {
		goto L437
	} else {
		goto L441
	}
L439:
	;
	goto L440
L440:
	;
	F_free_root(m, v2928+int32(2324), int32(0))
	mBase = m.M
	v2997 = m.ExcPending
	if v2997 != 0 {
		goto L437
	} else {
		goto L442
	}
L441:
	;
	goto L440
L442:
	;
	goto L436
L443:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z26sql_backup_definition_filePK25st_mysql_const_lex_stringPS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v5 + v6
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v10 + v6
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		base.MemoryCopy(m, v9, v13, v12)
	} else {
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v15)), 0, 1))) = uint8(v17)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v19+int32(1))), 0, 1))) = uint8(v23)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = F_my_copy(m, v25, v26, int32(16))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		return v28
	}
}
