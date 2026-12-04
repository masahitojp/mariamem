package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN13MYSQL_BIN_LOG14log_xa_prepareEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(224)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
	if v14 == v4 {
		v180 = v4
		m.G0 = v11 + int32(224)
		return v180
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
		if v18 != int32(105) {
			v180 = v4
			m.G0 = v11 + int32(224)
			return v180
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v22<<(uint(int32(5))%32))), 7572, 4)))
			if v26 == int32(0) {
				v180 = v4
				m.G0 = v11 + int32(224)
				return v180
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
				if v30 != 0 {
					v31 = F__ZN3THD21binlog_setup_trx_dataEv(m, l1)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						if v31 == int32(0) {
							v180 = int32(1)
							m.G0 = v11 + int32(224)
							return v180
						} else {
							v42 = int32(1)
							v46 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v11+int32(8), l1, int32(8728740), int32(6), v42, v42, v42, int32(0))
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4))) = int32(2)
								v52 = int32(0)
								v55 = v31 + int32(272)
								v56 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, l0+int32(8), v46, v52, v52, v55)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									v58 = int32(m.ExcTag)
									v59 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v62 = F__ZN15Query_log_eventD2Ev(m, v46)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
									} else {
										{
											m.ExcTag = uint32(v58)
											m.ExcVals[0] = uint64(v59)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(16754308)
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 72, 4)))
									if v70 != 0 {
										F_my_free(m, v70)
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v78 = m.ExcPending
											if v78 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(16752116)
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
											if v81 == int32(0) {
												v97 = int32(1)
												if v56 != 0 {
													v180 = v97
													m.G0 = v11 + int32(224)
													return v180
												} else {
													v99 = F_my_b_flush_io_cache(m, v55, int32(0))
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
														return int32(0)
													} else {
														if v99 != 0 {
															v180 = v97
															m.G0 = v11 + int32(224)
															return v180
														} else {
															v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
															v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(40))), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 456, 4))) = v104 + int32(12)
															v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
															v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(8))), 0, 4)))
															if v114 == int32(0) {
																v131 = int32(0)
															} else {
																v119 = int32(0)
																v120 = v114
																for {
																	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 1))))
																	if v121&int32(1) != 0 {
																		v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
																		v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 44, 4)))
																		v129 = v119 + base.B2i32(v125 != int32(0))
																	} else {
																		v129 = v119
																	}
																	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
																	if v130 != 0 {
																		v119 = v129
																		v120 = v130
																		continue
																	} else {
																		break
																	}
																	break
																}
																v131 = v129
															}
															v134 = F___pthread_mutex_lock(m, int32(27470880))
															mBase = m.M
															v136 = v31 + int32(432)
															v138 = v131 & int32(255)
															v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
															v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 208, 4)))
															v142 = m.T0[v141].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
															mBase = m.M
															v143 = m.ExcPending
															if v143 != 0 {
																return int32(0)
															} else {
																v145 = F___pthread_mutex_unlock(m, int32(27470880))
																mBase = m.M
																if v142 == int32(0) {
																	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 212, 4)))
																	v151 = m.T0[v150].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
																	mBase = m.M
																	v152 = m.ExcPending
																	if v152 != 0 {
																		return int32(0)
																	} else {
																		v153 = v151
																		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																		if v155 != 0 {
																			F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																			mBase = m.M
																			v157 = m.ExcPending
																			if v157 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																				v172 = int32(0)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																				v180 = v153
																				m.G0 = v11 + int32(224)
																				return v180
																			}
																		} else {
																			F__ZN17binlog_cache_data5resetEv(m, v55)
																			mBase = m.M
																			v169 = m.ExcPending
																			if v169 != 0 {
																				return int32(0)
																			} else {
																				v170 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																				v172 = int32(0)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																				v180 = v153
																				m.G0 = v11 + int32(224)
																				return v180
																			}
																		}
																	}
																} else {
																	v153 = v97
																	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																	if v155 != 0 {
																		F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																		mBase = m.M
																		v157 = m.ExcPending
																		if v157 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																			v172 = int32(0)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																			v180 = v153
																			m.G0 = v11 + int32(224)
																			return v180
																		}
																	} else {
																		F__ZN17binlog_cache_data5resetEv(m, v55)
																		mBase = m.M
																		v169 = m.ExcPending
																		if v169 != 0 {
																			return int32(0)
																		} else {
																			v170 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																			v172 = int32(0)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																			v180 = v153
																			m.G0 = v11 + int32(224)
																			return v180
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 42, 1))))
												if v84&int32(1) == int32(0) {
													v97 = int32(1)
													if v56 != 0 {
														v180 = v97
														m.G0 = v11 + int32(224)
														return v180
													} else {
														v99 = F_my_b_flush_io_cache(m, v55, int32(0))
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
															return int32(0)
														} else {
															if v99 != 0 {
																v180 = v97
																m.G0 = v11 + int32(224)
																return v180
															} else {
																v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(40))), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 456, 4))) = v104 + int32(12)
																v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(8))), 0, 4)))
																if v114 == int32(0) {
																	v131 = int32(0)
																} else {
																	v119 = int32(0)
																	v120 = v114
																	for {
																		v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 1))))
																		if v121&int32(1) != 0 {
																			v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
																			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 44, 4)))
																			v129 = v119 + base.B2i32(v125 != int32(0))
																		} else {
																			v129 = v119
																		}
																		v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
																		if v130 != 0 {
																			v119 = v129
																			v120 = v130
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v131 = v129
																}
																v134 = F___pthread_mutex_lock(m, int32(27470880))
																mBase = m.M
																v136 = v31 + int32(432)
																v138 = v131 & int32(255)
																v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 208, 4)))
																v142 = m.T0[v141].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
																mBase = m.M
																v143 = m.ExcPending
																if v143 != 0 {
																	return int32(0)
																} else {
																	v145 = F___pthread_mutex_unlock(m, int32(27470880))
																	mBase = m.M
																	if v142 == int32(0) {
																		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																		v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 212, 4)))
																		v151 = m.T0[v150].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
																		mBase = m.M
																		v152 = m.ExcPending
																		if v152 != 0 {
																			return int32(0)
																		} else {
																			v153 = v151
																			v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																			if v155 != 0 {
																				F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																				mBase = m.M
																				v157 = m.ExcPending
																				if v157 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																					v172 = int32(0)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																					v180 = v153
																					m.G0 = v11 + int32(224)
																					return v180
																				}
																			} else {
																				F__ZN17binlog_cache_data5resetEv(m, v55)
																				mBase = m.M
																				v169 = m.ExcPending
																				if v169 != 0 {
																					return int32(0)
																				} else {
																					v170 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																					v172 = int32(0)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																					v180 = v153
																					m.G0 = v11 + int32(224)
																					return v180
																				}
																			}
																		}
																	} else {
																		v153 = v97
																		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																		if v155 != 0 {
																			F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																			mBase = m.M
																			v157 = m.ExcPending
																			if v157 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																				v172 = int32(0)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																				v180 = v153
																				m.G0 = v11 + int32(224)
																				return v180
																			}
																		} else {
																			F__ZN17binlog_cache_data5resetEv(m, v55)
																			mBase = m.M
																			v169 = m.ExcPending
																			if v169 != 0 {
																				return int32(0)
																			} else {
																				v170 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																				v172 = int32(0)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																				v180 = v153
																				m.G0 = v11 + int32(224)
																				return v180
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													F_my_free(m, v81)
													mBase = m.M
													v90 = m.ExcPending
													if v90 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v96 = m.ExcPending
														if v96 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v97 = int32(1)
														if v56 != 0 {
															v180 = v97
															m.G0 = v11 + int32(224)
															return v180
														} else {
															v99 = F_my_b_flush_io_cache(m, v55, int32(0))
															mBase = m.M
															v100 = m.ExcPending
															if v100 != 0 {
																return int32(0)
															} else {
																if v99 != 0 {
																	v180 = v97
																	m.G0 = v11 + int32(224)
																	return v180
																} else {
																	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(40))), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 456, 4))) = v104 + int32(12)
																	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(8))), 0, 4)))
																	if v114 == int32(0) {
																		v131 = int32(0)
																	} else {
																		v119 = int32(0)
																		v120 = v114
																		for {
																			v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 1))))
																			if v121&int32(1) != 0 {
																				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
																				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 44, 4)))
																				v129 = v119 + base.B2i32(v125 != int32(0))
																			} else {
																				v129 = v119
																			}
																			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
																			if v130 != 0 {
																				v119 = v129
																				v120 = v130
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v131 = v129
																	}
																	v134 = F___pthread_mutex_lock(m, int32(27470880))
																	mBase = m.M
																	v136 = v31 + int32(432)
																	v138 = v131 & int32(255)
																	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 208, 4)))
																	v142 = m.T0[v141].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
																	mBase = m.M
																	v143 = m.ExcPending
																	if v143 != 0 {
																		return int32(0)
																	} else {
																		v145 = F___pthread_mutex_unlock(m, int32(27470880))
																		mBase = m.M
																		if v142 == int32(0) {
																			v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 212, 4)))
																			v151 = m.T0[v150].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
																			mBase = m.M
																			v152 = m.ExcPending
																			if v152 != 0 {
																				return int32(0)
																			} else {
																				v153 = v151
																				v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																				if v155 != 0 {
																					F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																					mBase = m.M
																					v157 = m.ExcPending
																					if v157 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																						v172 = int32(0)
																						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																						v180 = v153
																						m.G0 = v11 + int32(224)
																						return v180
																					}
																				} else {
																					F__ZN17binlog_cache_data5resetEv(m, v55)
																					mBase = m.M
																					v169 = m.ExcPending
																					if v169 != 0 {
																						return int32(0)
																					} else {
																						v170 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																						v172 = int32(0)
																						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																						v180 = v153
																						m.G0 = v11 + int32(224)
																						return v180
																					}
																				}
																			}
																		} else {
																			v153 = v97
																			v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																			if v155 != 0 {
																				F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																				mBase = m.M
																				v157 = m.ExcPending
																				if v157 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																					v172 = int32(0)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																					v180 = v153
																					m.G0 = v11 + int32(224)
																					return v180
																				}
																			} else {
																				F__ZN17binlog_cache_data5resetEv(m, v55)
																				mBase = m.M
																				v169 = m.ExcPending
																				if v169 != 0 {
																					return int32(0)
																				} else {
																					v170 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																					v172 = int32(0)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																					v180 = v153
																					m.G0 = v11 + int32(224)
																					return v180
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
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(16752116)
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
										if v81 == int32(0) {
											v97 = int32(1)
											if v56 != 0 {
												v180 = v97
												m.G0 = v11 + int32(224)
												return v180
											} else {
												v99 = F_my_b_flush_io_cache(m, v55, int32(0))
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
													return int32(0)
												} else {
													if v99 != 0 {
														v180 = v97
														m.G0 = v11 + int32(224)
														return v180
													} else {
														v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
														v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(40))), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 456, 4))) = v104 + int32(12)
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
														v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(8))), 0, 4)))
														if v114 == int32(0) {
															v131 = int32(0)
														} else {
															v119 = int32(0)
															v120 = v114
															for {
																v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 1))))
																if v121&int32(1) != 0 {
																	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
																	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 44, 4)))
																	v129 = v119 + base.B2i32(v125 != int32(0))
																} else {
																	v129 = v119
																}
																v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
																if v130 != 0 {
																	v119 = v129
																	v120 = v130
																	continue
																} else {
																	break
																}
																break
															}
															v131 = v129
														}
														v134 = F___pthread_mutex_lock(m, int32(27470880))
														mBase = m.M
														v136 = v31 + int32(432)
														v138 = v131 & int32(255)
														v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
														v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 208, 4)))
														v142 = m.T0[v141].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
														mBase = m.M
														v143 = m.ExcPending
														if v143 != 0 {
															return int32(0)
														} else {
															v145 = F___pthread_mutex_unlock(m, int32(27470880))
															mBase = m.M
															if v142 == int32(0) {
																v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 212, 4)))
																v151 = m.T0[v150].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
																mBase = m.M
																v152 = m.ExcPending
																if v152 != 0 {
																	return int32(0)
																} else {
																	v153 = v151
																	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																	if v155 != 0 {
																		F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																		mBase = m.M
																		v157 = m.ExcPending
																		if v157 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																			v172 = int32(0)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																			v180 = v153
																			m.G0 = v11 + int32(224)
																			return v180
																		}
																	} else {
																		F__ZN17binlog_cache_data5resetEv(m, v55)
																		mBase = m.M
																		v169 = m.ExcPending
																		if v169 != 0 {
																			return int32(0)
																		} else {
																			v170 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																			v172 = int32(0)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																			v180 = v153
																			m.G0 = v11 + int32(224)
																			return v180
																		}
																	}
																}
															} else {
																v153 = v97
																v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																if v155 != 0 {
																	F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																	mBase = m.M
																	v157 = m.ExcPending
																	if v157 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																		v172 = int32(0)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																		v180 = v153
																		m.G0 = v11 + int32(224)
																		return v180
																	}
																} else {
																	F__ZN17binlog_cache_data5resetEv(m, v55)
																	mBase = m.M
																	v169 = m.ExcPending
																	if v169 != 0 {
																		return int32(0)
																	} else {
																		v170 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																		v172 = int32(0)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																		v180 = v153
																		m.G0 = v11 + int32(224)
																		return v180
																	}
																}
															}
														}
													}
												}
											}
										} else {
											v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 42, 1))))
											if v84&int32(1) == int32(0) {
												v97 = int32(1)
												if v56 != 0 {
													v180 = v97
													m.G0 = v11 + int32(224)
													return v180
												} else {
													v99 = F_my_b_flush_io_cache(m, v55, int32(0))
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
														return int32(0)
													} else {
														if v99 != 0 {
															v180 = v97
															m.G0 = v11 + int32(224)
															return v180
														} else {
															v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
															v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(40))), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 456, 4))) = v104 + int32(12)
															v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
															v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(8))), 0, 4)))
															if v114 == int32(0) {
																v131 = int32(0)
															} else {
																v119 = int32(0)
																v120 = v114
																for {
																	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 1))))
																	if v121&int32(1) != 0 {
																		v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
																		v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 44, 4)))
																		v129 = v119 + base.B2i32(v125 != int32(0))
																	} else {
																		v129 = v119
																	}
																	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
																	if v130 != 0 {
																		v119 = v129
																		v120 = v130
																		continue
																	} else {
																		break
																	}
																	break
																}
																v131 = v129
															}
															v134 = F___pthread_mutex_lock(m, int32(27470880))
															mBase = m.M
															v136 = v31 + int32(432)
															v138 = v131 & int32(255)
															v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
															v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 208, 4)))
															v142 = m.T0[v141].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
															mBase = m.M
															v143 = m.ExcPending
															if v143 != 0 {
																return int32(0)
															} else {
																v145 = F___pthread_mutex_unlock(m, int32(27470880))
																mBase = m.M
																if v142 == int32(0) {
																	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 212, 4)))
																	v151 = m.T0[v150].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
																	mBase = m.M
																	v152 = m.ExcPending
																	if v152 != 0 {
																		return int32(0)
																	} else {
																		v153 = v151
																		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																		if v155 != 0 {
																			F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																			mBase = m.M
																			v157 = m.ExcPending
																			if v157 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																				v172 = int32(0)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																				v180 = v153
																				m.G0 = v11 + int32(224)
																				return v180
																			}
																		} else {
																			F__ZN17binlog_cache_data5resetEv(m, v55)
																			mBase = m.M
																			v169 = m.ExcPending
																			if v169 != 0 {
																				return int32(0)
																			} else {
																				v170 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																				v172 = int32(0)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																				v180 = v153
																				m.G0 = v11 + int32(224)
																				return v180
																			}
																		}
																	}
																} else {
																	v153 = v97
																	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																	if v155 != 0 {
																		F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																		mBase = m.M
																		v157 = m.ExcPending
																		if v157 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																			v172 = int32(0)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																			v180 = v153
																			m.G0 = v11 + int32(224)
																			return v180
																		}
																	} else {
																		F__ZN17binlog_cache_data5resetEv(m, v55)
																		mBase = m.M
																		v169 = m.ExcPending
																		if v169 != 0 {
																			return int32(0)
																		} else {
																			v170 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																			v172 = int32(0)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																			v180 = v153
																			m.G0 = v11 + int32(224)
																			return v180
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												F_my_free(m, v81)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v96 = m.ExcPending
													if v96 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v97 = int32(1)
													if v56 != 0 {
														v180 = v97
														m.G0 = v11 + int32(224)
														return v180
													} else {
														v99 = F_my_b_flush_io_cache(m, v55, int32(0))
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
															return int32(0)
														} else {
															if v99 != 0 {
																v180 = v97
																m.G0 = v11 + int32(224)
																return v180
															} else {
																v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(40))), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 456, 4))) = v104 + int32(12)
																v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
																v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(8))), 0, 4)))
																if v114 == int32(0) {
																	v131 = int32(0)
																} else {
																	v119 = int32(0)
																	v120 = v114
																	for {
																		v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 1))))
																		if v121&int32(1) != 0 {
																			v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
																			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 44, 4)))
																			v129 = v119 + base.B2i32(v125 != int32(0))
																		} else {
																			v129 = v119
																		}
																		v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
																		if v130 != 0 {
																			v119 = v129
																			v120 = v130
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v131 = v129
																}
																v134 = F___pthread_mutex_lock(m, int32(27470880))
																mBase = m.M
																v136 = v31 + int32(432)
																v138 = v131 & int32(255)
																v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 208, 4)))
																v142 = m.T0[v141].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
																mBase = m.M
																v143 = m.ExcPending
																if v143 != 0 {
																	return int32(0)
																} else {
																	v145 = F___pthread_mutex_unlock(m, int32(27470880))
																	mBase = m.M
																	if v142 == int32(0) {
																		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																		v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 212, 4)))
																		v151 = m.T0[v150].(func(*base.Module, int32, int32, int32) int32)(m, l1, v136, v138)
																		mBase = m.M
																		v152 = m.ExcPending
																		if v152 != 0 {
																			return int32(0)
																		} else {
																			v153 = v151
																			v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																			if v155 != 0 {
																				F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																				mBase = m.M
																				v157 = m.ExcPending
																				if v157 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																					v172 = int32(0)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																					v180 = v153
																					m.G0 = v11 + int32(224)
																					return v180
																				}
																			} else {
																				F__ZN17binlog_cache_data5resetEv(m, v55)
																				mBase = m.M
																				v169 = m.ExcPending
																				if v169 != 0 {
																					return int32(0)
																				} else {
																					v170 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																					v172 = int32(0)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																					v180 = v153
																					m.G0 = v11 + int32(224)
																					return v180
																				}
																			}
																		}
																	} else {
																		v153 = v97
																		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
																		if v155 != 0 {
																			F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v55)
																			mBase = m.M
																			v157 = m.ExcPending
																			if v157 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1208, 4))) = v31 + int32(1204)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1200, 8))) = int64(0)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 8))) = int64(-1)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 372, 4))) = int32(9368)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 308, 4))) = v31
																				v172 = int32(0)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																				v180 = v153
																				m.G0 = v11 + int32(224)
																				return v180
																			}
																		} else {
																			F__ZN17binlog_cache_data5resetEv(m, v55)
																			mBase = m.M
																			v169 = m.ExcPending
																			if v169 != 0 {
																				return int32(0)
																			} else {
																				v170 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 1))) = uint8(v170)
																				v172 = int32(0)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1225, 2))) = uint16(v172)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1213, 2))) = uint16(v172)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1192, 8))) = int64(0)
																				v180 = v153
																				m.G0 = v11 + int32(224)
																				return v180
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
					v66 = F__Z13binlog_commitP3THDbb(m, l1, l2, int32(0))
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						v180 = v66
						m.G0 = v11 + int32(224)
						return v180
					}
				}
			}
		}
	}
}
func F__ZN13MYSQL_BIN_LOG18do_binlog_recoveryEPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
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
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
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
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(1488)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1464, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 952, 1))) = uint8(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 944, 8))) = int64(-1)
	v20, v20__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(1472), v20, v20__h)
	v26 = F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg(m, v12+int32(576), int32(255))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L4
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16752116)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
	if v224 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L4:
	;
	v33 = F__ZN13MYSQL_BIN_LOG12find_log_posEP11st_log_infoPKcb(m, l0, v12+int32(944), int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v217 = v188
	goto L3
L6:
	;
	v206 = int32(m.ExcTag)
	v207 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v210 = F__ZN9Log_eventD2Ev(m, v26)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L1
	} else {
		goto L74
	}
L7:
	;
	if v33 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if v33 != int32(-1) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 120, 1))))
	if v47 != 0 {
		goto L19
	} else {
		goto L20
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v33
	F__Z15sql_print_errorPKcz(m, int32(8883636), v12)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L6
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v41 = F__ZN13MYSQL_BIN_LOG20read_state_from_fileEv(m)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L6
	} else {
		goto L15
	}
L14:
	;
	v217 = v33
	goto L3
L15:
	;
	if v41 != int32(2) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v46 = v41
	goto L18
L17:
	;
	v46 = int32(0)
	goto L18
L18:
	;
	v217 = v46
	goto L3
L19:
	;
	goto L23
L20:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 121, 1))))
	if v48 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 122, 1))))
	if v49 != 0 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v217 = int32(1)
	goto L3
L23:
	;
	goto L27
L24:
	;
	if v92 != int32(-1) {
		goto L36
	} else {
		goto L37
	}
L25:
	;
	v92 = F__ZN13MYSQL_BIN_LOG13find_next_logEP11st_log_infob(m, l0, v12+int32(944))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L6
	} else {
		goto L34
	}
L26:
	;
	goto L25
L27:
	;
	v66 = v12 - int32(-64)
	v67 = v12 + int32(952)
	v68 = int32(511)
	goto L30
L29:
	;
	v84 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v84)
	goto L26
L30:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v70)
	if v70 == int32(0) {
		goto L26
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v74 = int32(1)
	v75 = v66 + v74
	v79 = v68 - v74
	if v79 != 0 {
		v66 = v75
		v67 = v67 + v74
		v68 = v79
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	if v92 == int32(0) {
		goto L23
	} else {
		goto L35
	}
L35:
	;
	goto L24
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v92
	F__Z15sql_print_errorPKcz(m, int32(8883636), v12+int32(16))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L6
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v111 = F__Z11open_binlogP11st_io_cachePKcPS2_(m, v12+int32(776), v12-int32(-64), v12+int32(940))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L6
	} else {
		goto L40
	}
L39:
	;
	v217 = int32(-2)
	goto L3
L40:
	;
	if v111 < int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 940, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v115
	F__Z15sql_print_errorPKcz(m, int32(8519084), v12+int32(32))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L6
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27397944, 0, 1))))
	v129 = m.G1
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
	goto L46
L44:
	;
	v217 = int32(1)
	goto L3
L45:
	;
	v192 = F_end_io_cache(m, v12+int32(776))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L6
	} else {
		goto L72
	}
L46:
	;
	if v132 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 10446, 1))))
	if v136 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v140 = int32(-1)
	goto L49
L49:
	;
	v141 = F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm(m, v12+int32(776), v12+int32(60), v26, v128, v140)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L6
	} else {
		goto L53
	}
L50:
	;
	v137 = int32(27398092)
	goto L52
L51:
	;
	v137 = v132 + int32(2136)
	goto L52
L52:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v140 = v138
	goto L49
L53:
	;
	if v141 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v188 = int32(-1)
	goto L45
L55:
	;
	goto L56
L56:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16, 4)))
	v148 = m.T0[v147].(func(*base.Module, int32) int32)(m, v141)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L6
	} else {
		goto L57
	}
L57:
	;
	if v148 != int32(15) {
		v183 = int32(-1)
		goto L58
	} else {
		goto L59
	}
L58:
	;
	goto L68
L59:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 40, 1))))
	if v153&int32(1) != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
	F__Z21sql_print_informationPKcz(m, int32(8510182), v12+int32(48))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L6
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v170 = F__ZN13MYSQL_BIN_LOG20read_state_from_fileEv(m)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L6
	} else {
		goto L65
	}
L63:
	;
	v168 = F__ZN13MYSQL_BIN_LOG7recoverEP11st_log_infoPKcP11st_io_cacheP28Format_description_log_eventb(m, l0, v12+int32(944), v12-int32(-64), v12+int32(776), v141, l2)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L6
	} else {
		goto L64
	}
L64:
	;
	v183 = v168
	goto L58
L65:
	;
	if v170 != int32(2) {
		v183 = v170
		goto L58
	} else {
		goto L66
	}
L66:
	;
	v181 = F__ZN13MYSQL_BIN_LOG7recoverEP11st_log_infoPKcP11st_io_cacheP28Format_description_log_eventb(m, l0, v12+int32(944), v12-int32(-64), v12+int32(776), v141, int32(0))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L6
	} else {
		goto L67
	}
L67:
	;
	v183 = v181
	goto L58
L68:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 36, 4)))
	m.T0[v185].(func(*base.Module, int32))(m, v141)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v188 = v183
	goto L45
L70:
	;
	goto L6
L71:
	;
	goto L69
L72:
	;
	v195 = F_my_close(m, v111, int32(16))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L6
	} else {
		goto L73
	}
L73:
	;
	goto L5
L74:
	;
	{
		m.ExcTag = uint32(v206)
		m.ExcVals[0] = uint64(v207)
		m.ExcPending = 1
	}
	goto L1
L75:
	;
	m.G0 = v12 + int32(1488)
	return v217
L76:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 42, 1))))
	if v227&int32(1) == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	goto L78
L78:
	;
	F_my_free(m, v224)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L75
L80:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L1
	} else {
		goto L82
	}
L81:
	;
	goto L79
L82:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int64
	_ = v190
	var v191 int64
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int64
	_ = v223
	var v224 int64
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int64
	_ = v256
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v356 int64
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v363 int64
	_ = v363
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v394 int64
	_ = v394
	var v395 int32
	_ = v395
	var v398 int64
	_ = v398
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v430 int32
	_ = v430
	var v432 int64
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v490 int32
	_ = v490
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v534 int32
	_ = v534
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v572 int32
	_ = v572
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v625 int64
	_ = v625
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v646 int64
	_ = v646
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v665 int64
	_ = v665
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v692 int64
	_ = v692
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v718 int32
	_ = v718
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v768 int64
	_ = v768
	var v769 int64
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v776 int32
	_ = v776
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v785 int64
	_ = v785
	var v786 int64
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v793 int32
	_ = v793
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v805 int32
	_ = v805
	var v814 int64
	_ = v814
	var v817 int32
	_ = v817
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v838 int64
	_ = v838
	var v840 int64
	_ = v840
	var v841 int32
	_ = v841
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v885 int32
	_ = v885
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v953 int32
	_ = v953
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	v4 = int32(0)
	v13 = int64(0)
	v17 = m.G0
	v19 = v17 - int32(32)
	m.G0 = v19
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 23, 1))) = uint8(v4)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470232, 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v26 == int32(1) {
		v646 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v650 = F___pthread_mutex_lock(m, int32(27470852))
	mBase = m.M
	v652 = F___pthread_mutex_unlock(m, int32(27466700))
	mBase = m.M
	v654 = F___pthread_mutex_lock(m, int32(27470880))
	mBase = m.M
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v656 != 0 {
		goto L182
	} else {
		goto L183
	}
L2:
	;
	if l0 != l1 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v437 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+int32(372))), 0, 4))) = v436
	goto L136
L4:
	;
	v34 = m.G1
	v38 = l0
	v46 = v4
	v48 = v13
	goto L9
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10192, 8)))
	v33 = v31
	goto L4
L6:
	;
	goto L7
L7:
	;
	if l0 != 0 {
		v33 = v13
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v430 = v4
	v432 = v13
	v435 = int32(1)
	goto L3
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v52 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(372))), 0, 4))) = v51
	goto L11
L10:
	;
	v430 = v416
	v432 = v394
	v435 = int32(0)
	goto L3
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v58)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v320
	if v320 != 0 {
		goto L104
	} else {
		goto L105
	}
L13:
	;
	return
L14:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v64 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v320 = int32(1026)
	goto L12
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4))) = v308
	goto L15
L17:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	if v282 != 0 {
		goto L92
	} else {
		goto L93
	}
L18:
	;
	if l2 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1212, 1))))
	if v165 != int32(1) {
		goto L56
	} else {
		goto L57
	}
L21:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 9936, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 40, 4)))
	if v72 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1212, 1))))
	if v95 != int32(1) {
		goto L33
	} else {
		goto L34
	}
L24:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(40))), 0, 4)))
	if v75 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v83 = int32(0)
	goto L26
L26:
	;
	v84 = int32(0)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1213, 1))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 1))))
	v90 = F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb(m, v70, v84, v83, v85, v33, v84, base.B2i32(v61 == int32(16)), v89)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L13
	} else {
		goto L31
	}
L27:
	;
	v83 = base.B2i32(v80 == int32(2))
	goto L26
L28:
	;
	v80 = int32(4)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	v80 = v79
	goto L27
L31:
	;
	if v90 != 0 {
		goto L15
	} else {
		goto L32
	}
L32:
	;
	goto L23
L33:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1213, 1))))
	if v120 != int32(1) {
		goto L42
	} else {
		goto L43
	}
L34:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 232, 4)))
	if v98 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 264, 4))))
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 8)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 48, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4)))
	if v101 == v102+base.I64_extend_i32_s(v103-v104) {
		goto L33
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v116 = v57 + int32(8)
	v117 = F__ZN9Event_log11write_cacheEP3THDP17binlog_cache_data(m, v114, v116)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L13
	} else {
		goto L40
	}
L38:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 236, 1))))
	if v109&int32(10) == int32(0) {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	if v117 != 0 {
		v308 = v116
		goto L16
	} else {
		goto L41
	}
L41:
	;
	goto L33
L42:
	;
	v145 = int32(0)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470768, 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 44, 4)))
	if v151 == int32(3) {
		goto L51
	} else {
		goto L52
	}
L43:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 496, 4)))
	if v123 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 528, 4))))
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 272, 8)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 312, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 304, 4)))
	if v126 == v127+base.I64_extend_i32_s(v128-v129) {
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v141 = v57 + int32(272)
	v142 = F__ZN9Event_log11write_cacheEP3THDP17binlog_cache_data(m, v139, v141)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L13
	} else {
		goto L49
	}
L47:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 500, 1))))
	if v134&int32(10) == int32(0) {
		goto L42
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	if v142 != 0 {
		v308 = v141
		goto L16
	} else {
		goto L50
	}
L50:
	;
	goto L42
L51:
	;
	v154 = v149
	goto L53
L52:
	;
	v154 = v145
	goto L53
L53:
	;
	v157 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, int32(27466696), v147, v154, int32(0), int32(27467464))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L13
	} else {
		goto L54
	}
L54:
	;
	if v157 != 0 {
		v308 = v145
		goto L16
	} else {
		goto L55
	}
L55:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 3824, 8)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	v162 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 3824, 8))) = v160 + v162
	goto L17
L56:
	;
	v213 = int32(8)
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1213, 1))))
	if v214 != int32(1) {
		v254 = v213
		goto L73
	} else {
		goto L74
	}
L57:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 232, 4)))
	if v168 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v171 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 264, 4))))
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 8)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 48, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4)))
	if v171 == v172+base.I64_extend_i32_s(v173-v174) {
		goto L56
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1213, 1))))
	if v184 != int32(1) {
		goto L56
	} else {
		goto L63
	}
L61:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 236, 1))))
	if v179&int32(10) == int32(0) {
		goto L56
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 496, 4)))
	if v187 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v190 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 528, 4))))
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 272, 8)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 312, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 304, 4)))
	if v190 == v191+base.I64_extend_i32_s(v192-v193) {
		goto L56
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v206 = F_my_b_flush_io_cache(m, v57+int32(8), int32(0))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L13
	} else {
		goto L69
	}
L67:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 500, 1))))
	if v198&int32(10) == int32(0) {
		goto L56
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	if v206 != 0 {
		goto L15
	} else {
		goto L70
	}
L70:
	;
	v211 = F_my_b_flush_io_cache(m, v57+int32(272), int32(0))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L13
	} else {
		goto L71
	}
L71:
	;
	if v211 != 0 {
		goto L15
	} else {
		goto L72
	}
L72:
	;
	goto L56
L73:
	;
	v255 = v57 + v254
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 8)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 104, 4)))
	if v259 == int32(2) {
		goto L87
	} else {
		goto L88
	}
L74:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1212, 1))))
	if v217 != int32(1) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v254 = int32(272)
	goto L73
L76:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 232, 4)))
	if v220 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v240 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 528, 4))))
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 272, 8)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 312, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 304, 4)))
	if v240 == v241+base.I64_extend_i32_s(v242-v243) {
		v254 = v213
		goto L73
	} else {
		goto L85
	}
L78:
	;
	v223 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 264, 4))))
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 8)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 48, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4)))
	if v223 == v224+base.I64_extend_i32_s(v225-v226) {
		goto L75
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 496, 4)))
	if v239 != 0 {
		goto L75
	} else {
		goto L84
	}
L81:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 236, 1))))
	if v231&int32(10) == int32(0) {
		goto L75
	} else {
		goto L82
	}
L82:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 496, 4)))
	if v236 == int32(0) {
		goto L77
	} else {
		goto L83
	}
L83:
	;
	goto L75
L84:
	;
	goto L77
L85:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 500, 1))))
	if v248&int32(10) == int32(0) {
		v254 = v213
		goto L73
	} else {
		goto L86
	}
L86:
	;
	goto L75
L87:
	;
	v262 = int32(40)
	goto L89
L88:
	;
	v262 = int32(16)
	goto L89
L89:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v262)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 28, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 200, 8))) = v256 + base.I64_extend_i32_s(v264-v265)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v271 = int32(0)
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 1))))
	v276 = F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb(m, v270, v255, v271, v214, v33, v271, base.B2i32(v61 == int32(16)), v275)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L13
	} else {
		goto L90
	}
L90:
	;
	if v276 != 0 {
		goto L15
	} else {
		goto L91
	}
L91:
	;
	goto L17
L92:
	;
	v283 = int32(0)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470768, 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 44, 4)))
	if v288 == int32(3) {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L94
L94:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 144, 4)))
	if v297 != 0 {
		goto L100
	} else {
		goto L101
	}
L95:
	;
	v291 = v286
	goto L97
L96:
	;
	v291 = v283
	goto L97
L97:
	;
	v294 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, int32(27466696), v282, v291, int32(0), int32(27467464))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L13
	} else {
		goto L98
	}
L98:
	;
	if v294 != 0 {
		v308 = v283
		goto L16
	} else {
		goto L99
	}
L99:
	;
	goto L94
L100:
	;
	v308 = v57 + int32(8)
	goto L16
L101:
	;
	goto L102
L102:
	;
	v300 = int32(0)
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 408, 4)))
	if v301 == v300 {
		v320 = v300
		goto L12
	} else {
		goto L103
	}
L103:
	;
	v308 = v57 + int32(272)
	goto L16
L104:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = v322
	goto L106
L105:
	;
	goto L106
L106:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v325 != 0 {
		v394 = v48
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1214, 1))))
	if v395 == int32(1) {
		goto L129
	} else {
		goto L130
	}
L108:
	;
	goto L111
L109:
	;
	v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467464, 0, 8)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467504, 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467496, 0, 4)))
	v363 = v356 + base.I64_extend_i32_s(v358-v360)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1192, 8))) = v363
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469520, 0, 4)))
	if v366 == int32(0) {
		v394 = v363
		goto L107
	} else {
		goto L118
	}
L110:
	;
	goto L109
L111:
	;
	v331 = v56 + int32(680)
	v332 = int32(27466732)
	v333 = int32(511)
	goto L114
L113:
	;
	v349 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v349)
	goto L110
L114:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))) = uint8(v335)
	if v335 == int32(0) {
		goto L110
	} else {
		goto L116
	}
L115:
	;
	goto L113
L116:
	;
	v339 = int32(1)
	v340 = v331 + v339
	v344 = v333 - v339
	if v344 != 0 {
		v331 = v340
		v332 = v332 + v339
		v333 = v344
		goto L114
	} else {
		goto L117
	}
L117:
	;
	goto L115
L118:
	;
	v369 = base.I32_wrap_i64(v363)
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v377 = F__ZN17Gtid_index_writer24process_gtid_check_batchEjPK8rpl_gtidPPS0_Pj(m, v366, v369, v370+int32(16360), v19+int32(28), v19+int32(24))
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L13
	} else {
		goto L119
	}
L119:
	;
	if v377 != 0 {
		v394 = v363
		goto L107
	} else {
		goto L120
	}
L120:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	if v379 == int32(0) {
		v394 = v363
		goto L107
	} else {
		goto L121
	}
L121:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469520, 0, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
	v385 = F__ZL41queue_binlog_background_gtid_index_updateP17Gtid_index_writerjP8rpl_gtidj(m, v383, v369, v379, v384)
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L13
	} else {
		goto L122
	}
L122:
	;
	if v385 == int32(0) {
		v394 = v363
		goto L107
	} else {
		goto L123
	}
L123:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	F_my_free(m, v389)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L13
	} else {
		goto L124
	}
L124:
	;
	v394 = v363
	goto L107
L125:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v417 != 0 {
		v38 = v417
		v46 = v416
		v48 = v394
		goto L9
	} else {
		goto L135
	}
L126:
	;
	v412 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1232, 1))) = uint8(v412)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1224, 1))) = uint8(v411)
	v416 = v410
	goto L125
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1228, 4))) = v24
	v407 = int32(1)
	v410 = v46 + v407
	v411 = v407
	goto L126
L128:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 37, 1))))
	if v403 != int32(1) {
		v410 = v46
		v411 = int32(0)
		goto L126
	} else {
		goto L134
	}
L129:
	;
	v398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1216, 8)))
	if v398 != int64(0) {
		goto L128
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 37, 1))))
	if v401 != 0 {
		goto L127
	} else {
		goto L133
	}
L132:
	;
	goto L131
L133:
	;
	v416 = v46
	goto L125
L134:
	;
	goto L127
L135:
	;
	goto L10
L136:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v442 != 0 {
		v646 = v432
		goto L1
	} else {
		goto L137
	}
L137:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467588, 0, 4)))
	v447 = F_my_b_flush_io_cache(m, int32(27467464), int32(1))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L13
	} else {
		goto L140
	}
L138:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v552 != 0 {
		v646 = v432
		goto L1
	} else {
		goto L166
	}
L139:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v502 != 0 {
		v646 = v432
		goto L1
	} else {
		goto L155
	}
L140:
	;
	if v447 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469524, 0, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4)))
	if v453 == int32(0) {
		goto L139
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	if v435 != 0 {
		goto L138
	} else {
		goto L148
	}
L144:
	;
	v456 = int32(27469528)
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469528, 0, 4)))
	v460 = v458 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469528, 0, 4))) = v460
	if base.Ui32(v460) < base.Ui32(v453) {
		goto L139
	} else {
		goto L145
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469528, 0, 4))) = int32(0)
	v467 = F_my_sync(m, v444, int32(16))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L13
	} else {
		goto L146
	}
L146:
	;
	if v467 == int32(0) {
		goto L139
	} else {
		goto L147
	}
L147:
	;
	goto L143
L148:
	;
	v473 = m.G1
	v477 = l0
	goto L149
L149:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 20, 4)))
	if v490 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	goto L138
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 20, 4))) = int32(1026)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 28, 4))) = int32(0)
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 24, 4))) = v497
	goto L153
L152:
	;
	goto L153
L153:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	if v499 != 0 {
		v477 = v499
		goto L149
	} else {
		goto L154
	}
L154:
	;
	goto L150
L155:
	;
	v504 = F___pthread_mutex_lock(m, int32(27467696))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27470248, 0, 8))) = v432
	v507 = int32(27467988)
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467988, 0, 4)))
	if v509 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v534 = F___pthread_mutex_unlock(m, int32(27467696))
	mBase = m.M
	goto L138
L157:
	;
	v513 = F___private_cond_signal(m, v507, int32(-1))
	mBase = m.M
	goto L156
L158:
	;
	goto L159
L159:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467988, 12, 4)))
	if v514 != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v516 = int32(27467996)
	goto L163
L161:
	;
	goto L162
L162:
	;
	goto L156
L163:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467996, 0, 4)))
	v523 = base.AtomicRmwCmpxchg32(m, v516, int32(0), v519, v519+int32(1))
	if v519 != v523 {
		goto L163
	} else {
		goto L165
	}
L164:
	;
	F___wasilibc_futex_wake_wasix(m, v516, int32(2147483647))
	mBase = m.M
	goto L162
L165:
	;
	goto L164
L166:
	;
	if v430 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v554 = F___pthread_mutex_lock(m, int32(27467856))
	mBase = m.M
	v561 = int32(27469536)
	goto L171
L168:
	;
	goto L169
L169:
	;
	v603 = int32(0)
	v607 = F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m, v603, v19+int32(23), v603)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L13
	} else {
		goto L176
	}
L170:
	;
	v586 = F___pthread_mutex_unlock(m, int32(27467856))
	mBase = m.M
	goto L169
L171:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 4)))
	if v572 == int32(27469540) {
		goto L170
	} else {
		goto L173
	}
L172:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 24, 4))) = v581 + v430
	goto L170
L173:
	;
	if v572 == int32(0) {
		goto L170
	} else {
		goto L174
	}
L174:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 20, 4)))
	if v579 != v24 {
		v561 = v572 + int32(8)
		goto L171
	} else {
		goto L175
	}
L175:
	;
	goto L172
L176:
	;
	if v607 != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v610 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 1232, 1))) = uint8(v610)
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466728, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v613
	v615 = m.G1
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v616
	F_my_error(m, int32(1026), int32(64), v19)
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L13
	} else {
		goto L180
	}
L178:
	;
	goto L179
L179:
	;
	v625 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467464, 0, 8)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467504, 0, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467496, 0, 4)))
	v646 = v625 + base.I64_extend_i32_s(v627-v629)
	goto L1
L180:
	;
	v622 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 23, 1))) = uint8(v622)
	goto L179
L181:
	;
	v662 = F___pthread_mutex_unlock(m, int32(27470852))
	mBase = m.M
	v663 = int32(27469488)
	v665 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469488, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469488, 0, 8))) = v665 + int64(1)
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18560472, 0, 1))))
	if v670 != 0 {
		goto L186
	} else {
		goto L187
	}
L182:
	;
	v657 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 41, 1))) = uint8(v657)
	goto L181
L183:
	;
	goto L184
L184:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27470224, 0, 8))) = v646
	goto L181
L185:
	;
	m.G0 = v19 + int32(32)
	return
L186:
	;
	if l0 != 0 {
		goto L189
	} else {
		goto L190
	}
L187:
	;
	goto L188
L188:
	;
	v981 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27469424, 0, 1))))
	if v981 != 0 {
		goto L265
	} else {
		goto L266
	}
L189:
	;
	v674 = l0
	goto L192
L190:
	;
	goto L191
L191:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v936 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936+int32(372))), 0, 4))) = v935
	goto L257
L192:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 8, 4)))
	v688 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 1225, 1))) = uint8(v688)
	v690 = int32(27469480)
	v692 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469480, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27469480, 0, 8))) = v692 + int64(1)
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 4, 4)))
	v697 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697+int32(372))), 0, 4))) = v696
	goto L194
L193:
	;
	goto L191
L194:
	;
	v701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 1214, 1))))
	if v701 != int32(1) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v752 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 1225, 1))))
	if v752 != 0 {
		goto L209
	} else {
		goto L210
	}
L196:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 20, 4)))
	if v704 != 0 {
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 4, 4)))
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 9936, 4)))
	v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 36, 1))))
	if v709 != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v710 = int32(8)
	goto L200
L199:
	;
	v710 = int32(24)
	goto L200
L200:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+v710)), 0, 4)))
	if v712 == int32(0) {
		goto L195
	} else {
		goto L201
	}
L201:
	;
	v718 = v712
	goto L202
L202:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 4, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 68, 4)))
	if v732 != 0 {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	goto L195
L204:
	;
	m.T0[v732].(func(*base.Module, int32, int32))(m, v705, v709)
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		goto L13
	} else {
		goto L207
	}
L205:
	;
	goto L206
L206:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	if v735 != 0 {
		v718 = v735
		goto L202
	} else {
		goto L208
	}
L207:
	;
	goto L206
L208:
	;
	goto L203
L209:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 4, 4)))
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 10676, 4)))
	if v848 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L210:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v754 == int32(0) {
		goto L209
	} else {
		goto L211
	}
L211:
	;
	v758 = int32(8)
	v759 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 1213, 1))))
	if v759 != int32(1) {
		v799 = v758
		goto L215
	} else {
		goto L216
	}
L212:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 20, 4)))
	if v826 != 0 {
		goto L209
	} else {
		goto L233
	}
L213:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 208, 1))) = uint8(v823)
	goto L212
L214:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 184, 4)))
	if v801 != 0 {
		goto L229
	} else {
		goto L230
	}
L215:
	;
	v800 = v687 + v799
	goto L214
L216:
	;
	v762 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 1212, 1))))
	if v762 != int32(1) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v799 = int32(272)
	goto L215
L218:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 232, 4)))
	if v765 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	v785 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 528, 4))))
	v786 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 272, 8)))
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 312, 4)))
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 304, 4)))
	if v785 == v786+base.I64_extend_i32_s(v787-v788) {
		v799 = v758
		goto L215
	} else {
		goto L227
	}
L220:
	;
	v768 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 264, 4))))
	v769 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 8, 8)))
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 48, 4)))
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 40, 4)))
	if v768 == v769+base.I64_extend_i32_s(v770-v771) {
		goto L217
	} else {
		goto L223
	}
L221:
	;
	goto L222
L222:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 496, 4)))
	if v784 != 0 {
		goto L217
	} else {
		goto L226
	}
L223:
	;
	v776 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 236, 1))))
	if v776&int32(10) == int32(0) {
		goto L217
	} else {
		goto L224
	}
L224:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 496, 4)))
	if v781 == int32(0) {
		goto L219
	} else {
		goto L225
	}
L225:
	;
	goto L217
L226:
	;
	goto L219
L227:
	;
	v793 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 500, 1))))
	if v793&int32(10) == int32(0) {
		v799 = v758
		goto L215
	} else {
		goto L228
	}
L228:
	;
	goto L217
L229:
	;
	v802 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 1227, 1))) = uint8(v802)
	v823 = int32(0)
	goto L213
L230:
	;
	goto L231
L231:
	;
	v805 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 1227, 1))))
	if v805 != int32(1) {
		goto L212
	} else {
		goto L232
	}
L232:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 548, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 544, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 536, 8))) = int64(85899345921)
	v814 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 1216, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 560, 8))) = v814
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 556, 4))) = v817
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 184, 4))) = v687 + int32(536)
	v823 = int32(1)
	goto L213
L233:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 4, 4)))
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 176, 4)))
	v835 = m.T0[v834].(func(*base.Module, int32, int32, int32) int32)(m, v800, v800+int32(160), v829+int32(16360))
	mBase = m.M
	v836 = m.ExcPending
	if v836 != 0 {
		goto L13
	} else {
		goto L234
	}
L234:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 20, 4))) = v835
	if v835 != 0 {
		goto L209
	} else {
		goto L235
	}
L235:
	;
	v838 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 680, 8))) = v838
	v840 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 168, 8)))
	v841 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 1226, 1))) = uint8(v841)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 1192, 8))) = v840
	goto L209
L236:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4)))
	if l0 == v674 {
		goto L249
	} else {
		goto L250
	}
L237:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 80, 4)))
	if v851 == int32(0) {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 20, 4)))
	v857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 102, 1))))
	if v857 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	goto L236
L240:
	;
	v860 = F___pthread_mutex_lock(m, v848)
	mBase = m.M
	v861 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 100, 1))) = uint8(v861)
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 80, 4))) = int32(0)
	v866 = F___pthread_mutex_unlock(m, v848)
	mBase = m.M
	if v863 != 0 {
		goto L243
	} else {
		goto L244
	}
L241:
	;
	goto L242
L242:
	;
	goto L239
L243:
	;
	v869 = v863
	goto L246
L244:
	;
	goto L245
L245:
	;
	v885 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 100, 1))) = uint8(v885)
	goto L242
L246:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 84, 4)))
	v872 = F___pthread_mutex_lock(m, v869)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 96, 4))) = v854
	v874 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v869, int32(88), 4))), uint32(v874))
	v879 = F_pthread_cond_signal(m, v869+int32(28))
	mBase = m.M
	v880 = F___pthread_mutex_unlock(m, v869)
	mBase = m.M
	if v871 != 0 {
		v869 = v871
		goto L246
	} else {
		goto L248
	}
L247:
	;
	goto L245
L248:
	;
	goto L247
L249:
	;
	if v891 != 0 {
		v674 = v891
		goto L192
	} else {
		goto L256
	}
L250:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 4, 4)))
	v894 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 39, 1))))
	if v894 == int32(1) {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 10676, 4)))
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 20, 4)))
	v899 = F___pthread_mutex_lock(m, v897)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 96, 4))) = v898
	v901 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v897, int32(88), 4))), uint32(v901))
	v906 = F_pthread_cond_signal(m, v897+int32(28))
	mBase = m.M
	v907 = F___pthread_mutex_unlock(m, v897)
	mBase = m.M
	goto L254
L252:
	;
	goto L253
L253:
	;
	v910 = v893 + int32(16276)
	v911 = F___pthread_mutex_lock(m, v910)
	mBase = m.M
	v912 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 16275, 1))) = uint8(v912)
	v914 = F___pthread_mutex_unlock(m, v910)
	mBase = m.M
	v917 = F_pthread_cond_signal(m, v893+int32(16304))
	mBase = m.M
	goto L255
L254:
	;
	goto L249
L255:
	;
	goto L249
L256:
	;
	goto L193
L257:
	;
	v941 = F___pthread_mutex_unlock(m, int32(27470880))
	mBase = m.M
	v942 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 23, 1))))
	if v942 != int32(1) {
		goto L185
	} else {
		goto L258
	}
L258:
	;
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v946 != 0 {
		goto L185
	} else {
		goto L259
	}
L259:
	;
	v948 = F___pthread_mutex_lock(m, int32(27467856))
	mBase = m.M
	v953 = int32(27469536)
	goto L260
L260:
	;
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 0, 4)))
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 20, 4)))
	if v969 != v24 {
		v953 = v966 + int32(8)
		goto L260
	} else {
		goto L262
	}
L261:
	;
	v972 = F___pthread_mutex_unlock(m, int32(27467856))
	mBase = m.M
	F__Z28ha_commit_checkpoint_requestPvPFvS_E(m, v966, int32(9371))
	mBase = m.M
	v975 = m.ExcPending
	if v975 != 0 {
		goto L13
	} else {
		goto L263
	}
L262:
	;
	goto L261
L263:
	;
	F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27466688), v24, int32(1))
	mBase = m.M
	v979 = m.ExcPending
	if v979 != 0 {
		goto L13
	} else {
		goto L264
	}
L264:
	;
	goto L185
L265:
	;
	goto L268
L266:
	;
	goto L267
L267:
	;
	v1021 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27469424, 0, 1))) = uint8(v1021)
	v1023 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 23, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 38, 1))) = uint8(v1023)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v24
	goto L185
L268:
	;
	v1001 = F___pthread_cond_timedwait(m, int32(27469428), int32(27470880), int32(0))
	mBase = m.M
	goto L270
L269:
	;
	goto L267
L270:
	;
	v1003 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27469424, 0, 1))))
	if v1003 != 0 {
		goto L268
	} else {
		goto L271
	}
L271:
	;
	goto L269
}
func F__ZN13MYSQL_BIN_LOG4openEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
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
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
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
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v17 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 - int32(-64)
	return v363
L2:
	;
	v18 = int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414788, 0, 4)))
	v21 = int32(0)
	v29 = F_my_hash_init2(m, v20, v14, v21, int32(18521900), int32(128), v21, int32(140), int32(9374), int32(9375), v18)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 4)))
	if v320 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L5:
	;
	return int32(0)
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398024, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397796, 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v34, v36, v14)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v40 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	F_my_hash_free(m, v14)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v44 = m.G0
	v46 = v44 - int32(160)
	m.G0 = v46
	v48 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 156, 1))) = uint8(v48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 148, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v14
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v58 = F_my_malloc(m, int32(18350080), v48)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L15
	}
L11:
	;
	v363 = v18
	goto L1
L12:
	;
	m.G0 = v46 + int32(160)
	F_my_hash_free(m, v14)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L5
	} else {
		goto L74
	}
L13:
	;
	v289 = m.G1
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+int32(372))), 0, 4)))
	goto L72
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 152, 4))) = v133
	v136 = int32(1)
	v143 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, int32(0), int32(3298), v136, int32(8), v46+int32(12))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L5
	} else {
		goto L37
	}
L15:
	;
	if v58 != 0 {
		v132 = v58
		v133 = int32(131072)
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v65 = F_my_malloc(m, int32(9175040), int32(0))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	if v65 != 0 {
		v132 = v65
		v133 = int32(65536)
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v72 = F_my_malloc(m, int32(4587520), int32(0))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	if v72 != 0 {
		v132 = v72
		v133 = int32(32768)
		goto L14
	} else {
		goto L20
	}
L20:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v79 = F_my_malloc(m, int32(2293760), int32(0))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	if v79 != 0 {
		v132 = v79
		v133 = int32(16384)
		goto L14
	} else {
		goto L22
	}
L22:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v86 = F_my_malloc(m, int32(1146880), int32(0))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L5
	} else {
		goto L23
	}
L23:
	;
	if v86 != 0 {
		v132 = v86
		v133 = int32(8192)
		goto L14
	} else {
		goto L24
	}
L24:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v93 = F_my_malloc(m, int32(573440), int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	if v93 != 0 {
		v132 = v93
		v133 = int32(4096)
		goto L14
	} else {
		goto L26
	}
L26:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v100 = F_my_malloc(m, int32(286720), int32(0))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	if v100 != 0 {
		v132 = v100
		v133 = int32(2048)
		goto L14
	} else {
		goto L28
	}
L28:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v107 = F_my_malloc(m, int32(143360), int32(0))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L5
	} else {
		goto L29
	}
L29:
	;
	if v107 != 0 {
		v132 = v107
		v133 = int32(1024)
		goto L14
	} else {
		goto L30
	}
L30:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v114 = F_my_malloc(m, int32(71680), int32(0))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L5
	} else {
		goto L31
	}
L31:
	;
	if v114 != 0 {
		v132 = v114
		v133 = int32(512)
		goto L14
	} else {
		goto L32
	}
L32:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v121 = F_my_malloc(m, int32(35840), int32(0))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L5
	} else {
		goto L33
	}
L33:
	;
	if v121 != 0 {
		v132 = v121
		v133 = int32(256)
		goto L14
	} else {
		goto L34
	}
L34:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414776, 0, 4)))
	v127 = F_my_malloc(m, int32(17920), int32(0))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	if v127 == int32(0) {
		goto L13
	} else {
		goto L36
	}
L36:
	;
	v132 = v127
	v133 = int32(128)
	goto L14
L37:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
	F_my_free(m, v145)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L5
	} else {
		goto L38
	}
L38:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 156, 1))))
	if v148 != 0 {
		v303 = v136
		goto L12
	} else {
		goto L39
	}
L39:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v149 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v159 = int32(0)
	goto L43
L41:
	;
	goto L42
L42:
	;
	v303 = int32(0)
	goto L12
L43:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if base.Ui32(v159) < base.Ui32(v164) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	goto L42
L45:
	;
	v274 = v159 + int32(1)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if base.Ui32(v274) < base.Ui32(v275) {
		v159 = v274
		goto L43
	} else {
		goto L71
	}
L46:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 152, 4)))
	if v172 != 0 {
		goto L45
	} else {
		goto L50
	}
L47:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v159*int32(12))), 8, 4)))
	v171 = v170
	goto L49
L48:
	;
	v171 = int32(0)
	goto L49
L49:
	;
	goto L46
L50:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 144, 4)))
	if v173 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	F__Z16xid_cache_insertP5xid_t(m, v171+int32(4))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L5
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))) = int32(0)
	v183 = F___pthread_mutex_lock(m, int32(27470880))
	mBase = m.M
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 216, 4)))
	v187 = m.G1
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(372))), 0, 4)))
	goto L55
L54:
	;
	goto L45
L55:
	;
	v192 = v171 + int32(4)
	v195 = m.T0[v186].(func(*base.Module, int32, int32, int32) int32)(m, v190, v192, v46+int32(8))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L5
	} else {
		goto L56
	}
L56:
	;
	v198 = F___pthread_mutex_unlock(m, int32(27470880))
	mBase = m.M
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 220, 4)))
	v202 = m.G1
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+int32(372))), 0, 4)))
	goto L57
L57:
	;
	v208 = m.T0[v201].(func(*base.Module, int32, int32, int32) int32)(m, v205, v192, v46+int32(8))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 148, 4)))
	if v210 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v214 = int32(0)
	v217 = v46 + int32(20)
	v221 = v210
	goto L62
L60:
	;
	goto L61
L61:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 224, 4)))
	m.T0[v253].(func(*base.Module, int32, int32))(m, v192, v46+int32(8))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L5
	} else {
		goto L69
	}
L62:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 148, 4)))
	if int32(base.Ui32(v223)>>(uint(v214)%32))&int32(1) != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L61
L64:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 52, 4)))
	v229 = m.T0[v228].(func(*base.Module, int32) int32)(m, v192)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L5
	} else {
		goto L67
	}
L65:
	;
	v232 = v221
	goto L66
L66:
	;
	v236 = v214 + int32(1)
	if base.Ui32(v236) < base.Ui32(v232) {
		v214 = v236
		v217 = v217 + int32(4)
		v221 = v232
		goto L62
	} else {
		goto L68
	}
L67:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 148, 4)))
	v232 = v231
	goto L66
L68:
	;
	goto L63
L69:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 204, 4)))
	m.T0[v259].(func(*base.Module, int32))(m, v256)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L5
	} else {
		goto L70
	}
L70:
	;
	goto L45
L71:
	;
	goto L44
L72:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 2516, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(8960)
	F__Z15sql_print_errorPKcz(m, v295, v46)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L5
	} else {
		goto L73
	}
L73:
	;
	v303 = int32(1)
	goto L12
L74:
	;
	if v303 != 0 {
		v363 = v18
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v317 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2845, 1))) = uint8(v317)
	v363 = int32(0)
	goto L1
L76:
	;
	F__ZN13MYSQL_BIN_LOG7cleanupEv(m, l0)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L5
	} else {
		goto L90
	}
L77:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397980, 0, 4)))
	if v324 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	F__Z21sql_print_informationPKcz(m, int32(8656254), int32(0))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L5
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v354 = F__ZN13MYSQL_BIN_LOG18do_binlog_recoveryEPKcb(m, l0, l1, int32(1))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L5
	} else {
		goto L89
	}
L81:
	;
	v329 = int32(0)
	v331 = F__Z10ha_recoverP7st_hashP11st_mem_root(m, v329, v329)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L5
	} else {
		goto L82
	}
L82:
	;
	if v331 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	F__Z15sql_print_errorPKcz(m, int32(8683155), int32(0))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L5
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	F__Z21sql_print_informationPKcz(m, int32(8528378), int32(0))
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L5
	} else {
		goto L87
	}
L86:
	;
	goto L85
L87:
	;
	v342 = l0 + int32(12)
	v343 = F___pthread_mutex_lock(m, v342)
	mBase = m.M
	v344 = int32(0)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398024, 0, 4)))
	v350 = F__ZN13MYSQL_BIN_LOG4openEPKcS1_m10cache_typembbb(m, l0, l1, v344, int32(2), v347, v344, v344)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L5
	} else {
		goto L88
	}
L88:
	;
	v352 = F___pthread_mutex_unlock(m, v342)
	mBase = m.M
	goto L76
L89:
	;
	v356 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2845, 1))) = uint8(v356)
	v363 = v354
	goto L1
L90:
	;
	v363 = int32(1)
	goto L1
}
func F__ZN13MYSQL_BIN_LOG7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 770, 1))))
	if v7 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v543 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L4:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 770, 1))) = uint8(v81)
	v84 = l0 + int32(12)
	v85 = F___pthread_mutex_lock(m, v84)
	mBase = m.M
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v87 != 0 {
		goto L25
	} else {
		goto L26
	}
L5:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27471132, 0, 1))))
	if v12 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v16 = l0 + int32(2864)
	v17 = F___pthread_mutex_lock(m, v16)
	mBase = m.M
	v19 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27471133, 0, 1))) = uint8(v19)
	v22 = l0 + int32(2892)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v24 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27471133, 0, 1))))
	if v49 != 0 {
		goto L17
	} else {
		goto L18
	}
L8:
	;
	v28 = F___private_cond_signal(m, v22, int32(1))
	mBase = m.M
	goto L7
L9:
	;
	goto L10
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if v29 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v31 = l0 + int32(2900)
	goto L14
L12:
	;
	goto L13
L13:
	;
	goto L7
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v38 = base.AtomicRmwCmpxchg32(m, v31, int32(0), v34, v34+int32(1))
	if v34 != v38 {
		goto L14
	} else {
		goto L16
	}
L15:
	;
	F___wasilibc_futex_wake_wasix(m, v31, int32(1))
	mBase = m.M
	goto L13
L16:
	;
	goto L15
L17:
	;
	goto L20
L18:
	;
	goto L19
L19:
	;
	v68 = F___pthread_mutex_unlock(m, v16)
	mBase = m.M
	v70 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27471133, 0, 1))) = uint8(v70)
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27471132, 0, 1))) = uint8(v73)
	goto L4
L20:
	;
	v59 = F___pthread_cond_timedwait(m, l0+int32(2944), v16, int32(0))
	mBase = m.M
	goto L22
L21:
	;
	goto L19
L22:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27471133, 0, 1))))
	if v61 != 0 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v94 = F___pthread_mutex_unlock(m, v84)
	mBase = m.M
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3016, 4)))
	if v95 != 0 {
		goto L31
	} else {
		goto L32
	}
L25:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
	if v88 != 0 {
		goto L24
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	F__ZN13MYSQL_BIN_LOG5closeEj(m, l0, int32(5))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
	goto L24
L29:
	;
	return
L30:
	;
	goto L24
L31:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 36, 4)))
	m.T0[v97].(func(*base.Module, int32))(m, v95)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3012, 4)))
	if v100 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L33
L35:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 36, 4)))
	m.T0[v102].(func(*base.Module, int32))(m, v100)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L29
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 4)))
	v107 = l0 + int32(2852)
	if v105 != v107 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L37
L39:
	;
	v110 = v105
	goto L42
L40:
	;
	goto L41
L41:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	goto L53
L42:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	if v116 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v115
	goto L46
L45:
	;
	goto L46
L46:
	;
	if v115 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4))) = v118
	goto L49
L48:
	;
	goto L49
L49:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 8))) = int64(0)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	m.T0[v123].(func(*base.Module, int32))(m, v110)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L29
	} else {
		goto L50
	}
L50:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 4)))
	if v126 != v107 {
		v110 = v126
		goto L42
	} else {
		goto L51
	}
L51:
	;
	goto L43
L52:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1140))), 0, 4)))
	goto L57
L53:
	;
	goto L55
L55:
	;
	goto L52
L56:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1060))), 0, 4)))
	goto L61
L57:
	;
	goto L59
L59:
	;
	goto L56
L60:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1168))), 0, 4)))
	goto L65
L61:
	;
	goto L63
L63:
	;
	goto L60
L64:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(2864))), 0, 4)))
	goto L69
L65:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1008))), 0, 4)))
	goto L73
L69:
	;
	goto L71
L71:
	;
	goto L68
L72:
	;
	v181 = l0 + int32(1248)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	if v184 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L73:
	;
	goto L75
L75:
	;
	goto L72
L76:
	;
	v232 = l0 + int32(1300)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if v235 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L77:
	;
	goto L76
L78:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 12, 4)))
	if v187 == int32(0) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v191 = l0 + int32(1260)
	goto L80
L80:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v199 = base.AtomicRmwCmpxchg32(m, v191, int32(0), v195, v195|int32(-2147483648))
	if v195 != v199 {
		goto L80
	} else {
		goto L82
	}
L81:
	;
	v202 = l0 + int32(1256)
	goto L83
L82:
	;
	goto L81
L83:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v210 = base.AtomicRmwCmpxchg32(m, v202, int32(0), v206, v206+int32(1))
	if v206 != v210 {
		goto L83
	} else {
		goto L85
	}
L84:
	;
	v212 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v202, v212)
	mBase = m.M
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	if v214&v212 == int32(0) {
		goto L77
	} else {
		goto L86
	}
L85:
	;
	goto L84
L86:
	;
	v220 = v214
	goto L87
L87:
	;
	F___wait(m, v191, int32(0), v220)
	mBase = m.M
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	if v224&int32(2147483647) != 0 {
		v220 = v224
		goto L87
	} else {
		goto L89
	}
L88:
	;
	goto L77
L89:
	;
	goto L88
L90:
	;
	v283 = l0 + int32(2740)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	if v286 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L91:
	;
	goto L90
L92:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 12, 4)))
	if v238 == int32(0) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v242 = l0 + int32(1312)
	goto L94
L94:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v250 = base.AtomicRmwCmpxchg32(m, v242, int32(0), v246, v246|int32(-2147483648))
	if v246 != v250 {
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v253 = l0 + int32(1308)
	goto L97
L96:
	;
	goto L95
L97:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v261 = base.AtomicRmwCmpxchg32(m, v253, int32(0), v257, v257+int32(1))
	if v257 != v261 {
		goto L97
	} else {
		goto L99
	}
L98:
	;
	v263 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v253, v263)
	mBase = m.M
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	if v265&v263 == int32(0) {
		goto L91
	} else {
		goto L100
	}
L99:
	;
	goto L98
L100:
	;
	v271 = v265
	goto L101
L101:
	;
	F___wait(m, v242, int32(0), v271)
	mBase = m.M
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	if v275&int32(2147483647) != 0 {
		v271 = v275
		goto L101
	} else {
		goto L103
	}
L102:
	;
	goto L91
L103:
	;
	goto L102
L104:
	;
	v334 = l0 + int32(1088)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	if v337 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L105:
	;
	goto L104
L106:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4)))
	if v289 == int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v293 = l0 + int32(2752)
	goto L108
L108:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v301 = base.AtomicRmwCmpxchg32(m, v293, int32(0), v297, v297|int32(-2147483648))
	if v297 != v301 {
		goto L108
	} else {
		goto L110
	}
L109:
	;
	v304 = l0 + int32(2748)
	goto L111
L110:
	;
	goto L109
L111:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	v312 = base.AtomicRmwCmpxchg32(m, v304, int32(0), v308, v308+int32(1))
	if v308 != v312 {
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v314 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v304, v314)
	mBase = m.M
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	if v316&v314 == int32(0) {
		goto L105
	} else {
		goto L114
	}
L113:
	;
	goto L112
L114:
	;
	v322 = v316
	goto L115
L115:
	;
	F___wait(m, v293, int32(0), v322)
	mBase = m.M
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	if v326&int32(2147483647) != 0 {
		v322 = v326
		goto L115
	} else {
		goto L117
	}
L116:
	;
	goto L105
L117:
	;
	goto L116
L118:
	;
	v385 = l0 + int32(1196)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4)))
	if v388 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L119:
	;
	goto L118
L120:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 12, 4)))
	if v340 == int32(0) {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v344 = l0 + int32(1100)
	goto L122
L122:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v352 = base.AtomicRmwCmpxchg32(m, v344, int32(0), v348, v348|int32(-2147483648))
	if v348 != v352 {
		goto L122
	} else {
		goto L124
	}
L123:
	;
	v355 = l0 + int32(1096)
	goto L125
L124:
	;
	goto L123
L125:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v363 = base.AtomicRmwCmpxchg32(m, v355, int32(0), v359, v359+int32(1))
	if v359 != v363 {
		goto L125
	} else {
		goto L127
	}
L126:
	;
	v365 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v355, v365)
	mBase = m.M
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	if v367&v365 == int32(0) {
		goto L119
	} else {
		goto L128
	}
L127:
	;
	goto L126
L128:
	;
	v373 = v367
	goto L129
L129:
	;
	F___wait(m, v344, int32(0), v373)
	mBase = m.M
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	if v377&int32(2147483647) != 0 {
		v373 = v377
		goto L129
	} else {
		goto L131
	}
L130:
	;
	goto L119
L131:
	;
	goto L130
L132:
	;
	v436 = l0 + int32(2892)
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	if v439 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L133:
	;
	goto L132
L134:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 12, 4)))
	if v391 == int32(0) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v395 = l0 + int32(1208)
	goto L136
L136:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v403 = base.AtomicRmwCmpxchg32(m, v395, int32(0), v399, v399|int32(-2147483648))
	if v399 != v403 {
		goto L136
	} else {
		goto L138
	}
L137:
	;
	v406 = l0 + int32(1204)
	goto L139
L138:
	;
	goto L137
L139:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	v414 = base.AtomicRmwCmpxchg32(m, v406, int32(0), v410, v410+int32(1))
	if v410 != v414 {
		goto L139
	} else {
		goto L141
	}
L140:
	;
	v416 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v406, v416)
	mBase = m.M
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	if v418&v416 == int32(0) {
		goto L133
	} else {
		goto L142
	}
L141:
	;
	goto L140
L142:
	;
	v424 = v418
	goto L143
L143:
	;
	F___wait(m, v395, int32(0), v424)
	mBase = m.M
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	if v428&int32(2147483647) != 0 {
		v424 = v428
		goto L143
	} else {
		goto L145
	}
L144:
	;
	goto L133
L145:
	;
	goto L144
L146:
	;
	v487 = l0 + int32(2944)
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
	if v490 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L147:
	;
	goto L146
L148:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4)))
	if v442 == int32(0) {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v446 = l0 + int32(2904)
	goto L150
L150:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v454 = base.AtomicRmwCmpxchg32(m, v446, int32(0), v450, v450|int32(-2147483648))
	if v450 != v454 {
		goto L150
	} else {
		goto L152
	}
L151:
	;
	v457 = l0 + int32(2900)
	goto L153
L152:
	;
	goto L151
L153:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
	v465 = base.AtomicRmwCmpxchg32(m, v457, int32(0), v461, v461+int32(1))
	if v461 != v465 {
		goto L153
	} else {
		goto L155
	}
L154:
	;
	v467 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v457, v467)
	mBase = m.M
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	if v469&v467 == int32(0) {
		goto L147
	} else {
		goto L156
	}
L155:
	;
	goto L154
L156:
	;
	v475 = v469
	goto L157
L157:
	;
	F___wait(m, v446, int32(0), v475)
	mBase = m.M
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	if v479&int32(2147483647) != 0 {
		v475 = v479
		goto L157
	} else {
		goto L159
	}
L158:
	;
	goto L147
L159:
	;
	goto L158
L160:
	;
	goto L3
L161:
	;
	goto L160
L162:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 12, 4)))
	if v493 == int32(0) {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	v497 = l0 + int32(2956)
	goto L164
L164:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4)))
	v505 = base.AtomicRmwCmpxchg32(m, v497, int32(0), v501, v501|int32(-2147483648))
	if v501 != v505 {
		goto L164
	} else {
		goto L166
	}
L165:
	;
	v508 = l0 + int32(2952)
	goto L167
L166:
	;
	goto L165
L167:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4)))
	v516 = base.AtomicRmwCmpxchg32(m, v508, int32(0), v512, v512+int32(1))
	if v512 != v516 {
		goto L167
	} else {
		goto L169
	}
L168:
	;
	v518 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v508, v518)
	mBase = m.M
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4)))
	if v520&v518 == int32(0) {
		goto L161
	} else {
		goto L170
	}
L169:
	;
	goto L168
L170:
	;
	v526 = v520
	goto L171
L171:
	;
	F___wait(m, v497, int32(0), v526)
	mBase = m.M
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4)))
	if v530&int32(2147483647) != 0 {
		v526 = v530
		goto L171
	} else {
		goto L173
	}
L172:
	;
	goto L161
L173:
	;
	goto L172
L174:
	;
	v548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27470988, 0, 1))))
	if v548 != 0 {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	goto L176
L176:
	;
	return
L177:
	;
	v550 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27470988, 0, 1))) = uint8(v550)
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470936, 0, 4)))
	if v553 != 0 {
		goto L180
	} else {
		goto L181
	}
L178:
	;
	goto L179
L179:
	;
	goto L176
L180:
	;
	v554 = int32(0)
	goto L183
L181:
	;
	goto L182
L182:
	;
	F_my_hash_reset(m, int32(27470924))
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L29
	} else {
		goto L191
	}
L183:
	;
	v560 = int32(27470924)
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470924, 12, 4)))
	if base.Ui32(v554) < base.Ui32(v562) {
		goto L186
	} else {
		goto L187
	}
L184:
	;
	goto L182
L185:
	;
	F_my_hash_free(m, v569+int32(4))
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L29
	} else {
		goto L189
	}
L186:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470924, 20, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v554*int32(12))), 8, 4)))
	v569 = v568
	goto L188
L187:
	;
	v569 = int32(0)
	goto L188
L188:
	;
	goto L185
L189:
	;
	v575 = v554 + int32(1)
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470936, 0, 4)))
	if base.Ui32(v575) < base.Ui32(v577) {
		v554 = v575
		goto L183
	} else {
		goto L190
	}
L190:
	;
	goto L184
L191:
	;
	F_my_hash_free(m, int32(27470924))
	mBase = m.M
	v590 = m.ExcPending
	if v590 != 0 {
		goto L29
	} else {
		goto L192
	}
L192:
	;
	F_delete_dynamic(m, int32(27471020))
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L29
	} else {
		goto L193
	}
L193:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470992, 0, 4)))
	goto L195
L194:
	;
	goto L179
L195:
	;
	goto L197
L197:
	;
	goto L194
}
