package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_Atomic_Int_AddFetch(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	v4 = base.AtomicRmwAdd32(m, l0, int32(0), l1)
	return v4 + l1
}
func F_wolfSSL_Atomic_Int_CompareExchange(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v4 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = base.AtomicRmwCmpxchg32(m, l0, v4, v5, l2)
	v8 = base.B2i32(v5 == v7)
	if v8 == v4 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v7
	} else {
	}
	return v8
}
func F_wolfSSL_Atomic_Int_FetchAdd(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	v4 = base.AtomicRmwAdd32(m, l0, int32(0), l1)
	return v4
}
func F_wolfSSL_BUF_MEM_resize(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	v3 = int32(0)
	if l0 == v3 {
		v51 = v3
		return v51
	} else {
		if l1 <= int32(0) {
			v51 = v3
			return v51
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if l1 == v10 {
				v51 = l1
				return v51
			} else {
				if base.Ui32(v10) < base.Ui32(l1) {
					v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if base.Ui32(v13) < base.Ui32(l1) {
						v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v16 = int32(3)
						v19 = base.I32_div_u_s(l1+v16, v16)
						v21 = v19 << (uint(int32(2)) % 32)
						v22 = F_wolfSSL_Realloc(m, v15, v21)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return int32(0)
						} else {
							if v22 == int32(0) {
								v51 = v3
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v21
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
								v51 = l1
							}
							return v51
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
						v51 = l1
						return v51
					}
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v34 = int32(3)
					v37 = base.I32_div_u_s(l1+v34, v34)
					v39 = v37 << (uint(int32(2)) % 32)
					v40 = F_wolfSSL_Realloc(m, v33, v39)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						if v40 == int32(0) {
							v51 = v3
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v39
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v40
							v51 = l1
						}
						return v51
					}
				}
			}
		}
	}
}
func F_wolfSSL_CONF_cmd_value_type(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = F_wolfssl_conf_find_cmd(m, v3, l1)
	mBase = m.M
	if v4 == int32(0) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
		return v9
	}
}
func F_wolfSSL_CondWait(m *base.Module, l0 int32) int32 {
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = int32(0)
		v11 = F___pthread_cond_timedwait(m, l0+int32(24), l0, v7)
		if v11 != 0 {
			v12 = int32(-125)
		} else {
			v12 = v7
		}
		return v12
	}
}
func F_wolfSSL_ECDH_compute_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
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
	var v202 int32
	_ = v202
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l0 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
		v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		m.G0 = v9 + int32(16)
		return v202
	} else {
		if l2 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
			v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			m.G0 = v9 + int32(16)
			return v202
		} else {
			if l3 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				m.G0 = v9 + int32(16)
				return v202
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				if v17 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
					v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					m.G0 = v9 + int32(16)
					return v202
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
					if v20 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
						v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						m.G0 = v9 + int32(16)
						return v202
					} else {
						v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))))
						if v23&int32(1) == int32(0) {
							v28 = int32(0)
							v34 = int32(-1)
							if l3 == v28 {
								v138 = v34
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
								if v37 == int32(0) {
									v138 = v34
								} else {
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									if v40 == int32(0) {
										v138 = v34
									} else {
										v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
										if v43 < int32(0) {
											v127 = v34
											v128 = v28
										} else {
											v46 = F_wc_ecc_is_valid_idx(m, v43)
											mBase = m.M
											if v46 == int32(0) {
												v127 = v34
												v128 = v28
											} else {
												v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = v50
												v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))) = v52*int32(52) + int32(18537440)
												v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
												if v58 != 0 {
													v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
													if v59 == int32(0) {
														v127 = v34
														v128 = v28
													} else {
														v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
														if v62 != 0 {
															v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
															if v63 == int32(0) {
																v88 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																v127 = v34
																v128 = v28
															} else {
																v66 = F_sp_copy(m, v63, v59)
																mBase = m.M
																if v66 != 0 {
																	v88 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																	v127 = v34
																	v128 = v28
																} else {
																	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
																	if v68 != 0 {
																		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
																		if v69 == int32(0) {
																			v88 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																			v127 = v34
																			v128 = v28
																		} else {
																			v74 = F_sp_copy(m, v69, v59+int32(2060))
																			mBase = m.M
																			if v74 != 0 {
																				v88 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																				v127 = v34
																				v128 = v28
																			} else {
																				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
																				if v76 == int32(0) {
																					v91 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v91)
																					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
																					v97 = F_wc_ecc_copy_point(m, v94, v37+int32(24))
																					mBase = m.M
																					if v97 != 0 {
																						v127 = v34
																						v128 = v28
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(1)
																						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																						if v102 == int32(0) {
																							v122 = int32(1)
																							v127 = v122
																							v128 = v122
																						} else {
																							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																							if v105 == int32(0) {
																								v127 = v34
																								v128 = v28
																							} else {
																								v109 = v37 + int32(6208)
																								v110 = F_sp_copy(m, v105, v109)
																								mBase = m.M
																								if v110 != 0 {
																									v127 = v34
																									v128 = v28
																								} else {
																									v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																									if v111 == int32(0) {
																										v122 = int32(1)
																										v127 = v122
																										v128 = v122
																									} else {
																										if v58 != 0 {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
																											v122 = int32(1)
																											v127 = v122
																											v128 = v122
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(3)
																											v118 = int32(1)
																											v127 = v118
																											v128 = v118
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
																					if v79 == int32(0) {
																						v88 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																						v127 = v34
																						v128 = v28
																					} else {
																						v84 = F_sp_copy(m, v79, v59+int32(4120))
																						mBase = m.M
																						if v84 == int32(0) {
																							v91 = int32(1)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v91)
																							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
																							v97 = F_wc_ecc_copy_point(m, v94, v37+int32(24))
																							mBase = m.M
																							if v97 != 0 {
																								v127 = v34
																								v128 = v28
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(1)
																								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																								if v102 == int32(0) {
																									v122 = int32(1)
																									v127 = v122
																									v128 = v122
																								} else {
																									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																									if v105 == int32(0) {
																										v127 = v34
																										v128 = v28
																									} else {
																										v109 = v37 + int32(6208)
																										v110 = F_sp_copy(m, v105, v109)
																										mBase = m.M
																										if v110 != 0 {
																											v127 = v34
																											v128 = v28
																										} else {
																											v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																											if v111 == int32(0) {
																												v122 = int32(1)
																												v127 = v122
																												v128 = v122
																											} else {
																												if v58 != 0 {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
																													v122 = int32(1)
																													v127 = v122
																													v128 = v122
																												} else {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(3)
																													v118 = int32(1)
																													v127 = v118
																													v128 = v118
																												}
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v88 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																							v127 = v34
																							v128 = v28
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
																		if v76 == int32(0) {
																			v91 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v91)
																			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
																			v97 = F_wc_ecc_copy_point(m, v94, v37+int32(24))
																			mBase = m.M
																			if v97 != 0 {
																				v127 = v34
																				v128 = v28
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(1)
																				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																				if v102 == int32(0) {
																					v122 = int32(1)
																					v127 = v122
																					v128 = v122
																				} else {
																					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																					if v105 == int32(0) {
																						v127 = v34
																						v128 = v28
																					} else {
																						v109 = v37 + int32(6208)
																						v110 = F_sp_copy(m, v105, v109)
																						mBase = m.M
																						if v110 != 0 {
																							v127 = v34
																							v128 = v28
																						} else {
																							v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																							if v111 == int32(0) {
																								v122 = int32(1)
																								v127 = v122
																								v128 = v122
																							} else {
																								if v58 != 0 {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
																									v122 = int32(1)
																									v127 = v122
																									v128 = v122
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(3)
																									v118 = int32(1)
																									v127 = v118
																									v128 = v118
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
																			if v79 == int32(0) {
																				v88 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																				v127 = v34
																				v128 = v28
																			} else {
																				v84 = F_sp_copy(m, v79, v59+int32(4120))
																				mBase = m.M
																				if v84 == int32(0) {
																					v91 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v91)
																					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
																					v97 = F_wc_ecc_copy_point(m, v94, v37+int32(24))
																					mBase = m.M
																					if v97 != 0 {
																						v127 = v34
																						v128 = v28
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(1)
																						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																						if v102 == int32(0) {
																							v122 = int32(1)
																							v127 = v122
																							v128 = v122
																						} else {
																							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																							if v105 == int32(0) {
																								v127 = v34
																								v128 = v28
																							} else {
																								v109 = v37 + int32(6208)
																								v110 = F_sp_copy(m, v105, v109)
																								mBase = m.M
																								if v110 != 0 {
																									v127 = v34
																									v128 = v28
																								} else {
																									v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																									if v111 == int32(0) {
																										v122 = int32(1)
																										v127 = v122
																										v128 = v122
																									} else {
																										if v58 != 0 {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
																											v122 = int32(1)
																											v127 = v122
																											v128 = v122
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(3)
																											v118 = int32(1)
																											v127 = v118
																											v128 = v118
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v88 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																					v127 = v34
																					v128 = v28
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
															if v68 != 0 {
																v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
																if v69 == int32(0) {
																	v88 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																	v127 = v34
																	v128 = v28
																} else {
																	v74 = F_sp_copy(m, v69, v59+int32(2060))
																	mBase = m.M
																	if v74 != 0 {
																		v88 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																		v127 = v34
																		v128 = v28
																	} else {
																		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
																		if v76 == int32(0) {
																			v91 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v91)
																			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
																			v97 = F_wc_ecc_copy_point(m, v94, v37+int32(24))
																			mBase = m.M
																			if v97 != 0 {
																				v127 = v34
																				v128 = v28
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(1)
																				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																				if v102 == int32(0) {
																					v122 = int32(1)
																					v127 = v122
																					v128 = v122
																				} else {
																					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																					if v105 == int32(0) {
																						v127 = v34
																						v128 = v28
																					} else {
																						v109 = v37 + int32(6208)
																						v110 = F_sp_copy(m, v105, v109)
																						mBase = m.M
																						if v110 != 0 {
																							v127 = v34
																							v128 = v28
																						} else {
																							v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																							if v111 == int32(0) {
																								v122 = int32(1)
																								v127 = v122
																								v128 = v122
																							} else {
																								if v58 != 0 {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
																									v122 = int32(1)
																									v127 = v122
																									v128 = v122
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(3)
																									v118 = int32(1)
																									v127 = v118
																									v128 = v118
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
																			if v79 == int32(0) {
																				v88 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																				v127 = v34
																				v128 = v28
																			} else {
																				v84 = F_sp_copy(m, v79, v59+int32(4120))
																				mBase = m.M
																				if v84 == int32(0) {
																					v91 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v91)
																					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
																					v97 = F_wc_ecc_copy_point(m, v94, v37+int32(24))
																					mBase = m.M
																					if v97 != 0 {
																						v127 = v34
																						v128 = v28
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(1)
																						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																						if v102 == int32(0) {
																							v122 = int32(1)
																							v127 = v122
																							v128 = v122
																						} else {
																							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																							if v105 == int32(0) {
																								v127 = v34
																								v128 = v28
																							} else {
																								v109 = v37 + int32(6208)
																								v110 = F_sp_copy(m, v105, v109)
																								mBase = m.M
																								if v110 != 0 {
																									v127 = v34
																									v128 = v28
																								} else {
																									v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																									if v111 == int32(0) {
																										v122 = int32(1)
																										v127 = v122
																										v128 = v122
																									} else {
																										if v58 != 0 {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
																											v122 = int32(1)
																											v127 = v122
																											v128 = v122
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(3)
																											v118 = int32(1)
																											v127 = v118
																											v128 = v118
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v88 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																					v127 = v34
																					v128 = v28
																				}
																			}
																		}
																	}
																}
															} else {
																v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
																if v76 == int32(0) {
																	v91 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v91)
																	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
																	v97 = F_wc_ecc_copy_point(m, v94, v37+int32(24))
																	mBase = m.M
																	if v97 != 0 {
																		v127 = v34
																		v128 = v28
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(1)
																		v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																		if v102 == int32(0) {
																			v122 = int32(1)
																			v127 = v122
																			v128 = v122
																		} else {
																			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																			if v105 == int32(0) {
																				v127 = v34
																				v128 = v28
																			} else {
																				v109 = v37 + int32(6208)
																				v110 = F_sp_copy(m, v105, v109)
																				mBase = m.M
																				if v110 != 0 {
																					v127 = v34
																					v128 = v28
																				} else {
																					v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																					if v111 == int32(0) {
																						v122 = int32(1)
																						v127 = v122
																						v128 = v122
																					} else {
																						if v58 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
																							v122 = int32(1)
																							v127 = v122
																							v128 = v122
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(3)
																							v118 = int32(1)
																							v127 = v118
																							v128 = v118
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
																	if v79 == int32(0) {
																		v88 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																		v127 = v34
																		v128 = v28
																	} else {
																		v84 = F_sp_copy(m, v79, v59+int32(4120))
																		mBase = m.M
																		if v84 == int32(0) {
																			v91 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v91)
																			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
																			v97 = F_wc_ecc_copy_point(m, v94, v37+int32(24))
																			mBase = m.M
																			if v97 != 0 {
																				v127 = v34
																				v128 = v28
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(1)
																				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																				if v102 == int32(0) {
																					v122 = int32(1)
																					v127 = v122
																					v128 = v122
																				} else {
																					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																					if v105 == int32(0) {
																						v127 = v34
																						v128 = v28
																					} else {
																						v109 = v37 + int32(6208)
																						v110 = F_sp_copy(m, v105, v109)
																						mBase = m.M
																						if v110 != 0 {
																							v127 = v34
																							v128 = v28
																						} else {
																							v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																							if v111 == int32(0) {
																								v122 = int32(1)
																								v127 = v122
																								v128 = v122
																							} else {
																								if v58 != 0 {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
																									v122 = int32(1)
																									v127 = v122
																									v128 = v122
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(3)
																									v118 = int32(1)
																									v127 = v118
																									v128 = v118
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v88 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 1))) = uint8(v88)
																			v127 = v34
																			v128 = v28
																		}
																	}
																}
															}
														}
													}
												} else {
													v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
													if v102 == int32(0) {
														v122 = int32(1)
														v127 = v122
														v128 = v122
													} else {
														v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
														if v105 == int32(0) {
															v127 = v34
															v128 = v28
														} else {
															v109 = v37 + int32(6208)
															v110 = F_sp_copy(m, v105, v109)
															mBase = m.M
															if v110 != 0 {
																v127 = v34
																v128 = v28
															} else {
																v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																if v111 == int32(0) {
																	v122 = int32(1)
																	v127 = v122
																	v128 = v122
																} else {
																	if v58 != 0 {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(2)
																		v122 = int32(1)
																		v127 = v122
																		v128 = v122
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(3)
																		v118 = int32(1)
																		v127 = v118
																		v128 = v118
																	}
																}
															}
														}
													}
												}
											}
										}
										v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))))
										v132 = v129&int32(254) | v128
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))) = uint8(v132)
										v138 = v127
									}
								}
							}
							if v138 != int32(1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								m.G0 = v9 + int32(16)
								return v202
							} else {
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
								v143 = v142
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l1
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4)))
								if v145 != 0 {
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
									v149 = F_wc_ecc_shared_secret_ex(m, v143, v146, l0, v9+int32(12))
									mBase = m.M
									v152 = m.ExcPending
									if v152 != 0 {
										return int32(0)
									} else {
										if v149 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
										} else {
										}
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										m.G0 = v9 + int32(16)
										return v202
									}
								} else {
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
									if v157 != 0 {
										v183 = int32(18997860)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v183
										v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
										v188 = F_wc_ecc_shared_secret_ex(m, v143, v185, l0, v9+int32(12))
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											v190 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v190
											if v188 == v190 {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
											}
											v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											m.G0 = v9 + int32(16)
											return v202
										}
									} else {
										v161 = F___pthread_mutex_lock(m, int32(18998020))
										mBase = m.M
										if v161 != 0 {
											v162 = int32(-106)
										} else {
											v162 = int32(0)
										}
										if v162 == int32(0) {
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
											if v166 != 0 {
												v176 = F___pthread_mutex_unlock(m, int32(18998020))
												mBase = m.M
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
												if v181 != 0 {
													v182 = int32(18997860)
												} else {
													v182 = int32(0)
												}
												v183 = v182
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v183
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
												v188 = F_wc_ecc_shared_secret_ex(m, v143, v185, l0, v9+int32(12))
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return int32(0)
												} else {
													v190 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v190
													if v188 == v190 {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
													}
													v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													m.G0 = v9 + int32(16)
													return v202
												}
											} else {
												v168 = F_wc_InitRng(m, int32(18997860))
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return int32(0)
												} else {
													if v168 != 0 {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
													}
													v176 = F___pthread_mutex_unlock(m, int32(18998020))
													mBase = m.M
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
													if v181 != 0 {
														v182 = int32(18997860)
													} else {
														v182 = int32(0)
													}
													v183 = v182
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v183
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
													v188 = F_wc_ecc_shared_secret_ex(m, v143, v185, l0, v9+int32(12))
													mBase = m.M
													v189 = m.ExcPending
													if v189 != 0 {
														return int32(0)
													} else {
														v190 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v190
														if v188 == v190 {
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
														}
														v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
														m.G0 = v9 + int32(16)
														return v202
													}
												}
											}
										} else {
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
											if v181 != 0 {
												v182 = int32(18997860)
											} else {
												v182 = int32(0)
											}
											v183 = v182
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v183
											v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
											v188 = F_wc_ecc_shared_secret_ex(m, v143, v185, l0, v9+int32(12))
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return int32(0)
											} else {
												v190 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v190
												if v188 == v190 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
												}
												v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
												m.G0 = v9 + int32(16)
												return v202
											}
										}
									}
								}
							}
						} else {
							v143 = v20
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l1
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4)))
							if v145 != 0 {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
								v149 = F_wc_ecc_shared_secret_ex(m, v143, v146, l0, v9+int32(12))
								mBase = m.M
								v152 = m.ExcPending
								if v152 != 0 {
									return int32(0)
								} else {
									if v149 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
									} else {
									}
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									m.G0 = v9 + int32(16)
									return v202
								}
							} else {
								v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
								if v157 != 0 {
									v183 = int32(18997860)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v183
									v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
									v188 = F_wc_ecc_shared_secret_ex(m, v143, v185, l0, v9+int32(12))
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return int32(0)
									} else {
										v190 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v190
										if v188 == v190 {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
										}
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										m.G0 = v9 + int32(16)
										return v202
									}
								} else {
									v161 = F___pthread_mutex_lock(m, int32(18998020))
									mBase = m.M
									if v161 != 0 {
										v162 = int32(-106)
									} else {
										v162 = int32(0)
									}
									if v162 == int32(0) {
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
										if v166 != 0 {
											v176 = F___pthread_mutex_unlock(m, int32(18998020))
											mBase = m.M
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
											if v181 != 0 {
												v182 = int32(18997860)
											} else {
												v182 = int32(0)
											}
											v183 = v182
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v183
											v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
											v188 = F_wc_ecc_shared_secret_ex(m, v143, v185, l0, v9+int32(12))
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return int32(0)
											} else {
												v190 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v190
												if v188 == v190 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
												}
												v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
												m.G0 = v9 + int32(16)
												return v202
											}
										} else {
											v168 = F_wc_InitRng(m, int32(18997860))
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return int32(0)
											} else {
												if v168 != 0 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
												}
												v176 = F___pthread_mutex_unlock(m, int32(18998020))
												mBase = m.M
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
												if v181 != 0 {
													v182 = int32(18997860)
												} else {
													v182 = int32(0)
												}
												v183 = v182
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v183
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
												v188 = F_wc_ecc_shared_secret_ex(m, v143, v185, l0, v9+int32(12))
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return int32(0)
												} else {
													v190 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v190
													if v188 == v190 {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
													}
													v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													m.G0 = v9 + int32(16)
													return v202
												}
											}
										}
									} else {
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
										if v181 != 0 {
											v182 = int32(18997860)
										} else {
											v182 = int32(0)
										}
										v183 = v182
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v183
										v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
										v188 = F_wc_ecc_shared_secret_ex(m, v143, v185, l0, v9+int32(12))
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											v190 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8268, 4))) = v190
											if v188 == v190 {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
											}
											v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											m.G0 = v9 + int32(16)
											return v202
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
func F_wolfSSL_ED25519_sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	v7 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	if l5 == v7 {
		v89 = v7
	} else {
		if l4 == int32(0) {
			v89 = v7
		} else {
			if l0 == int32(0) {
				v89 = v7
			} else {
				if l2 == int32(0) {
					v89 = v7
				} else {
					if l3 != int32(64) {
						v89 = v7
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						if base.Ui32(v23) < base.Ui32(int32(64)) {
							v89 = v7
						} else {
							v27 = v11 + int32(8)
							if v27 == int32(0) {
								v35 = int32(-173)
							} else {
								v31 = int32(0)
								base.MemoryFill(m, v27, v31, int32(104))
								v35 = v31
							}
							if v35 != 0 {
								v89 = v7
							} else {
								v36 = int32(32)
								v43 = F_wc_ed25519_import_private_key_ex(m, l2, v36, l2+v36, v36, v11+int32(8), int32(0))
								mBase = m.M
								if v43 == int32(0) {
									v49 = int32(0)
									v51 = F_wc_ed25519_sign_msg_ex(m, l0, l1, l4, l5, v11+int32(8), int32(255), v49, v49)
									mBase = m.M
									v54 = base.B2i32(v51 == int32(0))
								} else {
									v54 = v7
								}
								v56 = v11 + int32(8)
								if v56 != 0 {
									v59 = base.AtomicFence(m)
									v61 = v56 & int32(3)
									if v61 == int32(0) {
										base.MemoryFill(m, v56, int32(0), int32(104))
									} else {
										v68 = int32(4) - v61
										if v68 != 0 {
											base.MemoryFill(m, v56, int32(0), v68)
										} else {
										}
										v71 = v56 + v68
										v72 = int32(0)
										base.MemoryFill(m, v71, v72, int32(100))
										if v61 == v72 {
										} else {
											if v61 == int32(0) {
											} else {
												base.MemoryFill(m, v71+int32(100), int32(0), v61)
											}
										}
									}
									v85 = base.AtomicFence(m)
								} else {
								}
								v89 = v54
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v11 + int32(112)
	return v89
}
func F_wolfSSL_GetSide(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		return int32(base.Ui32(v6)>>(uint(int32(8))%32)) & int32(3)
	}
}
func F_wolfSSL_GetVersion(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v6 != int32(3) {
			return int32(-326)
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if base.Ui32(int32(5)) <= base.Ui32(v12) {
				v15 = int32(-326)
			} else {
				v15 = v12
			}
			return v15
		}
	}
}
func F_wolfSSL_MD5_Transform(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	v4 = int32(-173)
	if l0 == int32(0) {
		v11 = v4
	} else {
		if l1 == int32(0) {
			v11 = v4
		} else {
			F_Transform_1(m, l0, l1)
			v11 = int32(0)
		}
	}
	return base.B2i32(v11 == int32(0))
}
func F_wolfSSL_NewThreadNoJoin(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v3
	if l0 == v3 {
		v31 = int32(-173)
		m.G0 = v6 + int32(16)
		return v31
	} else {
		v17 = F___wrap_pthread_create(m, v6+int32(12), int32(0), l0, l1)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 != 0 {
				v31 = int32(-125)
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				v23 = int32(2)
				v26 = base.AtomicRmwCmpxchg32(m, v21, int32(28), v23, int32(3))
				if v26 != v23 {
					v29 = F___pthread_join(m, v21)
					mBase = m.M
					v30 = v29
				} else {
					v30 = int32(0)
				}
				v31 = v30
			}
			m.G0 = v6 + int32(16)
			return v31
		}
	}
}
func F_wolfSSL_NoKeyShares(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
		if v6&int32(3) == int32(0) {
			return int32(-344)
		} else {
			v14 = F_TLSX_KeyShare_Empty(m, l0)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v14) <= base.Ui32(int32(1)) {
					v20 = int32(1)
				} else {
					v20 = v14
				}
				return v20
			}
		}
	}
}
func F_wolfSSL_OCSP_parse_url(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v6
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v17 != int32(104) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v168
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v157 != 0 {
		goto L55
	} else {
		goto L56
	}
L3:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v145 == int32(0) {
		goto L2
	} else {
		goto L53
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v20 != int32(116) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v23 != int32(116) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v26 != int32(112) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v30 = l0 + int32(4)
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v31 != int32(58) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L3
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v63
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	if v66 != int32(58) {
		goto L3
	} else {
		goto L19
	}
L10:
	;
	if v31 != int32(115) {
		goto L3
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v55 = F_wolfSSL_Malloc(m, int32(3))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L14
	} else {
		goto L17
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
	v39 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	if v39 == int32(0) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 1))) = uint8(v45)
	v47 = int32(8815555)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8815555, 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))) = uint8(v48)
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8815555, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))) = uint16(v50)
	v63 = v39
	v64 = l0 + int32(5)
	goto L9
L17:
	;
	if v55 == int32(0) {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	v59 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 1))) = uint8(v59)
	v61 = int32(12344)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))) = uint16(v61)
	v63 = v55
	v64 = v30
	goto L9
L19:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1, 1))))
	if v69 != int32(47) {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2, 1))))
	if v72 != int32(47) {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v78 = v64 + int32(3)
	v79 = int32(47)
	v80 = F___strchrnul(m, v78, v79)
	mBase = m.M
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v82 == v79 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v86 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v86 = v80
	goto L25
L24:
	;
	v86 = int32(0)
	goto L25
L25:
	;
	goto L22
L26:
	;
	v89 = v86
	goto L28
L27:
	;
	v89 = int32(8827215)
	goto L28
L28:
	;
	v91 = F_CopyString(m, v89, int32(-1))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L14
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v91
	v94 = int32(58)
	v95 = F___strchrnul(m, v78, v94)
	mBase = m.M
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v97 == v94 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v131 = F_CopyString(m, v78, v130)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L14
	} else {
		goto L51
	}
L31:
	;
	v130 = v123 - v78
	goto L30
L32:
	;
	if v101 != 0 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v101 = v95
	goto L35
L34:
	;
	v101 = int32(0)
	goto L35
L35:
	;
	goto L32
L36:
	;
	v105 = v101 + int32(1)
	if base.B2i32(v86 != int32(0))&base.B2i32(base.Ui32(v86) <= base.Ui32(v105)) != 0 {
		goto L3
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if v86 == int32(0) {
		v130 = int32(-1)
		goto L30
	} else {
		goto L50
	}
L39:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1, 1))))
	if v108 == int32(0) {
		goto L3
	} else {
		goto L40
	}
L40:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v111 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	F_wolfSSL_Free(m, v111)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L14
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	if v86 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L43
L45:
	;
	v116 = v86 - v105
	goto L47
L46:
	;
	v116 = int32(-1)
	goto L47
L47:
	;
	v117 = F_CopyString(m, v105, v116)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L14
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v117
	if v117 != 0 {
		v123 = v101
		goto L31
	} else {
		goto L49
	}
L49:
	;
	goto L3
L50:
	;
	v123 = v86
	goto L31
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131
	if v131 == int32(0) {
		goto L2
	} else {
		goto L52
	}
L52:
	;
	v168 = int32(1)
	goto L1
L53:
	;
	F_wolfSSL_Free(m, v145)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L14
	} else {
		goto L54
	}
L54:
	;
	goto L2
L55:
	;
	F_wolfSSL_Free(m, v157)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L14
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v162 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L57
L59:
	;
	F_wolfSSL_Free(m, v162)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L14
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v165 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v165
	v168 = v165
	goto L1
L62:
	;
	goto L61
}
func F_wolfSSL_PKCS12_verify_mac(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = F_wc_PKCS12_verify_ex(m, l0, l1, l2)
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v8 == int32(0))
		}
	}
}
func F_wolfSSL_SHA224_Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	v4 = F_wc_Sha256Update(m, l0, l1, l2)
	return base.B2i32(v4 == int32(0))
}
func F_wolfSSL_SHA256_Init(m *base.Module, l0 int32) int32 {
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		v15 = int32(-173)
	} else {
		v5, v5__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
		base.Simd_p_v128_store(m, l0, int32(16), v5, v5__h)
		v8, v8__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
		v9 = int32(0)
		base.Simd_p_v128_store(m, l0, v9, v8, v8__h)
		v11, v11__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(96), v11, v11__h)
		v15 = v9
	}
	return base.B2i32(v15 == int32(0))
}
func F_wolfSSL_SSLDisableRead(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	if l0 != 0 {
		v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v2 | int32(1073741824)
	} else {
	}
	return
}
func F_wolfSSL_SetInternalIV(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		switch v8 - int32(1) {
		case 0, 1, 2:
			base.Simd_p_fx377(m, l0)
			v28 = int32(1)
		case 3, 4, 5:
			base.Simd_p_fx377(m, l0)
			v28 = int32(1)
		case 6, 7, 8, 13, 14, 37, 38:
			v28 = int32(1)
		case 9:
			v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v23
			v28 = int32(1)
		default:
			v28 = int32(-1)
		case 11:
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8))) = v25
			v28 = int32(1)
		case 20, 21, 22:
			base.Simd_p_fx377(m, l0)
			v28 = int32(1)
		}
		return v28
	}
}
func F_wolfSSL_SetMinEccKey_Sz(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v4 = int32(-173)
	if l0 == int32(0) {
		v17 = v4
	} else {
		if l1 < int32(0) {
			v17 = v4
		} else {
			v14 = int32(base.Ui32((l1+int32(7))&int32(65528)) >> (uint(int32(3)) % 32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 2))) = uint16(v14)
			v17 = int32(1)
		}
	}
	return v17
}
func F_wolfSSL_add_all_algorithms(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
	if v4 != 0 {
		v14 = int32(1)
		return v14
	} else {
		v7 = F_wolfSSL_Init(m)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(1) {
				v13 = int32(1)
			} else {
				v13 = int32(-1)
			}
			v14 = v13
			return v14
		}
	}
}
func F_wolfSSL_clear(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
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
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v145 int32
	_ = v145
	var v158 int32
	_ = v158
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v164 int32
	_ = v164
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v320 int32
	_ = v320
	if l0 == int32(0) {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
		if v11 == int32(0) {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
			F_wolfSSL_FreeSession(m, l0, v14)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v21 = F_wolfSSL_Malloc(m, int32(216))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					if v21 == int32(0) {
						v25 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v25
						return v25
					} else {
						base.MemoryFill(m, v21, int32(0), int32(216))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(8))), 0, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4))) = v19
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8))) = int64(-4294967293)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v21
						v42 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 2))) = uint16(v42)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v42
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 4))) = v42
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 1))) = uint8(v42)
						v51 = int32(804)
						v52, v52__h = base.Simd_p_v128_load64_zero(m, l0, v51)
						__sv1, __sv1__h = base.Simd_p_v128_and(v52, v52__h, 0xf7dfffe7f843fff3, 0x0)
						base.Simd_p_v128_store64_lane(m, l0, v51, v42, __sv1, __sv1__h)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
						F_TLSX_FreeAll(m, v58, v59)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							v62 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4))) = v62
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
							if v64 == v62 {
							} else {
								v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 265, 1))))
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
								v70 = base.AtomicFence(m)
								v71 = v68 - v67
								if v71&int32(3) == int32(0) {
									v108 = v69
									v109 = v71
									if base.Ui32(int32(4)) <= base.Ui32(v108) {
										v115 = v108 & int32(-4)
										if v115 != 0 {
											base.MemoryFill(m, v109, int32(0), v115)
										} else {
										}
										v121 = v108 & int32(3)
										v122 = v109 + v115
									} else {
										v121 = v108
										v122 = v109
									}
									if v121 == int32(0) {
									} else {
										if v121 == int32(0) {
										} else {
											base.MemoryFill(m, v122, int32(0), v121)
										}
									}
									v130 = base.AtomicFence(m)
								} else {
									if v69 == int32(0) {
									} else {
										v78 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))) = uint8(v78)
										v80 = int32(1)
										v81 = v69 - v80
										v83 = v71 + v80
										if v83&int32(3) == v78 {
											v108 = v81
											v109 = v83
											if base.Ui32(int32(4)) <= base.Ui32(v108) {
												v115 = v108 & int32(-4)
												if v115 != 0 {
													base.MemoryFill(m, v109, int32(0), v115)
												} else {
												}
												v121 = v108 & int32(3)
												v122 = v109 + v115
											} else {
												v121 = v108
												v122 = v109
											}
											if v121 == int32(0) {
											} else {
												if v121 == int32(0) {
												} else {
													base.MemoryFill(m, v122, int32(0), v121)
												}
											}
											v130 = base.AtomicFence(m)
										} else {
											if v81 == int32(0) {
											} else {
												v90 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))) = uint8(v90)
												v92 = int32(2)
												v93 = v69 - v92
												v95 = v71 + v92
												if v95&int32(3) == v90 {
													v108 = v93
													v109 = v95
													if base.Ui32(int32(4)) <= base.Ui32(v108) {
														v115 = v108 & int32(-4)
														if v115 != 0 {
															base.MemoryFill(m, v109, int32(0), v115)
														} else {
														}
														v121 = v108 & int32(3)
														v122 = v109 + v115
													} else {
														v121 = v108
														v122 = v109
													}
													if v121 == int32(0) {
													} else {
														if v121 == int32(0) {
														} else {
															base.MemoryFill(m, v122, int32(0), v121)
														}
													}
													v130 = base.AtomicFence(m)
												} else {
													if v93 == int32(0) {
													} else {
														v102 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2, 1))) = uint8(v102)
														v104 = int32(3)
														v108 = v69 - v104
														v109 = v71 + v104
														if base.Ui32(int32(4)) <= base.Ui32(v108) {
															v115 = v108 & int32(-4)
															if v115 != 0 {
																base.MemoryFill(m, v109, int32(0), v115)
															} else {
															}
															v121 = v108 & int32(3)
															v122 = v109 + v115
														} else {
															v121 = v108
															v122 = v109
														}
														if v121 == int32(0) {
														} else {
															if v121 == int32(0) {
															} else {
																base.MemoryFill(m, v122, int32(0), v121)
															}
														}
														v130 = base.AtomicFence(m)
													}
												}
											}
										}
									}
								}
							}
							v135 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = v135
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v135)
							F_FreeCiphers(m, l0)
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
								return int32(0)
							} else {
								v141 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v141
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v141
								v145 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4))) = v145
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v145
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v145
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))) = uint8(v145)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v145)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))) = uint8(v145)
								v158 = l0 + int32(498)
								v159, v159__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v158, int32(0), v159, v159__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4))) = int32(-1)
								v164 = int32(255)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 1))) = uint8(v164)
								v174 = m.G0
								v176 = v174 - int32(16)
								m.G0 = v176
								if l0 == int32(0) {
									v277 = int32(-173)
								} else {
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 80, 4)))
									v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									if v184&int32(768) == int32(0) {
										v203 = int32(8388608)
									} else {
										v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))))
										v194 = (v190 - int32(9)) & int32(255)
										if base.Ui32(int32(8)) < base.Ui32(v194) {
											v203 = int32(0)
										} else {
											v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(int32(2))%32)+int32(15921536))), 0, 4)))
											v203 = v201
										}
									}
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v203 | v204&int32(-8388609)
									v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v209 != 0 {
										v210 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 2))) = uint16(v210)
										v212 = int32(1)
										v213 = v204 & v212
										v215 = int32(base.Ui32(v184) >> (uint(int32(31)) % 32))
										v219 = int32(base.Ui32(v184)>>(uint(int32(29))%32)) & v212
										v223 = int32(base.Ui32(v184)>>(uint(int32(8))%32)) & int32(3)
										if v223 == int32(0) {
											v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 2))) = uint16(v226)
											v230 = int32(1)
											F_InitSuites(m, v209, v176+int32(4), l0, v230, l0, int32(base.Ui32(v184)>>(uint(int32(30))%32))&v230, v215, v219, v230, v213, l0, l0, v230, v230, l0, int32(0))
											mBase = m.M
										} else {
											v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 6, 2))) = uint16(v240)
											v244 = int32(1)
											F_InitSuites(m, v209, v176+int32(6), l0, v244, l0, v244, v215, v219, v244, v213, l0, l0, v244, v244, l0, v223)
											mBase = m.M
										}
										v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										v251 = v250
									} else {
										v251 = v184
									}
									if v182 != 0 {
										v277 = int32(1)
									} else {
										if v251&int32(768) != 0 {
											v277 = int32(1)
										} else {
											v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
											if v258 != 0 {
												v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
												if v259 != 0 {
													v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
													if v263 != 0 {
														v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
														if v264 != 0 {
															v277 = int32(1)
														} else {
															v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
															if v266 != 0 {
																v277 = int32(1)
															} else {
																v277 = int32(-317)
															}
														}
													} else {
														v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
														if v266 != 0 {
															v277 = int32(1)
														} else {
															v277 = int32(-317)
														}
													}
												} else {
													v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 80, 4)))
													if v261 != 0 {
														v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
														if v263 != 0 {
															v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
															if v264 != 0 {
																v277 = int32(1)
															} else {
																v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
																if v266 != 0 {
																	v277 = int32(1)
																} else {
																	v277 = int32(-317)
																}
															}
														} else {
															v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
															if v266 != 0 {
																v277 = int32(1)
															} else {
																v277 = int32(-317)
															}
														}
													} else {
														v277 = int32(-317)
													}
												}
											} else {
												v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 80, 4)))
												if v261 != 0 {
													v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
													if v263 != 0 {
														v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
														if v264 != 0 {
															v277 = int32(1)
														} else {
															v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
															if v266 != 0 {
																v277 = int32(1)
															} else {
																v277 = int32(-317)
															}
														}
													} else {
														v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
														if v266 != 0 {
															v277 = int32(1)
														} else {
															v277 = int32(-317)
														}
													}
												} else {
													v277 = int32(-317)
												}
											}
										}
									}
								}
								m.G0 = v176 + int32(16)
								if v277 != int32(1) {
									v320 = v42
									return v320
								} else {
									v283 = F_InitHandshakeHashes(m, l0)
									mBase = m.M
									v284 = m.ExcPending
									if v284 != 0 {
										return int32(0)
									} else {
										if v283 != 0 {
											v320 = v42
											return v320
										} else {
											v286 = l0 + int32(1056)
											F_FreeX509(m, v286)
											mBase = m.M
											v288 = m.ExcPending
											if v288 != 0 {
												return int32(0)
											} else {
												v289 = int32(0)
												v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
												if v286 != 0 {
													v291 = int32(0)
													base.MemoryFill(m, v286, v291, int32(3420))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 156, 4))) = v290
													v298 = int32(1280)
													base.MemoryFill(m, l0+int32(1816), v291, v298)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 2040, 4))) = v290
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 752, 4))) = l0 + int32(1820)
													base.MemoryFill(m, l0+int32(3108), v291, v298)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 3332, 4))) = v290
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 2044, 4))) = l0 + int32(3112)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 160, 1))) = uint8(v289)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1220))), 0, 4))) = int32(1)
												} else {
												}
												v320 = int32(1)
												return v320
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
			v42 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 2))) = uint16(v42)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 4))) = v42
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 1))) = uint8(v42)
			v51 = int32(804)
			v52, v52__h = base.Simd_p_v128_load64_zero(m, l0, v51)
			__sv2, __sv2__h = base.Simd_p_v128_and(v52, v52__h, 0xf7dfffe7f843fff3, 0x0)
			base.Simd_p_v128_store64_lane(m, l0, v51, v42, __sv2, __sv2__h)
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			F_TLSX_FreeAll(m, v58, v59)
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				return int32(0)
			} else {
				v62 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4))) = v62
				v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
				if v64 == v62 {
				} else {
					v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 265, 1))))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
					v70 = base.AtomicFence(m)
					v71 = v68 - v67
					if v71&int32(3) == int32(0) {
						v108 = v69
						v109 = v71
						if base.Ui32(int32(4)) <= base.Ui32(v108) {
							v115 = v108 & int32(-4)
							if v115 != 0 {
								base.MemoryFill(m, v109, int32(0), v115)
							} else {
							}
							v121 = v108 & int32(3)
							v122 = v109 + v115
						} else {
							v121 = v108
							v122 = v109
						}
						if v121 == int32(0) {
						} else {
							if v121 == int32(0) {
							} else {
								base.MemoryFill(m, v122, int32(0), v121)
							}
						}
						v130 = base.AtomicFence(m)
					} else {
						if v69 == int32(0) {
						} else {
							v78 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))) = uint8(v78)
							v80 = int32(1)
							v81 = v69 - v80
							v83 = v71 + v80
							if v83&int32(3) == v78 {
								v108 = v81
								v109 = v83
								if base.Ui32(int32(4)) <= base.Ui32(v108) {
									v115 = v108 & int32(-4)
									if v115 != 0 {
										base.MemoryFill(m, v109, int32(0), v115)
									} else {
									}
									v121 = v108 & int32(3)
									v122 = v109 + v115
								} else {
									v121 = v108
									v122 = v109
								}
								if v121 == int32(0) {
								} else {
									if v121 == int32(0) {
									} else {
										base.MemoryFill(m, v122, int32(0), v121)
									}
								}
								v130 = base.AtomicFence(m)
							} else {
								if v81 == int32(0) {
								} else {
									v90 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))) = uint8(v90)
									v92 = int32(2)
									v93 = v69 - v92
									v95 = v71 + v92
									if v95&int32(3) == v90 {
										v108 = v93
										v109 = v95
										if base.Ui32(int32(4)) <= base.Ui32(v108) {
											v115 = v108 & int32(-4)
											if v115 != 0 {
												base.MemoryFill(m, v109, int32(0), v115)
											} else {
											}
											v121 = v108 & int32(3)
											v122 = v109 + v115
										} else {
											v121 = v108
											v122 = v109
										}
										if v121 == int32(0) {
										} else {
											if v121 == int32(0) {
											} else {
												base.MemoryFill(m, v122, int32(0), v121)
											}
										}
										v130 = base.AtomicFence(m)
									} else {
										if v93 == int32(0) {
										} else {
											v102 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2, 1))) = uint8(v102)
											v104 = int32(3)
											v108 = v69 - v104
											v109 = v71 + v104
											if base.Ui32(int32(4)) <= base.Ui32(v108) {
												v115 = v108 & int32(-4)
												if v115 != 0 {
													base.MemoryFill(m, v109, int32(0), v115)
												} else {
												}
												v121 = v108 & int32(3)
												v122 = v109 + v115
											} else {
												v121 = v108
												v122 = v109
											}
											if v121 == int32(0) {
											} else {
												if v121 == int32(0) {
												} else {
													base.MemoryFill(m, v122, int32(0), v121)
												}
											}
											v130 = base.AtomicFence(m)
										}
									}
								}
							}
						}
					}
				}
				v135 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = v135
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v135)
				F_FreeCiphers(m, l0)
				mBase = m.M
				v140 = m.ExcPending
				if v140 != 0 {
					return int32(0)
				} else {
					v141 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v141
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v141
					v145 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4))) = v145
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v145
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v145
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))) = uint8(v145)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v145)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))) = uint8(v145)
					v158 = l0 + int32(498)
					v159, v159__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v158, int32(0), v159, v159__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4))) = int32(-1)
					v164 = int32(255)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 1))) = uint8(v164)
					v174 = m.G0
					v176 = v174 - int32(16)
					m.G0 = v176
					if l0 == int32(0) {
						v277 = int32(-173)
					} else {
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 80, 4)))
						v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
						if v184&int32(768) == int32(0) {
							v203 = int32(8388608)
						} else {
							v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))))
							v194 = (v190 - int32(9)) & int32(255)
							if base.Ui32(int32(8)) < base.Ui32(v194) {
								v203 = int32(0)
							} else {
								v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(int32(2))%32)+int32(15921536))), 0, 4)))
								v203 = v201
							}
						}
						v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v203 | v204&int32(-8388609)
						v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v209 != 0 {
							v210 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 2))) = uint16(v210)
							v212 = int32(1)
							v213 = v204 & v212
							v215 = int32(base.Ui32(v184) >> (uint(int32(31)) % 32))
							v219 = int32(base.Ui32(v184)>>(uint(int32(29))%32)) & v212
							v223 = int32(base.Ui32(v184)>>(uint(int32(8))%32)) & int32(3)
							if v223 == int32(0) {
								v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 2))) = uint16(v226)
								v230 = int32(1)
								F_InitSuites(m, v209, v176+int32(4), l0, v230, l0, int32(base.Ui32(v184)>>(uint(int32(30))%32))&v230, v215, v219, v230, v213, l0, l0, v230, v230, l0, int32(0))
								mBase = m.M
							} else {
								v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 6, 2))) = uint16(v240)
								v244 = int32(1)
								F_InitSuites(m, v209, v176+int32(6), l0, v244, l0, v244, v215, v219, v244, v213, l0, l0, v244, v244, l0, v223)
								mBase = m.M
							}
							v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							v251 = v250
						} else {
							v251 = v184
						}
						if v182 != 0 {
							v277 = int32(1)
						} else {
							if v251&int32(768) != 0 {
								v277 = int32(1)
							} else {
								v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
								if v258 != 0 {
									v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
									if v259 != 0 {
										v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
										if v263 != 0 {
											v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
											if v264 != 0 {
												v277 = int32(1)
											} else {
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
												if v266 != 0 {
													v277 = int32(1)
												} else {
													v277 = int32(-317)
												}
											}
										} else {
											v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
											if v266 != 0 {
												v277 = int32(1)
											} else {
												v277 = int32(-317)
											}
										}
									} else {
										v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 80, 4)))
										if v261 != 0 {
											v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
											if v263 != 0 {
												v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
												if v264 != 0 {
													v277 = int32(1)
												} else {
													v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
													if v266 != 0 {
														v277 = int32(1)
													} else {
														v277 = int32(-317)
													}
												}
											} else {
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
												if v266 != 0 {
													v277 = int32(1)
												} else {
													v277 = int32(-317)
												}
											}
										} else {
											v277 = int32(-317)
										}
									}
								} else {
									v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 80, 4)))
									if v261 != 0 {
										v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
										if v263 != 0 {
											v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
											if v264 != 0 {
												v277 = int32(1)
											} else {
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
												if v266 != 0 {
													v277 = int32(1)
												} else {
													v277 = int32(-317)
												}
											}
										} else {
											v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4)))
											if v266 != 0 {
												v277 = int32(1)
											} else {
												v277 = int32(-317)
											}
										}
									} else {
										v277 = int32(-317)
									}
								}
							}
						}
					}
					m.G0 = v176 + int32(16)
					if v277 != int32(1) {
						v320 = v42
						return v320
					} else {
						v283 = F_InitHandshakeHashes(m, l0)
						mBase = m.M
						v284 = m.ExcPending
						if v284 != 0 {
							return int32(0)
						} else {
							if v283 != 0 {
								v320 = v42
								return v320
							} else {
								v286 = l0 + int32(1056)
								F_FreeX509(m, v286)
								mBase = m.M
								v288 = m.ExcPending
								if v288 != 0 {
									return int32(0)
								} else {
									v289 = int32(0)
									v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
									if v286 != 0 {
										v291 = int32(0)
										base.MemoryFill(m, v286, v291, int32(3420))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 156, 4))) = v290
										v298 = int32(1280)
										base.MemoryFill(m, l0+int32(1816), v291, v298)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 2040, 4))) = v290
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 752, 4))) = l0 + int32(1820)
										base.MemoryFill(m, l0+int32(3108), v291, v298)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 3332, 4))) = v290
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 2044, 4))) = l0 + int32(3112)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 160, 1))) = uint8(v289)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1220))), 0, 4))) = int32(1)
									} else {
									}
									v320 = int32(1)
									return v320
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_clear_group_messages(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v6 & int32(-1025)
		return int32(1)
	}
}
func F_wolfSSL_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	if l0 != 0 {
		v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 120, 4)))
		F_FreeSSL(m, l0, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_wolfSSL_get1_session(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	v2 = int32(0)
	if l0 == v2 {
		v101 = v2
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
		if v6 == int32(0) {
			v101 = v2
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			if v9 == int32(3) {
				v12 = int32(0)
				v16 = m.G0
				v18 = v16 + int32(-64)
				m.G0 = v18
				if v6 == v12 {
					v82 = v12
				} else {
					if base.Ui32(v6) < base.Ui32(int32(18980256)) {
						v82 = v6
					} else {
						if base.Ui32(int32(18997856)) <= base.Ui32(v6) {
							v82 = v6
						} else {
							v27 = F_wc_LockMutex(m, int32(18980224))
							mBase = m.M
							if v27 != 0 {
								v82 = v12
							} else {
								v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
								if base.Ui32(int32(10)) < base.Ui32(v28) {
									v76 = v12
								} else {
									v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
									if base.Ui32(int32(2)) < base.Ui32(v31) {
										v76 = v12
									} else {
										v34 = base.AtomicFence(m)
										v36 = F_wc_LockMutex(m, int32(18972976))
										mBase = m.M
										if v36 != 0 {
											v76 = v12
										} else {
											v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
											v38 = base.AtomicFence(m)
											v45 = v28*int32(656) + int32(18973008) + v37*int32(216)
											v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 108, 1))))
											if v46 == int32(0) {
												v71 = v12
											} else {
												v54 = F_wc_Md5Hash(m, v45+int32(76), int32(32), v18)
												mBase = m.M
												if v54 != 0 {
													v71 = v12
												} else {
													v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
													v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
													v63 = int32(8)
													if v56 == int32(base.Ui32((v57^base.I32_rotr(v57, int32(16)))&int32(-16711936))>>(uint(v63)%32))^base.I32_rotr(v57, v63) {
														v69 = v45 + int32(8)
													} else {
														v69 = int32(0)
													}
													v71 = v69
												}
											}
											v74 = F_wc_UnLockMutex(m, int32(18972976))
											mBase = m.M
											v76 = v71
										}
									}
								}
								v80 = F_wc_UnLockMutex(m, int32(18980224))
								mBase = m.M
								v82 = v76
							}
						}
					}
				}
				m.G0 = v18 - int32(-64)
				if v82 == int32(0) {
					v101 = v2
				} else {
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
					if v90 != int32(3) {
						v101 = v2
					} else {
						v97 = base.AtomicRmwAdd32(m, v82+int32(8), int32(0), int32(1))
						v101 = v6
					}
				}
			} else {
				v101 = v6
			}
		}
	}
	return v101
}
func F_wolfSSL_get_ciphers(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	v3 = int32(0)
	v8 = int32(-173)
	if l0 == v3 {
		v223 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v223
L2:
	;
	if l1 <= int32(0) {
		v223 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = l0
	v15 = l1
	v17 = int32(18523008)
	v18 = v3
	goto L4
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v22 = F_strlen(m, v21)
	mBase = m.M
	v24 = v22 + int32(1)
	if v15 <= v24 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v223 = v216
	goto L1
L6:
	;
	return int32(-132)
L7:
	;
	goto L8
L8:
	;
	if (v14^v21)&int32(3) != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	v203 = v14 + v22
	if v18 < int32(36) {
		goto L58
	} else {
		goto L59
	}
L10:
	;
	if v194 != 0 {
		goto L55
	} else {
		goto L56
	}
L11:
	;
	v194 = int32(0)
	v196 = v187
	goto L10
L12:
	;
	v168 = v160
	v169 = v161
	v170 = v162
	goto L49
L13:
	;
	if v150 == int32(0) {
		v187 = v151
		goto L11
	} else {
		goto L48
	}
L14:
	;
	v150 = v15
	v151 = v14
	v152 = v21
	goto L13
L15:
	;
	goto L16
L16:
	;
	v36 = int32(0)
	v37 = base.B2i32(v15 != v36)
	if v21&int32(3) == v36 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v114 == int32(0) {
		v187 = v112
		goto L11
	} else {
		goto L39
	}
L18:
	;
	v111 = v15
	v112 = v14
	v113 = v21
	v114 = v37
	goto L17
L19:
	;
	goto L20
L20:
	;
	if v15 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v111 = v15
	v112 = v14
	v113 = v21
	v114 = v37
	goto L17
L22:
	;
	goto L23
L23:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v44)
	if v44 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v194 = v15
	v196 = v14
	goto L10
L25:
	;
	goto L26
L26:
	;
	v48 = int32(1)
	v49 = v14 + v48
	v51 = v15 - v48
	v52 = int32(0)
	v55 = v21 + v48
	if v55&int32(3) == v52 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v111 = v51
	v112 = v49
	v113 = v55
	v114 = base.B2i32(v51 != v52)
	goto L17
L28:
	;
	if v51 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v62)
	if v62 == int32(0) {
		v194 = v51
		v196 = v49
		goto L10
	} else {
		goto L30
	}
L30:
	;
	v66 = int32(2)
	v67 = v14 + v66
	v69 = v15 - v66
	v70 = int32(0)
	v73 = v21 + v66
	if v73&int32(3) == v70 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v111 = v69
	v112 = v67
	v113 = v73
	v114 = base.B2i32(v69 != v70)
	goto L17
L32:
	;
	if v69 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v80)
	if v80 == int32(0) {
		v194 = v69
		v196 = v67
		goto L10
	} else {
		goto L34
	}
L34:
	;
	v84 = int32(3)
	v85 = v14 + v84
	v87 = v15 - v84
	v88 = int32(0)
	v91 = v21 + v84
	if v91&v84 == v88 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v111 = v87
	v112 = v85
	v113 = v91
	v114 = base.B2i32(v87 != v88)
	goto L17
L36:
	;
	if v87 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v98)
	if v98 == int32(0) {
		v194 = v87
		v196 = v85
		goto L10
	} else {
		goto L38
	}
L38:
	;
	v102 = int32(4)
	v107 = v15 - v102
	v111 = v107
	v112 = v14 + v102
	v113 = v21 + v102
	v114 = base.B2i32(v107 != int32(0))
	goto L17
L39:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if v118 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v194 = v111
	v196 = v112
	goto L10
L41:
	;
	goto L42
L42:
	;
	if base.Ui32(v111) < base.Ui32(int32(4)) {
		v150 = v111
		v151 = v112
		v152 = v113
		goto L13
	} else {
		goto L43
	}
L43:
	;
	v125 = v111
	v126 = v112
	v127 = v113
	goto L44
L44:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v135 = int32(-2139062144)
	if (int32(16843008)-v132|v132)&v135 != v135 {
		v160 = v125
		v161 = v126
		v162 = v127
		goto L12
	} else {
		goto L46
	}
L45:
	;
	v150 = v145
	v151 = v141
	v152 = v143
	goto L13
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = v132
	v140 = int32(4)
	v141 = v126 + v140
	v143 = v127 + v140
	v145 = v125 - v140
	if base.Ui32(int32(3)) < base.Ui32(v145) {
		v125 = v145
		v126 = v141
		v127 = v143
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v160 = v150
	v161 = v151
	v162 = v152
	goto L12
L49:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))) = uint8(v174)
	if v174 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v187 = v179
	goto L11
L51:
	;
	v194 = v168
	v196 = v169
	goto L10
L52:
	;
	goto L53
L53:
	;
	v178 = int32(1)
	v179 = v169 + v178
	v183 = v168 - v178
	if v183 != 0 {
		v168 = v183
		v169 = v179
		v170 = v170 + v178
		goto L49
	} else {
		goto L54
	}
L54:
	;
	goto L50
L55:
	;
	base.MemoryFill(m, v196, int32(0), v194)
	goto L57
L56:
	;
	goto L57
L57:
	;
	goto L9
L58:
	;
	v206 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))) = uint8(v206)
	v210 = v203 + int32(1)
	goto L60
L59:
	;
	v210 = v203
	goto L60
L60:
	;
	v211 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v211)
	v216 = int32(1)
	v218 = v18 + v216
	if v218 != int32(37) {
		v14 = v210
		v15 = v15 - v24
		v17 = v17 + int32(16)
		v18 = v218
		goto L4
	} else {
		goto L61
	}
L61:
	;
	goto L5
}
func F_wolfSSL_get_shutdown(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))))
		if v7 != 0 {
			return int32(3)
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			v14 = int32(base.Ui32(v10)>>(uint(int32(26))%32)) & int32(1)
			if v10&int32(41943040) != 0 {
				v19 = v14 | int32(2)
			} else {
				v19 = v14
			}
			return v19
		}
	}
}
func F_wolfSSL_get_sigalg_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	v1 = l0
	v2 = l1
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(-173)
	if l2 == int32(0) {
		v107 = v11
	} else {
		if l3 == int32(0) {
			v107 = v11
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v1)
			v19 = v9 + int32(14)
			v21 = v9 + int32(13)
			v23 = v9 + int32(12)
			v25 = int32(255)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v25)
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
			if v27 == int32(8) {
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
				if v30 == int32(7) {
					v33 = int32(9)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v33)
					v35 = int32(6)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v35)
				} else {
					if base.Ui32((v30-int32(9))&int32(255)) <= base.Ui32(int32(2)) {
						v43 = int32(10)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v43)
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
						v47 = v45 - int32(5)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v47)
					} else {
						v49 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v49)
						v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v51)
					}
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v27)
				v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v54)
			}
			v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
			if base.B2i32(base.Ui32(v57) <= base.Ui32(int32(19)))&(int32(base.Ui32(int32(786191))>>(uint(v57)%32))&int32(1)) == int32(0) {
				v67 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v67
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v67
				v107 = v11
			} else {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57<<(uint(int32(2))%32)+int32(15930664))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v75
				v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 1))))
				switch v77 {
				case 0, 7, 9:
					v99 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v99
					v107 = v99
				case 1:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(3)
					v107 = int32(0)
				case 2:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
					v107 = int32(0)
				case 3:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(5)
					v107 = int32(0)
				case 4:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(6)
					v107 = int32(0)
				case 5:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(7)
					v107 = int32(0)
				case 6:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(8)
					v107 = int32(0)
				case 8:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(14)
					v107 = int32(0)
				default:
					v102 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v102
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v102
					v107 = v11
				}
			}
		}
	}
	m.G0 = v9 + int32(16)
	return v107
}
func F_wolfSSL_get_state(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
		return v6
	}
}
func F_wolfSSL_get_timeout(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 468, 4)))
		return v6
	}
}
func F_wolfSSL_get_wfd(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
		return v6
	}
}
func F_wolfSSL_is_init_finished(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
		return base.B2i32(v6 == int32(16))
	}
}
func F_wolfSSL_is_server(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
		return base.B2i32(v6&int32(3) == int32(0))
	}
}
func F_wolfSSL_lib_version_hex(m *base.Module) int32 {
	return int32(83922945)
}
func F_wolfSSL_library_init(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = F_wolfSSL_Init(m)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 == int32(1) {
			v9 = int32(1)
		} else {
			v9 = int32(-1)
		}
		return v9
	}
}
func F_wolfSSL_mutual_auth(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
		if v7&int32(3) != 0 {
			return int32(-344)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v12&int32(-1048577) | l1<<(uint(int32(20))%32)&int32(1048576)
			return int32(0)
		}
	}
}
func F_wolfSSL_no_ticket_TLSv13(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(-173)
	if l0 == int32(0) {
		v32 = v8
	} else {
		v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 14, 2))) = uint16(v11)
		v14 = v6 + int32(14)
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
		v16 = int32(3)
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
		if base.B2i32(v15 == v16)&base.B2i32(base.Ui32(v16) < base.Ui32(v18)) == int32(0) {
			v32 = v8
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			if v26&int32(768) == int32(256) {
				v31 = int32(-344)
			} else {
				v31 = int32(0)
			}
			v32 = v31
		}
	}
	m.G0 = v6 + int32(16)
	return v32
}
func F_wolfSSL_set0_verify_cert_store(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v3 = int32(0)
	if l0 == v3 {
		v33 = v3
		return v33
	} else {
		if l1 == int32(0) {
			v33 = v3
			return v33
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
			if v10 == int32(0) {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 328, 4)))
				if v14 != 0 {
					v17 = v14
				} else {
					v17 = v13 + int32(276)
				}
				v18 = v17
			} else {
				v18 = v10
			}
			v20 = int32(1)
			if l1 == v18 {
				v33 = v20
				return v33
			} else {
				F_wolfSSL_X509_STORE_free(m, v10)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 328, 4)))
					if l1 != v28 {
						v30 = l1
					} else {
						v30 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4))) = v30
					v33 = v20
					return v33
				}
			}
		}
	}
}
func F_wolfSSL_set_connect_state(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
		if v3 == int32(0) {
			v11 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v11
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
			if v13 == v11 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = int32(0)
				v24 = F_InitSSL_Side(m, l0, int32(1))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return
				} else {
					return
				}
			} else {
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))))
				if v16 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = int32(0)
					v24 = F_InitSSL_Side(m, l0, int32(1))
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return
					} else {
						return
					}
				} else {
					F_wolfSSL_Free(m, v13)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = int32(0)
						v24 = F_InitSSL_Side(m, l0, int32(1))
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		} else {
			v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))))
			if v6 == int32(0) {
				v11 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v11
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
				if v13 == v11 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = int32(0)
					v24 = F_InitSSL_Side(m, l0, int32(1))
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return
					} else {
						return
					}
				} else {
					v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))))
					if v16 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = int32(0)
						v24 = F_InitSSL_Side(m, l0, int32(1))
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return
						} else {
							return
						}
					} else {
						F_wolfSSL_Free(m, v13)
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = int32(0)
							v24 = F_InitSSL_Side(m, l0, int32(1))
							mBase = m.M
							v25 = m.ExcPending
							if v25 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			} else {
				F_wolfSSL_Free(m, v3)
				mBase = m.M
				v10 = m.ExcPending
				if v10 != 0 {
					return
				} else {
					v11 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v11
					v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
					if v13 == v11 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = int32(0)
						v24 = F_InitSSL_Side(m, l0, int32(1))
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return
						} else {
							return
						}
					} else {
						v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))))
						if v16 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = int32(0)
							v24 = F_InitSSL_Side(m, l0, int32(1))
							mBase = m.M
							v25 = m.ExcPending
							if v25 != 0 {
								return
							} else {
								return
							}
						} else {
							F_wolfSSL_Free(m, v13)
							mBase = m.M
							v20 = m.ExcPending
							if v20 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = int32(0)
								v24 = F_InitSSL_Side(m, l0, int32(1))
								mBase = m.M
								v25 = m.ExcPending
								if v25 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_set_group_messages(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v6 | int32(1024)
		return int32(1)
	}
}
func F_wolfSSL_set_groups(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v162 int32
	_ = v162
	v3 = l2
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v162 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v162
L2:
	;
	if l1 == int32(0) {
		v162 = v13
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(10) < v3 {
		v162 = v13
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v20)
	v23 = v11 + int32(14)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	goto L5
L5:
	;
	if base.B2i32(v24 == int32(3))&base.B2i32(v27 != int32(0)) == int32(0) {
		v162 = v13
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v33 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))) = uint8(v33)
	v36 = l0 + int32(4496)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v37 == v33 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	if int32(0) < v3 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v40 == int32(10) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v62 = v37
	v67 = v36
	goto L11
L10:
	;
	v46 = v37
	goto L12
L11:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v62, l1)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
	if v51 == int32(0) {
		goto L7
	} else {
		goto L14
	}
L13:
	;
	v62 = v51
	v67 = v46 + int32(16)
	goto L11
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v54 != int32(10) {
		v46 = v51
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	return int32(0)
L17:
	;
	goto L7
L18:
	;
	v89 = l1
	v91 = l0 + int32(928)
	v92 = v3
	goto L21
L19:
	;
	goto L20
L20:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))) = uint8(v3)
	v162 = int32(1)
	goto L1
L21:
	;
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))))
	v97 = F_wolfSSL_UseSupportedCurve(m, l0, v96)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L16
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	if v97 != int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v101 == int32(0) {
		v162 = v97
		goto L1
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 2))) = uint16(v138)
	v145 = v92 - int32(1)
	if v145 != 0 {
		v89 = v89 + int32(4)
		v91 = v91 + int32(2)
		v92 = v145
		goto L21
	} else {
		goto L36
	}
L27:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if v104 != int32(10) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v108 = v101
	goto L31
L29:
	;
	v124 = v101
	v131 = v36
	goto L30
L30:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v124, v124)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L16
	} else {
		goto L35
	}
L31:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4)))
	if v115 == int32(0) {
		v162 = v97
		goto L1
	} else {
		goto L33
	}
L32:
	;
	v124 = v115
	v131 = v108 + int32(16)
	goto L30
L33:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	if v118 != int32(10) {
		v108 = v115
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v162 = v97
	goto L1
L36:
	;
	goto L22
}
func F_wolfSSL_set_max_proto_version(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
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
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	v3 = int32(0)
	if l0 == v3 {
		v86 = v3
		return v86
	} else {
		switch l1 - int32(768) {
		case 0:
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
			v66 = v63 | int32(8192)
			v69 = v66 | int32(67108864)
			v72 = v69 | int32(134217728)
			v74 = v72 | int32(536870912)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v74
			v76 = v74
			v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v80 = int32(738205696)
			v86 = base.B2i32(v77 == int32(3)) & base.B2i32(v76&v80 != v80)
			return v86
		case 1:
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
			v66 = v62
			v69 = v66 | int32(67108864)
			v72 = v69 | int32(134217728)
			v74 = v72 | int32(536870912)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v74
			v76 = v74
			v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v80 = int32(738205696)
			v86 = base.B2i32(v77 == int32(3)) & base.B2i32(v76&v80 != v80)
			return v86
		case 2:
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
			v69 = v61
			v72 = v69 | int32(134217728)
			v74 = v72 | int32(536870912)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v74
			v76 = v74
			v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v80 = int32(738205696)
			v86 = base.B2i32(v77 == int32(3)) & base.B2i32(v76&v80 != v80)
			return v86
		case 3:
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
			v72 = v60
			v74 = v72 | int32(536870912)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v74
			v76 = v74
			v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v80 = int32(738205696)
			v86 = base.B2i32(v77 == int32(3)) & base.B2i32(v76&v80 != v80)
			return v86
		case 4:
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
			v76 = v59
			v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v80 = int32(738205696)
			v86 = base.B2i32(v77 == int32(3)) & base.B2i32(v76&v80 != v80)
			return v86
		default:
			if l1 != 0 {
				v86 = v3
				return v86
			} else {
				v8 = int32(1)
				v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v9 == int32(3) {
					v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
					v13 = int32(738205696)
					if v12&v13 != v13 {
						v86 = v8
						return v86
					} else {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
						v19 = v17 | int32(536870912)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v19
						v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
						v24 = int32(738205696)
						if base.B2i32(v21 == int32(3))&base.B2i32(v19&v24 != v24) != 0 {
							v86 = v8
							return v86
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
							v31 = v29 | int32(671088640)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v31
							v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							v36 = int32(738205696)
							if base.B2i32(v33 == int32(3))&base.B2i32(v31&v36 != v36) != 0 {
								v86 = v8
								return v86
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
								v43 = v41 | int32(738197504)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v43
								v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
								v48 = int32(738205696)
								if base.B2i32(v45 == int32(3))&base.B2i32(v43&v48 != v48) != 0 {
									v86 = v8
									return v86
								} else {
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v53 | int32(738205696)
									return int32(0)
								}
							}
						}
					}
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
					v19 = v17 | int32(536870912)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v19
					v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
					v24 = int32(738205696)
					if base.B2i32(v21 == int32(3))&base.B2i32(v19&v24 != v24) != 0 {
						v86 = v8
						return v86
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
						v31 = v29 | int32(671088640)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v31
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
						v36 = int32(738205696)
						if base.B2i32(v33 == int32(3))&base.B2i32(v31&v36 != v36) != 0 {
							v86 = v8
							return v86
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
							v43 = v41 | int32(738197504)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v43
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							v48 = int32(738205696)
							if base.B2i32(v45 == int32(3))&base.B2i32(v43&v48 != v48) != 0 {
								v86 = v8
								return v86
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v53 | int32(738205696)
								return int32(0)
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_set_msg_callback(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l0 == int32(0) {
		return int32(0)
	} else {
		if l1 != 0 {
			v7 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))) = uint8(v7)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_set_msg_callback_arg(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_set_wfd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l0 + int32(456)
	return int32(1)
}
func F_wolfSSL_shutdown(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	v2 = int32(0)
	if l0 == v2 {
		return int32(-1)
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
		if v9&int32(1) != 0 {
			v135 = F_wolfSSL_clear(m, l0)
			mBase = m.M
			v136 = m.ExcPending
			if v136 != 0 {
				return int32(0)
			} else {
				if v135 != 0 {
					v137 = int32(1)
				} else {
					v137 = int32(-1)
				}
				v138 = v137
				return v138
			}
		} else {
			v12 = int32(-1)
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
			if v13 != int32(-327) {
				v53 = v12
				v54 = v2
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				if v56&int32(92274688) == int32(0) {
					v63 = F_SendAlert(m, l0, int32(1), int32(0))
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v63
						if v63 != int32(-327) {
							v69 = v63
						} else {
							v69 = int32(0)
						}
						if v69 == int32(0) {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v72 | int32(67108864)
						} else {
						}
						if v63 < int32(0) {
							F_WOLFSSL_ERROR_LINE(m, v63, int32(8544883), int32(4083), int32(8706838), int32(0))
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								return int32(-1)
							}
						} else {
							v86 = int32(2)
							v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 807, 1))))
							if v87&v86 == int32(0) {
								v138 = v86
								return v138
							} else {
								v92 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v92)
								v135 = F_wolfSSL_clear(m, l0)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									if v135 != 0 {
										v137 = int32(1)
									} else {
										v137 = int32(-1)
									}
									v138 = v137
									return v138
								}
							}
						}
					}
				} else {
					if v56&int32(100663296) != int32(67108864) {
						if v54 == int32(0) {
							v138 = v53
							return v138
						} else {
							v135 = F_wolfSSL_clear(m, l0)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								if v135 != 0 {
									v137 = int32(1)
								} else {
									v137 = int32(-1)
								}
								v138 = v137
								return v138
							}
						}
					} else {
						v101 = F_ProcessReply(m, l0)
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							return int32(0)
						} else {
							switch v101 + int32(323) {
							case 0:
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-323)
								return int32(-1)
							case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
								if v117 == int32(0) {
									return int32(2)
								} else {
									F_WOLFSSL_ERROR_LINE(m, v117, int32(8544883), int32(4128), int32(8706838), int32(0))
									mBase = m.M
									v127 = m.ExcPending
									if v127 != 0 {
										return int32(0)
									} else {
										return int32(-1)
									}
								}
							case 15:
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
								v111 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v111)
								v135 = F_wolfSSL_clear(m, l0)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									if v135 != 0 {
										v137 = int32(1)
									} else {
										v137 = int32(-1)
									}
									v138 = v137
									return v138
								}
							default:
								if v101 == int32(-125) {
									v138 = int32(-1)
									return v138
								} else {
									if v101 != int32(-343) {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
										if v117 == int32(0) {
											return int32(2)
										} else {
											F_WOLFSSL_ERROR_LINE(m, v117, int32(8544883), int32(4128), int32(8706838), int32(0))
											mBase = m.M
											v127 = m.ExcPending
											if v127 != 0 {
												return int32(0)
											} else {
												return int32(-1)
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
										v111 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v111)
										v135 = F_wolfSSL_clear(m, l0)
										mBase = m.M
										v136 = m.ExcPending
										if v136 != 0 {
											return int32(0)
										} else {
											if v135 != 0 {
												v137 = int32(1)
											} else {
												v137 = int32(-1)
											}
											v138 = v137
											return v138
										}
									}
								}
							}
						}
					}
				}
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
				if v16 == int32(0) {
					v53 = v12
					v54 = v2
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					if v56&int32(92274688) == int32(0) {
						v63 = F_SendAlert(m, l0, int32(1), int32(0))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v63
							if v63 != int32(-327) {
								v69 = v63
							} else {
								v69 = int32(0)
							}
							if v69 == int32(0) {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v72 | int32(67108864)
							} else {
							}
							if v63 < int32(0) {
								F_WOLFSSL_ERROR_LINE(m, v63, int32(8544883), int32(4083), int32(8706838), int32(0))
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									return int32(-1)
								}
							} else {
								v86 = int32(2)
								v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 807, 1))))
								if v87&v86 == int32(0) {
									v138 = v86
									return v138
								} else {
									v92 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v92)
									v135 = F_wolfSSL_clear(m, l0)
									mBase = m.M
									v136 = m.ExcPending
									if v136 != 0 {
										return int32(0)
									} else {
										if v135 != 0 {
											v137 = int32(1)
										} else {
											v137 = int32(-1)
										}
										v138 = v137
										return v138
									}
								}
							}
						}
					} else {
						if v56&int32(100663296) != int32(67108864) {
							if v54 == int32(0) {
								v138 = v53
								return v138
							} else {
								v135 = F_wolfSSL_clear(m, l0)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									if v135 != 0 {
										v137 = int32(1)
									} else {
										v137 = int32(-1)
									}
									v138 = v137
									return v138
								}
							}
						} else {
							v101 = F_ProcessReply(m, l0)
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								return int32(0)
							} else {
								switch v101 + int32(323) {
								case 0:
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-323)
									return int32(-1)
								case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
									if v117 == int32(0) {
										return int32(2)
									} else {
										F_WOLFSSL_ERROR_LINE(m, v117, int32(8544883), int32(4128), int32(8706838), int32(0))
										mBase = m.M
										v127 = m.ExcPending
										if v127 != 0 {
											return int32(0)
										} else {
											return int32(-1)
										}
									}
								case 15:
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
									v111 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v111)
									v135 = F_wolfSSL_clear(m, l0)
									mBase = m.M
									v136 = m.ExcPending
									if v136 != 0 {
										return int32(0)
									} else {
										if v135 != 0 {
											v137 = int32(1)
										} else {
											v137 = int32(-1)
										}
										v138 = v137
										return v138
									}
								default:
									if v101 == int32(-125) {
										v138 = int32(-1)
										return v138
									} else {
										if v101 != int32(-343) {
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
											if v117 == int32(0) {
												return int32(2)
											} else {
												F_WOLFSSL_ERROR_LINE(m, v117, int32(8544883), int32(4128), int32(8706838), int32(0))
												mBase = m.M
												v127 = m.ExcPending
												if v127 != 0 {
													return int32(0)
												} else {
													return int32(-1)
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
											v111 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v111)
											v135 = F_wolfSSL_clear(m, l0)
											mBase = m.M
											v136 = m.ExcPending
											if v136 != 0 {
												return int32(0)
											} else {
												if v135 != 0 {
													v137 = int32(1)
												} else {
													v137 = int32(-1)
												}
												v138 = v137
												return v138
											}
										}
									}
								}
							}
						}
					}
				} else {
					v19 = F_SendBuffered(m, l0)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						if v19 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v19
							if v19 == int32(-327) {
								v138 = v12
								return v138
							} else {
								F_WOLFSSL_ERROR_LINE(m, v19, int32(8544883), int32(4049), int32(8706838), int32(0))
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									return int32(-1)
								}
							}
						} else {
							v34 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v34
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							if v38&int32(67108864) == v34 {
								v53 = v34
								v54 = v34
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								if v56&int32(92274688) == int32(0) {
									v63 = F_SendAlert(m, l0, int32(1), int32(0))
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v63
										if v63 != int32(-327) {
											v69 = v63
										} else {
											v69 = int32(0)
										}
										if v69 == int32(0) {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v72 | int32(67108864)
										} else {
										}
										if v63 < int32(0) {
											F_WOLFSSL_ERROR_LINE(m, v63, int32(8544883), int32(4083), int32(8706838), int32(0))
											mBase = m.M
											v83 = m.ExcPending
											if v83 != 0 {
												return int32(0)
											} else {
												return int32(-1)
											}
										} else {
											v86 = int32(2)
											v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 807, 1))))
											if v87&v86 == int32(0) {
												v138 = v86
												return v138
											} else {
												v92 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v92)
												v135 = F_wolfSSL_clear(m, l0)
												mBase = m.M
												v136 = m.ExcPending
												if v136 != 0 {
													return int32(0)
												} else {
													if v135 != 0 {
														v137 = int32(1)
													} else {
														v137 = int32(-1)
													}
													v138 = v137
													return v138
												}
											}
										}
									}
								} else {
									if v56&int32(100663296) != int32(67108864) {
										if v54 == int32(0) {
											v138 = v53
											return v138
										} else {
											v135 = F_wolfSSL_clear(m, l0)
											mBase = m.M
											v136 = m.ExcPending
											if v136 != 0 {
												return int32(0)
											} else {
												if v135 != 0 {
													v137 = int32(1)
												} else {
													v137 = int32(-1)
												}
												v138 = v137
												return v138
											}
										}
									} else {
										v101 = F_ProcessReply(m, l0)
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											return int32(0)
										} else {
											switch v101 + int32(323) {
											case 0:
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-323)
												return int32(-1)
											case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
												if v117 == int32(0) {
													return int32(2)
												} else {
													F_WOLFSSL_ERROR_LINE(m, v117, int32(8544883), int32(4128), int32(8706838), int32(0))
													mBase = m.M
													v127 = m.ExcPending
													if v127 != 0 {
														return int32(0)
													} else {
														return int32(-1)
													}
												}
											case 15:
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
												v111 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v111)
												v135 = F_wolfSSL_clear(m, l0)
												mBase = m.M
												v136 = m.ExcPending
												if v136 != 0 {
													return int32(0)
												} else {
													if v135 != 0 {
														v137 = int32(1)
													} else {
														v137 = int32(-1)
													}
													v138 = v137
													return v138
												}
											default:
												if v101 == int32(-125) {
													v138 = int32(-1)
													return v138
												} else {
													if v101 != int32(-343) {
														v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
														if v117 == int32(0) {
															return int32(2)
														} else {
															F_WOLFSSL_ERROR_LINE(m, v117, int32(8544883), int32(4128), int32(8706838), int32(0))
															mBase = m.M
															v127 = m.ExcPending
															if v127 != 0 {
																return int32(0)
															} else {
																return int32(-1)
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
														v111 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v111)
														v135 = F_wolfSSL_clear(m, l0)
														mBase = m.M
														v136 = m.ExcPending
														if v136 != 0 {
															return int32(0)
														} else {
															if v135 != 0 {
																v137 = int32(1)
															} else {
																v137 = int32(-1)
															}
															v138 = v137
															return v138
														}
													}
												}
											}
										}
									}
								}
							} else {
								if v38&int32(33554432) == int32(0) {
									return int32(2)
								} else {
									v49 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v49)
									v53 = v49
									v54 = v49
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									if v56&int32(92274688) == int32(0) {
										v63 = F_SendAlert(m, l0, int32(1), int32(0))
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v63
											if v63 != int32(-327) {
												v69 = v63
											} else {
												v69 = int32(0)
											}
											if v69 == int32(0) {
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v72 | int32(67108864)
											} else {
											}
											if v63 < int32(0) {
												F_WOLFSSL_ERROR_LINE(m, v63, int32(8544883), int32(4083), int32(8706838), int32(0))
												mBase = m.M
												v83 = m.ExcPending
												if v83 != 0 {
													return int32(0)
												} else {
													return int32(-1)
												}
											} else {
												v86 = int32(2)
												v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 807, 1))))
												if v87&v86 == int32(0) {
													v138 = v86
													return v138
												} else {
													v92 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v92)
													v135 = F_wolfSSL_clear(m, l0)
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														return int32(0)
													} else {
														if v135 != 0 {
															v137 = int32(1)
														} else {
															v137 = int32(-1)
														}
														v138 = v137
														return v138
													}
												}
											}
										}
									} else {
										if v56&int32(100663296) != int32(67108864) {
											if v54 == int32(0) {
												v138 = v53
												return v138
											} else {
												v135 = F_wolfSSL_clear(m, l0)
												mBase = m.M
												v136 = m.ExcPending
												if v136 != 0 {
													return int32(0)
												} else {
													if v135 != 0 {
														v137 = int32(1)
													} else {
														v137 = int32(-1)
													}
													v138 = v137
													return v138
												}
											}
										} else {
											v101 = F_ProcessReply(m, l0)
											mBase = m.M
											v102 = m.ExcPending
											if v102 != 0 {
												return int32(0)
											} else {
												switch v101 + int32(323) {
												case 0:
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-323)
													return int32(-1)
												case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
													if v117 == int32(0) {
														return int32(2)
													} else {
														F_WOLFSSL_ERROR_LINE(m, v117, int32(8544883), int32(4128), int32(8706838), int32(0))
														mBase = m.M
														v127 = m.ExcPending
														if v127 != 0 {
															return int32(0)
														} else {
															return int32(-1)
														}
													}
												case 15:
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
													v111 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v111)
													v135 = F_wolfSSL_clear(m, l0)
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														return int32(0)
													} else {
														if v135 != 0 {
															v137 = int32(1)
														} else {
															v137 = int32(-1)
														}
														v138 = v137
														return v138
													}
												default:
													if v101 == int32(-125) {
														v138 = int32(-1)
														return v138
													} else {
														if v101 != int32(-343) {
															v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
															if v117 == int32(0) {
																return int32(2)
															} else {
																F_WOLFSSL_ERROR_LINE(m, v117, int32(8544883), int32(4128), int32(8706838), int32(0))
																mBase = m.M
																v127 = m.ExcPending
																if v127 != 0 {
																	return int32(0)
																} else {
																	return int32(-1)
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
															v111 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))) = uint8(v111)
															v135 = F_wolfSSL_clear(m, l0)
															mBase = m.M
															v136 = m.ExcPending
															if v136 != 0 {
																return int32(0)
															} else {
																if v135 != 0 {
																	v137 = int32(1)
																} else {
																	v137 = int32(-1)
																}
																v138 = v137
																return v138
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
func F_wolfSSL_state(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
		return v6
	}
}
func F_wolfSSL_strnstr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	v6 = F_strlen(m, l1)
	mBase = m.M
	if v6 == int32(0) {
		v60 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v60
L2:
	;
	if base.Ui32(l2) < base.Ui32(v6) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v60 = int32(0)
	goto L1
L4:
	;
	v10 = l0
	v12 = l2
	goto L5
L5:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	if v15 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L6:
	;
	goto L3
L7:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v18 == v15 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v20 = int32(0)
	if v6 == v20 {
		v44 = v20
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	v49 = int32(1)
	v52 = v12 - v49
	if base.Ui32(v6) <= base.Ui32(v52) {
		v10 = v10 + v49
		v12 = v52
		goto L5
	} else {
		goto L21
	}
L11:
	;
	if v44 == int32(0) {
		v60 = v10
		goto L1
	} else {
		goto L20
	}
L12:
	;
	goto L11
L13:
	;
	v25 = v10
	v26 = l1
	v27 = v6
	goto L14
L14:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v31 == v32 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v44 = v31 - v32
	goto L12
L16:
	;
	v34 = int32(1)
	v39 = v27 - v34
	if v39 != 0 {
		v25 = v25 + v34
		v26 = v26 + v34
		v27 = v39
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v44 = v20
	goto L12
L20:
	;
	goto L10
L21:
	;
	goto L6
}
func F_wolfSSL_total_renegotiations(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4500, 4)))
		return v6
	}
}
func F_wolfSSL_use_PrivateKey_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v11 = int32(1)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		v22 = F_ProcessBuffer(m, v10, l1, l2, l3, v11, l0, v8+int32(12), int32(0), int32(base.Ui32(v15^int32(-1))>>(uint(int32(11))%32))&v11, l0)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v27 = v22
			m.G0 = v8 + int32(16)
			return v27
		}
	} else {
		v27 = int32(-173)
		m.G0 = v8 + int32(16)
		return v27
	}
}
func F_wolfSSL_use_old_poly(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v3&int32(-32769) | l1<<(uint(int32(15))%32)&int32(32768)
	return int32(0)
}
func F_wolfSSL_version(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v2 = int32(0)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v4 != int32(254) {
		if v4 != int32(3) {
			v28 = v2
			return v28
		} else {
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if base.Ui32(int32(5)) <= base.Ui32(v9) {
				v28 = v2
				return v28
			} else {
				return v9 | int32(768)
			}
		}
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
		if base.Ui32(v15) <= base.Ui32(int32(251)) {
			v28 = v2
		} else {
			v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v15+int32(4))&int32(255)<<(uint(int32(1))%32)+int32(15930860))), 0, 2))))
			v28 = v26
		}
		return v28
	}
}
func F_wolfssl_dhparams_read_pem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v62 int32
	_ = v62
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v166 int32
	_ = v166
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v5
	v19 = F_PemToDer(m, l1, l2, int32(3), v9+int32(8), v5, v5, v5)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if l1 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L2:
	;
	v243 = int32(1)
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if int32(0) <= v19 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v28 = int32(0)
	v31 = F_PemToDer(m, l1, l2, int32(26), v9+int32(8), v28, v28, v28)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v31 != 0 {
		v243 = v5
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v41 = F_wc_LockMutex(m, int32(18998096))
	mBase = m.M
	if v41 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v92 == int32(162) {
		goto L32
	} else {
		goto L33
	}
L9:
	;
	goto L15
L10:
	;
	v92 = int32(-106)
	goto L11
L11:
	;
	goto L8
L12:
	;
	v87 = F_wc_UnLockMutex(m, int32(18998096))
	mBase = m.M
	v92 = v85
	goto L11
L13:
	;
	if v62 == int32(0) {
		v85 = int32(-192)
		goto L12
	} else {
		goto L22
	}
L15:
	;
	goto L16
L16:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
	goto L13
L22:
	;
	goto L24
L24:
	;
	goto L25
L25:
	;
	goto L27
L27:
	;
	goto L28
L28:
	;
	goto L30
L30:
	;
	goto L31
L31:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 172, 4)))
	v85 = v79
	goto L12
L32:
	;
	v95 = int32(150995451)
	goto L34
L33:
	;
	v95 = v92
	goto L34
L34:
	;
	v96 = int32(0)
	if v96 <= v92 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v99 = v95
	goto L37
L36:
	;
	v99 = v96
	goto L37
L37:
	;
	v101 = v99 & int32(16777215)
	if base.B2i32(base.Ui32(int32(4)) <= base.Ui32(v101-int32(507)))&base.B2i32(v101 != int32(162)) != 0 {
		goto L2
	} else {
		goto L38
	}
L38:
	;
	v110 = int32(0) - v99
	if base.Ui32(v99-int32(1000)) < base.Ui32(int32(9)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v115 = v110
	goto L41
L40:
	;
	v115 = v99
	goto L41
L41:
	;
	if base.Ui32(v99-int32(97)) < base.Ui32(int32(203)) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v120 = v110
	goto L44
L43:
	;
	v120 = v115
	goto L44
L44:
	;
	if base.Ui32(v99-int32(301)) < base.Ui32(int32(217)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v125 = v110
	goto L47
L46:
	;
	v125 = v120
	goto L47
L47:
	;
	if v125 != int32(507) {
		goto L2
	} else {
		goto L48
	}
L48:
	;
	goto L49
L49:
	;
	F_wc_RemoveErrorNode(m, int32(-1))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L3
	} else {
		goto L51
	}
L50:
	;
	goto L2
L51:
	;
	v145 = F_wc_LockMutex(m, int32(18998096))
	mBase = m.M
	if v145 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v196 == int32(162) {
		goto L76
	} else {
		goto L77
	}
L53:
	;
	goto L59
L54:
	;
	v196 = int32(-106)
	goto L55
L55:
	;
	goto L52
L56:
	;
	v191 = F_wc_UnLockMutex(m, int32(18998096))
	mBase = m.M
	v196 = v189
	goto L55
L57:
	;
	if v166 == int32(0) {
		v189 = int32(-192)
		goto L56
	} else {
		goto L66
	}
L59:
	;
	goto L60
L60:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
	goto L57
L66:
	;
	goto L68
L68:
	;
	goto L69
L69:
	;
	goto L71
L71:
	;
	goto L72
L72:
	;
	goto L74
L74:
	;
	goto L75
L75:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 172, 4)))
	v189 = v183
	goto L56
L76:
	;
	v199 = int32(150995451)
	goto L78
L77:
	;
	v199 = v196
	goto L78
L78:
	;
	v200 = int32(0)
	if v200 <= v196 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v203 = v199
	goto L81
L80:
	;
	v203 = v200
	goto L81
L81:
	;
	v205 = v203 & int32(16777215)
	if base.B2i32(base.Ui32(int32(4)) <= base.Ui32(v205-int32(507)))&base.B2i32(v205 != int32(162)) != 0 {
		goto L2
	} else {
		goto L82
	}
L82:
	;
	v214 = int32(0) - v203
	if base.Ui32(v203-int32(1000)) < base.Ui32(int32(9)) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v219 = v214
	goto L85
L84:
	;
	v219 = v203
	goto L85
L85:
	;
	if base.Ui32(v203-int32(97)) < base.Ui32(int32(203)) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v224 = v214
	goto L88
L87:
	;
	v224 = v219
	goto L88
L88:
	;
	if base.Ui32(v203-int32(301)) < base.Ui32(int32(217)) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v229 = v214
	goto L91
L90:
	;
	v229 = v224
	goto L91
L91:
	;
	if v229 == int32(507) {
		goto L49
	} else {
		goto L92
	}
L92:
	;
	goto L50
L93:
	;
	v251 = int32(0)
	if v243 == v251 {
		v328 = v251
		goto L97
	} else {
		goto L98
	}
L94:
	;
	if l3 == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	F_wolfSSL_Free(m, l1)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L3
	} else {
		goto L96
	}
L96:
	;
	goto L93
L97:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v331 != 0 {
		goto L128
	} else {
		goto L129
	}
L98:
	;
	if l0 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 8, 4)))
	v264 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v264
	if v263 <= v264 {
		goto L107
	} else {
		goto L108
	}
L100:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v254 != 0 {
		v260 = v254
		goto L99
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v256 = F_wolfSSL_DH_new(m)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L3
	} else {
		goto L104
	}
L103:
	;
	goto L102
L104:
	;
	if v256 == int32(0) {
		v328 = v251
		goto L97
	} else {
		goto L105
	}
L105:
	;
	v260 = v256
	goto L99
L106:
	;
	if l0 != 0 {
		goto L125
	} else {
		goto L126
	}
L107:
	;
	if l0 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L108:
	;
	if v262 == int32(0) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 20, 4)))
	if v270 == int32(0) {
		goto L107
	} else {
		goto L110
	}
L110:
	;
	v274 = v9 + int32(12)
	v277 = m.G0
	v279 = v277 - int32(112)
	m.G0 = v279
	v281 = int32(-173)
	if v262 == int32(0) {
		v303 = v281
		goto L112
	} else {
		goto L113
	}
L111:
	;
	if v303 != 0 {
		goto L116
	} else {
		goto L117
	}
L112:
	;
	m.G0 = v279 + int32(112)
	goto L111
L113:
	;
	if v274 == int32(0) {
		v303 = v281
		goto L112
	} else {
		goto L114
	}
L114:
	;
	if v270 == int32(0) {
		v303 = v281
		goto L112
	} else {
		goto L115
	}
L115:
	;
	base.MemoryFill(m, v279, int32(0), int32(112))
	v291 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 80, 1))) = uint8(v291)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 52, 1))) = uint8(v291)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 36, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 64, 4))) = v270 + int32(2060)
	v302 = F_GetASN_Items(m, int32(15940704), v279, int32(4), int32(1), v262, v274, v263)
	mBase = m.M
	v303 = v302
	goto L112
L116:
	;
	goto L118
L117:
	;
	v308 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 24, 1))) = uint8(v308)
	v311 = F_SetDhExternal_ex(m, v260, int32(29))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L3
	} else {
		goto L119
	}
L118:
	;
	goto L107
L119:
	;
	if v311 == int32(1) {
		goto L106
	} else {
		goto L120
	}
L120:
	;
	goto L118
L121:
	;
	F_wolfSSL_DH_free(m, v260)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L3
	} else {
		goto L124
	}
L122:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v260 != v320 {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v328 = int32(0)
	goto L97
L124:
	;
	v328 = int32(0)
	goto L97
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v260
	goto L127
L126:
	;
	goto L127
L127:
	;
	v328 = v260
	goto L97
L128:
	;
	F_FreeDer(m, v9+int32(8))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L3
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	m.G0 = v9 + int32(16)
	return v328
L131:
	;
	goto L130
}
func F_wolfssl_dns_entry_othername_to_gn(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279, v279__h uint64
	_, _ = v279, v279__h
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v3
	v21 = F_wolfSSL_d2i_ASN1_OBJECT(m, v3, v11+int32(12), v15)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v405
L2:
	;
	return int32(0)
L3:
	;
	if v21 == int32(0) {
		v405 = v3
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v30 = v11 + int32(8)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v35 = v33 - v27 + v15
	v36 = int32(0)
	v45 = int32(-140)
	if v27 == v36 {
		v242 = v45
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 1))))
	if v348&int32(2) != 0 {
		goto L81
	} else {
		goto L82
	}
L6:
	;
	v343 = v338
	v344 = int32(0)
	goto L5
L7:
	;
	v338 = int32(0)
	goto L6
L8:
	;
	if v242 < int32(0) {
		goto L7
	} else {
		goto L51
	}
L9:
	;
	goto L8
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v50 = v48 + int32(1)
	if base.Ui32(v35) < base.Ui32(v50) {
		v242 = v45
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v48)), 0, 1))))
	if v53 != int32(160) {
		v242 = v45
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v56 = v48 + int32(2)
	if base.Ui32(v35) < base.Ui32(v56) {
		v242 = v45
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v50)), 0, 1))))
	v60 = base.I32_extend8_s(v59)
	if int32(0) <= v60 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if base.Ui32(v35) < base.Ui32(v204+v206) {
		v242 = v45
		goto L9
	} else {
		goto L42
	}
L15:
	;
	v204 = v59
	v206 = v56
	goto L14
L16:
	;
	goto L17
L17:
	;
	v64 = v59 & int32(127)
	if v60 != int32(-128) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	if v187 < int32(0) {
		v242 = v45
		goto L9
	} else {
		goto L40
	}
L19:
	;
	v87 = int32(3)
	v88 = v59 & v87
	if base.Ui32(v87) <= base.Ui32(v64-int32(1)) {
		goto L30
	} else {
		goto L31
	}
L20:
	;
	v83 = v48 + int32(3)
	if base.Ui32(v35) < base.Ui32(v83) {
		v242 = v45
		goto L9
	} else {
		goto L28
	}
L21:
	;
	if v64 == int32(1) {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	v77 = v36
	goto L23
L23:
	;
	v78 = v56 + v64
	if base.Ui32(v35) < base.Ui32(v78) {
		v242 = v45
		goto L9
	} else {
		goto L26
	}
L24:
	;
	if base.Ui32(int32(4)) < base.Ui32(v64) {
		v242 = v45
		goto L9
	} else {
		goto L25
	}
L25:
	;
	v77 = int32(1) << (uint(v64<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L23
L26:
	;
	if v64 != 0 {
		v85 = v77
		v86 = v78
		goto L19
	} else {
		goto L27
	}
L27:
	;
	v187 = int32(0)
	v189 = v56
	v192 = v77
	goto L18
L28:
	;
	v85 = int32(128)
	v86 = v83
	goto L19
L29:
	;
	v187 = v173
	v189 = v86
	v192 = v85
	goto L18
L30:
	;
	v95 = v59 & int32(124)
	v98 = v48 + v95 + int32(2)
	v104 = v95
	goto L33
L31:
	;
	v136 = int32(0)
	v138 = v56
	goto L32
L32:
	;
	v151 = v136
	v152 = v27 + v138
	v157 = v88
	goto L37
L33:
	;
	v114 = v104 - int32(4)
	if v114 != 0 {
		v104 = v114
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v98-int32(4))), 0, 4)))
	v124 = int32(8)
	v128 = int32(base.Ui32((v118^base.I32_rotr(v118, int32(16)))&int32(-16711936))>>(uint(v124)%32)) ^ base.I32_rotr(v118, v124)
	if v88 == int32(0) {
		v173 = v128
		goto L29
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	v136 = v128
	v138 = v98
	goto L32
L37:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	v163 = v160 | v151<<(uint(int32(8))%32)
	v164 = int32(1)
	v167 = v157 - v164
	if v167 != 0 {
		v151 = v163
		v152 = v152 + v164
		v157 = v167
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v173 = v163
	goto L29
L39:
	;
	goto L38
L40:
	;
	if base.Ui32(v187) < base.Ui32(v192) {
		v242 = v45
		goto L9
	} else {
		goto L41
	}
L41:
	;
	v204 = v187
	v206 = v189
	goto L14
L42:
	;
	if v204 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(4))), 0, 4))) = v204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v206
	v242 = v204
	goto L9
L44:
	;
	goto L43
L45:
	;
	goto L46
L46:
	;
	goto L50
L50:
	;
	goto L43
L51:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v248 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L2
	} else {
		goto L52
	}
L52:
	;
	if v248 == int32(0) {
		goto L7
	} else {
		goto L53
	}
L53:
	;
	v252 = int32(0)
	base.MemoryFill(m, v248, v252, int32(88))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 68, 4))) = int32(16)
	v258 = v35 - v246
	if v27 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v306 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L2
	} else {
		goto L75
	}
L55:
	;
	v259 = v252
	goto L57
L56:
	;
	v259 = v258
	goto L57
L57:
	;
	if v259 != 0 {
		goto L54
	} else {
		goto L58
	}
L58:
	;
	v260 = v27 + v246
	if v258 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v263 = F_strlen(m, v260)
	mBase = m.M
	if v263 < int32(0) {
		goto L54
	} else {
		goto L62
	}
L60:
	;
	v266 = v258
	goto L61
L61:
	;
	if base.Ui32(int32(64)) <= base.Ui32(v266) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v266 = v263
	goto L61
L63:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 84, 1))) = uint8(v294)
	if v27 != 0 {
		goto L69
	} else {
		goto L70
	}
L64:
	;
	v271 = F_wolfSSL_Malloc(m, v266+int32(1))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L2
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v279, v279__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v248, int32(48), v279, v279__h)
	base.Simd_p_v128_store(m, v248, int32(32), v279, v279__h)
	base.Simd_p_v128_store(m, v248, int32(16), v279, v279__h)
	v289 = int32(0)
	base.Simd_p_v128_store(m, v248, v289, v279, v279__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 76, 4))) = v248
	v293 = v248
	v294 = v289
	goto L63
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 76, 4))) = v271
	if v271 == int32(0) {
		goto L54
	} else {
		goto L68
	}
L68:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 84, 1))))
	v293 = v271
	v294 = v276 | int32(1)
	goto L63
L69:
	;
	if v266 != 0 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 64, 4))) = v266
	goto L54
L72:
	;
	base.MemoryCopy(m, v293, v260, v266)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 76, 4)))
	v299 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v266)), 0, 1))) = uint8(v299)
	goto L71
L75:
	;
	if v306 == int32(0) {
		v338 = v248
		goto L6
	} else {
		goto L76
	}
L76:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 8))) = int64(0)
	F_wolfssl_asn1_type_free_value(m, v306)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L2
	} else {
		goto L77
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 4, 4))) = v248
	F_wolfSSL_GENERAL_NAME_type_free(m, l1)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L2
	} else {
		goto L78
	}
L78:
	;
	v319 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v319
	v323 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L2
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v323
	if v323 == int32(0) {
		v343 = v319
		v344 = v306
		goto L5
	} else {
		goto L80
	}
L80:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 8))) = int64(0)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4))) = v21
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4))) = v306
	v405 = int32(1)
	goto L1
L81:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v351 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4)))
	if v357 != 0 {
		goto L88
	} else {
		goto L89
	}
L84:
	;
	F_wolfSSL_Free(m, v351)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L2
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = int32(0)
	goto L83
L87:
	;
	goto L86
L88:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 32, 1))))
	if v358&int32(1) == int32(0) {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	goto L90
L90:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 1))))
	if v374&int32(1) != 0 {
		goto L96
	} else {
		goto L97
	}
L91:
	;
	F_wolfSSL_Free(m, v357)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L2
	} else {
		goto L95
	}
L92:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 24, 4)))
	if v363 == int32(0) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	F_wolfSSL_Free(m, v363)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L2
	} else {
		goto L94
	}
L94:
	;
	goto L91
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4))) = int32(0)
	goto L90
L96:
	;
	F_wolfSSL_Free(m, v21)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L2
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	if v344 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L98
L100:
	;
	F_wolfssl_asn1_type_free_value(m, v344)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L2
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v383 = int32(0)
	if v343 == v383 {
		v405 = v383
		goto L1
	} else {
		goto L105
	}
L103:
	;
	F_wolfSSL_Free(m, v344)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L2
	} else {
		goto L104
	}
L104:
	;
	goto L102
L105:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 64, 4)))
	if v386 <= int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	F_wolfSSL_Free(m, v343)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L2
	} else {
		goto L111
	}
L107:
	;
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 1))))
	if v389&int32(1) == int32(0) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 76, 4)))
	if v394 == int32(0) {
		goto L106
	} else {
		goto L109
	}
L109:
	;
	F_wolfSSL_Free(m, v394)
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L2
	} else {
		goto L110
	}
L110:
	;
	goto L106
L111:
	;
	v405 = v383
	goto L1
}
func F_wolfssl_local_GetRecordSize(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	if l0 == int32(0) {
		return int32(-173)
	} else {
		if l2 != 0 {
			v8 = int32(0)
			v16 = F_BuildMessage(m, l0, v8, v8, v8, l1, int32(23), v8, int32(1), v8, v8)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if int32(0) <= v16 {
					v56 = v16
					return v56
				} else {
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
					if v22 == int32(2) {
						v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
						v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
						if v28 == int32(9) {
							v31 = v25
						} else {
							v31 = v25 + int32(8)
						}
						v38 = v31
					} else {
						v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
						v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 502, 2))))
						v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
						v38 = v32 + (v33 + v34)
					}
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					return v38 + (l1 + int32(5)) + int32(base.Ui32(v42)>>(uint(int32(19))%32))&int32(8)
				}
			}
		} else {
			v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
			if v51&int32(64) != 0 {
				v54 = int32(13)
			} else {
				v54 = int32(5)
			}
			v56 = v54 + l1
			return v56
		}
	}
}
func F_wolfssl_local_MatchBaseName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	v6 = int32(0)
	if l2 <= v6 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	if l1 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L6
L6:
	;
	if l3 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	if l4 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	goto L15
L15:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v29 == int32(46) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	goto L18
L18:
	;
	switch l0 - int32(1) {
	case 0:
		goto L23
	case 1:
		v147 = l1
		v148 = l2
		goto L22
	default:
		v225 = v6
		goto L19
	case 3:
		goto L24
	}
L19:
	;
	return v225
L20:
	;
	v182 = l4 + int32(1)
	v183 = v172
	v185 = l3
	goto L66
L21:
	;
	if v143 != l4 {
		v225 = v129
		goto L19
	} else {
		goto L65
	}
L22:
	;
	v155 = v148 - l4
	if v155 <= int32(0) {
		goto L61
	} else {
		goto L62
	}
L23:
	;
	v66 = int32(1)
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v67 == int32(46) {
		v101 = v66
		goto L34
	} else {
		goto L35
	}
L24:
	;
	v36 = int32(0)
	if l4 == v36 {
		v60 = v36
		goto L26
	} else {
		goto L27
	}
L25:
	;
	return base.B2i32(v60 == int32(0))
L26:
	;
	goto L25
L27:
	;
	v41 = l1
	v42 = l3
	v43 = l4
	goto L28
L28:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v47 == v48 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v60 = v47 - v48
	goto L26
L30:
	;
	v50 = int32(1)
	v55 = v43 - v50
	if v55 != 0 {
		v41 = v41 + v50
		v42 = v42 + v50
		v43 = v55
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v60 = v36
	goto L26
L34:
	;
	v105 = int32(0)
	v110 = int32(-1)
	goto L46
L35:
	;
	if v67 == int32(64) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	return int32(0)
L37:
	;
	goto L38
L38:
	;
	v80 = int32(1)
	goto L39
L39:
	;
	v85 = v80 + int32(1)
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+l3)), 0, 1))))
	if v87 == int32(64) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if l4 <= v80 {
		v101 = v66
		goto L34
	} else {
		goto L44
	}
L41:
	;
	goto L40
L42:
	;
	if v80 < l4 {
		v80 = v85
		goto L39
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	if l4 == v85 {
		v225 = v6
		goto L19
	} else {
		goto L45
	}
L45:
	;
	v101 = int32(0)
	goto L34
L46:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+l1)), 0, 1))))
	if v115 != int32(64) {
		v124 = v110
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v129 = int32(0)
	if v124 <= v129 {
		v225 = v129
		goto L19
	} else {
		goto L52
	}
L48:
	;
	v127 = v105 + int32(1)
	if l2 != v127 {
		v105 = v127
		v110 = v124
		goto L46
	} else {
		goto L51
	}
L49:
	;
	v118 = int32(0)
	if base.B2i32(v118 <= v110) == v118 {
		v124 = v105
		goto L48
	} else {
		goto L50
	}
L50:
	;
	return int32(0)
L51:
	;
	goto L47
L52:
	;
	if v124 == l2-int32(1) {
		v225 = v129
		goto L19
	} else {
		goto L53
	}
L53:
	;
	if v101 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v138 = l1 + v124 + int32(1)
	goto L56
L55:
	;
	v138 = l1
	goto L56
L56:
	;
	if v101 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v142 = v124 ^ int32(-1)
	goto L59
L58:
	;
	v142 = int32(0)
	goto L59
L59:
	;
	v143 = v142 + l2
	if v67 != int32(46) {
		goto L21
	} else {
		goto L60
	}
L60:
	;
	v147 = v138
	v148 = v143
	goto L22
L61:
	;
	v172 = v155 + v147
	goto L20
L62:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v158 == int32(46) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v147-int32(1))), 0, 1))))
	if v164 == int32(46) {
		goto L61
	} else {
		goto L64
	}
L64:
	;
	return int32(0)
L65:
	;
	v172 = v138
	goto L20
L66:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	if base.Ui32(v191-int32(65)) < base.Ui32(int32(26)) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	v225 = v210
	goto L19
L68:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	if base.Ui32(v199-int32(65)) < base.Ui32(int32(26)) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	v198 = v191 | int32(32)
	goto L71
L70:
	;
	v198 = v191
	goto L71
L71:
	;
	goto L68
L72:
	;
	if v198 != v206 {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v206 = v199 | int32(32)
	goto L75
L74:
	;
	v206 = v199
	goto L75
L75:
	;
	goto L72
L76:
	;
	return int32(0)
L77:
	;
	goto L78
L78:
	;
	v210 = int32(1)
	v216 = v182 - v210
	if v210 < v216 {
		v182 = v216
		v183 = v183 + v210
		v185 = v185 + v210
		goto L66
	} else {
		goto L79
	}
L79:
	;
	goto L67
}
func F_wolfssl_local_MatchIpSubnet(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	v5 = int32(0)
	if l3 <= v5 {
		v96 = v5
	} else {
		if l1 <= int32(0) {
			v96 = v5
		} else {
			if l0 == int32(0) {
				v96 = v5
			} else {
				if l2 == int32(0) {
					v96 = v5
				} else {
					if l3 != l1<<(uint(int32(1))%32) {
						v96 = v5
					} else {
						if base.Ui32(int32(4)) <= base.Ui32(l1) {
							v25 = l1 & int32(2147483644)
							v30 = l2
							v31 = l0
							v32, v32__h = 0x0, 0x0
							v33 = v25
							for {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v30)), 0, 4)))
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
								v45, v45__h = base.Simd_p_fx43(m, v35&(v36^v37), v32, v32__h, 0x0, 0x0)
								v46 = int32(4)
								v51 = v33 - v46
								if v51 != 0 {
									v30 = v30 + v46
									v31 = v31 + v46
									v32, v32__h = v45, v45__h
									v33 = v51
									continue
								} else {
									break
								}
								break
							}
							v52 = int32(31)
							__sv1, __sv1__h = base.Simd_p_fx44(m, v45, v45__h)
							v60 = (base.Simd_p_v128_any_true(__sv1, __sv1__h) ^ int32(-1)) & int32(1)
							if l1 == v25 {
								v96 = v60
							} else {
								v65 = v25
								v66 = v60
								v74 = v65
								v75 = v66
								for {
									v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+(l1+l2))), 0, 1))))
									v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v74)), 0, 1))))
									v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v74)), 0, 1))))
									if v81&(v83^v85) != 0 {
										v88 = int32(0)
									} else {
										v88 = v75
									}
									v90 = v74 + int32(1)
									if l1 != v90 {
										v74 = v90
										v75 = v88
										continue
									} else {
										break
									}
									break
								}
								v96 = v88
							}
						} else {
							v65 = int32(0)
							v66 = int32(1)
							v74 = v65
							v75 = v66
							for {
								v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+(l1+l2))), 0, 1))))
								v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v74)), 0, 1))))
								v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v74)), 0, 1))))
								if v81&(v83^v85) != 0 {
									v88 = int32(0)
								} else {
									v88 = v75
								}
								v90 = v74 + int32(1)
								if l1 != v90 {
									v74 = v90
									v75 = v88
									continue
								} else {
									break
								}
								break
							}
							v96 = v88
						}
					}
				}
			}
		}
	}
	return v96
}
