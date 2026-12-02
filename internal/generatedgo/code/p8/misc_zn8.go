package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN8DatafileC2ERKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16856468)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v19
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))) = uint8(v21)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 45, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v23)
	base.MemoryFill(m, l0-int32(-64), v3, int32(144))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v34 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760388), int32(8595184), int32(106))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L5
	} else {
		goto L20
	}
L2:
	;
	v35 = F_strlen(m, v34)
	mBase = m.M
	v37 = v35 + int32(1)
	v38 = F___wrap_malloc(m, v37)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v74 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v74
	return l0
L5:
	;
	return int32(0)
L6:
	;
	if v37 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	base.MemoryCopy(m, v38, v34, v37)
	goto L9
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
	if v38 == int32(0) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v49 = F_strlen(m, v38)
	mBase = m.M
	v56 = v49 + int32(1)
	goto L13
L11:
	;
	if v68 != 0 {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	goto L11
L13:
	;
	v58 = int32(0)
	if v56 == v58 {
		v68 = v58
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v68 = v63
	goto L12
L15:
	;
	v62 = v56 - int32(1)
	v63 = v62 + v38
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v64 != int32(47) {
		v56 = v62
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v71 = v68 + int32(1)
	goto L19
L18:
	;
	v71 = v38
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v71
	return l0
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN8DatetimeC2EP3THDPiPK13st_mysql_time16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v35 int64
	_ = v35
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152, v152__h uint64
	_, _ = v152, v152__h
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v165 int64
	_ = v165
	var v166 int64
	_ = v166
	var v167 int64
	_ = v167
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v179 int64
	_ = v179
	var v187 int64
	_ = v187
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v195 int64
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v261 int32
	_ = v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	switch v8 + int32(2) {
	case 0, 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
		return l0
	case 2, 3:
		v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))))
		if v119 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
		} else {
			v121 = int32(1)
			v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if base.Ui32(int32(9999)) < base.Ui32(v122) {
				v148 = v121
			} else {
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				if base.Ui32(int32(12)) < base.Ui32(v125) {
					v148 = v121
				} else {
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
					if base.Ui32(int32(31)) < base.Ui32(v128) {
						v148 = v121
					} else {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
						if base.Ui32(int32(59)) < base.Ui32(v131) {
							v148 = v121
						} else {
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
							if base.Ui32(int32(59)) < base.Ui32(v134) {
								v148 = v121
							} else {
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
								if base.Ui32(int32(999999)) < base.Ui32(v137) {
									v148 = v121
								} else {
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
									if v143 == int32(2) {
										v146 = int32(838)
									} else {
										v146 = int32(23)
									}
									v148 = base.B2i32(base.Ui32(v146) < base.Ui32(v140))
								}
							}
						}
					}
				}
			}
			if v148 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
			} else {
				v149 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v149
				v151 = int32(16)
				base.Simd_p_fx42(m, l3, l0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(1)
				v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
				v164 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
				v165 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
				v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
				v167 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))))
				v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
				v169 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
				v179 = int64(60)
				v187 = v163 + (v164+(v165+(v166+(v167+(v168+v169*int64(13))<<(uint(int64(5))%64))*int64(24))*v179)*v179)*int64(1000000)
				v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
				if v189 != 0 {
					v190 = int64(0) - v187
				} else {
					v190 = v187
				}
				v195 = base.I64_extend_i32_u(l4 & int32(58720256))
				v196 = int32(0)
				v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				if v199 == int32(2) {
					v261 = v196
				} else {
					if v190 != int64(0) {
						if v195&int64(8388608) != int64(0) {
							v206 = int32(2)
							v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v207 == int32(0) {
								v253 = v206
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
								v261 = int32(1)
							} else {
								v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v210 == int32(0) {
									v253 = v206
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
									v261 = int32(1)
								} else {
									v214 = int32(2)
									v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
									if v215 != 0 {
										v253 = v214
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
										v261 = int32(1)
									} else {
										if v195&int64(33554432) != int64(0) {
											v261 = v196
										} else {
											v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v220 == int32(0) {
												v261 = v196
											} else {
												v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(18548351))), 0, 1))))
												if base.Ui32(v223) <= base.Ui32(v226) {
													v261 = v196
												} else {
													if v220 != int32(2) {
														v253 = v214
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
														v261 = int32(1)
													} else {
														v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														if v230&int32(3) != 0 {
															v253 = v214
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
															v261 = int32(1)
														} else {
															v234 = base.I32_rem_u_s(v230, int32(100))
															if v234 == int32(0) {
																v238 = base.I32_rem_u_s(v230, int32(400))
																if v223 != int32(29) {
																	v253 = v214
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
																	v261 = int32(1)
																} else {
																	if v230 == int32(0) {
																		v253 = v214
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
																		v261 = int32(1)
																	} else {
																		if v238 != 0 {
																			v253 = v214
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
																			v261 = int32(1)
																		} else {
																			v261 = v196
																		}
																	}
																}
															} else {
																if v223 != int32(29) {
																	v253 = v214
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
																	v261 = int32(1)
																} else {
																	v261 = v196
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
							v214 = int32(2)
							v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
							if v215 != 0 {
								v253 = v214
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
								v261 = int32(1)
							} else {
								if v195&int64(33554432) != int64(0) {
									v261 = v196
								} else {
									v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v220 == int32(0) {
										v261 = v196
									} else {
										v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(18548351))), 0, 1))))
										if base.Ui32(v223) <= base.Ui32(v226) {
											v261 = v196
										} else {
											if v220 != int32(2) {
												v253 = v214
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
												v261 = int32(1)
											} else {
												v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												if v230&int32(3) != 0 {
													v253 = v214
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
													v261 = int32(1)
												} else {
													v234 = base.I32_rem_u_s(v230, int32(100))
													if v234 == int32(0) {
														v238 = base.I32_rem_u_s(v230, int32(400))
														if v223 != int32(29) {
															v253 = v214
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
															v261 = int32(1)
														} else {
															if v230 == int32(0) {
																v253 = v214
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
																v261 = int32(1)
															} else {
																if v238 != 0 {
																	v253 = v214
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
																	v261 = int32(1)
																} else {
																	v261 = v196
																}
															}
														}
													} else {
														if v223 != int32(29) {
															v253 = v214
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
															v261 = int32(1)
														} else {
															v261 = v196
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
						if v195&int64(16777216) == int64(0) {
							v261 = v196
						} else {
							v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v253 = v249 | int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v253
							v261 = int32(1)
						}
					}
				}
				if v261 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
				} else {
				}
			}
		}
		return l0
	case 4:
		v11 = F__Z16time_to_datetimeP3THDPK13st_mysql_timePS1_(m, l1, l3, l0)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			if v11 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
				v19 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
				v20 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
				v21 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
				v22 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
				v23 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))))
				v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
				v25 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
				v35 = int64(60)
				v43 = v19 + (v20+(v21+(v22+(v23+(v24+v25*int64(13))<<(uint(int64(5))%64))*int64(24))*v35)*v35)*int64(1000000)
				v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
				if v45 != 0 {
					v46 = int64(0) - v43
				} else {
					v46 = v43
				}
				v51 = base.I64_extend_i32_u(l4 & int32(58720256))
				v52 = int32(0)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				if v55 == int32(2) {
					v117 = v52
				} else {
					if v46 != int64(0) {
						if v51&int64(8388608) != int64(0) {
							v62 = int32(2)
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v63 == int32(0) {
								v109 = v62
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
								v117 = int32(1)
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v66 == int32(0) {
									v109 = v62
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
									v117 = int32(1)
								} else {
									v70 = int32(2)
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
									if v71 != 0 {
										v109 = v70
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
										v117 = int32(1)
									} else {
										if v51&int64(33554432) != int64(0) {
											v117 = v52
										} else {
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v76 == int32(0) {
												v117 = v52
											} else {
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(18548351))), 0, 1))))
												if base.Ui32(v79) <= base.Ui32(v82) {
													v117 = v52
												} else {
													if v76 != int32(2) {
														v109 = v70
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
														v117 = int32(1)
													} else {
														v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														if v86&int32(3) != 0 {
															v109 = v70
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
															v117 = int32(1)
														} else {
															v90 = base.I32_rem_u_s(v86, int32(100))
															if v90 == int32(0) {
																v94 = base.I32_rem_u_s(v86, int32(400))
																if v79 != int32(29) {
																	v109 = v70
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
																	v117 = int32(1)
																} else {
																	if v86 == int32(0) {
																		v109 = v70
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
																		v117 = int32(1)
																	} else {
																		if v94 != 0 {
																			v109 = v70
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
																			v117 = int32(1)
																		} else {
																			v117 = v52
																		}
																	}
																}
															} else {
																if v79 != int32(29) {
																	v109 = v70
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
																	v117 = int32(1)
																} else {
																	v117 = v52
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
							v70 = int32(2)
							v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
							if v71 != 0 {
								v109 = v70
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
								v117 = int32(1)
							} else {
								if v51&int64(33554432) != int64(0) {
									v117 = v52
								} else {
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v76 == int32(0) {
										v117 = v52
									} else {
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(18548351))), 0, 1))))
										if base.Ui32(v79) <= base.Ui32(v82) {
											v117 = v52
										} else {
											if v76 != int32(2) {
												v109 = v70
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
												v117 = int32(1)
											} else {
												v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												if v86&int32(3) != 0 {
													v109 = v70
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
													v117 = int32(1)
												} else {
													v90 = base.I32_rem_u_s(v86, int32(100))
													if v90 == int32(0) {
														v94 = base.I32_rem_u_s(v86, int32(400))
														if v79 != int32(29) {
															v109 = v70
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
															v117 = int32(1)
														} else {
															if v86 == int32(0) {
																v109 = v70
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
																v117 = int32(1)
															} else {
																if v94 != 0 {
																	v109 = v70
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
																	v117 = int32(1)
																} else {
																	v117 = v52
																}
															}
														}
													} else {
														if v79 != int32(29) {
															v109 = v70
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
															v117 = int32(1)
														} else {
															v117 = v52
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
						if v51&int64(16777216) == int64(0) {
							v117 = v52
						} else {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v109 = v105 | int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v109
							v117 = int32(1)
						}
					}
				}
				if v117 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
				} else {
				}
			}
			return l0
		}
	default:
		return l0
	}
}
func F__ZN8DeadlockL6reportEP5trx_tb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int64
	_ = v139
	var v143 int64
	_ = v143
	var v146 int64
	_ = v146
	var v151 int64
	_ = v151
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int64
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int64
	_ = v309
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v353 int64
	_ = v353
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v367 int32
	_ = v367
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v423 int32
	_ = v423
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v462 int32
	_ = v462
	var v466 int64
	_ = v466
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v515 int32
	_ = v515
	var v516 int64
	_ = v516
	var v519 int32
	_ = v519
	var v535 int32
	_ = v535
	var v538 int64
	_ = v538
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v614 int32
	_ = v614
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v639 int32
	_ = v639
	var v651 int32
	_ = v651
	var v658 int32
	_ = v658
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v696 int32
	_ = v696
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v730 int32
	_ = v730
	var v742 int32
	_ = v742
	var v748 int32
	_ = v748
	var v755 int32
	_ = v755
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v793 int32
	_ = v793
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v891 int32
	_ = v891
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v923 int32
	_ = v923
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v950 int32
	_ = v950
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v962 int32
	_ = v962
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v975 int32
	_ = v975
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v994 int32
	_ = v994
	var v999 int32
	_ = v999
	var v1004 int32
	_ = v1004
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1024 int32
	_ = v1024
	var v1028 int32
	_ = v1028
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1066 int32
	_ = v1066
	var v1070 int32
	_ = v1070
	var v1074 int32
	_ = v1074
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1104 int32
	_ = v1104
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1117 int32
	_ = v1117
	var v1122 int32
	_ = v1122
	var v1133 int32
	_ = v1133
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1149 int32
	_ = v1149
	var v1152 int32
	_ = v1152
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1169 int32
	_ = v1169
	var v1173 int32
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1181 int32
	_ = v1181
	var v1184 int64
	_ = v1184
	v3 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(80)
	m.G0 = v21
	if l1 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v47 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L2:
	;
	goto L3
L3:
	;
	v27 = int32(0)
	v31 = base.AtomicRmwCmpxchg32(m, int32(27585408), v27, v27, int32(2147483647))
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	if v32 == int32(0) {
		goto L1
	} else {
		goto L10
	}
L6:
	;
	goto L4
L7:
	;
	v32 = int32(10)
	goto L9
L8:
	;
	v32 = v27
	goto L9
L9:
	;
	goto L6
L10:
	;
	v39 = F___pthread_mutex_unlock(m, int32(27585536))
	mBase = m.M
	F__ZN10lock_sys_t7wr_lockEv(m)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	v45 = F___pthread_mutex_lock(m, int32(27585536))
	mBase = m.M
	goto L1
L13:
	;
	if v87 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L14:
	;
	v87 = v47
	goto L13
L15:
	;
	if l0 == v47 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v51 = int32(1)
	v55 = v47
	v56 = l0
	v57 = v51
	v60 = v51
	goto L17
L17:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 132, 4)))
	if v71 == int32(0) {
		v87 = v71
		goto L13
	} else {
		goto L19
	}
L18:
	;
	v87 = v71
	goto L13
L19:
	;
	v74 = int32(1)
	v77 = base.B2i32(v57 == v60)
	if v57 == v60 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v78 = v74
	goto L22
L21:
	;
	v78 = v60 + v74
	goto L22
L22:
	;
	if v57 == v60 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v80 = v55
	goto L25
L24:
	;
	v80 = v56
	goto L25
L25:
	;
	if v80 != v71 {
		v55 = v71
		v56 = v80
		v57 = v57 << (uint(v77) % 32)
		v60 = v78
		goto L17
	} else {
		goto L26
	}
L26:
	;
	goto L18
L27:
	;
	if l1 != 0 {
		goto L275
	} else {
		goto L276
	}
L28:
	;
	v102 = int32(0)
	v1117 = v102
	v1122 = v102
	goto L27
L29:
	;
	goto L30
L30:
	;
	v104 = int32(0)
	v105 = int32(27585592)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585592, 0, 4)))
	v108 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585592, 0, 4))) = v107 + v108
	v115 = v87
	v117 = v108
	v120 = v104
	v121 = v104
	v122 = int64(0)
	goto L31
L31:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 132, 4)))
	v132 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1284, 4))))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1464, 4)))
	if v133 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585324, 0, 4)))
	v164 = int32(1)
	if base.Ui32(v163-v164) <= base.Ui32(v164) {
		goto L46
	} else {
		goto L47
	}
L33:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+int32(9936))), 0, 4)))
	v139 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+int32(12))), 0, 1))))
	v143 = v139 << (uint(int64(62)) % 64)
	goto L35
L34:
	;
	v143 = int64(0)
	goto L35
L35:
	;
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1512, 8)))
	v151 = v143 | (base.I64_extend_i32_u(base.B2i32(l0 != v131)) | (v146+v132)<<(uint(int64(1))%64))
	v155 = base.B2i32(v120 == int32(0)) | base.B2i32(base.Ui64(v151) < base.Ui64(v122))
	if v155 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v156 = v151
	goto L38
L37:
	;
	v156 = v122
	goto L38
L38:
	;
	if v155 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v157 = v131
	goto L41
L40:
	;
	v157 = v120
	goto L41
L41:
	;
	if v155 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v158 = v117
	goto L44
L43:
	;
	v158 = v121
	goto L44
L44:
	;
	if v131 != v87 {
		v115 = v131
		v117 = v117 + int32(1)
		v120 = v157
		v121 = v158
		v122 = v156
		goto L31
	} else {
		goto L45
	}
L45:
	;
	goto L32
L46:
	;
	v168 = m.G0
	v170 = v168 - int32(144)
	m.G0 = v170
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585612, 0, 4)))
	F_rewind(m, v173)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L11
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v600 = int32(1)
	base.AtomicStore32_8(m, v157, int32(192), v600)
	goto L131
L49:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585612, 0, 4)))
	F__Z18ut_print_timestampP8_IO_FILE(m, v177)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L11
	} else {
		goto L50
	}
L50:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742732, 0, 1))))
	if v181 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	base.MemoryFill(m, v170, int32(0), int32(140))
	v185 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v170)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L11
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	m.G0 = v170 + int32(144)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v212 = v87
	v220 = v3
	goto L61
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 140, 4))) = int32(8840091)
	goto L55
L55:
	;
	v191 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v185, v170+int32(140))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	F__ZN2ib4infoD2Ev(m, v185)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L11
	} else {
		goto L60
	}
L57:
	;
	v193 = int32(m.ExcTag)
	v194 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v170
	F__ZN2ib4infoD2Ev(m, v185)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L11
	} else {
		goto L59
	}
L58:
	;
	goto L56
L59:
	;
	{
		m.ExcTag = uint32(v193)
		m.ExcVals[0] = uint64(v194)
		m.ExcPending = 1
	}
	goto L11
L60:
	;
	goto L53
L61:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 132, 4)))
	v228 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v226, int32(128), 4)))))
	v230 = v220 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v230
	v238 = F_snprintf(m, v21+int32(32), int32(44), int32(8945755), v21+int32(16))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L11
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v158
	v576 = F_snprintf(m, v21+int32(32), int32(44), int32(16872592), v21)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L11
	} else {
		goto L129
	}
L63:
	;
	F__ZN8DeadlockL5printEPKc(m, v21+int32(32))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L11
	} else {
		goto L64
	}
L64:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585612, 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1328, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1284, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1280, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(28))), 0, 4)))
	F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm(m, v245, v226, v246, v247, v251)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L11
	} else {
		goto L65
	}
L65:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742732, 0, 1))))
	if v255 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm(m, v207, v226, v246, v247, v251)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L11
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	F__ZN8DeadlockL5printEPKc(m, int32(8945909))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L11
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	F__ZN8DeadlockL5printERK9ib_lock_t(m, v228)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L11
	} else {
		goto L71
	}
L71:
	;
	if v163 == int32(1) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	if v226 != v87 {
		v212 = v226
		v220 = v230
		goto L61
	} else {
		goto L128
	}
L73:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 56, 4)))
	if v265&int32(8) != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 40, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 360, 4)))
	if v269 == int32(0) {
		goto L72
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v306 = v265 & int32(8192)
	if v306 != 0 {
		goto L84
	} else {
		goto L85
	}
L77:
	;
	F__ZN8DeadlockL5printEPKc(m, int32(8945819))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L11
	} else {
		goto L78
	}
L78:
	;
	v277 = v269
	goto L79
L79:
	;
	F__ZN8DeadlockL5printERK9ib_lock_t(m, v277)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L11
	} else {
		goto L81
	}
L80:
	;
	goto L72
L81:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 48, 4)))
	if v295 == int32(0) {
		goto L72
	} else {
		goto L82
	}
L82:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 57, 1))))
	if v298&int32(1) == int32(0) {
		v277 = v295
		goto L79
	} else {
		goto L83
	}
L83:
	;
	goto L80
L84:
	;
	v307 = int32(27585524)
	goto L86
L85:
	;
	v307 = int32(27585516)
	goto L86
L86:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 40, 8)))
	if v306 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v319 = int32(27585520)
	goto L89
L88:
	;
	v319 = int32(27585512)
	goto L89
L89:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v321 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v309)>>(uint(int64(32))%64)))*int32(1048577)+base.I32_wrap_i64(v309), v320)
	v322 = int32(2)
	v326 = base.I32_div_u_s(v321, int32(15))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v321<<(uint(v322)%32)+v326<<(uint(v322)%32)+int32(4))), 0, 4)))
	if v332 == int32(0) {
		goto L72
	} else {
		goto L90
	}
L90:
	;
	v337 = v332
	goto L91
L91:
	;
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 40, 8)))
	if v309 != v353 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(48))), 0, 4)))
	if v358 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L93:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 16, 4)))
	if v355 != 0 {
		v337 = v355
		goto L91
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	goto L92
L96:
	;
	goto L72
L97:
	;
	F__ZN8DeadlockL5printEPKc(m, int32(8945819))
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L11
	} else {
		goto L117
	}
L98:
	;
	v439 = int32(base.Ui32(v423) >> (uint(int32(3)) % 32))
	v443 = int32(1) << (uint(v423&int32(7)) % 32)
	v446 = v337
	goto L109
L99:
	;
	v423 = int32(-1)
	goto L98
L100:
	;
	v367 = int32(0)
	goto L101
L101:
	;
	v385 = int32(1) << (uint(v367&int32(7)) % 32)
	v387 = int32(base.Ui32(v367) >> (uint(int32(3)) % 32))
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228-int32(-64)+v387)), 0, 1))))
	if v385&v389 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 48, 4)))
	if base.Ui32(v396) <= base.Ui32(v367) {
		v423 = v367
		goto L98
	} else {
		goto L107
	}
L103:
	;
	v394 = v367 + int32(1)
	if v394 != v358 {
		v367 = v394
		goto L101
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	goto L102
L106:
	;
	goto L99
L107:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+v387)), 64, 1))))
	if v385&v399 != 0 {
		v477 = v337
		v478 = v367
		v485 = v385
		v486 = v387
		goto L97
	} else {
		goto L108
	}
L108:
	;
	v423 = v367
	goto L98
L109:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 16, 4)))
	if v462 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v477 = v462
	v478 = v423
	v485 = v443
	v486 = v439
	goto L97
L111:
	;
	v477 = int32(0)
	v478 = v423
	v485 = v443
	v486 = v439
	goto L97
L112:
	;
	goto L113
L113:
	;
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 40, 8)))
	if v466 != v309 {
		v446 = v462
		goto L109
	} else {
		goto L114
	}
L114:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 48, 4)))
	if base.Ui32(v468) <= base.Ui32(v423) {
		v446 = v462
		goto L109
	} else {
		goto L115
	}
L115:
	;
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462+v439)), 64, 1))))
	if v443&v471 == int32(0) {
		v446 = v462
		goto L109
	} else {
		goto L116
	}
L116:
	;
	goto L110
L117:
	;
	v498 = v477
	goto L118
L118:
	;
	F__ZN8DeadlockL5printERK9ib_lock_t(m, v498)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L11
	} else {
		goto L120
	}
L119:
	;
	goto L72
L120:
	;
	v516 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 40, 8)))
	v519 = v498
	goto L121
L121:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 16, 4)))
	if v535 == int32(0) {
		goto L72
	} else {
		goto L123
	}
L122:
	;
	v547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 57, 1))))
	if v547&int32(1) == int32(0) {
		v498 = v535
		goto L118
	} else {
		goto L127
	}
L123:
	;
	v538 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 40, 8)))
	if v538 != v516 {
		v519 = v535
		goto L121
	} else {
		goto L124
	}
L124:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 48, 4)))
	if base.Ui32(v540) <= base.Ui32(v478) {
		v519 = v535
		goto L121
	} else {
		goto L125
	}
L125:
	;
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535+v486)), 64, 1))))
	if v485&v543 == int32(0) {
		v519 = v535
		goto L121
	} else {
		goto L126
	}
L126:
	;
	goto L122
L127:
	;
	goto L119
L128:
	;
	goto L62
L129:
	;
	F__ZN8DeadlockL5printEPKc(m, v21+int32(32))
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L11
	} else {
		goto L130
	}
L130:
	;
	goto L48
L131:
	;
	v604 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v157, int32(128), 4)))))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	v607 = v605 + int32(88)
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 1))))
	if v614&int32(15) == int32(0) {
		goto L135
	} else {
		goto L136
	}
L132:
	;
	if v755 != 0 {
		goto L181
	} else {
		goto L182
	}
L134:
	;
	goto L132
L135:
	;
	v620 = int32(10)
	v622 = base.AtomicRmwCmpxchg32(m, v607, int32(4), int32(0), v620)
	v755 = v622 & v620
	goto L134
L136:
	;
	goto L137
L137:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 4, 4)))
	v628 = v626 & int32(1073741823)
	v629 = m.G1
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629+int32(4))), 0, 4)))
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 20, 4)))
	if v628 != v633 {
		goto L142
	} else {
		goto L143
	}
L138:
	;
	v755 = v748
	goto L134
L139:
	;
	v748 = v742
	goto L138
L140:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 16, 4))) = v718
	v721 = v632 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 12, 4))) = v721
	v724 = v605 + int32(104)
	if v718 != v721 {
		goto L177
	} else {
		goto L178
	}
L141:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4)))
	if v705 == int32(0) {
		v715 = v702
		goto L140
	} else {
		goto L173
	}
L142:
	;
	v658 = int32(56)
	if v628 == int32(1073741822) {
		v742 = v658
		goto L139
	} else {
		goto L149
	}
L143:
	;
	if v625&int32(8) == int32(0) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	if v625&int32(3) != int32(1) {
		goto L142
	} else {
		goto L147
	}
L145:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 20, 4)))
	if int32(0) <= v639 {
		goto L144
	} else {
		goto L146
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 20, 4))) = int32(0)
	v702 = v626 & int32(1073741824)
	goto L141
L147:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v651) {
		v742 = int32(6)
		goto L139
	} else {
		goto L148
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 20, 4))) = v651 + int32(1)
	v748 = int32(0)
	goto L138
L149:
	;
	if v628 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	if v625&int32(128) != 0 {
		goto L156
	} else {
		goto L157
	}
L151:
	;
	if v626 == int32(0) {
		goto L150
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v748 = int32(10)
	goto L138
L154:
	;
	if v625&int32(4) != 0 {
		goto L150
	} else {
		goto L155
	}
L155:
	;
	goto L153
L156:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 76, 4)))
	if v670 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	v683 = v633
	goto L158
L158:
	;
	v688 = base.AtomicRmwCmpxchg32(m, v607, int32(4), v626, v683|v626&int32(1073741824))
	if v626 != v688 {
		goto L165
	} else {
		goto L166
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 76, 4))) = int32(-12)
	goto L161
L160:
	;
	goto L161
L161:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 80, 4))) = v605 + int32(104)
	if v675 != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v681 = v633 | int32(-2147483648)
	goto L164
L163:
	;
	v681 = v633
	goto L164
L164:
	;
	v683 = v681
	goto L158
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 80, 4))) = int32(0)
	v692 = int32(12)
	if v625&v692 == v692 {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	goto L167
L167:
	;
	if v625&int32(8) == int32(0) {
		v715 = v626
		goto L140
	} else {
		goto L172
	}
L168:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4)))
	if v696 != 0 {
		v742 = v658
		goto L139
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	v748 = int32(10)
	goto L138
L171:
	;
	goto L170
L172:
	;
	v702 = v626
	goto L141
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 80, 4))) = int32(0)
	if v625&int32(4) != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v714 = int32(56)
	goto L176
L175:
	;
	v714 = int32(10)
	goto L176
L176:
	;
	v748 = v714
	goto L138
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718-int32(4))), 0, 4))) = v724
	goto L179
L178:
	;
	goto L179
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 72, 4))) = v724
	v730 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 80, 4))) = v730
	if v715 == v730 {
		v742 = v730
		goto L139
	} else {
		goto L180
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 20, 4))) = int32(0)
	v742 = int32(62)
	goto L139
L181:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v607)
	mBase = m.M
	v760 = m.ExcPending
	if v760 != 0 {
		goto L11
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	goto L185
L184:
	;
	goto L183
L185:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 56, 4)))
	if v761&int32(8) == int32(0) {
		goto L189
	} else {
		goto L190
	}
L186:
	;
	goto L258
L187:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1061 = m.ExcPending
	if v1061 != 0 {
		goto L11
	} else {
		goto L257
	}
L188:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 132, 4)))
	if v919 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L189:
	;
	F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m, v604, int32(1))
	mBase = m.M
	v768 = m.ExcPending
	if v768 != 0 {
		goto L187
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	if v761 != int32(12) {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	goto L188
L193:
	;
	F__ZL18lock_table_dequeueP9ib_lock_tb(m, v604, int32(1))
	mBase = m.M
	v841 = m.ExcPending
	if v841 != 0 {
		goto L187
	} else {
		goto L206
	}
L194:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 1564, 4)))
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 1568, 4)))
	v774 = v772 << (uint(int32(2)) % 32)
	v776 = v774 - int32(4)
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771+v776)), 0, 4)))
	if v604 != v778 {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v793 = v774
	goto L200
L196:
	;
	if v776 == int32(0) {
		goto L193
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	v784 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 1568, 4))) = (v772<<(uint(v784)%32) - int32(4)) >> (uint(v784) % 32)
	goto L193
L199:
	;
	goto L195
L200:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+(v771-int32(8)))), 0, 4)))
	if v604 != v810 {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+v771-int32(8))), 0, 4))) = int32(0)
	goto L193
L202:
	;
	v812 = int32(4)
	v813 = v793 - v812
	if v813 != v812 {
		v793 = v813
		goto L200
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	goto L201
L205:
	;
	goto L193
L206:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 1300, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 1304, 4)))
	if v843 != v844 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 4))) = int32(0)
	goto L188
L208:
	;
	v848 = v843
	goto L211
L209:
	;
	goto L210
L210:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704274), int32(5114))
	mBase = m.M
	v891 = m.ExcPending
	if v891 != 0 {
		goto L187
	} else {
		goto L215
	}
L211:
	;
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 4)))
	if v864 == v604 {
		goto L207
	} else {
		goto L213
	}
L212:
	;
	goto L210
L213:
	;
	v867 = v848 + int32(4)
	if v867 != v844 {
		v848 = v867
		goto L211
	} else {
		goto L214
	}
L214:
	;
	goto L212
L215:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L216:
	;
	v1004 = base.AtomicLoad32_8u(m, v605, int32(192))
	if v1004 == int32(1) {
		goto L244
	} else {
		goto L245
	}
L217:
	;
	v994 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v918, int32(128), 4))), uint32(v994))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 132, 4))) = v994
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 56, 4))) = v999 & int32(-257)
	goto L216
L218:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585604, 0, 4)))
	if v923 == int32(0) {
		goto L217
	} else {
		goto L219
	}
L219:
	;
	v928 = v923
	v929 = int32(27585604)
	goto L220
L220:
	;
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4)))
	v935 = base.B2i32(base.Ui32(v934) < base.Ui32(v919))
	if base.Ui32(v934) < base.Ui32(v919) {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	if v936 == int32(27585604) {
		goto L217
	} else {
		goto L229
	}
L222:
	;
	v936 = v929
	goto L224
L223:
	;
	v936 = v928
	goto L224
L224:
	;
	if base.Ui32(v934) < base.Ui32(v919) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v939 = int32(4)
	goto L227
L226:
	;
	v939 = int32(0)
	goto L227
L227:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928+v939)), 0, 4)))
	if v941 != 0 {
		v928 = v941
		v929 = v936
		goto L220
	} else {
		goto L228
	}
L228:
	;
	goto L221
L229:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 16, 4)))
	if base.Ui32(v919) < base.Ui32(v944) {
		goto L217
	} else {
		goto L230
	}
L230:
	;
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 4, 4)))
	if v946 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L231:
	;
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585600, 0, 4)))
	if v936 == v975 {
		goto L241
	} else {
		goto L242
	}
L232:
	;
	v950 = v936
	goto L235
L233:
	;
	goto L234
L234:
	;
	v962 = v946
	goto L238
L235:
	;
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 8, 4)))
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 0, 4)))
	if v950 != v957 {
		v950 = v956
		goto L235
	} else {
		goto L237
	}
L236:
	;
	v968 = v956
	goto L231
L237:
	;
	goto L236
L238:
	;
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 0, 4)))
	if v966 != 0 {
		v962 = v966
		goto L238
	} else {
		goto L240
	}
L239:
	;
	v968 = v962
	goto L231
L240:
	;
	goto L239
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585600, 0, 4))) = v968
	goto L243
L242:
	;
	goto L243
L243:
	;
	v979 = int32(27585608)
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585608, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585608, 0, 4))) = v981 - int32(1)
	F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m, v923, v936)
	mBase = m.M
	F___wrap_free(m, v936)
	mBase = m.M
	goto L217
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 1496, 4))) = int32(16)
	goto L246
L245:
	;
	goto L246
L246:
	;
	v1009 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 196, 4))) = v1009
	v1012 = v605 + int32(136)
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 0, 4)))
	if v1014 == v1009 {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	goto L186
L248:
	;
	v1018 = F___private_cond_signal(m, v1012, int32(1))
	mBase = m.M
	goto L247
L249:
	;
	goto L250
L250:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 12, 4)))
	if v1019 != 0 {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v1021 = v605 + int32(144)
	goto L254
L252:
	;
	goto L253
L253:
	;
	goto L247
L254:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 0, 4)))
	v1028 = base.AtomicRmwCmpxchg32(m, v1021, int32(0), v1024, v1024+int32(1))
	if v1024 != v1028 {
		goto L254
	} else {
		goto L256
	}
L255:
	;
	F___wasilibc_futex_wake_wasix(m, v1021, int32(1))
	mBase = m.M
	goto L253
L256:
	;
	goto L255
L257:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L258:
	;
	v1062 = F___pthread_mutex_unlock(m, v607)
	mBase = m.M
	goto L259
L259:
	;
	v1066 = int32(0)
	if l1 == v1066 {
		v1117 = v1066
		v1122 = v157
		goto L27
	} else {
		goto L261
	}
L261:
	;
	if l0 != v157 {
		v1117 = v1066
		v1122 = v157
		goto L27
	} else {
		goto L262
	}
L262:
	;
	v1070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v1070 == int32(0) {
		v1117 = v1066
		v1122 = v157
		goto L27
	} else {
		goto L263
	}
L263:
	;
	v1074 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742732, 0, 1))))
	if v1074 == int32(0) {
		v1117 = v1066
		v1122 = v157
		goto L27
	} else {
		goto L264
	}
L264:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585612, 0, 4)))
	v1079 = F_fflush(m, v1078)
	mBase = m.M
	v1080 = m.ExcPending
	if v1080 != 0 {
		goto L11
	} else {
		goto L265
	}
L265:
	;
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585612, 0, 4)))
	v1083 = F_ftell(m, v1082)
	mBase = m.M
	if v1083 <= int32(0) {
		goto L266
	} else {
		goto L267
	}
L266:
	;
	v1117 = int32(0)
	v1122 = v157
	goto L27
L267:
	;
	v1088 = F___wrap_malloc(m, v1083+int32(1))
	mBase = m.M
	v1089 = m.ExcPending
	if v1089 != 0 {
		goto L11
	} else {
		goto L268
	}
L268:
	;
	if v1088 == int32(0) {
		goto L266
	} else {
		goto L269
	}
L269:
	;
	v1093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585612, 0, 4)))
	F_rewind(m, v1093)
	mBase = m.M
	v1095 = m.ExcPending
	if v1095 != 0 {
		goto L11
	} else {
		goto L270
	}
L270:
	;
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585612, 0, 4)))
	v1099 = F_fread(m, v1088, int32(1), v1083, v1098)
	mBase = m.M
	v1100 = m.ExcPending
	if v1100 != 0 {
		goto L11
	} else {
		goto L271
	}
L271:
	;
	if v1099 != 0 {
		goto L272
	} else {
		goto L273
	}
L272:
	;
	v1104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088+v1099-int32(1))), 0, 1))))
	v1109 = v1099 - base.B2i32(v1104 == int32(10))
	goto L274
L273:
	;
	v1109 = int32(0)
	goto L274
L274:
	;
	v1111 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109+v1088)), 0, 1))) = uint8(v1111)
	v1117 = v1088
	v1122 = v157
	goto L27
L275:
	;
	goto L278
L276:
	;
	goto L277
L277:
	;
	if v1117 != 0 {
		goto L294
	} else {
		goto L295
	}
L278:
	;
	v1133 = int32(27585408)
	goto L282
L279:
	;
	goto L277
L281:
	;
	goto L279
L282:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v1145 = int32(1)
	v1149 = v1144 & int32(2147483647)
	if v1149 != v1145 {
		goto L284
	} else {
		goto L285
	}
L283:
	;
	if v1156 != 0 {
		goto L291
	} else {
		goto L292
	}
L284:
	;
	v1152 = v1144 - v1145
	goto L286
L285:
	;
	v1152 = int32(0)
	goto L286
L286:
	;
	if v1149 != int32(2147483647) {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1156 = v1152
	goto L289
L288:
	;
	v1156 = int32(0)
	goto L289
L289:
	;
	v1158 = base.AtomicRmwCmpxchg32(m, v1133, int32(0), v1144, v1156)
	if v1158 != v1144 {
		goto L282
	} else {
		goto L290
	}
L290:
	;
	goto L283
L291:
	;
	goto L281
L292:
	;
	v1160 = int32(0)
	if base.B2i32(v1143 == v1160)&base.B2i32(v1160 <= v1144) != 0 {
		goto L291
	} else {
		goto L293
	}
L293:
	;
	F___wasilibc_futex_wake_wasix(m, v1133, v1149)
	mBase = m.M
	goto L291
L294:
	;
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v1169, int32(0), int32(1213), v1117)
	mBase = m.M
	v1173 = m.ExcPending
	if v1173 != 0 {
		goto L11
	} else {
		goto L297
	}
L295:
	;
	goto L296
L296:
	;
	m.G0 = v21 + int32(80)
	return v1122
L297:
	;
	if v1117 == int32(0) {
		goto L299
	} else {
		goto L300
	}
L298:
	;
	goto L296
L299:
	;
	F_dlfree(m, v1117)
	mBase = m.M
	goto L298
L300:
	;
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1177 == int32(0) {
		goto L299
	} else {
		goto L301
	}
L301:
	;
	v1181 = F_malloc_usable_size(m, v1117)
	mBase = m.M
	v1184 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1181))
	goto L299
}
func F__ZN8Geometry6as_wktEP6StringPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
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
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(1)
	v14 = l1 + int32(4)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
		v25 = F__ZN13Binary_string7reserveEmm(m, v14, v21+int32(2), int32(512))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v25 != 0 {
				v75 = v12
				m.G0 = v10 + int32(16)
				return v75
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
				v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					v34 = v21 + int32(1)
					if v34 != 0 {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
						base.MemoryCopy(m, v35+v36, v31, v34)
					} else {
					}
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v39 + v21
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
					v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						if v44 != int32(18559200) {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v51 = int32(40)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v49)), 0, 1))) = uint8(v51)
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v53 + int32(1)
						} else {
						}
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
						v59 = m.T0[v58].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							if v59 != 0 {
								v75 = v12
								m.G0 = v10 + int32(16)
								return v75
							} else {
								v61 = int32(0)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
								v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l0)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									if v64 == int32(18559200) {
										v75 = v61
										m.G0 = v10 + int32(16)
										return v75
									} else {
										v68 = int32(41)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v68)
										v73 = F__ZN6String6appendEPKcm(m, l1, v10+int32(15), int32(1))
										mBase = m.M
										v74 = m.ExcPending
										if v74 != 0 {
											return int32(0)
										} else {
											v75 = v61
											m.G0 = v10 + int32(16)
											return v75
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
func F__ZN8Protocol10send_errorEjPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v5, l1, l2, l3)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN8Protocol16prepare_for_sendEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
	return int32(0)
}
func F__ZN8Protocol17net_store_data_csEPKhmPK15charset_info_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 1))))
	if v14 == int32(1) {
		v17 = F__ZN8Protocol22wire_net_store_data_csEPKhmPK15charset_info_stS4_(m, l0, l1, l2, l3, l4)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v69 = v17
			m.G0 = v11 + int32(16)
			return v69
		}
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
		v24 = base.I32_div_u_s(v21*l2, v23)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 528, 4)))
		if v25 == int32(0) {
			v69 = int32(0)
			m.G0 = v11 + int32(16)
			return v69
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v32 = F_alloc_root(m, v29, v24+int32(5))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				if v32 == int32(0) {
					v69 = int32(1)
					m.G0 = v11 + int32(16)
					return v69
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v32 + int32(4)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					v45 = F_my_convert(m, v42, v24, l4, l1, l2, l3, v11+int32(12))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v45
						v48 = int32(0)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v50)), 0, 1))) = uint8(v48)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
						if base.Ui32(v55) < base.Ui32(v45) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4))) = v45
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v59 = v58
						} else {
							v59 = v54
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v59 + int32(84)
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v63 + int32(4)
						v69 = v48
						m.G0 = v11 + int32(16)
						return v69
					}
				}
			}
		}
	}
}
func F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v109 int64
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v201 int32
	_ = v201
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v5
	if v15 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v100 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v100
	v107 = l0 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v107
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v109
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v111
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 4)))
	if v113 != 0 {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v28 = F_alloc_root(m, v16, v15<<(uint(int32(2))%32))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v28 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v34 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L14
L7:
	;
	v40 = int32(0)
	v42 = v5
	goto L10
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v28
	goto L6
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v40)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v28)), 0, 4))) = v49
	v54 = v42 + int32(1)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v54) < base.Ui32(v55) {
		v40 = v40 + int32(4)
		v42 = v54
		goto L10
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v28
	if v15 == v55 {
		goto L1
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	goto L6
L14:
	;
	v86 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, l0+int32(4), v13+int32(12))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L3
	} else {
		goto L16
	}
L15:
	;
	goto L1
L16:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 != v88 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v120 = int32(0)
	goto L21
L19:
	;
	goto L20
L20:
	;
	if l2 != 0 {
		goto L49
	} else {
		goto L50
	}
L21:
	;
	v126 = v120 << (uint(int32(2)) % 32)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v126)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v127)), 0, 4))) = v131
	if v131 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v126)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 28, 4)))
	if v136 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v216 = v120 + int32(1)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 4)))
	if base.Ui32(v216) < base.Ui32(v217) {
		v120 = v216
		goto L21
	} else {
		goto L48
	}
L26:
	;
	v143 = v135
	goto L29
L27:
	;
	goto L28
L28:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 4))) = v201 + int32(1)
	goto L25
L29:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 28, 4)))
	if v147 != int32(18558896) {
		v143 = v147
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v154 = v143
	goto L32
L31:
	;
	goto L30
L32:
	;
	v160 = int32(1)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 48, 4)))
	if v162 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L28
L34:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 36, 4)))
	if v190 != 0 {
		v154 = v190
		goto L32
	} else {
		goto L47
	}
L35:
	;
	goto L34
L36:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 12, 4))) = v165 + v160
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 48, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 28, 4)))
	if v169 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4)))
	v177 = v168
	goto L38
L38:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 28, 4)))
	if v178 != int32(18558896) {
		v177 = v178
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v181 = v177
	goto L41
L40:
	;
	goto L39
L41:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 48, 4)))
	if v184 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L35
L43:
	;
	F__ZN7SEL_ARG19increment_use_countEl(m, v181, (v172-v160)*v160)
	mBase = m.M
	goto L45
L44:
	;
	goto L45
L45:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4)))
	if v186 != 0 {
		v181 = v186
		goto L41
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	goto L33
L48:
	;
	goto L22
L49:
	;
	m.G0 = v13 + int32(16)
	return l0
L50:
	;
	v229 = m.G1
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+int32(372))), 0, 4)))
	goto L51
L51:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4)))
	if v234 == int32(0) {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
	v244 = v234
	v245 = v233
	goto L53
L53:
	;
	goto L55
L54:
	;
	goto L49
L55:
	;
	v249 = F_alloc_root(m, v237, int32(56))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v249 != 0 {
		goto L61
	} else {
		goto L62
	}
L57:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L3
	} else {
		goto L59
	}
L58:
	;
	goto L56
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	goto L66
L61:
	;
	v258 = F__ZN10SEL_IMERGEC2EPS_jP15RANGE_OPT_PARAM(m, v249, v244, int32(0), l3)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L3
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
	goto L49
L64:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 40, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 44, 4)))
	if v260 != v261 {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v270 = F_alloc_root(m, v237, int32(8))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v270 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L3
	} else {
		goto L70
	}
L69:
	;
	goto L67
L70:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L71:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 4)))
	if v296 != 0 {
		v244 = v296
		v245 = v295
		goto L53
	} else {
		goto L75
	}
L72:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = int32(0)
	goto L71
L73:
	;
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4))) = v258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = int32(18584248)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = v270
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v289
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v291 + int32(1)
	goto L71
L75:
	;
	goto L54
}
func F__ZN8Sql_pathC2Ev(m *base.Module, l0 int32) int32 {
	base.MemoryFill(m, l0, int32(0), int32(132))
	return l0
}
func F__ZN8TR_table21warn_schema_incorrectEPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v22 int32
	_ = v22
	var v35 int32
	_ = v35
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 420, 4)))
	if v14 == int32(120304) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v10
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v11
		F__Z15sql_print_errorPKcz(m, int32(8837353), v8)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			m.G0 = v8 + int32(48)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(32))), 0, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = int32(120304)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v10
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v11
		F__Z15sql_print_errorPKcz(m, int32(8855308), v8+int32(16))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return
		} else {
			m.G0 = v8 + int32(48)
			return
		}
	}
}
func F__ZN8TR_table5checkEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v133 int32
	_ = v133
	var v148 int32
	_ = v148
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
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v185 int32
	_ = v185
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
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
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v434 int64
	_ = v434
	var v437 int64
	_ = v437
	var v440 int32
	_ = v440
	var v441, v441__h uint64
	_, _ = v441, v441__h
	var v446, v446__h uint64
	_, _ = v446, v446__h
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	v6 = m.G0
	v8 = v6 - int32(432)
	m.G0 = v8
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v8 + int32(432)
	return v474
L2:
	;
	v474 = int32(1)
	goto L1
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v10
	F__Z17sql_print_warningPKcz(m, int32(8860371), v8)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
	if v23 != int32(12) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	goto L2
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 420, 4)))
	if v28 == int32(120304) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 588, 4)))
	if v54 != int32(5) {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 264, 4))) = int32(8888661)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 260, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 256, 4))) = v27
	F__Z15sql_print_errorPKcz(m, int32(8837353), v8+int32(256))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L6
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(288))), 0, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 284, 4))) = int32(120304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 280, 4))) = int32(8888661)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 276, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 272, 4))) = v27
	F__Z15sql_print_errorPKcz(m, int32(8855308), v8+int32(272))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L6
	} else {
		goto L15
	}
L14:
	;
	goto L2
L15:
	;
	goto L2
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 240, 4))) = int32(5)
	v65 = F_snprintf(m, v8+int32(304), int32(128), int32(8881751), v8+int32(240))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L6
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 116, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 240, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v100)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L6
	} else {
		goto L25
	}
L19:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 420, 4)))
	if v71 == int32(120304) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 196, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 200, 4))) = v8 + int32(304)
	F__Z15sql_print_errorPKcz(m, int32(8837353), v8+int32(192))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L6
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(224))), 0, 4))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 220, 4))) = int32(120304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 212, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 208, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4))) = v8 + int32(304)
	F__Z15sql_print_errorPKcz(m, int32(8855308), v8+int32(208))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L6
	} else {
		goto L24
	}
L23:
	;
	goto L2
L24:
	;
	goto L2
L25:
	;
	if v103 != int32(8) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 176, 4))) = int32(0)
	v115 = F_snprintf(m, v8+int32(304), int32(128), int32(8888528), v8+int32(176))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L6
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 116, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 240, 4)))
	v154 = m.T0[v153].(func(*base.Module, int32) int32)(m, v151)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L6
	} else {
		goto L35
	}
L29:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 420, 4)))
	if v121 == int32(120304) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 4))) = v8 + int32(304)
	F__Z15sql_print_errorPKcz(m, int32(8837353), v8+int32(128))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L6
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(160))), 0, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(120304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 144, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v8 + int32(304)
	F__Z15sql_print_errorPKcz(m, int32(8855308), v8+int32(144))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L6
	} else {
		goto L34
	}
L33:
	;
	goto L2
L34:
	;
	goto L2
L35:
	;
	if v154 != int32(8) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v158 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = v158
	v167 = F_snprintf(m, v8+int32(304), int32(128), int32(8888528), v8+int32(112))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L6
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 116, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 8, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 240, 4)))
	v206 = m.T0[v205].(func(*base.Module, int32) int32)(m, v203)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L6
	} else {
		goto L45
	}
L39:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 420, 4)))
	if v173 == int32(120304) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4))) = v8 + int32(304)
	F__Z15sql_print_errorPKcz(m, int32(8837353), v8-int32(-64))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L6
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(96))), 0, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4))) = int32(120304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4))) = v8 + int32(304)
	F__Z15sql_print_errorPKcz(m, int32(8855308), v8+int32(80))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L6
	} else {
		goto L44
	}
L43:
	;
	v474 = v158
	goto L1
L44:
	;
	v474 = v158
	goto L1
L45:
	;
	if v206 != int32(7) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = int32(2)
	v218 = F_snprintf(m, v8+int32(304), int32(128), int32(8891077), v8+int32(48))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L6
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 116, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 240, 4)))
	v229 = m.T0[v228].(func(*base.Module, int32) int32)(m, v226)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L6
	} else {
		goto L51
	}
L49:
	;
	F__ZN8TR_table21warn_schema_incorrectEPKc(m, l0, v8+int32(304))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L6
	} else {
		goto L50
	}
L50:
	;
	goto L2
L51:
	;
	if v229 != int32(7) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = int32(3)
	v241 = F_snprintf(m, v8+int32(304), int32(128), int32(8891077), v8+int32(32))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L6
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 116, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 16, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 240, 4)))
	v252 = m.T0[v251].(func(*base.Module, int32) int32)(m, v249)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L6
	} else {
		goto L58
	}
L55:
	;
	F__ZN8TR_table21warn_schema_incorrectEPKc(m, l0, v8+int32(304))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L6
	} else {
		goto L56
	}
L56:
	;
	goto L2
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(4)
	v463 = F_snprintf(m, v8+int32(304), int32(128), int32(8892054), v8+int32(16))
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L6
	} else {
		goto L111
	}
L58:
	;
	if v252 != int32(254) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 116, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 16, 4)))
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 97, 1))))
	if v259&int32(1) == int32(0) {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 148, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	if v265 != int32(4) {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8788802, 0, 1))))
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	if v274 == int32(0) {
		v297 = v273
		v298 = v274
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v298-v297 != 0 {
		goto L57
	} else {
		goto L70
	}
L63:
	;
	goto L62
L64:
	;
	if v273 != v274 {
		v297 = v273
		v298 = v274
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v282 = v269 + int32(1)
	v283 = int32(8788803)
	goto L66
L66:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 1))))
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	if v287 == int32(0) {
		v297 = v286
		v298 = v287
		goto L63
	} else {
		goto L68
	}
L67:
	;
	v297 = v286
	v298 = v287
	goto L63
L68:
	;
	v290 = int32(1)
	if v286 == v287 {
		v282 = v282 + v290
		v283 = v283 + v290
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 4)))
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8788836, 0, 1))))
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	if v305 == int32(0) {
		v328 = v304
		v329 = v305
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v329-v328 != 0 {
		goto L57
	} else {
		goto L79
	}
L72:
	;
	goto L71
L73:
	;
	if v304 != v305 {
		v328 = v304
		v329 = v305
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v313 = v300 + int32(1)
	v314 = int32(8788837)
	goto L75
L75:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))))
	if v318 == int32(0) {
		v328 = v317
		v329 = v318
		goto L72
	} else {
		goto L77
	}
L76:
	;
	v328 = v317
	v329 = v318
	goto L72
L77:
	;
	v321 = int32(1)
	if v317 == v318 {
		v313 = v313 + v321
		v314 = v314 + v321
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 8, 4)))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8794699, 0, 1))))
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))))
	if v336 == int32(0) {
		v359 = v335
		v360 = v336
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v360-v359 != 0 {
		goto L57
	} else {
		goto L88
	}
L81:
	;
	goto L80
L82:
	;
	if v335 != v336 {
		v359 = v335
		v360 = v336
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v344 = v331 + int32(1)
	v345 = int32(8794700)
	goto L84
L84:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	if v349 == int32(0) {
		v359 = v348
		v360 = v349
		goto L81
	} else {
		goto L86
	}
L85:
	;
	v359 = v348
	v360 = v349
	goto L81
L86:
	;
	v352 = int32(1)
	if v348 == v349 {
		v344 = v344 + v352
		v345 = v345 + v352
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 12, 4)))
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8779974, 0, 1))))
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
	if v367 == int32(0) {
		v390 = v366
		v391 = v367
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v391-v390 != 0 {
		goto L57
	} else {
		goto L97
	}
L90:
	;
	goto L89
L91:
	;
	if v366 != v367 {
		v390 = v366
		v391 = v367
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v375 = v362 + int32(1)
	v376 = int32(8779975)
	goto L93
L93:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 1))))
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))))
	if v380 == int32(0) {
		v390 = v379
		v391 = v380
		goto L90
	} else {
		goto L95
	}
L94:
	;
	v390 = v379
	v391 = v380
	goto L90
L95:
	;
	v383 = int32(1)
	if v379 == v380 {
		v375 = v375 + v383
		v376 = v376 + v383
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 112, 4)))
	if v393 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v434 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8883616, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 342, 8))) = v434
	v437 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8883610, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 336, 8))) = v437
	v440 = int32(0)
	v441, v441__h = base.Simd_p_v128_load(m, int32(8883594), v440)
	base.Simd_p_v128_store(m, v8, int32(320), v441, v441__h)
	v446, v446__h = base.Simd_p_v128_load(m, int32(8883578), v440)
	v447 = int32(304)
	base.Simd_p_v128_store(m, v8, v447, v446, v446__h)
	F__ZN8TR_table21warn_schema_incorrectEPKc(m, l0, v8+v447)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L6
	} else {
		goto L110
	}
L99:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 72, 4)))
	if v396 == int32(0) {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 24, 4)))
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8667011, 0, 1))))
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))))
	if v405 == int32(0) {
		v428 = v404
		v429 = v405
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v429-v428 != 0 {
		goto L98
	} else {
		goto L109
	}
L102:
	;
	goto L101
L103:
	;
	if v404 != v405 {
		v428 = v404
		v429 = v405
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v413 = v400 + int32(1)
	v414 = int32(8667012)
	goto L105
L105:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 1))))
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 1))))
	if v418 == int32(0) {
		v428 = v417
		v429 = v418
		goto L102
	} else {
		goto L107
	}
L106:
	;
	v428 = v417
	v429 = v418
	goto L102
L107:
	;
	v421 = int32(1)
	if v417 == v418 {
		v413 = v413 + v421
		v414 = v414 + v421
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v474 = int32(0)
	goto L1
L110:
	;
	goto L2
L111:
	;
	F__ZN8TR_table21warn_schema_incorrectEPKc(m, l0, v8+int32(304))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L6
	} else {
		goto L112
	}
L112:
	;
	goto L2
}
func F__ZN8TR_table5queryEy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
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
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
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
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v154 int64
	_ = v154
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v179 int64
	_ = v179
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v228, v228__h uint64
	_, _ = v228, v228__h
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int64
	_ = v260
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v356 int32
	_ = v356
	var v357 int64
	_ = v357
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v424 int32
	_ = v424
	v3 = int32(0)
	v17, v17__h = 0x0, 0x0
	v18 = m.G0
	v20 = v18 - int32(128)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v22 != 0 {
		v60 = v3
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v20 + int32(128)
	return v424
L2:
	;
	v62 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v62
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 132, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 48, 4))) = l0
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 52, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v20 + int32(16)
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 76, 1))))
	goto L19
L3:
	;
	v24 = F__Znwm(m, int32(48))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4))) = int32(0)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 212, 4)))
	v33 = F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup(m, v31, l0, v24)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 212, 4))) = v32
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4)))
	if v38 == int32(1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v42 = int32(0)
	v46 = F__ZN8TR_table5checkEb(m, l0, base.B2i32(v33 == v42))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if v33 != 0 {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	if v46 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v48 = v42
	goto L13
L12:
	;
	v48 = int32(2)
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4))) = v48
	if v46 == int32(0) {
		v60 = v31
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v424 = v3
	goto L1
L15:
	;
	v55 = int32(2)
	goto L17
L16:
	;
	v55 = int32(0)
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4))) = v55
	if v33 == int32(0) {
		v424 = v3
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v60 = v31
	goto L2
L19:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 20, 4)))
	v87 = F_alloc_root(m, v85, int32(176))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L25
L21:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L4
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v67
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 76, 1))) = uint8(v83)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 52, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 48, 4))) = v72
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = v68
	goto L83
L25:
	;
	if v87 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v381 = v266
	v387 = v333
	goto L24
L27:
	;
	v356 = int32(m.ExcTag)
	v357 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v67
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 76, 1))) = uint8(v83)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 52, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 48, 4))) = v72
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = v68
	goto L74
L28:
	;
	v95 = int32(0)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 116, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v102 = F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m, v87, v96, v71+int32(44), v101)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		v343 = v95
		goto L27
	} else {
		goto L31
	}
L29:
	;
	v104 = v60
	goto L30
L30:
	;
	goto L32
L31:
	;
	v104 = v95
	goto L30
L32:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
	v108 = F_alloc_root(m, v106, int32(96))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v108 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		v343 = v104
		goto L27
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v118 = F__ZN4ItemC2EP3THD(m, v108, v117)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 88, 8))) = l1
	v124 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 10, 1))) = uint8(v124)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(16264724)
	v133 = int32(0)
	goto L39
L38:
	;
	v133 = v104
	goto L39
L39:
	;
	goto L40
L40:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 20, 4)))
	v137 = F_alloc_root(m, v135, int32(448))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v137 != 0 {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		v343 = v133
		goto L27
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v145 = int32(0)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v147 = F__ZN4ItemC2EP3THD(m, v137, v146)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 80, 4))) = v145
	v152 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 112, 1))) = uint8(v152)
	v154 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 104, 8))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 92, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 88, 4))) = v87
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 120, 8))) = v154
	v161 = v147 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4))) = v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(16360184)
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 68, 2))))
	v167 = v165 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 68, 2))) = uint16(v167)
	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 70, 2))))
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(16361128)
	v177 = v170 | v169
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 70, 2))) = uint16(v177)
	v179 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 200, 8))) = v179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 192, 4))) = v147 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 184, 8))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 168, 4))) = v145
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 164, 1))) = uint8(v152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 148, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 144, 4))) = int32(18767492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 140, 4))) = v147 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 136, 4))) = v161
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 208, 2))) = uint16(v145)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 300, 8))) = v179
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 309, 1))) = uint8(v145)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 292, 4))) = v147 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 196, 4))) = v145
	v211 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	v213 = v211 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v213)>>(uint(int64(32))%64))) != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v137
	v249 = int32(0)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v254 = F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E(m, v250, l0, v20+int32(12), v249)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		v343 = v249
		goto L27
	} else {
		goto L51
	}
L48:
	;
	v218 = int32(-1)
	goto L50
L49:
	;
	v218 = base.I32_wrap_i64(v213)
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = v218
	v220 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 308, 1))) = uint8(v220)
	v222 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 392, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 296, 4))) = v220
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 412, 2))) = uint16(v220)
	v228, v228__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v147, int32(396), v228, v228__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 416, 4))) = v222
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 436, 2))) = uint16(v220)
	base.Simd_p_v128_store(m, v147, int32(420), v17, v17__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 440, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 128, 4))) = int32(16228340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(16227428)
	goto L47
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v254
	if v254 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v257 = int32(0)
	v381 = v257
	v387 = v257
	goto L24
L53:
	;
	goto L54
L54:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v260 = int64(0)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v266 = F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi(m, v259, v260, v260, v262, int32(0), v20+int32(28))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		v343 = v249
		goto L27
	} else {
		goto L56
	}
L55:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v281 = int32(0)
	v282 = int32(1)
	v285 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v20+int32(32), v279, v280, v266, v281, v282, v282, v281)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		v343 = v266
		goto L27
	} else {
		goto L62
	}
L56:
	;
	if v266 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	if v268 == int32(0) {
		goto L55
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v271 = int32(0)
	F_my_error(m, int32(1041), v271, v271)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		v343 = v266
		goto L27
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	v381 = v266
	v387 = v271
	goto L24
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v285
	goto L63
L63:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4)))
	v308 = m.T0[v307].(func(*base.Module, int32) int32)(m, v20+int32(32))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		v343 = v266
		goto L27
	} else {
		goto L65
	}
L64:
	;
	v333 = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = l1
	F_my_error(m, int32(4129), v333, v20)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		v343 = v266
		goto L27
	} else {
		goto L73
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v308
	if v308 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 10404, 4)))
	if v312 != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16248, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 556, 4)))
	if v314 == int32(5) {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	v317 = int32(1)
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 4)))
	if v318 == int32(0) {
		v381 = v266
		v387 = v317
		goto L24
	} else {
		goto L70
	}
L70:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 172, 4)))
	v323 = m.T0[v322].(func(*base.Module, int32) int32)(m, v318)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		v343 = v266
		goto L27
	} else {
		goto L71
	}
L71:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16248, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 556, 4)))
	if v323&base.B2i32(v326 != int32(5)) == int32(0) {
		goto L63
	} else {
		goto L72
	}
L72:
	;
	v381 = v266
	v387 = v317
	goto L24
L73:
	;
	goto L26
L74:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v20+int32(32))
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v343 != 0 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L4
	} else {
		goto L78
	}
L77:
	;
	goto L75
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L79:
	;
	F__ZN10SQL_SELECTD2Ev(m, v343)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L4
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	{
		m.ExcTag = uint32(v356)
		m.ExcVals[0] = uint64(v357)
		m.ExcPending = 1
	}
	goto L4
L82:
	;
	goto L81
L83:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v20+int32(32))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	if v381 == int32(0) {
		v424 = v387
		goto L1
	} else {
		goto L88
	}
L85:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L4
	} else {
		goto L87
	}
L86:
	;
	goto L84
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	F__ZN10SQL_SELECTD2Ev(m, v381)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L4
	} else {
		goto L89
	}
L89:
	;
	v424 = v387
	goto L1
}
func F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	v6 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	switch v7 - int32(1) {
	case 0:
		v83 = F__ZN8Temporal38datetime_add_nanoseconds_or_invalidateEP3THDPim(m, l0, l1, l2, l4)
		mBase = m.M
		v86 = m.ExcPending
		if v86 != 0 {
			return int32(0)
		} else {
			if v83 != 0 {
				return int32(1)
			} else {
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548192, 0, 4)))
				v92 = base.I32_rem_s(v89, v91)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v89 - v92
				v97 = v6
				return v97
			}
		}
	case 1:
		if base.Ui32(l4) < base.Ui32(int32(500)) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v16 = base.I32_div_u_s(l4+int32(500), int32(1000))
			v17 = v12 + v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v17
			if base.Ui32(v17) < base.Ui32(int32(1000000)) {
			} else {
				v22 = base.I32_rem_u_s(v17, int32(1000000))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v22
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if base.Ui32(v24) <= base.Ui32(int32(58)) {
					v30 = v24 + int32(1)
				} else {
					v30 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v30
				if base.Ui32(v24) < base.Ui32(int32(59)) {
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if base.Ui32(v34) <= base.Ui32(int32(58)) {
						v40 = v34 + int32(1)
					} else {
						v40 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v40
					if base.Ui32(v34) < base.Ui32(int32(59)) {
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v46 = v44 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v46
						if l3&int32(24) != 0 {
							v52 = int32(87649415)
						} else {
							v52 = int32(838)
						}
						if base.Ui32(v46) <= base.Ui32(v52) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(999999)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(253403070523)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v52
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v59 | int32(2)
						}
					}
				}
			}
		}
		v65 = int32(0)
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548192, 0, 4)))
		v69 = base.I32_rem_s(v66, v68)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v66 - v69
		if v69 != v66 {
			v97 = v65
			return v97
		} else {
			v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
			if v73 == int32(0) {
				v97 = v65
				return v97
			} else {
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v76 != 0 {
					v97 = v65
					return v97
				} else {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v77 != 0 {
						v97 = v65
						return v97
					} else {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if v78 != 0 {
							v97 = v65
							return v97
						} else {
							v79 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v79)
							return v79
						}
					}
				}
			}
		}
	default:
		v97 = v6
		return v97
	}
}
func F__ZN8feedback3UrlD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16880984)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F_my_free(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return l0
	}
}
func F__ZN8feedback8Url_http4sendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v142 int32
	_ = v142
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
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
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
	var v296 int32
	_ = v296
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v434 int32
	_ = v434
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v472 int32
	_ = v472
	v11 = m.G0
	v13 = v11 - int32(1232)
	m.G0 = v13
	v15, v15__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(184), v15, v15__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 176, 8))) = int64(25769803777)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v13 + int32(1232)
	return v472
L2:
	;
	v146 = v142
	v147 = int32(0)
	goto L36
L3:
	;
	v107 = v43
	goto L27
L4:
	;
	v25 = int32(36)
	goto L6
L5:
	;
	v25 = int32(12)
	goto L6
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v25)), 0, 4)))
	if v24 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v30 = int32(44)
	goto L9
L8:
	;
	v30 = int32(20)
	goto L9
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v30)), 0, 4)))
	v37 = F_getaddrinfo(m, v27, v32, v13+int32(168), v13+int32(204))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v37 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 204, 4)))
	if v43 != 0 {
		goto L3
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v46 = int32(16071776)
	v48 = v37 + int32(1)
	if v48 == int32(0) {
		v73 = v46
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v142 = int32(0)
	goto L2
L16:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v87 != 0 {
		goto L23
	} else {
		goto L24
	}
L17:
	;
	v52 = v46
	v55 = v48
	goto L18
L18:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v61 == int32(0) {
		v73 = v52
		goto L16
	} else {
		goto L20
	}
L19:
	;
	v73 = v69
	goto L16
L20:
	;
	v64 = int32(1)
	v66 = F_strlen(m, v52+v64)
	mBase = m.M
	v69 = v66 + v52 + int32(2)
	v71 = v55 + v64
	if v71 != 0 {
		v52 = v69
		v55 = v71
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4))) = v45
	F__Z15sql_print_errorPKcz(m, int32(8517297), v13+int32(144))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L10
	} else {
		goto L26
	}
L23:
	;
	v92 = v87
	goto L25
L24:
	;
	v89 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v89
	v92 = v89
	goto L25
L25:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
	v94 = F___lctrans_impl(m, v73+base.B2i32(v82 == int32(0)), v93)
	mBase = m.M
	goto L22
L26:
	;
	v472 = int32(1)
	goto L1
L27:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	v116 = F_socket(m, v113, v114, v115)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v116
	if v116 != int32(-1) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 204, 4)))
	v142 = v131
	goto L2
L29:
	;
	goto L28
L30:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 20, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 16, 4)))
	v122 = F_connect(m, v116, v120, v121)
	mBase = m.M
	if v122 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 28, 4)))
	if v129 != 0 {
		v107 = v129
		goto L27
	} else {
		goto L34
	}
L33:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v126 = F___wrap_close(m, v125)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(-1)
	goto L32
L34:
	;
	goto L29
L35:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v168 == int32(-1) {
		goto L42
	} else {
		goto L43
	}
L36:
	;
	v151 = v147 + int32(1)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 28, 4)))
	if v152 != 0 {
		v146 = v152
		v147 = v151
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v153 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 68, 2))))
	v156 = v146 + v153*int32(-80)
	v158 = v156 - int32(-64)
	F___lock(m, v158)
	mBase = m.M
	v160 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 70, 2))))
	v161 = v160 - v151
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 70, 2))) = uint16(v161)
	if v151&int32(65535) == v160 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L37
L39:
	;
	F___wrap_free(m, v156)
	mBase = m.M
	goto L35
L40:
	;
	goto L41
L41:
	;
	F___unlock(m, v158)
	mBase = m.M
	goto L35
L42:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v171
	F__Z15sql_print_errorPKcz(m, int32(8905491), v13)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L10
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v177 = int32(1)
	v180 = F_vio_new(m, v168, v177, int32(0))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L10
	} else {
		goto L46
	}
L45:
	;
	v472 = int32(1)
	goto L1
L46:
	;
	if v180 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v184
	F__Z15sql_print_errorPKcz(m, int32(8905539), v13+int32(16))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L10
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v195 != int32(1) {
		v278 = int32(0)
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v192 = F___wrap_close(m, v191)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(-1)
	v472 = v177
	goto L1
L51:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4))) = v280
	if v279 != 0 {
		goto L83
	} else {
		goto L84
	}
L52:
	;
	v198 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4))) = v198
	v211 = F_new_VioSSLConnectorFd(m, v198, v198, v198, v198, v198, v13+int32(164), v198, v198)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L10
	} else {
		goto L53
	}
L53:
	;
	if v211 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748072, 0, 4)))
	v217 = F_sslconnect(m, v211, v180, v214, v13+int32(160))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L10
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4)))
	if v221 != 0 {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	if v217 == int32(0) {
		v278 = v211
		goto L51
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v257
	F__Z15sql_print_errorPKcz(m, int32(8518625), v13+int32(32))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L10
	} else {
		goto L76
	}
L60:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221<<(uint(int32(2))%32))), 16018352, 4)))
	goto L63
L61:
	;
	goto L62
L62:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
	v227 = v13 + int32(208)
	v230 = m.G0
	v232 = v230 - int32(80)
	m.G0 = v232
	goto L66
L63:
	;
	v256 = v224
	goto L59
L64:
	;
	v252 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1231, 1))) = uint8(v252)
	v256 = v13 + int32(208)
	goto L59
L65:
	;
	m.G0 = v232 + int32(80)
	goto L64
L66:
	;
	if v227 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v237 = v227
	goto L71
L70:
	;
	v237 = int32(18995712)
	goto L71
L71:
	;
	F_SetErrorString(m, v225, v237)
	mBase = m.M
	goto L65
L76:
	;
	if v211 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	F_wolfSSL_CTX_free(m, v265)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L10
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v271 = F___wrap_close(m, v270)
	mBase = m.M
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 160, 4)))
	m.T0[v272].(func(*base.Module, int32))(m, v180)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L10
	} else {
		goto L82
	}
L80:
	;
	F_my_free(m, v211)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L10
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(-1)
	v472 = int32(1)
	goto L1
L83:
	;
	v289 = int32(8824544)
	goto L85
L84:
	;
	v289 = int32(8925258)
	goto L85
L85:
	;
	v292 = F_my_snprintf(m, v13+int32(208), int32(1024), v289, v13+int32(128))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L10
	} else {
		goto L86
	}
L86:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(112))), 0, 4))) = int32(8610055)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4))) = l2 + int32(187)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4))) = v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v294
	v315 = F_my_snprintf(m, v292+(v13+int32(208)), int32(1024)-v292, int32(8950926), v13+int32(96))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L10
	} else {
		goto L87
	}
L87:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748072, 0, 4)))
	F_vio_timeout(m, v180, int32(0), v319)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L10
	} else {
		goto L88
	}
L88:
	;
	v322 = int32(1)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748072, 0, 4)))
	F_vio_timeout(m, v180, v322, v325)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L10
	} else {
		goto L89
	}
L89:
	;
	v330 = v292 + v315
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 172, 4)))
	v332 = m.T0[v331].(func(*base.Module, int32, int32, int32) int32)(m, v180, v13+int32(208), v330)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L10
	} else {
		goto L93
	}
L90:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 160, 4)))
	m.T0[v455].(func(*base.Module, int32))(m, v180)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L10
	} else {
		goto L121
	}
L91:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v374
	F__Z21sql_print_informationPKcz(m, int32(8446231), v13-int32(-64))
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L10
	} else {
		goto L106
	}
L92:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v367
	F__Z15sql_print_errorPKcz(m, int32(8904117), v13+int32(80))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L10
	} else {
		goto L105
	}
L93:
	;
	if v332 != v330 {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 172, 4)))
	v338 = m.T0[v337].(func(*base.Module, int32, int32, int32) int32)(m, v180, int32(8610053), int32(40))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L10
	} else {
		goto L95
	}
L95:
	;
	if v338 != int32(40) {
		goto L92
	} else {
		goto L96
	}
L96:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 172, 4)))
	v345 = m.T0[v344].(func(*base.Module, int32, int32, int32) int32)(m, v180, int32(8951078), int32(103))
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L10
	} else {
		goto L97
	}
L97:
	;
	if v345 != int32(103) {
		goto L92
	} else {
		goto L98
	}
L98:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 172, 4)))
	v350 = m.T0[v349].(func(*base.Module, int32, int32, int32) int32)(m, v180, l1, l2)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L10
	} else {
		goto L99
	}
L99:
	;
	if v350 != l2 {
		goto L92
	} else {
		goto L100
	}
L100:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 172, 4)))
	v356 = m.T0[v355].(func(*base.Module, int32, int32, int32) int32)(m, v180, int32(8610053), int32(40))
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L10
	} else {
		goto L101
	}
L101:
	;
	if v356 != int32(40) {
		goto L92
	} else {
		goto L102
	}
L102:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 172, 4)))
	v363 = m.T0[v362].(func(*base.Module, int32, int32, int32) int32)(m, v180, int32(8950921), int32(4))
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L10
	} else {
		goto L103
	}
L103:
	;
	if v363 == int32(4) {
		goto L91
	} else {
		goto L104
	}
L104:
	;
	goto L92
L105:
	;
	v449 = v322
	goto L90
L106:
	;
	v383 = int32(0)
	goto L109
L107:
	;
	F__Z15sql_print_errorPKcz(m, int32(8414029), int32(0))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L10
	} else {
		goto L120
	}
L108:
	;
	v409 = int32(0)
	v411 = v13 + int32(208)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411+v383)), 0, 1))) = uint8(v409)
	v418 = F_strstr(m, v411, int32(8801035))
	mBase = m.M
	if v418 == v409 {
		goto L115
	} else {
		goto L116
	}
L109:
	;
	if v383 == int32(1023) {
		goto L108
	} else {
		goto L111
	}
L110:
	;
	if v383 == int32(0) {
		goto L107
	} else {
		goto L114
	}
L111:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 168, 4)))
	v400 = m.T0[v399].(func(*base.Module, int32, int32, int32) int32)(m, v180, v13+int32(208)+v383, int32(1023)-v383)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L10
	} else {
		goto L112
	}
L112:
	;
	if int32(0) < v400 {
		v383 = v400 + v383
		goto L109
	} else {
		goto L113
	}
L113:
	;
	goto L110
L114:
	;
	goto L108
L115:
	;
	F__Z17sql_print_warningPKcz(m, int32(8413983), int32(0))
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L10
	} else {
		goto L119
	}
L116:
	;
	v422 = v418 + int32(4)
	v424 = F_strstr(m, v422, int32(8801040))
	mBase = m.M
	if v424 == int32(0) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v427 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 1))) = uint8(v427)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v422
	F__Z21sql_print_informationPKcz(m, int32(8907560), v13+int32(48))
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L10
	} else {
		goto L118
	}
L118:
	;
	v449 = v409
	goto L90
L119:
	;
	v449 = v409
	goto L90
L120:
	;
	v449 = v322
	goto L90
L121:
	;
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v458 == int32(1) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	F_wolfSSL_CTX_free(m, v461)
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L10
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(-1)
	v472 = v449
	goto L1
L125:
	;
	F_my_free(m, v278)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L10
	} else {
		goto L126
	}
L126:
	;
	goto L124
}
func F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(4))), 0, 4)))
	v10 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(132), 4)))))
	if v8 == v10 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v12 + int32(1)
		return
	} else {
		v16 = int32(0)
		v19 = base.AtomicRmwCmpxchg32(m, l0, v16, v16, int32(3))
		if v19 != 0 {
			F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, l0)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				v24 = base.AtomicRmwOr32(m, l0, int32(124), int32(-2147483648))
				if v24 != 0 {
					F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, l0, v24)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1)
						if l1 != 0 {
							v30 = int32(-1)
						} else {
							v30 = v8
						}
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(132), 4))), uint32(v30))
						return
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1)
					if l1 != 0 {
						v30 = int32(-1)
					} else {
						v30 = v8
					}
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(132), 4))), uint32(v30))
					return
				}
			}
		} else {
			v24 = base.AtomicRmwOr32(m, l0, int32(124), int32(-2147483648))
			if v24 != 0 {
				F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, l0, v24)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1)
					if l1 != 0 {
						v30 = int32(-1)
					} else {
						v30 = v8
					}
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(132), 4))), uint32(v30))
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(1)
				if l1 != 0 {
					v30 = int32(-1)
				} else {
					v30 = v8
				}
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(132), 4))), uint32(v30))
				return
			}
		}
	}
}
