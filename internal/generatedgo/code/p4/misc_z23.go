package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z23convert_period_to_monthm(m *base.Module, l0 int32) int32 {
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	if base.Ui32(int32(-999912)) <= base.Ui32(l0-int32(999913)) {
		v7 = int32(100)
		v8 = base.I32_div_u_s(l0, v7)
		if base.Ui32(l0) < base.Ui32(int32(10000)) {
			v18 = v8 + int32(1900)
		} else {
			v18 = v8
		}
		if base.Ui32(l0) < base.Ui32(int32(7000)) {
			v21 = v8 + int32(2000)
		} else {
			v21 = v18
		}
		v28 = l0 - v8*v7 + v21*int32(12) - int32(1)
	} else {
		v28 = int32(0)
	}
	return v28
}
func F__Z23explain_append_mrr_infoP18QUICK_RANGE_SELECTP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v3 = int32(0)
	v5 = m.G0
	v6 = int32(128)
	v7 = v5 - v6
	m.G0 = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))) = uint8(v3)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, v12, v13, v7, v6)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return
	} else {
		if int32(0) < v17 {
			v21 = F__ZN6String6appendEPKcm(m, l1, v7, v17)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				m.G0 = v7 + int32(128)
				return
			}
		} else {
			m.G0 = v7 + int32(128)
			return
		}
	}
}
func F__Z23get_old_charset_by_nameRK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int64
	_ = v7
	var v9 int64
	_ = v9
	var v12 int64
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v35 int64
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v77 int64
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int64
	_ = v93
	var v95 int64
	_ = v95
	var v98 int64
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int64
	_ = v114
	var v116 int64
	_ = v116
	var v119 int64
	_ = v119
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v140 int64
	_ = v140
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int64
	_ = v156
	var v158 int64
	_ = v158
	var v161 int64
	_ = v161
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v182 int64
	_ = v182
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v197 int64
	_ = v197
	var v199 int64
	_ = v199
	var v202 int64
	_ = v202
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	v3 = int32(0)
	v4 = int32(16766256)
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16766256, 0, 8)))
	v9 = int64(32)
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v7), base.I32_wrap_i64(int64(base.Ui64(v7)>>(uint(v9)%64))), base.I32_wrap_i64(v12), base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(v9)%64))), v3)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		if v21 == int32(0) {
			v215 = v4
			v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
			v219 = F_get_charset_by_csname(m, v216, int32(32), int32(0))
			mBase = m.M
			v220 = m.ExcPending
			if v220 != 0 {
				return int32(0)
			} else {
				v222 = v219
				return v222
			}
		} else {
			v27 = int32(16766268)
			v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16766268, 0, 8)))
			v32 = int64(32)
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
			v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v30), base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(v32)%64))), base.I32_wrap_i64(v35), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(v32)%64))), int32(0))
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				if v44 == int32(0) {
					v215 = v27
					v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
					v219 = F_get_charset_by_csname(m, v216, int32(32), int32(0))
					mBase = m.M
					v220 = m.ExcPending
					if v220 != 0 {
						return int32(0)
					} else {
						v222 = v219
						return v222
					}
				} else {
					v48 = int32(16766280)
					v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16766280, 0, 8)))
					v53 = int64(32)
					v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
					v65 = m.T0[v64].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v51), base.I32_wrap_i64(int64(base.Ui64(v51)>>(uint(v53)%64))), base.I32_wrap_i64(v56), base.I32_wrap_i64(int64(base.Ui64(v56)>>(uint(v53)%64))), int32(0))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						if v65 == int32(0) {
							v215 = v48
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
							v219 = F_get_charset_by_csname(m, v216, int32(32), int32(0))
							mBase = m.M
							v220 = m.ExcPending
							if v220 != 0 {
								return int32(0)
							} else {
								v222 = v219
								return v222
							}
						} else {
							v69 = int32(16766292)
							v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16766292, 0, 8)))
							v74 = int64(32)
							v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
							v86 = m.T0[v85].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v72), base.I32_wrap_i64(int64(base.Ui64(v72)>>(uint(v74)%64))), base.I32_wrap_i64(v77), base.I32_wrap_i64(int64(base.Ui64(v77)>>(uint(v74)%64))), int32(0))
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int32(0)
							} else {
								if v86 == int32(0) {
									v215 = v69
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
									v219 = F_get_charset_by_csname(m, v216, int32(32), int32(0))
									mBase = m.M
									v220 = m.ExcPending
									if v220 != 0 {
										return int32(0)
									} else {
										v222 = v219
										return v222
									}
								} else {
									v90 = int32(16766304)
									v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16766304, 0, 8)))
									v95 = int64(32)
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
									v107 = m.T0[v106].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v93), base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(v95)%64))), base.I32_wrap_i64(v98), base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(v95)%64))), int32(0))
									mBase = m.M
									v108 = m.ExcPending
									if v108 != 0 {
										return int32(0)
									} else {
										if v107 == int32(0) {
											v215 = v90
											v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
											v219 = F_get_charset_by_csname(m, v216, int32(32), int32(0))
											mBase = m.M
											v220 = m.ExcPending
											if v220 != 0 {
												return int32(0)
											} else {
												v222 = v219
												return v222
											}
										} else {
											v111 = int32(16766316)
											v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16766316, 0, 8)))
											v116 = int64(32)
											v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
											v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
											v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
											v128 = m.T0[v127].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v114), base.I32_wrap_i64(int64(base.Ui64(v114)>>(uint(v116)%64))), base.I32_wrap_i64(v119), base.I32_wrap_i64(int64(base.Ui64(v119)>>(uint(v116)%64))), int32(0))
											mBase = m.M
											v129 = m.ExcPending
											if v129 != 0 {
												return int32(0)
											} else {
												if v128 == int32(0) {
													v215 = v111
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
													v219 = F_get_charset_by_csname(m, v216, int32(32), int32(0))
													mBase = m.M
													v220 = m.ExcPending
													if v220 != 0 {
														return int32(0)
													} else {
														v222 = v219
														return v222
													}
												} else {
													v132 = int32(16766328)
													v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16766328, 0, 8)))
													v137 = int64(32)
													v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
													v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
													v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
													v149 = m.T0[v148].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v135), base.I32_wrap_i64(int64(base.Ui64(v135)>>(uint(v137)%64))), base.I32_wrap_i64(v140), base.I32_wrap_i64(int64(base.Ui64(v140)>>(uint(v137)%64))), int32(0))
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														if v149 == int32(0) {
															v215 = v132
															v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
															v219 = F_get_charset_by_csname(m, v216, int32(32), int32(0))
															mBase = m.M
															v220 = m.ExcPending
															if v220 != 0 {
																return int32(0)
															} else {
																v222 = v219
																return v222
															}
														} else {
															v153 = int32(16766340)
															v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16766340, 0, 8)))
															v158 = int64(32)
															v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
															v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
															v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4)))
															v170 = m.T0[v169].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v156), base.I32_wrap_i64(int64(base.Ui64(v156)>>(uint(v158)%64))), base.I32_wrap_i64(v161), base.I32_wrap_i64(int64(base.Ui64(v161)>>(uint(v158)%64))), int32(0))
															mBase = m.M
															v171 = m.ExcPending
															if v171 != 0 {
																return int32(0)
															} else {
																if v170 == int32(0) {
																	v215 = v153
																	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
																	v219 = F_get_charset_by_csname(m, v216, int32(32), int32(0))
																	mBase = m.M
																	v220 = m.ExcPending
																	if v220 != 0 {
																		return int32(0)
																	} else {
																		v222 = v219
																		return v222
																	}
																} else {
																	v174 = int32(16766352)
																	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16766352, 0, 8)))
																	v179 = int64(32)
																	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
																	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
																	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4)))
																	v191 = m.T0[v190].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v177), base.I32_wrap_i64(int64(base.Ui64(v177)>>(uint(v179)%64))), base.I32_wrap_i64(v182), base.I32_wrap_i64(int64(base.Ui64(v182)>>(uint(v179)%64))), int32(0))
																	mBase = m.M
																	v192 = m.ExcPending
																	if v192 != 0 {
																		return int32(0)
																	} else {
																		if v191 == int32(0) {
																			v215 = v174
																			v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
																			v219 = F_get_charset_by_csname(m, v216, int32(32), int32(0))
																			mBase = m.M
																			v220 = m.ExcPending
																			if v220 != 0 {
																				return int32(0)
																			} else {
																				v222 = v219
																				return v222
																			}
																		} else {
																			v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16766364, 0, 8)))
																			v199 = int64(32)
																			v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
																			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
																			v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
																			v211 = m.T0[v210].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v197), base.I32_wrap_i64(int64(base.Ui64(v197)>>(uint(v199)%64))), base.I32_wrap_i64(v202), base.I32_wrap_i64(int64(base.Ui64(v202)>>(uint(v199)%64))), int32(0))
																			mBase = m.M
																			v212 = m.ExcPending
																			if v212 != 0 {
																				return int32(0)
																			} else {
																				if v211 != 0 {
																					v222 = v3
																					return v222
																				} else {
																					v215 = int32(16766364)
																					v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
																					v219 = F_get_charset_by_csname(m, v216, int32(32), int32(0))
																					mBase = m.M
																					v220 = m.ExcPending
																					if v220 != 0 {
																						return int32(0)
																					} else {
																						v222 = v219
																						return v222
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
func F__Z23ibb_xa_rollback_orderedP3THDPK5xid_tPPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v126 int64
	_ = v126
	var v129 int32
	_ = v129
	var v134 int64
	_ = v134
	var v136 int64
	_ = v136
	var v139 int32
	_ = v139
	v7 = m.G0
	v9 = v7 - int32(896)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v11 == int32(0) {
		v14 = F__ZL17alloc_oob_contextj(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v14
			v19 = v14
			v20 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 760, 1))) = uint8(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 748, 4))) = int32(16876100)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 756, 4))) = int32(0)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 761, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if base.Ui32(v28) < base.Ui32(int32(65)) {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 765, 1))) = uint8(v28)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if base.Ui32(int32(65)) <= base.Ui32(v32) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8814674), int32(8704550), int32(635))
					mBase = m.M
					v123 = m.ExcPending
					if v123 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 766, 1))) = uint8(v32)
					v36 = v28 + v32
					if v36 != 0 {
						base.MemoryCopy(m, v9+int32(767), l1+int32(12), v36)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 752, 4))) = v36 + int32(7)
					v46 = v9 + int32(24)
					v47 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 160, 4))) = v47
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 8))) = int64(68719476736)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v47
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 704, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = v9 + int32(56)
					v62 = v9 + int32(188)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 176, 4))) = v62
					v65 = v9 + int32(196)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 168, 4))) = v65
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 164, 4))) = v65
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 172, 4))) = v62
					v69 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4))) = v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 160, 4))) = v69
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 2))) = uint16(v69)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v69
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 696, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 712, 4))) = v69
					v86 = v9 + int32(188)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 176, 4))) = v86
					v89 = v9 + int32(196)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 168, 4))) = v89
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 164, 4))) = v89
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 172, 4))) = v86
					v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 6, 1))))
					v95 = v93 & int32(192)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 6, 1))) = uint8(v95)
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
					F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m, v9+int32(8), v9+int32(748), v46, int32(6), v102)
					mBase = m.M
					v104 = m.ExcPending
					if v104 != 0 {
						v107 = int32(m.ExcTag)
						v108 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN5mtr_tD2Ev(m, v46)
						mBase = m.M
						v112 = m.ExcPending
						if v112 != 0 {
						} else {
							{
								m.ExcTag = uint32(v107)
								m.ExcVals[0] = uint64(v108)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						F__ZN5mtr_t6commitEv(m, v46)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							v107 = int32(m.ExcTag)
							v108 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZN5mtr_tD2Ev(m, v46)
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
							} else {
								{
									m.ExcTag = uint32(v107)
									m.ExcVals[0] = uint64(v108)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v126 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v126
							v129 = int32(3)
							v134 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v126)&v129<<(uint(v129)%32), int32(27589568), 8)))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = v134
							v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 696, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 8))) = v136
							F__ZN5mtr_tD2Ev(m, v46)
							mBase = m.M
							v139 = m.ExcPending
							if v139 != 0 {
								return int32(0)
							} else {
								m.G0 = v9 + int32(896)
								return int32(0)
							}
						}
					}
				}
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8814724), int32(8704550), int32(633))
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v19 = v11
		v20 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 760, 1))) = uint8(v20)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 748, 4))) = int32(16876100)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 756, 4))) = int32(0)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 761, 4))) = v26
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if base.Ui32(v28) < base.Ui32(int32(65)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 765, 1))) = uint8(v28)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if base.Ui32(int32(65)) <= base.Ui32(v32) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8814674), int32(8704550), int32(635))
				mBase = m.M
				v123 = m.ExcPending
				if v123 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 766, 1))) = uint8(v32)
				v36 = v28 + v32
				if v36 != 0 {
					base.MemoryCopy(m, v9+int32(767), l1+int32(12), v36)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 752, 4))) = v36 + int32(7)
				v46 = v9 + int32(24)
				v47 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4))) = v47
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 160, 4))) = v47
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 8))) = int64(68719476736)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v47
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 704, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = v9 + int32(56)
				v62 = v9 + int32(188)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 176, 4))) = v62
				v65 = v9 + int32(196)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 168, 4))) = v65
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 164, 4))) = v65
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 172, 4))) = v62
				v69 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4))) = v69
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 160, 4))) = v69
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 2))) = uint16(v69)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v69
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 696, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v69
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 712, 4))) = v69
				v86 = v9 + int32(188)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 176, 4))) = v86
				v89 = v9 + int32(196)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 168, 4))) = v89
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 164, 4))) = v89
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 172, 4))) = v86
				v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 6, 1))))
				v95 = v93 & int32(192)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 6, 1))) = uint8(v95)
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
				F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m, v9+int32(8), v9+int32(748), v46, int32(6), v102)
				mBase = m.M
				v104 = m.ExcPending
				if v104 != 0 {
					v107 = int32(m.ExcTag)
					v108 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZN5mtr_tD2Ev(m, v46)
					mBase = m.M
					v112 = m.ExcPending
					if v112 != 0 {
					} else {
						{
							m.ExcTag = uint32(v107)
							m.ExcVals[0] = uint64(v108)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					F__ZN5mtr_t6commitEv(m, v46)
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
						v107 = int32(m.ExcTag)
						v108 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN5mtr_tD2Ev(m, v46)
						mBase = m.M
						v112 = m.ExcPending
						if v112 != 0 {
						} else {
							{
								m.ExcTag = uint32(v107)
								m.ExcVals[0] = uint64(v108)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v126 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v126
						v129 = int32(3)
						v134 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v126)&v129<<(uint(v129)%32), int32(27589568), 8)))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = v134
						v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 696, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 8))) = v136
						F__ZN5mtr_tD2Ev(m, v46)
						mBase = m.M
						v139 = m.ExcPending
						if v139 != 0 {
							return int32(0)
						} else {
							m.G0 = v9 + int32(896)
							return int32(0)
						}
					}
				}
			}
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8814724), int32(8704550), int32(633))
			mBase = m.M
			v118 = m.ExcPending
			if v118 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__Z23init_global_index_statsv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v1 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398228, 0, 4)))
	v13 = F_my_hash_init2(m, v1, int32(27501520), v1, v5, v7, v1, v1, int32(11815), int32(663), v1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		return
	}
}
func F__Z23prepare_select_for_nameP3THDPKcmP5TABLEP5FieldPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int64
	_ = v87
	var v88 int32
	_ = v88
	var v92 int64
	_ = v92
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int64
	_ = v129
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v158, v158__h uint64
	_, _ = v158, v158__h
	var v161 int32
	_ = v161
	var v176 int64
	_ = v176
	var v181 int64
	_ = v181
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192, v192__h uint64
	_, _ = v192, v192__h
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	v13 = m.G0
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v16 = F_alloc_root(m, v14, int32(232))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		m.ExcPending = 0
		m.G0 = v13
		F__ZSt9terminatev(m)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v16 != 0 {
			v27 = F_alloc_root(m, v14, int32(176))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v13
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v27 != 0 {
					v35 = F__ZN10Item_fieldC2EP3THDP5Field(m, v27, l0, l4)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						v38 = F_alloc_root(m, v14, int32(84))
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							m.ExcPending = 0
							m.G0 = v13
							F__ZSt9terminatev(m)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v38 != 0 {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 444, 4)))
								v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, l4)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									v50 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v38, l0, l1, l2, v48)
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										v53 = F_alloc_root(m, v14, int32(84))
										mBase = m.M
										v54 = m.ExcPending
										if v54 != 0 {
											m.ExcPending = 0
											m.G0 = v13
											F__ZSt9terminatev(m)
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v53 != 0 {
												v61 = m.G0
												v63 = F_strlen(m, int32(8717050))
												mBase = m.M
												v64 = F__ZN4ItemC2EP3THD(m, v53, l0)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(16283964)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(16283084)
												F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m, v64+int32(28), int32(8717050), v63, int32(18522012))
												mBase = m.M
												v74 = m.ExcPending
												if v74 != 0 {
													v106 = int32(m.ExcTag)
													v107 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v61
													v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
													mBase = m.M
													v111 = m.ExcPending
													if v111 != 0 {
													} else {
														{
															m.ExcTag = uint32(v106)
															m.ExcVals[0] = uint64(v107)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 28, 4)))
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 4)))
													v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 36, 4)))
													v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
													v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
													v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v75, v76, v76+v77)
													mBase = m.M
													v82 = m.ExcPending
													if v82 != 0 {
														v106 = int32(m.ExcTag)
														v107 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v61
														v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
														mBase = m.M
														v111 = m.ExcPending
														if v111 != 0 {
														} else {
															{
																m.ExcTag = uint32(v106)
																m.ExcVals[0] = uint64(v107)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 8))) = int64(957777707014)
														v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 28, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v85
														v87 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 88, 4))))
														v88 = int32(39)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))) = uint16(v88)
														v92 = v87 * base.I64_extend_i32_u(v81)
														if base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(32))%64))) != 0 {
															v97 = int32(-1)
														} else {
															v97 = base.I32_wrap_i64(v92)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v97
														v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 4)))
														v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 36, 4)))
														F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v64, l0, v99, v100, v85)
														mBase = m.M
														v102 = m.ExcPending
														if v102 != 0 {
															v106 = int32(m.ExcTag)
															v107 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v61
															v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
															mBase = m.M
															v111 = m.ExcPending
															if v111 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v106)
																	m.ExcVals[0] = uint64(v107)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(16824936)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(16824056)
															v122 = F__ZN4ItemC2EP3THD(m, v16, l0)
															mBase = m.M
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4))) = int32(2)
															v125 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 80, 4))) = v125
															v127 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 112, 1))) = uint8(v127)
															v129 = int64(0)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 104, 8))) = v129
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 92, 4))) = v38
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 88, 4))) = v27
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 120, 8))) = v129
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16362360)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 84, 4))) = v122 + int32(88)
															v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))))
															v142 = v140 & int32(65531)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))) = uint16(v142)
															v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
															v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 8))) = int64(957777707015)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = int32(18522012)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16363304)
															v152 = v145 | v144
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 70, 2))) = uint16(v152)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 132, 1))) = uint8(v125)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 128, 4))) = int32(16763684)
															v158, v158__h = 0x0, 0x0
															base.Simd_p_v128_store(m, v122, int32(136), v158, v158__h)
															v161 = int32(18521900)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 172, 4))) = v161
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 164, 8))) = int64(1095216660481)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 160, 4))) = v161
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 156, 2))) = uint16(v125)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 152, 4))) = v53
															base.Simd_p_v128_store(m, v122, int32(176), v158, v158__h)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 192, 2))) = uint16(v125)
															v176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16762780)
															v181 = v176 * int64(21)
															if base.I32_wrap_i64(int64(base.Ui64(v181)>>(uint(int64(32))%64))) != 0 {
																v186 = int32(-1)
															} else {
																v186 = base.I32_wrap_i64(v181)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4))) = v186
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 196, 4))) = int32(18521900)
															v190 = int32(0)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 216, 2))) = uint16(v190)
															v192, v192__h = 0x0, 0x0
															base.Simd_p_v128_store(m, v122, int32(200), v192, v192__h)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 224, 1))) = uint8(v190)
															v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
															if v205 != 0 {
																return int32(0)
															} else {
																v208 = F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m, l0, v16, l3, l5)
																mBase = m.M
																v209 = m.ExcPending
																if v209 != 0 {
																	return int32(0)
																} else {
																	return v208
																}
															}
														}
													}
												}
											} else {
												v122 = F__ZN4ItemC2EP3THD(m, v16, l0)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4))) = int32(2)
												v125 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 80, 4))) = v125
												v127 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 112, 1))) = uint8(v127)
												v129 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 104, 8))) = v129
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 92, 4))) = v38
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 88, 4))) = v27
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 120, 8))) = v129
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16362360)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 84, 4))) = v122 + int32(88)
												v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))))
												v142 = v140 & int32(65531)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))) = uint16(v142)
												v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
												v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 8))) = int64(957777707015)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = int32(18522012)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16363304)
												v152 = v145 | v144
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 70, 2))) = uint16(v152)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 132, 1))) = uint8(v125)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 128, 4))) = int32(16763684)
												v158, v158__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v122, int32(136), v158, v158__h)
												v161 = int32(18521900)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 172, 4))) = v161
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 164, 8))) = int64(1095216660481)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 160, 4))) = v161
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 156, 2))) = uint16(v125)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 152, 4))) = v53
												base.Simd_p_v128_store(m, v122, int32(176), v158, v158__h)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 192, 2))) = uint16(v125)
												v176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16762780)
												v181 = v176 * int64(21)
												if base.I32_wrap_i64(int64(base.Ui64(v181)>>(uint(int64(32))%64))) != 0 {
													v186 = int32(-1)
												} else {
													v186 = base.I32_wrap_i64(v181)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4))) = v186
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 196, 4))) = int32(18521900)
												v190 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 216, 2))) = uint16(v190)
												v192, v192__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v122, int32(200), v192, v192__h)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 224, 1))) = uint8(v190)
												v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
												if v205 != 0 {
													return int32(0)
												} else {
													v208 = F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m, l0, v16, l3, l5)
													mBase = m.M
													v209 = m.ExcPending
													if v209 != 0 {
														return int32(0)
													} else {
														return v208
													}
												}
											}
										}
									}
								}
							} else {
								v53 = F_alloc_root(m, v14, int32(84))
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									m.ExcPending = 0
									m.G0 = v13
									F__ZSt9terminatev(m)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v53 != 0 {
										v61 = m.G0
										v63 = F_strlen(m, int32(8717050))
										mBase = m.M
										v64 = F__ZN4ItemC2EP3THD(m, v53, l0)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(16283964)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(16283084)
										F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m, v64+int32(28), int32(8717050), v63, int32(18522012))
										mBase = m.M
										v74 = m.ExcPending
										if v74 != 0 {
											v106 = int32(m.ExcTag)
											v107 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v61
											v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
											} else {
												{
													m.ExcTag = uint32(v106)
													m.ExcVals[0] = uint64(v107)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 28, 4)))
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 4)))
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 36, 4)))
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
											v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v75, v76, v76+v77)
											mBase = m.M
											v82 = m.ExcPending
											if v82 != 0 {
												v106 = int32(m.ExcTag)
												v107 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v61
												v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
												} else {
													{
														m.ExcTag = uint32(v106)
														m.ExcVals[0] = uint64(v107)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 8))) = int64(957777707014)
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 28, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v85
												v87 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 88, 4))))
												v88 = int32(39)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))) = uint16(v88)
												v92 = v87 * base.I64_extend_i32_u(v81)
												if base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(32))%64))) != 0 {
													v97 = int32(-1)
												} else {
													v97 = base.I32_wrap_i64(v92)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v97
												v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 4)))
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 36, 4)))
												F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v64, l0, v99, v100, v85)
												mBase = m.M
												v102 = m.ExcPending
												if v102 != 0 {
													v106 = int32(m.ExcTag)
													v107 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v61
													v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
													mBase = m.M
													v111 = m.ExcPending
													if v111 != 0 {
													} else {
														{
															m.ExcTag = uint32(v106)
															m.ExcVals[0] = uint64(v107)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(16824936)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(16824056)
													v122 = F__ZN4ItemC2EP3THD(m, v16, l0)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4))) = int32(2)
													v125 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 80, 4))) = v125
													v127 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 112, 1))) = uint8(v127)
													v129 = int64(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 104, 8))) = v129
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 92, 4))) = v38
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 88, 4))) = v27
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 120, 8))) = v129
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16362360)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 84, 4))) = v122 + int32(88)
													v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))))
													v142 = v140 & int32(65531)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))) = uint16(v142)
													v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
													v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 8))) = int64(957777707015)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = int32(18522012)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16363304)
													v152 = v145 | v144
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 70, 2))) = uint16(v152)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 132, 1))) = uint8(v125)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 128, 4))) = int32(16763684)
													v158, v158__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v122, int32(136), v158, v158__h)
													v161 = int32(18521900)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 172, 4))) = v161
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 164, 8))) = int64(1095216660481)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 160, 4))) = v161
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 156, 2))) = uint16(v125)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 152, 4))) = v53
													base.Simd_p_v128_store(m, v122, int32(176), v158, v158__h)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 192, 2))) = uint16(v125)
													v176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16762780)
													v181 = v176 * int64(21)
													if base.I32_wrap_i64(int64(base.Ui64(v181)>>(uint(int64(32))%64))) != 0 {
														v186 = int32(-1)
													} else {
														v186 = base.I32_wrap_i64(v181)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4))) = v186
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 196, 4))) = int32(18521900)
													v190 = int32(0)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 216, 2))) = uint16(v190)
													v192, v192__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v122, int32(200), v192, v192__h)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 224, 1))) = uint8(v190)
													v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
													if v205 != 0 {
														return int32(0)
													} else {
														v208 = F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m, l0, v16, l3, l5)
														mBase = m.M
														v209 = m.ExcPending
														if v209 != 0 {
															return int32(0)
														} else {
															return v208
														}
													}
												}
											}
										}
									} else {
										v122 = F__ZN4ItemC2EP3THD(m, v16, l0)
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4))) = int32(2)
										v125 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 80, 4))) = v125
										v127 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 112, 1))) = uint8(v127)
										v129 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 104, 8))) = v129
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 92, 4))) = v38
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 88, 4))) = v27
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 120, 8))) = v129
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16362360)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 84, 4))) = v122 + int32(88)
										v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))))
										v142 = v140 & int32(65531)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))) = uint16(v142)
										v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
										v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = int32(18522012)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16363304)
										v152 = v145 | v144
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 70, 2))) = uint16(v152)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 132, 1))) = uint8(v125)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 128, 4))) = int32(16763684)
										v158, v158__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v122, int32(136), v158, v158__h)
										v161 = int32(18521900)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 172, 4))) = v161
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 164, 8))) = int64(1095216660481)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 160, 4))) = v161
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 156, 2))) = uint16(v125)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 152, 4))) = v53
										base.Simd_p_v128_store(m, v122, int32(176), v158, v158__h)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 192, 2))) = uint16(v125)
										v176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16762780)
										v181 = v176 * int64(21)
										if base.I32_wrap_i64(int64(base.Ui64(v181)>>(uint(int64(32))%64))) != 0 {
											v186 = int32(-1)
										} else {
											v186 = base.I32_wrap_i64(v181)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4))) = v186
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 196, 4))) = int32(18521900)
										v190 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 216, 2))) = uint16(v190)
										v192, v192__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v122, int32(200), v192, v192__h)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 224, 1))) = uint8(v190)
										v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
										if v205 != 0 {
											return int32(0)
										} else {
											v208 = F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m, l0, v16, l3, l5)
											mBase = m.M
											v209 = m.ExcPending
											if v209 != 0 {
												return int32(0)
											} else {
												return v208
											}
										}
									}
								}
							}
						}
					}
				} else {
					v38 = F_alloc_root(m, v14, int32(84))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						m.ExcPending = 0
						m.G0 = v13
						F__ZSt9terminatev(m)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v38 != 0 {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 444, 4)))
							v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, l4)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								v50 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v38, l0, l1, l2, v48)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									v53 = F_alloc_root(m, v14, int32(84))
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										m.ExcPending = 0
										m.G0 = v13
										F__ZSt9terminatev(m)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v53 != 0 {
											v61 = m.G0
											v63 = F_strlen(m, int32(8717050))
											mBase = m.M
											v64 = F__ZN4ItemC2EP3THD(m, v53, l0)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(16283964)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(16283084)
											F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m, v64+int32(28), int32(8717050), v63, int32(18522012))
											mBase = m.M
											v74 = m.ExcPending
											if v74 != 0 {
												v106 = int32(m.ExcTag)
												v107 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v61
												v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
												} else {
													{
														m.ExcTag = uint32(v106)
														m.ExcVals[0] = uint64(v107)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 28, 4)))
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 4)))
												v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 36, 4)))
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
												v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v75, v76, v76+v77)
												mBase = m.M
												v82 = m.ExcPending
												if v82 != 0 {
													v106 = int32(m.ExcTag)
													v107 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v61
													v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
													mBase = m.M
													v111 = m.ExcPending
													if v111 != 0 {
													} else {
														{
															m.ExcTag = uint32(v106)
															m.ExcVals[0] = uint64(v107)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 8))) = int64(957777707014)
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 28, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v85
													v87 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 88, 4))))
													v88 = int32(39)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))) = uint16(v88)
													v92 = v87 * base.I64_extend_i32_u(v81)
													if base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(32))%64))) != 0 {
														v97 = int32(-1)
													} else {
														v97 = base.I32_wrap_i64(v92)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v97
													v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 4)))
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 36, 4)))
													F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v64, l0, v99, v100, v85)
													mBase = m.M
													v102 = m.ExcPending
													if v102 != 0 {
														v106 = int32(m.ExcTag)
														v107 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v61
														v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
														mBase = m.M
														v111 = m.ExcPending
														if v111 != 0 {
														} else {
															{
																m.ExcTag = uint32(v106)
																m.ExcVals[0] = uint64(v107)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(16824936)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(16824056)
														v122 = F__ZN4ItemC2EP3THD(m, v16, l0)
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4))) = int32(2)
														v125 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 80, 4))) = v125
														v127 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 112, 1))) = uint8(v127)
														v129 = int64(0)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 104, 8))) = v129
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 92, 4))) = v38
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 88, 4))) = v27
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 120, 8))) = v129
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16362360)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 84, 4))) = v122 + int32(88)
														v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))))
														v142 = v140 & int32(65531)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))) = uint16(v142)
														v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
														v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 8))) = int64(957777707015)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = int32(18522012)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16363304)
														v152 = v145 | v144
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 70, 2))) = uint16(v152)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 132, 1))) = uint8(v125)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 128, 4))) = int32(16763684)
														v158, v158__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v122, int32(136), v158, v158__h)
														v161 = int32(18521900)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 172, 4))) = v161
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 164, 8))) = int64(1095216660481)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 160, 4))) = v161
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 156, 2))) = uint16(v125)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 152, 4))) = v53
														base.Simd_p_v128_store(m, v122, int32(176), v158, v158__h)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 192, 2))) = uint16(v125)
														v176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16762780)
														v181 = v176 * int64(21)
														if base.I32_wrap_i64(int64(base.Ui64(v181)>>(uint(int64(32))%64))) != 0 {
															v186 = int32(-1)
														} else {
															v186 = base.I32_wrap_i64(v181)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4))) = v186
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 196, 4))) = int32(18521900)
														v190 = int32(0)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 216, 2))) = uint16(v190)
														v192, v192__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v122, int32(200), v192, v192__h)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 224, 1))) = uint8(v190)
														v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
														if v205 != 0 {
															return int32(0)
														} else {
															v208 = F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m, l0, v16, l3, l5)
															mBase = m.M
															v209 = m.ExcPending
															if v209 != 0 {
																return int32(0)
															} else {
																return v208
															}
														}
													}
												}
											}
										} else {
											v122 = F__ZN4ItemC2EP3THD(m, v16, l0)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4))) = int32(2)
											v125 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 80, 4))) = v125
											v127 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 112, 1))) = uint8(v127)
											v129 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 104, 8))) = v129
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 92, 4))) = v38
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 88, 4))) = v27
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 120, 8))) = v129
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16362360)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 84, 4))) = v122 + int32(88)
											v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))))
											v142 = v140 & int32(65531)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))) = uint16(v142)
											v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
											v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = int32(18522012)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16363304)
											v152 = v145 | v144
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 70, 2))) = uint16(v152)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 132, 1))) = uint8(v125)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 128, 4))) = int32(16763684)
											v158, v158__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v122, int32(136), v158, v158__h)
											v161 = int32(18521900)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 172, 4))) = v161
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 164, 8))) = int64(1095216660481)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 160, 4))) = v161
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 156, 2))) = uint16(v125)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 152, 4))) = v53
											base.Simd_p_v128_store(m, v122, int32(176), v158, v158__h)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 192, 2))) = uint16(v125)
											v176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16762780)
											v181 = v176 * int64(21)
											if base.I32_wrap_i64(int64(base.Ui64(v181)>>(uint(int64(32))%64))) != 0 {
												v186 = int32(-1)
											} else {
												v186 = base.I32_wrap_i64(v181)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4))) = v186
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 196, 4))) = int32(18521900)
											v190 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 216, 2))) = uint16(v190)
											v192, v192__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v122, int32(200), v192, v192__h)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 224, 1))) = uint8(v190)
											v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
											if v205 != 0 {
												return int32(0)
											} else {
												v208 = F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m, l0, v16, l3, l5)
												mBase = m.M
												v209 = m.ExcPending
												if v209 != 0 {
													return int32(0)
												} else {
													return v208
												}
											}
										}
									}
								}
							}
						} else {
							v53 = F_alloc_root(m, v14, int32(84))
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								m.ExcPending = 0
								m.G0 = v13
								F__ZSt9terminatev(m)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v53 != 0 {
									v61 = m.G0
									v63 = F_strlen(m, int32(8717050))
									mBase = m.M
									v64 = F__ZN4ItemC2EP3THD(m, v53, l0)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(16283964)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(16283084)
									F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m, v64+int32(28), int32(8717050), v63, int32(18522012))
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										v106 = int32(m.ExcTag)
										v107 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v61
										v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
										} else {
											{
												m.ExcTag = uint32(v106)
												m.ExcVals[0] = uint64(v107)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 28, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 4)))
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 36, 4)))
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
										v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v75, v76, v76+v77)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											v106 = int32(m.ExcTag)
											v107 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v61
											v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
											} else {
												{
													m.ExcTag = uint32(v106)
													m.ExcVals[0] = uint64(v107)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 8))) = int64(957777707014)
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 28, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v85
											v87 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 88, 4))))
											v88 = int32(39)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))) = uint16(v88)
											v92 = v87 * base.I64_extend_i32_u(v81)
											if base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(int64(32))%64))) != 0 {
												v97 = int32(-1)
											} else {
												v97 = base.I32_wrap_i64(v92)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v97
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 4)))
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 36, 4)))
											F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v64, l0, v99, v100, v85)
											mBase = m.M
											v102 = m.ExcPending
											if v102 != 0 {
												v106 = int32(m.ExcTag)
												v107 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v61
												v110 = F__ZN16Item_basic_valueD2Ev(m, v64)
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
												} else {
													{
														m.ExcTag = uint32(v106)
														m.ExcVals[0] = uint64(v107)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = int32(16824936)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(16824056)
												v122 = F__ZN4ItemC2EP3THD(m, v16, l0)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4))) = int32(2)
												v125 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 80, 4))) = v125
												v127 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 112, 1))) = uint8(v127)
												v129 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 104, 8))) = v129
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 92, 4))) = v38
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 88, 4))) = v27
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 120, 8))) = v129
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16362360)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 84, 4))) = v122 + int32(88)
												v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))))
												v142 = v140 & int32(65531)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))) = uint16(v142)
												v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
												v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 8))) = int64(957777707015)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = int32(18522012)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16363304)
												v152 = v145 | v144
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 70, 2))) = uint16(v152)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 132, 1))) = uint8(v125)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 128, 4))) = int32(16763684)
												v158, v158__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v122, int32(136), v158, v158__h)
												v161 = int32(18521900)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 172, 4))) = v161
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 164, 8))) = int64(1095216660481)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 160, 4))) = v161
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 156, 2))) = uint16(v125)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 152, 4))) = v53
												base.Simd_p_v128_store(m, v122, int32(176), v158, v158__h)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 192, 2))) = uint16(v125)
												v176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16762780)
												v181 = v176 * int64(21)
												if base.I32_wrap_i64(int64(base.Ui64(v181)>>(uint(int64(32))%64))) != 0 {
													v186 = int32(-1)
												} else {
													v186 = base.I32_wrap_i64(v181)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4))) = v186
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 196, 4))) = int32(18521900)
												v190 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 216, 2))) = uint16(v190)
												v192, v192__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v122, int32(200), v192, v192__h)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 224, 1))) = uint8(v190)
												v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
												if v205 != 0 {
													return int32(0)
												} else {
													v208 = F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m, l0, v16, l3, l5)
													mBase = m.M
													v209 = m.ExcPending
													if v209 != 0 {
														return int32(0)
													} else {
														return v208
													}
												}
											}
										}
									}
								} else {
									v122 = F__ZN4ItemC2EP3THD(m, v16, l0)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4))) = int32(2)
									v125 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 80, 4))) = v125
									v127 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 112, 1))) = uint8(v127)
									v129 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 104, 8))) = v129
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 92, 4))) = v38
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 88, 4))) = v27
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 120, 8))) = v129
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16362360)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 84, 4))) = v122 + int32(88)
									v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))))
									v142 = v140 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))) = uint16(v142)
									v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
									v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16363304)
									v152 = v145 | v144
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 70, 2))) = uint16(v152)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 132, 1))) = uint8(v125)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 128, 4))) = int32(16763684)
									v158, v158__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v122, int32(136), v158, v158__h)
									v161 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 172, 4))) = v161
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 164, 8))) = int64(1095216660481)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 160, 4))) = v161
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 156, 2))) = uint16(v125)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 152, 4))) = v53
									base.Simd_p_v128_store(m, v122, int32(176), v158, v158__h)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 192, 2))) = uint16(v125)
									v176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16762780)
									v181 = v176 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v181)>>(uint(int64(32))%64))) != 0 {
										v186 = int32(-1)
									} else {
										v186 = base.I32_wrap_i64(v181)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4))) = v186
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 196, 4))) = int32(18521900)
									v190 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 216, 2))) = uint16(v190)
									v192, v192__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v122, int32(200), v192, v192__h)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 224, 1))) = uint8(v190)
									v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
									if v205 != 0 {
										return int32(0)
									} else {
										v208 = F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m, l0, v16, l3, l5)
										mBase = m.M
										v209 = m.ExcPending
										if v209 != 0 {
											return int32(0)
										} else {
											return v208
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
			if v205 != 0 {
				return int32(0)
			} else {
				v208 = F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m, l0, v16, l3, l5)
				mBase = m.M
				v209 = m.ExcPending
				if v209 != 0 {
					return int32(0)
				} else {
					return v208
				}
			}
		}
	}
}
func F__Z23row_log_table_get_errorPK12dict_index_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 48, 4)))
	return v3
}
func F__Z23row_vers_build_cur_vrowPKhP12dict_index_tPPtS2_yyP16mem_block_info_tS6_P5mtr_tP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161, v161__h uint64
	_, _ = v161, v161__h
	var v167 int32
	_ = v167
	var v180 int32
	_ = v180
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199, v199__h uint64
	_, _ = v199, v199__h
	var v223 int32
	_ = v223
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261, v261__h uint64
	_, _ = v261, v261__h
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271, v271__h uint64
	_, _ = v271, v271__h
	var v277 int32
	_ = v277
	var v290 int32
	_ = v290
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309, v309__h uint64
	_, _ = v309, v309__h
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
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
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v597 int32
	_ = v597
	var v610 int32
	_ = v610
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v652 int32
	_ = v652
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v744 int64
	_ = v744
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v753 int32
	_ = v753
	var v762 int32
	_ = v762
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v825 int32
	_ = v825
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v849 int32
	_ = v849
	var v853 int32
	_ = v853
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v877 int32
	_ = v877
	var v882 int32
	_ = v882
	var v894 int32
	_ = v894
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v913 int32
	_ = v913
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v939 int32
	_ = v939
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v982 int32
	_ = v982
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v1018 int32
	_ = v1018
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1040 int32
	_ = v1040
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = l6
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v30 = int32(base.Ui32(v26)>>(uint(int32(14))%32)) & int32(4095)
	if v30 != 0 {
		v47 = v30
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v47)), 6, 1))))
	if v49&int32(128) != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
	v37 = int32(base.Ui32(v33)>>(uint(int32(10))%32)) & int32(1023)
	if v37 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v47 = int32(0)
	goto L1
L4:
	;
	goto L5
L5:
	;
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v37<<(uint(int32(1))%32))), 4, 2))))
	v47 = v44 & int32(16383)
	goto L1
L6:
	;
	m.G0 = v22 + int32(16)
	return v1040
L7:
	;
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v1026 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l0, l1, int32(0), int32(base.Ui32(v1018)>>(uint(int32(20))%32))&int32(1023), int32(-1), v22+int32(4))
	mBase = m.M
	v1027 = m.ExcPending
	if v1027 != 0 {
		goto L11
	} else {
		goto L129
	}
L8:
	;
	v52 = int32(0)
	v56 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(2), l1, l0, v25, v52, v52, l6)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(0)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+int32(24))), 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+int32(44))), 0, 4)))
	v431 = int32(20)
	v432 = int32(base.Ui32(v430) >> (uint(v431) % 32))
	v434 = v432 & int32(1023)
	v436 = v434 * v431
	v440 = (v436 + v431) & int32(65528)
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+int32(36))), 0, 4)))
	v444 = v440 + v443
	if base.Ui32(v426) < base.Ui32(v444) {
		goto L58
	} else {
		goto L59
	}
L11:
	;
	return int32(0)
L12:
	;
	v60 = F__Z26row_vers_build_clust_v_colP8dtuple_tP12dict_index_tS2_P16mem_block_info_tP5TABLE(m, v56, l1, l3, l6, l9)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v60 == int32(0) {
		v1040 = v52
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(24))), 0, 4)))
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 6, 2))))
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2, 2))))
	v71 = int32(20)
	v72 = (v68 + v69) * v71
	v76 = (v72 + v71) & int32(8388600)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(36))), 0, 4)))
	v80 = v76 + v79
	if base.Ui32(v67) < base.Ui32(v80) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v84 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l7, v72+int32(16))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L11
	} else {
		goto L18
	}
L16:
	;
	v90 = v64
	v91 = v79
	v92 = v80
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(36))), 0, 4))) = v92
	v96 = v90 + v91
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 6, 2))) = uint16(v68)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 2, 2))) = uint16(v69)
	v99 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v99)
	v103 = v96 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4))) = v103
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 2))) = uint16(v69)
	if v68 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(36))), 0, 4)))
	v90 = v84
	v91 = v88
	v92 = v88 + v76
	goto L17
L19:
	;
	v110 = v103 + v69*int32(20)
	goto L21
L20:
	;
	v110 = v99
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4))) = v110
	if v69 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if v68 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L23:
	;
	if v69 != int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v130 = v99
	v131 = int32(20)
	goto L27
L25:
	;
	v180 = v99
	goto L26
L26:
	;
	v191 = v180 * int32(20)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	v193 = v191 + v192
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	v195 = v194 + v191
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 4))) = v196
	v198 = int32(0)
	base.Simd_p_fx0(m, v195, v193)
	goto L22
L27:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	v142 = int32(20)
	v143 = v140 + v131 - v142
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	v147 = v144 + v131 - v142
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 16, 4))) = v148
	v150 = int32(0)
	base.Simd_p_fx0(m, v147, v143)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	v155 = v154 + v131
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	v157 = v156 + v131
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4))) = v158
	base.Simd_p_fx0(m, v157, v155)
	v167 = v130 + int32(2)
	if v69&int32(65534) != v167 {
		v130 = v167
		v131 = v131 + int32(40)
		goto L27
	} else {
		goto L29
	}
L28:
	;
	if v69&int32(1) == int32(0) {
		goto L22
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v180 = v167
	goto L26
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v96
	v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 6, 2))))
	if v332 == int32(0) {
		goto L7
	} else {
		goto L40
	}
L32:
	;
	v223 = int32(0)
	if v68 != int32(1) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v240 = v223
	v241 = int32(20)
	goto L36
L34:
	;
	v290 = v223
	goto L35
L35:
	;
	v301 = v290 * int32(20)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	v303 = v301 + v302
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v305 = v304 + v301
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 16, 4))) = v306
	v308 = int32(0)
	base.Simd_p_fx0(m, v305, v303)
	goto L31
L36:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	v252 = int32(20)
	v253 = v250 + v241 - v252
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v257 = v254 + v241 - v252
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 16, 4))) = v258
	v260 = int32(0)
	base.Simd_p_fx0(m, v257, v253)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	v265 = v264 + v241
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v267 = v266 + v241
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 16, 4))) = v268
	base.Simd_p_fx0(m, v267, v265)
	v277 = v240 + int32(2)
	if v68&int32(65534) != v277 {
		v240 = v277
		v241 = v241 + int32(40)
		goto L36
	} else {
		goto L38
	}
L37:
	;
	if v68&int32(1) == int32(0) {
		goto L31
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v290 = v277
	goto L35
L40:
	;
	v335 = int32(0)
	v346 = v332
	v347 = v335
	v350 = v335
	goto L41
L41:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	v357 = v356 + v347
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+int32(8))), 0, 4)))
	if v360 != int32(-1) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L7
L43:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	if v363 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v411 = v346
	goto L45
L45:
	;
	v417 = v350 + int32(1)
	if base.Ui32(v417) < base.Ui32(v411&int32(65535)) {
		v346 = v411
		v347 = v347 + int32(20)
		v350 = v417
		goto L41
	} else {
		goto L57
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = v405
	v408 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 6, 2))))
	v411 = v408
	goto L45
L47:
	;
	v405 = int32(0)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+int32(24))), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+int32(36))), 0, 4)))
	v377 = (v360 + int32(7)) & int32(-8)
	v378 = v373 + v377
	if base.Ui32(v370) < base.Ui32(v378) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v360 == int32(0) {
		v405 = v399
		goto L46
	} else {
		goto L56
	}
L51:
	;
	v381 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l7, v360)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L11
	} else {
		goto L54
	}
L52:
	;
	v389 = v373
	v390 = v367
	v391 = v378
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(36))), 0, 4))) = v391
	v399 = v389 + v390
	goto L50
L54:
	;
	if v381 == int32(0) {
		v399 = int32(0)
		goto L50
	} else {
		goto L55
	}
L55:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+int32(36))), 0, 4)))
	v389 = v387
	v390 = v381
	v391 = v387 + v377
	goto L53
L56:
	;
	base.MemoryCopy(m, v399, v363, v360)
	v405 = v399
	goto L46
L57:
	;
	goto L42
L58:
	;
	v448 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l7, v436+int32(16))
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L11
	} else {
		goto L61
	}
L59:
	;
	v454 = v423
	v455 = v443
	v456 = v444
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+int32(36))), 0, 4))) = v456
	v460 = v454 + v455
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 6, 2))) = uint16(v434)
	v462 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))) = uint8(v462)
	v465 = v460 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 8, 4))) = v465
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 2, 4))) = v462
	if v434 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+int32(36))), 0, 4)))
	v454 = v448
	v455 = v452
	v456 = v452 + v440
	goto L60
L62:
	;
	v470 = v465
	goto L64
L63:
	;
	v470 = v462
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v460
	if v434 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v484 = int32(0)
	v485 = int32(8)
	goto L68
L66:
	;
	goto L67
L67:
	;
	if v434 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 4)))
	v495 = v494 + v485
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4))) = int32(-1)
	v499 = v495 + int32(8)
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4))) = v500 & int32(-256)
	v505 = v495 - int32(4)
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))))
	v508 = v506 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))) = uint8(v508)
	v513 = v484 + int32(1)
	v514 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 6, 2))))
	if base.Ui32(v513) < base.Ui32(v514) {
		v484 = v513
		v485 = v485 + int32(20)
		goto L68
	} else {
		goto L70
	}
L69:
	;
	goto L67
L70:
	;
	goto L69
L71:
	;
	if l4 == int64(0) {
		goto L83
	} else {
		goto L84
	}
L72:
	;
	v538 = v432 & int32(3)
	v539 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v434) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v554 = v539
	v555 = int32(76)
	goto L76
L74:
	;
	v610 = v539
	goto L75
L75:
	;
	v634 = v610*int32(20) + int32(16)
	v636 = v538
	goto L80
L76:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 4)))
	v567 = v564 + v555 - int32(60)
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 4)))
	v569 = int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 4))) = v568 & v569
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 4)))
	v575 = v572 + v555 - int32(40)
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 4))) = v576 & v569
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 4)))
	v583 = v580 + v555 - int32(20)
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4))) = v584 & v569
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 4)))
	v589 = v588 + v555
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 4))) = v590 & v569
	v597 = v554 + int32(4)
	if v432&int32(1020) != v597 {
		v554 = v597
		v555 = v555 + int32(80)
		goto L76
	} else {
		goto L78
	}
L77:
	;
	if v538 == int32(0) {
		goto L71
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v610 = v597
	goto L75
L80:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 4)))
	v644 = v643 + v634
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 0, 4))) = v645 & int32(-256)
	v652 = v636 - int32(1)
	if v652 != 0 {
		v634 = v634 + int32(20)
		v636 = v652
		goto L80
	} else {
		goto L82
	}
L81:
	;
	goto L71
L82:
	;
	goto L81
L83:
	;
	v676 = int32(2)
	goto L85
L84:
	;
	v676 = int32(3)
	goto L85
L85:
	;
	v678 = l1 + int32(28)
	v694 = l0
	v695 = int32(0)
	v697 = v25
	goto L86
L86:
	;
	if v695&int32(1) != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4)))
	if v973 == int32(0) {
		goto L7
	} else {
		goto L124
	}
L88:
	;
	goto L87
L89:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v706 = int32(0)
	v709 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v706, int32(1024), v706)
	mBase = m.M
	v710 = m.ExcPending
	if v710 != 0 {
		goto L11
	} else {
		goto L90
	}
L90:
	;
	if v709 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 8, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 4, 4))) = v709
	goto L93
L92:
	;
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v709
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v724 = int32(base.Ui32(v720)>>(uint(int32(14))%32)) & int32(4095)
	if v724 != 0 {
		v739 = v724
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v740 = v739 + v694
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 9, 4)))
	v744 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740+int32(8))), 0, 1))))
	v745 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 6, 2))))
	v749 = F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m, v694, l1, v697, v709, v22+int32(12), l8, v676, int32(0), v22)
	mBase = m.M
	v750 = m.ExcPending
	if v750 != 0 {
		goto L11
	} else {
		goto L99
	}
L95:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 4)))
	v729 = int32(base.Ui32(v725)>>(uint(int32(10))%32)) & int32(1023)
	if v729 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v739 = int32(0)
	goto L94
L97:
	;
	goto L98
L98:
	;
	v736 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697+v729<<(uint(int32(1))%32))), 4, 2))))
	v739 = v736 & int32(16383)
	goto L94
L99:
	;
	if v705 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if v797 == int32(0) {
		goto L88
	} else {
		goto L107
	}
L101:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 8, 4)))
	if v753 == int32(0) {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v762 = v753
	goto L103
L103:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v705, v762)
	mBase = m.M
	v777 = m.ExcPending
	if v777 != 0 {
		goto L11
	} else {
		goto L105
	}
L104:
	;
	goto L100
L105:
	;
	if v775 != 0 {
		v762 = v775
		goto L103
	} else {
		goto L106
	}
L106:
	;
	goto L104
L107:
	;
	v800 = int32(8)
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v833 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v797, l1, int32(0), int32(base.Ui32(v825)>>(uint(int32(20))%32))&int32(1023), int32(-1), v22+v800)
	mBase = m.M
	v834 = m.ExcPending
	if v834 != 0 {
		goto L11
	} else {
		goto L108
	}
L108:
	;
	v835 = int32(1)
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(32))), 0, 4)))
	v838 = v836 & int32(1023)
	if v838 == int32(0) {
		v894 = v835
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v908 = int32(base.Ui32(v904)>>(uint(int32(14))%32)) & int32(4095)
	if v908 != 0 {
		v923 = v908
		goto L117
	} else {
		goto L118
	}
L110:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(40))), 0, 4)))
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v849 = v841
	v853 = v838
	goto L111
L111:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 4)))
	v863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 1, 1))))
	if v863&int32(32) == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v894 = v835
	goto L109
L113:
	;
	v882 = v853 - int32(1)
	if v882 != 0 {
		v849 = v849 + int32(12)
		v853 = v882
		goto L111
	} else {
		goto L116
	}
L114:
	;
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 12, 4)))
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 24, 4)))
	v877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868+int32(base.Ui32(v869)>>(uint(int32(10))%32))&int32(1023)*int32(20))), 16, 1))))
	if v877 != 0 {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v894 = int32(0)
	goto L109
L116:
	;
	goto L112
L117:
	;
	if l5 == base.I64_extend_i32_u(v745<<(uint(v800)%32)|int32(base.Ui32(v745)>>(uint(v800)%32)))&int64(65535)<<(uint(int64(40))%64)|v744<<(uint(int64(32))%64)|base.I64_extend_i32_u(int32(base.Ui32((v741^base.I32_rotr(v741, int32(16)))&int32(-16711936))>>(uint(v800)%32))^base.I32_rotr(v741, v800)) {
		goto L88
	} else {
		goto L122
	}
L118:
	;
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 4)))
	v913 = int32(base.Ui32(v909)>>(uint(int32(10))%32)) & int32(1023)
	if v913 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v923 = int32(0)
	goto L117
L120:
	;
	goto L121
L121:
	;
	v920 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833+v913<<(uint(int32(1))%32))), 4, 2))))
	v923 = v920 & int32(16383)
	goto L117
L122:
	;
	v925 = v923 + v903
	v926 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 0, 2))))
	v927 = int32(8)
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925+int32(2))), 0, 4)))
	if base.Ui64(l4) <= base.Ui64(base.I64_extend_i32_u(v926<<(uint(v927)%32)|int32(base.Ui32(v926)>>(uint(v927)%32)))&int64(65535)<<(uint(int64(32))%64)|base.I64_extend_i32_u(int32(base.Ui32((v939^base.I32_rotr(v939, int32(16)))&int32(-16711936))>>(uint(v927)%32))^base.I32_rotr(v939, v927))) {
		v694 = v903
		v695 = v894
		v697 = v833
		goto L86
	} else {
		goto L123
	}
L123:
	;
	goto L88
L124:
	;
	v982 = v973
	goto L125
L125:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v972, v982)
	mBase = m.M
	v997 = m.ExcPending
	if v997 != 0 {
		goto L11
	} else {
		goto L127
	}
L126:
	;
	goto L7
L127:
	;
	if v995 != 0 {
		v982 = v995
		goto L125
	} else {
		goto L128
	}
L128:
	;
	goto L126
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1026
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v1040 = v1029
	goto L6
}
