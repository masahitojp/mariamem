package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_WOLFSSL_ERROR_LINE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	v6 = m.G0
	v8 = v6 - int32(128)
	m.G0 = v8
	v13 = F___pthread_mutex_lock(m, int32(18995920))
	mBase = m.M
	if v13 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = l0
		v22 = F_snprintf(m, v8+int32(48), int32(80), int32(8697105), v8+int32(32))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			m.G0 = v8 + int32(128)
			return
		}
	} else {
		if l0&int32(-5) != int32(-327) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = l2
			v31 = l0 >> (uint(int32(31)) % 32)
			v33 = l0 ^ v31 - v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v33
			v41 = F_snprintf(m, v8+int32(48), int32(80), int32(8505913), v8+int32(16))
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return
			} else {
				v45 = F_wc_AddErrorNode(m, v33, l2, v8+int32(48), l3)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return
				} else {
					v59 = F___pthread_mutex_unlock(m, int32(18995920))
					mBase = m.M
					m.G0 = v8 + int32(128)
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l0
			v52 = F_snprintf(m, v8+int32(48), int32(80), int32(8697105), v8)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return
			} else {
				v59 = F___pthread_mutex_unlock(m, int32(18995920))
				mBase = m.M
				m.G0 = v8 + int32(128)
				return
			}
		}
	}
}
func F_wolfSSL_BioSend(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
	if v5 == int32(0) {
		return int32(-1)
	} else {
		v10 = F_wolfSSL_BIO_write(m, v5, l1, l2)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if int32(0) < v10 {
				v36 = v10
				return v36
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 1))))
				if v17 == int32(2) {
					v36 = v10
					return v36
				} else {
					if v10 != int32(-1) {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
						v29 = int32(20)
						if v28&v29 == v29 {
							v33 = int32(-2)
						} else {
							v33 = int32(-1)
						}
						v36 = v33
						return v36
					} else {
						if v17 != int32(5) {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
							v29 = int32(20)
							if v28&v29 == v29 {
								v33 = int32(-2)
							} else {
								v33 = int32(-1)
							}
							v36 = v33
							return v36
						} else {
							return int32(-2)
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CertDebugging_ON(m *base.Module) int32 {
	return int32(-174)
}
func F_wolfSSL_CertManagerEnableCRL(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	v4, v4__h = 0x0, 0x0
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v9 != 0 {
			v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
			v58 = int32(1)
			v59 = v57 | v58
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v59)
			if l1&v58 != 0 {
				v64 = v57 | int32(3)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v64)
			} else {
			}
			return int32(1)
		} else {
			v11 = F_wolfSSL_Malloc(m, int32(44))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v11
				if v11 == int32(0) {
					return int32(-125)
				} else {
					v20 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v20
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = int64(0)
					v24, v24__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v11, int32(16), v24, v24__h)
					base.Simd_p_v128_store(m, v11, v20, v4, v4__h)
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					if l0 != 0 {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						v33 = v31
					} else {
						v33 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4))) = v33
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 8))) = int64(0)
					v41 = F_wc_InitMutex(m, v29+int32(12))
					mBase = m.M
					if v41 != 0 {
						v45 = int32(-106)
					} else {
						v42 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4))) = v42
						v45 = v42
					}
					if v45 == int32(0) {
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
						v58 = int32(1)
						v59 = v57 | v58
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v59)
						if l1&v58 != 0 {
							v64 = v57 | int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v64)
						} else {
						}
						return int32(1)
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						F_FreeCRL(m, v48, int32(1))
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v52 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v52
							return v52
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CertManagerLoadCABuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v5 = int32(0)
	v8 = F_wolfSSL_CertManagerLoadCABufferType(m, l0, l1, l2, l3, v5, v5, int32(1))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F_wolfSSL_ED25519_generate_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v111 int32
	_ = v111
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v115 int32
	_ = v115
	var v118, v118__h uint64
	_, _ = v118, v118__h
	var v122, v122__h uint64
	_, _ = v122, v122__h
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v147 int32
	_ = v147
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(128)
	m.G0 = v11
	if l0 == v5 {
		v197 = v5
		m.G0 = v11 + int32(128)
		return v197
	} else {
		if l1 == int32(0) {
			v197 = v5
			m.G0 = v11 + int32(128)
			return v197
		} else {
			if l3 == int32(0) {
				v197 = v5
				m.G0 = v11 + int32(128)
				return v197
			} else {
				if l2 == int32(0) {
					v197 = v5
					m.G0 = v11 + int32(128)
					return v197
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if base.Ui32(v21) < base.Ui32(int32(64)) {
						v197 = v5
						m.G0 = v11 + int32(128)
						return v197
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						if base.Ui32(v24) < base.Ui32(int32(32)) {
							v197 = v5
							m.G0 = v11 + int32(128)
							return v197
						} else {
							v28 = v11 + int32(112)
							v31 = F_wc_InitRng(m, v28)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return int32(0)
							} else {
								if v31 == int32(0) {
									v67 = v28
									v69 = v11 + int32(8)
									if v69 == int32(0) {
										v77 = int32(-173)
									} else {
										v73 = int32(0)
										base.MemoryFill(m, v69, v73, int32(104))
										v77 = v73
									}
									if v77 == int32(0) {
										v83 = F_wc_ed25519_make_key(m, v67, int32(32), v11+int32(8))
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return int32(0)
										} else {
											if v83 == int32(0) {
												v88 = v11 + int32(8)
												v91 = int32(-173)
												if v88 == int32(0) {
													v151 = v91
													v155 = v151
												} else {
													if l1 == int32(0) {
														v151 = v91
														v155 = v151
													} else {
														if l0 == int32(0) {
															v151 = v91
															v155 = v151
														} else {
															v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 1))))
															if v98&int32(1) == int32(0) {
																v151 = v91
																v155 = v151
															} else {
																v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																v104 = int32(64)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v104
																if base.Ui32(v103) < base.Ui32(v104) {
																	v155 = int32(-132)
																} else {
																	v111 = int32(48)
																	v115 = int32(32)
																	v123 = int32(0)
																	v110, v110__h, v114, v114__h, v118, v118__h, v122, v122__h = base.Simd_p_fx729(m, v88, l0, v111, v115, v123)
																	if l2 == v123 {
																		v151 = v91
																		v155 = v151
																	} else {
																		if l3 == int32(0) {
																			v151 = v91
																			v155 = v151
																		} else {
																			v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																			if base.Ui32(v129) <= base.Ui32(int32(31)) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(32)
																				v155 = int32(-132)
																			} else {
																				v135 = int32(0)
																				v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 1))))
																				if v136&int32(2) == v135 {
																					v151 = v135
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(32)
																					v143 = int32(16)
																					v147 = int32(0)
																					v144, v144__h, v148, v148__h = base.Simd_p_fx51(m, v88, v143, l2, v147)
																					v151 = v135
																				}
																				v155 = v151
																			}
																		}
																	}
																}
															}
														}
													}
												}
												v158 = base.B2i32(v155 == int32(0))
											} else {
												v158 = v5
											}
											v160 = v11 + int32(8)
											if v160 != 0 {
												v163 = base.AtomicFence(m)
												v165 = v160 & int32(3)
												if v165 == int32(0) {
													base.MemoryFill(m, v160, int32(0), int32(104))
												} else {
													v172 = int32(4) - v165
													if v172 != 0 {
														base.MemoryFill(m, v160, int32(0), v172)
													} else {
													}
													v175 = v160 + v172
													v176 = int32(0)
													base.MemoryFill(m, v175, v176, int32(100))
													if v165 == v176 {
													} else {
														if v165 == int32(0) {
														} else {
															base.MemoryFill(m, v175+int32(100), int32(0), v165)
														}
													}
												}
												v189 = base.AtomicFence(m)
											} else {
											}
											v193 = v158
											if v31 != 0 {
												v197 = v193
												m.G0 = v11 + int32(128)
												return v197
											} else {
												v194 = F_wc_FreeRng(m, v67)
												mBase = m.M
												v195 = m.ExcPending
												if v195 != 0 {
													return int32(0)
												} else {
													v197 = v193
													m.G0 = v11 + int32(128)
													return v197
												}
											}
										}
									} else {
										v193 = v5
										if v31 != 0 {
											v197 = v193
											m.G0 = v11 + int32(128)
											return v197
										} else {
											v194 = F_wc_FreeRng(m, v67)
											mBase = m.M
											v195 = m.ExcPending
											if v195 != 0 {
												return int32(0)
											} else {
												v197 = v193
												m.G0 = v11 + int32(128)
												return v197
											}
										}
									}
								} else {
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
									if v40 != 0 {
										v67 = int32(18995684)
										v69 = v11 + int32(8)
										if v69 == int32(0) {
											v77 = int32(-173)
										} else {
											v73 = int32(0)
											base.MemoryFill(m, v69, v73, int32(104))
											v77 = v73
										}
										if v77 == int32(0) {
											v83 = F_wc_ed25519_make_key(m, v67, int32(32), v11+int32(8))
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												return int32(0)
											} else {
												if v83 == int32(0) {
													v88 = v11 + int32(8)
													v91 = int32(-173)
													if v88 == int32(0) {
														v151 = v91
														v155 = v151
													} else {
														if l1 == int32(0) {
															v151 = v91
															v155 = v151
														} else {
															if l0 == int32(0) {
																v151 = v91
																v155 = v151
															} else {
																v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 1))))
																if v98&int32(1) == int32(0) {
																	v151 = v91
																	v155 = v151
																} else {
																	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																	v104 = int32(64)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v104
																	if base.Ui32(v103) < base.Ui32(v104) {
																		v155 = int32(-132)
																	} else {
																		v111 = int32(48)
																		v115 = int32(32)
																		v123 = int32(0)
																		v110, v110__h, v114, v114__h, v118, v118__h, v122, v122__h = base.Simd_p_fx729(m, v88, l0, v111, v115, v123)
																		if l2 == v123 {
																			v151 = v91
																			v155 = v151
																		} else {
																			if l3 == int32(0) {
																				v151 = v91
																				v155 = v151
																			} else {
																				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																				if base.Ui32(v129) <= base.Ui32(int32(31)) {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(32)
																					v155 = int32(-132)
																				} else {
																					v135 = int32(0)
																					v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 1))))
																					if v136&int32(2) == v135 {
																						v151 = v135
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(32)
																						v143 = int32(16)
																						v147 = int32(0)
																						v144, v144__h, v148, v148__h = base.Simd_p_fx51(m, v88, v143, l2, v147)
																						v151 = v135
																					}
																					v155 = v151
																				}
																			}
																		}
																	}
																}
															}
														}
													}
													v158 = base.B2i32(v155 == int32(0))
												} else {
													v158 = v5
												}
												v160 = v11 + int32(8)
												if v160 != 0 {
													v163 = base.AtomicFence(m)
													v165 = v160 & int32(3)
													if v165 == int32(0) {
														base.MemoryFill(m, v160, int32(0), int32(104))
													} else {
														v172 = int32(4) - v165
														if v172 != 0 {
															base.MemoryFill(m, v160, int32(0), v172)
														} else {
														}
														v175 = v160 + v172
														v176 = int32(0)
														base.MemoryFill(m, v175, v176, int32(100))
														if v165 == v176 {
														} else {
															if v165 == int32(0) {
															} else {
																base.MemoryFill(m, v175+int32(100), int32(0), v165)
															}
														}
													}
													v189 = base.AtomicFence(m)
												} else {
												}
												v193 = v158
												if v31 != 0 {
													v197 = v193
													m.G0 = v11 + int32(128)
													return v197
												} else {
													v194 = F_wc_FreeRng(m, v67)
													mBase = m.M
													v195 = m.ExcPending
													if v195 != 0 {
														return int32(0)
													} else {
														v197 = v193
														m.G0 = v11 + int32(128)
														return v197
													}
												}
											}
										} else {
											v193 = v5
											if v31 != 0 {
												v197 = v193
												m.G0 = v11 + int32(128)
												return v197
											} else {
												v194 = F_wc_FreeRng(m, v67)
												mBase = m.M
												v195 = m.ExcPending
												if v195 != 0 {
													return int32(0)
												} else {
													v197 = v193
													m.G0 = v11 + int32(128)
													return v197
												}
											}
										}
									} else {
										v44 = F___pthread_mutex_lock(m, int32(18995844))
										mBase = m.M
										if v44 != 0 {
											v45 = int32(-106)
										} else {
											v45 = int32(0)
										}
										if v45 == int32(0) {
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
											if v49 != 0 {
												v59 = F___pthread_mutex_unlock(m, int32(18995844))
												mBase = m.M
												v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
												if v62 == int32(0) {
													v197 = v5
													m.G0 = v11 + int32(128)
													return v197
												} else {
													v67 = int32(18995684)
													v69 = v11 + int32(8)
													if v69 == int32(0) {
														v77 = int32(-173)
													} else {
														v73 = int32(0)
														base.MemoryFill(m, v69, v73, int32(104))
														v77 = v73
													}
													if v77 == int32(0) {
														v83 = F_wc_ed25519_make_key(m, v67, int32(32), v11+int32(8))
														mBase = m.M
														v84 = m.ExcPending
														if v84 != 0 {
															return int32(0)
														} else {
															if v83 == int32(0) {
																v88 = v11 + int32(8)
																v91 = int32(-173)
																if v88 == int32(0) {
																	v151 = v91
																	v155 = v151
																} else {
																	if l1 == int32(0) {
																		v151 = v91
																		v155 = v151
																	} else {
																		if l0 == int32(0) {
																			v151 = v91
																			v155 = v151
																		} else {
																			v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 1))))
																			if v98&int32(1) == int32(0) {
																				v151 = v91
																				v155 = v151
																			} else {
																				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																				v104 = int32(64)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v104
																				if base.Ui32(v103) < base.Ui32(v104) {
																					v155 = int32(-132)
																				} else {
																					v111 = int32(48)
																					v115 = int32(32)
																					v123 = int32(0)
																					v110, v110__h, v114, v114__h, v118, v118__h, v122, v122__h = base.Simd_p_fx729(m, v88, l0, v111, v115, v123)
																					if l2 == v123 {
																						v151 = v91
																						v155 = v151
																					} else {
																						if l3 == int32(0) {
																							v151 = v91
																							v155 = v151
																						} else {
																							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																							if base.Ui32(v129) <= base.Ui32(int32(31)) {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(32)
																								v155 = int32(-132)
																							} else {
																								v135 = int32(0)
																								v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 1))))
																								if v136&int32(2) == v135 {
																									v151 = v135
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(32)
																									v143 = int32(16)
																									v147 = int32(0)
																									v144, v144__h, v148, v148__h = base.Simd_p_fx51(m, v88, v143, l2, v147)
																									v151 = v135
																								}
																								v155 = v151
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
																v158 = base.B2i32(v155 == int32(0))
															} else {
																v158 = v5
															}
															v160 = v11 + int32(8)
															if v160 != 0 {
																v163 = base.AtomicFence(m)
																v165 = v160 & int32(3)
																if v165 == int32(0) {
																	base.MemoryFill(m, v160, int32(0), int32(104))
																} else {
																	v172 = int32(4) - v165
																	if v172 != 0 {
																		base.MemoryFill(m, v160, int32(0), v172)
																	} else {
																	}
																	v175 = v160 + v172
																	v176 = int32(0)
																	base.MemoryFill(m, v175, v176, int32(100))
																	if v165 == v176 {
																	} else {
																		if v165 == int32(0) {
																		} else {
																			base.MemoryFill(m, v175+int32(100), int32(0), v165)
																		}
																	}
																}
																v189 = base.AtomicFence(m)
															} else {
															}
															v193 = v158
															if v31 != 0 {
																v197 = v193
																m.G0 = v11 + int32(128)
																return v197
															} else {
																v194 = F_wc_FreeRng(m, v67)
																mBase = m.M
																v195 = m.ExcPending
																if v195 != 0 {
																	return int32(0)
																} else {
																	v197 = v193
																	m.G0 = v11 + int32(128)
																	return v197
																}
															}
														}
													} else {
														v193 = v5
														if v31 != 0 {
															v197 = v193
															m.G0 = v11 + int32(128)
															return v197
														} else {
															v194 = F_wc_FreeRng(m, v67)
															mBase = m.M
															v195 = m.ExcPending
															if v195 != 0 {
																return int32(0)
															} else {
																v197 = v193
																m.G0 = v11 + int32(128)
																return v197
															}
														}
													}
												}
											} else {
												v51 = F_wc_InitRng(m, int32(18995684))
												mBase = m.M
												v52 = m.ExcPending
												if v52 != 0 {
													return int32(0)
												} else {
													if v51 != 0 {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(1)
													}
													v59 = F___pthread_mutex_unlock(m, int32(18995844))
													mBase = m.M
													v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
													if v62 == int32(0) {
														v197 = v5
														m.G0 = v11 + int32(128)
														return v197
													} else {
														v67 = int32(18995684)
														v69 = v11 + int32(8)
														if v69 == int32(0) {
															v77 = int32(-173)
														} else {
															v73 = int32(0)
															base.MemoryFill(m, v69, v73, int32(104))
															v77 = v73
														}
														if v77 == int32(0) {
															v83 = F_wc_ed25519_make_key(m, v67, int32(32), v11+int32(8))
															mBase = m.M
															v84 = m.ExcPending
															if v84 != 0 {
																return int32(0)
															} else {
																if v83 == int32(0) {
																	v88 = v11 + int32(8)
																	v91 = int32(-173)
																	if v88 == int32(0) {
																		v151 = v91
																		v155 = v151
																	} else {
																		if l1 == int32(0) {
																			v151 = v91
																			v155 = v151
																		} else {
																			if l0 == int32(0) {
																				v151 = v91
																				v155 = v151
																			} else {
																				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 1))))
																				if v98&int32(1) == int32(0) {
																					v151 = v91
																					v155 = v151
																				} else {
																					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																					v104 = int32(64)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v104
																					if base.Ui32(v103) < base.Ui32(v104) {
																						v155 = int32(-132)
																					} else {
																						v111 = int32(48)
																						v115 = int32(32)
																						v123 = int32(0)
																						v110, v110__h, v114, v114__h, v118, v118__h, v122, v122__h = base.Simd_p_fx729(m, v88, l0, v111, v115, v123)
																						if l2 == v123 {
																							v151 = v91
																							v155 = v151
																						} else {
																							if l3 == int32(0) {
																								v151 = v91
																								v155 = v151
																							} else {
																								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																								if base.Ui32(v129) <= base.Ui32(int32(31)) {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(32)
																									v155 = int32(-132)
																								} else {
																									v135 = int32(0)
																									v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 1))))
																									if v136&int32(2) == v135 {
																										v151 = v135
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(32)
																										v143 = int32(16)
																										v147 = int32(0)
																										v144, v144__h, v148, v148__h = base.Simd_p_fx51(m, v88, v143, l2, v147)
																										v151 = v135
																									}
																									v155 = v151
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																	v158 = base.B2i32(v155 == int32(0))
																} else {
																	v158 = v5
																}
																v160 = v11 + int32(8)
																if v160 != 0 {
																	v163 = base.AtomicFence(m)
																	v165 = v160 & int32(3)
																	if v165 == int32(0) {
																		base.MemoryFill(m, v160, int32(0), int32(104))
																	} else {
																		v172 = int32(4) - v165
																		if v172 != 0 {
																			base.MemoryFill(m, v160, int32(0), v172)
																		} else {
																		}
																		v175 = v160 + v172
																		v176 = int32(0)
																		base.MemoryFill(m, v175, v176, int32(100))
																		if v165 == v176 {
																		} else {
																			if v165 == int32(0) {
																			} else {
																				base.MemoryFill(m, v175+int32(100), int32(0), v165)
																			}
																		}
																	}
																	v189 = base.AtomicFence(m)
																} else {
																}
																v193 = v158
																if v31 != 0 {
																	v197 = v193
																	m.G0 = v11 + int32(128)
																	return v197
																} else {
																	v194 = F_wc_FreeRng(m, v67)
																	mBase = m.M
																	v195 = m.ExcPending
																	if v195 != 0 {
																		return int32(0)
																	} else {
																		v197 = v193
																		m.G0 = v11 + int32(128)
																		return v197
																	}
																}
															}
														} else {
															v193 = v5
															if v31 != 0 {
																v197 = v193
																m.G0 = v11 + int32(128)
																return v197
															} else {
																v194 = F_wc_FreeRng(m, v67)
																mBase = m.M
																v195 = m.ExcPending
																if v195 != 0 {
																	return int32(0)
																} else {
																	v197 = v193
																	m.G0 = v11 + int32(128)
																	return v197
																}
															}
														}
													}
												}
											}
										} else {
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
											if v62 == int32(0) {
												v197 = v5
												m.G0 = v11 + int32(128)
												return v197
											} else {
												v67 = int32(18995684)
												v69 = v11 + int32(8)
												if v69 == int32(0) {
													v77 = int32(-173)
												} else {
													v73 = int32(0)
													base.MemoryFill(m, v69, v73, int32(104))
													v77 = v73
												}
												if v77 == int32(0) {
													v83 = F_wc_ed25519_make_key(m, v67, int32(32), v11+int32(8))
													mBase = m.M
													v84 = m.ExcPending
													if v84 != 0 {
														return int32(0)
													} else {
														if v83 == int32(0) {
															v88 = v11 + int32(8)
															v91 = int32(-173)
															if v88 == int32(0) {
																v151 = v91
																v155 = v151
															} else {
																if l1 == int32(0) {
																	v151 = v91
																	v155 = v151
																} else {
																	if l0 == int32(0) {
																		v151 = v91
																		v155 = v151
																	} else {
																		v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 1))))
																		if v98&int32(1) == int32(0) {
																			v151 = v91
																			v155 = v151
																		} else {
																			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																			v104 = int32(64)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v104
																			if base.Ui32(v103) < base.Ui32(v104) {
																				v155 = int32(-132)
																			} else {
																				v111 = int32(48)
																				v115 = int32(32)
																				v123 = int32(0)
																				v110, v110__h, v114, v114__h, v118, v118__h, v122, v122__h = base.Simd_p_fx729(m, v88, l0, v111, v115, v123)
																				if l2 == v123 {
																					v151 = v91
																					v155 = v151
																				} else {
																					if l3 == int32(0) {
																						v151 = v91
																						v155 = v151
																					} else {
																						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																						if base.Ui32(v129) <= base.Ui32(int32(31)) {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(32)
																							v155 = int32(-132)
																						} else {
																							v135 = int32(0)
																							v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 1))))
																							if v136&int32(2) == v135 {
																								v151 = v135
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(32)
																								v143 = int32(16)
																								v147 = int32(0)
																								v144, v144__h, v148, v148__h = base.Simd_p_fx51(m, v88, v143, l2, v147)
																								v151 = v135
																							}
																							v155 = v151
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
															v158 = base.B2i32(v155 == int32(0))
														} else {
															v158 = v5
														}
														v160 = v11 + int32(8)
														if v160 != 0 {
															v163 = base.AtomicFence(m)
															v165 = v160 & int32(3)
															if v165 == int32(0) {
																base.MemoryFill(m, v160, int32(0), int32(104))
															} else {
																v172 = int32(4) - v165
																if v172 != 0 {
																	base.MemoryFill(m, v160, int32(0), v172)
																} else {
																}
																v175 = v160 + v172
																v176 = int32(0)
																base.MemoryFill(m, v175, v176, int32(100))
																if v165 == v176 {
																} else {
																	if v165 == int32(0) {
																	} else {
																		base.MemoryFill(m, v175+int32(100), int32(0), v165)
																	}
																}
															}
															v189 = base.AtomicFence(m)
														} else {
														}
														v193 = v158
														if v31 != 0 {
															v197 = v193
															m.G0 = v11 + int32(128)
															return v197
														} else {
															v194 = F_wc_FreeRng(m, v67)
															mBase = m.M
															v195 = m.ExcPending
															if v195 != 0 {
																return int32(0)
															} else {
																v197 = v193
																m.G0 = v11 + int32(128)
																return v197
															}
														}
													}
												} else {
													v193 = v5
													if v31 != 0 {
														v197 = v193
														m.G0 = v11 + int32(128)
														return v197
													} else {
														v194 = F_wc_FreeRng(m, v67)
														mBase = m.M
														v195 = m.ExcPending
														if v195 != 0 {
															return int32(0)
														} else {
															v197 = v193
															m.G0 = v11 + int32(128)
															return v197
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
func F_wolfSSL_GetIOReadCtx(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
		return v6
	}
}
func F_wolfSSL_GetMaxOutputSize(m *base.Module, l0 int32) int32 {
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(-173)
	if l0 == int32(0) {
		v32 = v8
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
		if v11 != int32(16) {
			v32 = v8
		} else {
			if l0 != 0 {
				v18 = int32(16384)
			} else {
				v18 = int32(-173)
			}
			if base.Ui32(v18) < base.Ui32(int32(16385)) {
				v21 = int32(-1)
			} else {
				v21 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v21
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
			v32 = v18&v23 | (v25^int32(-1))&int32(16384)
		}
	}
	m.G0 = v6 + int32(16)
	return v32
}
func F_wolfSSL_GetObjectSize(m *base.Module) int32 {
	return int32(4540)
}
func F_wolfSSL_GetSession(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v5 = F_wolfSSL_GetSessionFromCache(m, l0, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 == int32(0) {
			return int32(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
			if l1 == int32(0) {
			} else {
				if v13 == int32(0) {
				} else {
					base.Simd_p_fx728(m, v13, l1)
				}
			}
			return v13
		}
	}
}
func F_wolfSSL_GetSessionClient(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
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
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 125, 1))))
	if v14&int32(16) != 0 {
		v217 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 - int32(-64)
	return v217
L2:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v17&int32(3) == int32(0) {
		v217 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(l2) < base.Ui32(int32(21)) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v26 = int32(-1)
	goto L6
L5:
	;
	v26 = int32(0)
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v35 = v28&l2 | (v30^int32(-1))&int32(20)
	v36 = int32(0)
	v38 = m.G0
	v40 = v38 - int32(96)
	m.G0 = v40
	v44 = F_wc_InitMd5_ex(m, v40, v36, int32(-2))
	mBase = m.M
	if v44 == v36 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v52 != 0 {
		v217 = v4
		goto L1
	} else {
		goto L14
	}
L8:
	;
	v47 = F_wc_Md5Update(m, v40, l1, v35)
	mBase = m.M
	if v47 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v52 = v44
	goto L10
L10:
	;
	m.G0 = v40 + int32(96)
	goto L7
L11:
	;
	v50 = F_wc_Md5Final(m, v40, v11)
	mBase = m.M
	v51 = v50
	goto L13
L12:
	;
	v51 = v47
	goto L13
L13:
	;
	v52 = v51
	goto L10
L14:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	v63 = F___pthread_mutex_lock(m, int32(18978048))
	mBase = m.M
	goto L16
L15:
	;
	if v63 != 0 {
		v217 = v4
		goto L1
	} else {
		goto L19
	}
L16:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v77 = base.I32_rem_u_s(v58<<(uint(int32(16))%32)|v59<<(uint(int32(24))%32)|v57<<(uint(int32(8))%32)|v56, int32(88))
	v79 = v77 * int32(200)
	v81 = v79 + int32(18978080)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	if base.Ui32(int32(23)) < base.Ui32(v82) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v85 = int32(-1)
	goto L22
L21:
	;
	v85 = int32(0)
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v94 = v87&int32(24) | v82&(v90^int32(-1))
	if v94 <= int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v212 = F___pthread_mutex_unlock(m, int32(18978048))
	mBase = m.M
	goto L69
L24:
	;
	v204 = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if base.Ui32(v101-int32(25)) < base.Ui32(int32(-24)) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v108 = int32(23)
	goto L29
L28:
	;
	v108 = v101 - int32(1)
	goto L29
L29:
	;
	v111 = v108
	v116 = v94 + int32(1)
	goto L30
L30:
	;
	v121 = v79 + int32(18978088) + v111<<(uint(int32(3))%32)
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v122) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v204 = v190
	goto L23
L32:
	;
	v204 = int32(0)
	goto L23
L33:
	;
	goto L34
L34:
	;
	v129 = F___pthread_mutex_lock(m, int32(18970800))
	mBase = m.M
	goto L36
L35:
	;
	if v129 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	v204 = int32(0)
	goto L23
L40:
	;
	goto L41
L41:
	;
	v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 2, 2))))
	v139 = v122*int32(656) + int32(18970832) + v136*int32(216)
	v142 = int32(0)
	if v35 == v142 {
		v166 = v142
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v188 = F___pthread_mutex_unlock(m, int32(18970800))
	mBase = m.M
	goto L61
L43:
	;
	if v166 != 0 {
		goto L42
	} else {
		goto L52
	}
L44:
	;
	goto L43
L45:
	;
	v147 = v139 + int32(166)
	v148 = l1
	v149 = v35
	goto L46
L46:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v153 == v154 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v166 = v153 - v154
	goto L44
L48:
	;
	v156 = int32(1)
	v161 = v149 - v156
	if v161 != 0 {
		v147 = v147 + v156
		v148 = v148 + v156
		v149 = v161
		goto L46
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	goto L47
L51:
	;
	v166 = v142
	goto L44
L52:
	;
	v169 = F_LowResTimer(m)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	return int32(0)
L54:
	;
	v174 = v139 + int32(8)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 64, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 60, 4)))
	if base.Ui32(v175+v176) <= base.Ui32(v169) {
		goto L42
	} else {
		goto L55
	}
L55:
	;
	v182 = F___pthread_mutex_unlock(m, int32(18970800))
	mBase = m.M
	goto L57
L56:
	;
	v204 = v174
	goto L23
L57:
	;
	goto L59
L59:
	;
	goto L56
L60:
	;
	v190 = int32(0)
	if v111 <= v190 {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	goto L63
L63:
	;
	goto L60
L64:
	;
	v196 = int32(23)
	goto L66
L65:
	;
	v196 = v111 - int32(1)
	goto L66
L66:
	;
	v197 = int32(1)
	v198 = v116 - v197
	if v197 < v198 {
		v111 = v196
		v116 = v198
		goto L30
	} else {
		goto L67
	}
L67:
	;
	goto L31
L68:
	;
	v217 = v204
	goto L1
L69:
	;
	goto L71
L71:
	;
	goto L68
}
func F_wolfSSL_LoadCRLBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	v7, v7__h = 0x0, 0x0
	v8 = int32(-173)
	if l0 == int32(0) {
		v89 = v8
		return v89
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v11 == int32(0) {
			v89 = v8
			return v89
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
			if v14 != 0 {
				v24 = v14 + int32(4)
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 328, 4)))
				if v17 != 0 {
					v22 = v17 + int32(4)
				} else {
					v22 = v11 + int32(104)
				}
				v24 = v22
			}
			if l2 <= int32(0) {
				v89 = v8
				return v89
			} else {
				if l1 == int32(0) {
					v89 = v8
					return v89
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
					if v29 == int32(0) {
						v89 = v8
						return v89
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
						if v32 != 0 {
							v83 = v32
							v85 = F_BufferLoadCRL(m, v83, l1, l2, l3, int32(1))
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return int32(0)
							} else {
								v89 = v85
								return v89
							}
						} else {
							v34 = F_wolfSSL_Malloc(m, int32(44))
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4))) = v34
								if v34 == int32(0) {
									v89 = int32(-1)
									return v89
								} else {
									v42 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 40, 4))) = v42
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 8))) = int64(0)
									v46, v46__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v34, int32(16), v46, v46__h)
									base.Simd_p_v128_store(m, v34, v42, v7, v7__h)
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
									if v29 != 0 {
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 4)))
										v55 = v53
									} else {
										v55 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v29
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 4))) = v55
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 8))) = int64(0)
									v63 = F_wc_InitMutex(m, v51+int32(12))
									mBase = m.M
									if v63 != 0 {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 36, 4))) = int32(0)
									}
									if v63 != 0 {
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
										F_FreeCRL(m, v68, int32(1))
										mBase = m.M
										v71 = m.ExcPending
										if v71 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4))) = int32(0)
											return int32(-1)
										}
									} else {
										v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 1))))
										v78 = v76 | int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 1))) = uint8(v78)
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
										v83 = v80
										v85 = F_BufferLoadCRL(m, v83, l1, l2, l3, int32(1))
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return int32(0)
										} else {
											v89 = v85
											return v89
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
func F_wolfSSL_NAME_CONSTRAINTS_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v8 = v6
	goto L7
L5:
	;
	goto L6
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v35 != 0 {
		goto L21
	} else {
		goto L22
	}
L7:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	if v13 == int32(5) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	F_wolfSSL_Free(m, v8)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L15
	} else {
		goto L19
	}
L10:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v16 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v19 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	F_wolfSSL_GENERAL_NAME_type_free(m, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	F_wolfSSL_Free(m, v16)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L15
	} else {
		goto L18
	}
L15:
	;
	return
L16:
	;
	F_wolfSSL_Free(m, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	goto L14
L18:
	;
	goto L9
L19:
	;
	if v12 != 0 {
		v8 = v12
		goto L7
	} else {
		goto L20
	}
L20:
	;
	goto L8
L21:
	;
	v37 = v35
	goto L24
L22:
	;
	goto L23
L23:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L15
	} else {
		goto L37
	}
L24:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	if v42 == int32(5) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	F_wolfSSL_Free(m, v37)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L15
	} else {
		goto L35
	}
L27:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v45 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v48 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	F_wolfSSL_GENERAL_NAME_type_free(m, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L15
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	F_wolfSSL_Free(m, v45)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L15
	} else {
		goto L34
	}
L32:
	;
	F_wolfSSL_Free(m, v48)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L15
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	goto L26
L35:
	;
	if v41 != 0 {
		v37 = v41
		goto L24
	} else {
		goto L36
	}
L36:
	;
	goto L25
L37:
	;
	goto L3
}
func F_wolfSSL_PKCS12_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v98 int32
	_ = v98
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v147 int32
	_ = v147
	var v150, v150__h uint64
	_, _ = v150, v150__h
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int64
	_ = v283
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296, v296__h uint64
	_, _ = v296, v296__h
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int64
	_ = v307
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v412 int32
	_ = v412
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v640 int32
	_ = v640
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664, v664__h uint64
	_, _ = v664, v664__h
	var v665 int32
	_ = v665
	var v668, v668__h uint64
	_, _ = v668, v668__h
	var v671 int32
	_ = v671
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v701 int32
	_ = v701
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v828 int32
	_ = v828
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v878 int32
	_ = v878
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v961 int32
	_ = v961
	var v990 int32
	_ = v990
	var v994 int32
	_ = v994
	var v1007 int32
	_ = v1007
	v6 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(1456)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1452, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1436, 4))) = v6
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L3
L2:
	;
	goto L3
L3:
	;
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	goto L6
L5:
	;
	goto L6
L6:
	;
	if l4 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	goto L9
L8:
	;
	goto L9
L9:
	;
	if l0 == int32(0) {
		v1007 = v6
		goto L10
	} else {
		goto L11
	}
L10:
	;
	m.G0 = v16 + int32(1456)
	return v1007
L11:
	;
	if l1 == int32(0) {
		v1007 = v6
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if l2 == int32(0) {
		v1007 = v6
		goto L10
	} else {
		goto L13
	}
L13:
	;
	if l3 == int32(0) {
		v1007 = v6
		goto L10
	} else {
		goto L14
	}
L14:
	;
	if l0 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if l4 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v42 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v42 = v41
	goto L15
L19:
	;
	v54 = v16 + int32(1436)
	goto L21
L20:
	;
	v54 = int32(0)
	goto L21
L21:
	;
	v55 = F_wc_PKCS12_parse(m, l0, l1, v16+int32(1444), v16+int32(1440), v16+int32(1452), v16+int32(1448), v54)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	if v55 < int32(0) {
		v1007 = v6
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1436, 4)))
	if v61 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v63 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L22
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1452, 4)))
	if v579 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v63
	if v63 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4)))
	if v68 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 8))) = int64(0)
	v95, v95__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v63, int32(0), v95, v95__h)
	v98 = v61
	goto L48
L32:
	;
	F_wolfSSL_Free(m, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L22
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1452, 4)))
	if v71 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L34
L36:
	;
	F_wolfSSL_Free(m, v71)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L22
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v74 = v61
	goto L40
L39:
	;
	goto L38
L40:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v88 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v1007 = v6
	goto L10
L42:
	;
	F_wolfSSL_Free(m, v88)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L22
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	F_wolfSSL_Free(m, v74)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L22
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	if v87 != 0 {
		v74 = v87
		goto L40
	} else {
		goto L47
	}
L47:
	;
	goto L41
L48:
	;
	v112 = F_wolfSSL_Malloc(m, int32(3420))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L22
	} else {
		goto L50
	}
L49:
	;
	goto L27
L50:
	;
	v114 = int32(1)
	if v112 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v143 = v16 + int32(16)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	v146, v146__h = 0x0, 0x0
	if v143 != 0 {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v115 = int32(0)
	base.MemoryFill(m, v112, v115, int32(3420))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 156, 4))) = v42
	v122 = int32(1280)
	base.MemoryFill(m, v112+int32(760), v115, v122)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2040, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 752, 4))) = v112 + int32(764)
	base.MemoryFill(m, v112+int32(2052), v115, v122)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 3332, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2044, 4))) = v112 + int32(2056)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 160, 1))) = uint8(v114)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(164))), 0, 4))) = int32(1)
	goto L54
L53:
	;
	goto L54
L54:
	;
	goto L51
L55:
	;
	v183 = int32(0)
	v187 = F_ParseCertRelative(m, v16+int32(16), v183, v183, v183, v183)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L22
	} else {
		goto L60
	}
L56:
	;
	v147 = int32(0)
	base.MemoryFill(m, v143, v147, int32(1420))
	v150, v150__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v143, int32(1272), v150, v150__h)
	v153 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1148, 1))) = uint8(v153)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1136, 1))) = uint8(v153)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1124, 1))) = uint8(v153)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1112, 1))) = uint8(v153)
	v161 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1100, 1))) = uint8(v161)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1088, 1))) = uint8(v153)
	v165 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1006, 2))) = uint16(v165)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 856, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 852, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 844, 4))) = v144
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 116, 1))) = uint8(v153)
	base.Simd_p_v128_store(m, v143, int32(1256), v146, v146__h)
	base.Simd_p_v128_store(m, v143, int32(1288), v146, v146__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1304, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1252, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1276, 4))) = int32(-2)
	goto L58
L57:
	;
	goto L58
L58:
	;
	goto L55
L59:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v561 != 0 {
		goto L178
	} else {
		goto L179
	}
L60:
	;
	if v187 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	F_FreeDecodedCert(m, v16+int32(16))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L22
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v211 = F_CopyDecodedToX509(m, v112, v16+int32(16))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L22
	} else {
		goto L70
	}
L64:
	;
	if v112 == int32(0) {
		goto L59
	} else {
		goto L65
	}
L65:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 160, 1))))
	if v195 == int32(0) {
		goto L59
	} else {
		goto L66
	}
L66:
	;
	v200 = int32(1)
	v202 = base.AtomicRmwSub32(m, v112+int32(164), int32(0), v200)
	if v202 != v200 {
		goto L59
	} else {
		goto L67
	}
L67:
	;
	F_FreeX509(m, v112)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L22
	} else {
		goto L68
	}
L68:
	;
	F_wolfSSL_Free(m, v112)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L22
	} else {
		goto L69
	}
L69:
	;
	goto L59
L70:
	;
	F_FreeDecodedCert(m, v16+int32(16))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L22
	} else {
		goto L71
	}
L71:
	;
	if v211 != 0 {
		goto L76
	} else {
		goto L77
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4)))
	if v522 != 0 {
		goto L162
	} else {
		goto L163
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4)))
	if v482 != 0 {
		goto L146
	} else {
		goto L147
	}
L74:
	;
	v458 = v391
	goto L142
L75:
	;
	v436 = v233
	goto L138
L76:
	;
	if v112 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v112 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L79:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v233 == int32(0) {
		goto L72
	} else {
		goto L85
	}
L80:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 160, 1))))
	if v219 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v224 = int32(1)
	v226 = base.AtomicRmwSub32(m, v112+int32(164), int32(0), v224)
	if v226 != v224 {
		goto L79
	} else {
		goto L82
	}
L82:
	;
	F_FreeX509(m, v112)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L22
	} else {
		goto L83
	}
L83:
	;
	F_wolfSSL_Free(m, v112)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L22
	} else {
		goto L84
	}
L84:
	;
	goto L79
L85:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v236) {
		goto L75
	} else {
		goto L86
	}
L86:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v236)%32))&int32(1) == int32(0) {
		goto L75
	} else {
		goto L87
	}
L87:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v251 = v233
	goto L88
L88:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 20, 4)))
	if v264 != int32(5) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L72
L90:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4)))
	m.T0[v249].(func(*base.Module, int32))(m, v267)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L22
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	F_wolfSSL_Free(m, v251)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L22
	} else {
		goto L94
	}
L93:
	;
	goto L92
L94:
	;
	if v263 != 0 {
		v251 = v263
		goto L88
	} else {
		goto L95
	}
L95:
	;
	goto L89
L96:
	;
	if v391 == int32(0) {
		goto L73
	} else {
		goto L127
	}
L97:
	;
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 160, 1))))
	if v369 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L98:
	;
	if v112 == int32(0) {
		v391 = v272
		goto L96
	} else {
		goto L121
	}
L99:
	;
	if v272 == int32(0) {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	if v277 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4)))
	if v280 == int32(5) {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L103
L103:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4)))
	v292 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L22
	} else {
		goto L107
	}
L104:
	;
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 8))) = v283
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = int32(1)
	goto L59
L105:
	;
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = int32(1)
	goto L59
L107:
	;
	if v292 == int32(0) {
		goto L97
	} else {
		goto L108
	}
L108:
	;
	v296, v296__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v292, int32(0), v296, v296__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 12, 4))) = v290
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 20, 4))) = v303
	if v303 == int32(5) {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v310 + int32(1)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4)))
	if v314 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L110:
	;
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 8))) = v307
	goto L109
L111:
	;
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4))) = v112
	goto L109
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = v335
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 16, 4))) = v348
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 16, 4))) = v292
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	if int32(0) < v351 {
		goto L59
	} else {
		goto L120
	}
L114:
	;
	v335 = v302
	v340 = v272
	goto L113
L115:
	;
	goto L116
L116:
	;
	v318 = v302
	v328 = v314
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4))) = v318
	v332 = v318 - int32(1)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 4)))
	if v333 != 0 {
		v318 = v332
		v328 = v333
		goto L117
	} else {
		goto L119
	}
L118:
	;
	v335 = v332
	v340 = v328
	goto L113
L119:
	;
	goto L118
L120:
	;
	goto L97
L121:
	;
	goto L97
L122:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v391 = v383
	goto L96
L123:
	;
	v374 = int32(1)
	v376 = base.AtomicRmwSub32(m, v112+int32(164), int32(0), v374)
	if v376 != v374 {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	F_FreeX509(m, v112)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L22
	} else {
		goto L125
	}
L125:
	;
	F_wolfSSL_Free(m, v112)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L22
	} else {
		goto L126
	}
L126:
	;
	goto L122
L127:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v399) {
		goto L74
	} else {
		goto L128
	}
L128:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v399)%32))&int32(1) == int32(0) {
		goto L74
	} else {
		goto L129
	}
L129:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v420 = v391
	goto L130
L130:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 16, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 20, 4)))
	if v427 != int32(5) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	goto L73
L132:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 4, 4)))
	m.T0[v412].(func(*base.Module, int32))(m, v430)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L22
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	F_wolfSSL_Free(m, v420)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L22
	} else {
		goto L136
	}
L135:
	;
	goto L134
L136:
	;
	if v426 != 0 {
		v420 = v426
		goto L130
	} else {
		goto L137
	}
L137:
	;
	goto L131
L138:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4)))
	F_wolfSSL_Free(m, v436)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L22
	} else {
		goto L140
	}
L139:
	;
	goto L72
L140:
	;
	if v448 != 0 {
		v436 = v448
		goto L138
	} else {
		goto L141
	}
L141:
	;
	goto L139
L142:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 16, 4)))
	F_wolfSSL_Free(m, v458)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L22
	} else {
		goto L144
	}
L143:
	;
	goto L73
L144:
	;
	if v464 != 0 {
		v458 = v464
		goto L142
	} else {
		goto L145
	}
L145:
	;
	goto L143
L146:
	;
	F_wolfSSL_Free(m, v482)
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L22
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1452, 4)))
	if v485 != 0 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	goto L148
L150:
	;
	F_wolfSSL_Free(m, v485)
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L22
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v488 = v98
	goto L154
L153:
	;
	goto L152
L154:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 8, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4)))
	if v502 != 0 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v1007 = v6
	goto L10
L156:
	;
	F_wolfSSL_Free(m, v502)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L22
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	F_wolfSSL_Free(m, v488)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L22
	} else {
		goto L160
	}
L159:
	;
	goto L158
L160:
	;
	if v501 != 0 {
		v488 = v501
		goto L154
	} else {
		goto L161
	}
L161:
	;
	goto L155
L162:
	;
	F_wolfSSL_Free(m, v522)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L22
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1452, 4)))
	if v525 != 0 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	goto L164
L166:
	;
	F_wolfSSL_Free(m, v525)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L22
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v528 = v98
	goto L170
L169:
	;
	goto L168
L170:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 8, 4)))
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	if v542 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v1007 = v6
	goto L10
L172:
	;
	F_wolfSSL_Free(m, v542)
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L22
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	F_wolfSSL_Free(m, v528)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L22
	} else {
		goto L176
	}
L175:
	;
	goto L174
L176:
	;
	if v541 != 0 {
		v528 = v541
		goto L170
	} else {
		goto L177
	}
L177:
	;
	goto L171
L178:
	;
	F_wolfSSL_Free(m, v561)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L22
	} else {
		goto L181
	}
L179:
	;
	goto L180
L180:
	;
	F_wolfSSL_Free(m, v98)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L22
	} else {
		goto L182
	}
L181:
	;
	goto L180
L182:
	;
	if v560 != 0 {
		v98 = v560
		goto L48
	} else {
		goto L183
	}
L183:
	;
	goto L49
L184:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1452, 4)))
	if v990 == int32(0) {
		v1007 = v6
		goto L10
	} else {
		goto L302
	}
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	goto L184
L186:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v938 == int32(0) {
		goto L294
	} else {
		goto L295
	}
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	goto L186
L188:
	;
	v894 = v721
	goto L290
L189:
	;
	v878 = v593
	goto L286
L190:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4)))
	if v766 == int32(0) {
		goto L244
	} else {
		goto L245
	}
L191:
	;
	v583 = F_wolfSSL_Malloc(m, int32(3420))
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L22
	} else {
		goto L192
	}
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v583
	if v583 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4)))
	if v588 != 0 {
		goto L196
	} else {
		goto L197
	}
L194:
	;
	goto L195
L195:
	;
	v632 = int32(1)
	if v583 != 0 {
		goto L213
	} else {
		goto L214
	}
L196:
	;
	F_wolfSSL_Free(m, v588)
	mBase = m.M
	v590 = m.ExcPending
	if v590 != 0 {
		goto L22
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	if l4 == int32(0) {
		goto L184
	} else {
		goto L200
	}
L199:
	;
	goto L198
L200:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v593 == int32(0) {
		goto L185
	} else {
		goto L201
	}
L201:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v596) {
		goto L189
	} else {
		goto L202
	}
L202:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v596)%32))&int32(1) == int32(0) {
		goto L189
	} else {
		goto L203
	}
L203:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v610 = v593
	goto L204
L204:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 16, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 20, 4)))
	if v624 != int32(5) {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	goto L185
L206:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 4, 4)))
	m.T0[v609].(func(*base.Module, int32))(m, v627)
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L22
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	F_wolfSSL_Free(m, v610)
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L22
	} else {
		goto L210
	}
L209:
	;
	goto L208
L210:
	;
	if v623 != 0 {
		v610 = v623
		goto L204
	} else {
		goto L211
	}
L211:
	;
	goto L205
L212:
	;
	v661 = v16 + int32(16)
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1452, 4)))
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1448, 4)))
	v664, v664__h = 0x0, 0x0
	if v661 != 0 {
		goto L217
	} else {
		goto L218
	}
L213:
	;
	v633 = int32(0)
	base.MemoryFill(m, v583, v633, int32(3420))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 156, 4))) = v42
	v640 = int32(1280)
	base.MemoryFill(m, v583+int32(760), v633, v640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 2040, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 752, 4))) = v583 + int32(764)
	base.MemoryFill(m, v583+int32(2052), v633, v640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 3332, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 2044, 4))) = v583 + int32(2056)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 160, 1))) = uint8(v632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583+int32(164))), 0, 4))) = int32(1)
	goto L215
L214:
	;
	goto L215
L215:
	;
	goto L212
L216:
	;
	v701 = int32(0)
	v705 = F_ParseCertRelative(m, v16+int32(16), v701, v701, v701, v701)
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L22
	} else {
		goto L220
	}
L217:
	;
	v665 = int32(0)
	base.MemoryFill(m, v661, v665, int32(1420))
	v668, v668__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v661, int32(1272), v668, v668__h)
	v671 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 1148, 1))) = uint8(v671)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 1136, 1))) = uint8(v671)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 1124, 1))) = uint8(v671)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 1112, 1))) = uint8(v671)
	v679 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 1100, 1))) = uint8(v679)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 1088, 1))) = uint8(v671)
	v683 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 1006, 2))) = uint16(v683)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 856, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 852, 4))) = v663
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 844, 4))) = v662
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 116, 1))) = uint8(v671)
	base.Simd_p_v128_store(m, v661, int32(1256), v664, v664__h)
	base.Simd_p_v128_store(m, v661, int32(1288), v664, v664__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 1304, 4))) = v665
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 1252, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 1276, 4))) = int32(-2)
	goto L219
L218:
	;
	goto L219
L219:
	;
	goto L216
L220:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v710 = F_CopyDecodedToX509(m, v707, v16+int32(16))
	mBase = m.M
	v711 = m.ExcPending
	if v711 != 0 {
		goto L22
	} else {
		goto L221
	}
L221:
	;
	F_FreeDecodedCert(m, v16+int32(16))
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L22
	} else {
		goto L222
	}
L222:
	;
	if v710 != 0 {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4)))
	if v716 != 0 {
		goto L226
	} else {
		goto L227
	}
L224:
	;
	goto L225
L225:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1452, 4)))
	if v760 == int32(0) {
		goto L190
	} else {
		goto L242
	}
L226:
	;
	F_wolfSSL_Free(m, v716)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L22
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	if l4 == int32(0) {
		goto L186
	} else {
		goto L230
	}
L229:
	;
	goto L228
L230:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v721 == int32(0) {
		goto L187
	} else {
		goto L231
	}
L231:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v724) {
		goto L188
	} else {
		goto L232
	}
L232:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v724)%32))&int32(1) == int32(0) {
		goto L188
	} else {
		goto L233
	}
L233:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v738 = v721
	goto L234
L234:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 16, 4)))
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 20, 4)))
	if v752 != int32(5) {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	goto L187
L236:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 4, 4)))
	m.T0[v737].(func(*base.Module, int32))(m, v755)
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		goto L22
	} else {
		goto L239
	}
L237:
	;
	goto L238
L238:
	;
	F_wolfSSL_Free(m, v738)
	mBase = m.M
	v759 = m.ExcPending
	if v759 != 0 {
		goto L22
	} else {
		goto L240
	}
L239:
	;
	goto L238
L240:
	;
	if v751 != 0 {
		v738 = v751
		goto L234
	} else {
		goto L241
	}
L241:
	;
	goto L235
L242:
	;
	F_wolfSSL_Free(m, v760)
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L22
	} else {
		goto L243
	}
L243:
	;
	goto L190
L244:
	;
	v1007 = int32(1)
	goto L10
L245:
	;
	goto L246
L246:
	;
	v771 = F_wolfSSL_Malloc(m, int32(92))
	mBase = m.M
	v772 = m.ExcPending
	if v772 != 0 {
		goto L22
	} else {
		goto L248
	}
L247:
	;
	v822 = int32(1)
	v823 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771+v823)), 0, 4))) = v822
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v771
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v828
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1440, 4)))
	v835 = F_d2i_evp_pkey(m, v823, l2, v16+int32(12), v833, v822)
	mBase = m.M
	v836 = m.ExcPending
	if v836 != 0 {
		goto L22
	} else {
		goto L267
	}
L248:
	;
	if v771 != 0 {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	base.MemoryFill(m, v771+int32(8), int32(0), int32(84))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 4, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 4))) = v42
	v784 = F_wc_InitRng_ex(m, v771+int32(36), v42, int32(-2))
	mBase = m.M
	v785 = m.ExcPending
	if v785 != 0 {
		goto L22
	} else {
		goto L252
	}
L250:
	;
	goto L251
L251:
	;
	v790 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v790
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v792 == v790 {
		goto L255
	} else {
		goto L256
	}
L252:
	;
	if v784 == int32(0) {
		goto L247
	} else {
		goto L253
	}
L253:
	;
	F_wolfSSL_Free(m, v771)
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L22
	} else {
		goto L254
	}
L254:
	;
	goto L251
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	if l4 != 0 {
		goto L261
	} else {
		goto L262
	}
L256:
	;
	v795 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 160, 1))))
	if v795 == int32(0) {
		goto L255
	} else {
		goto L257
	}
L257:
	;
	v800 = int32(1)
	v802 = base.AtomicRmwSub32(m, v792+int32(164), int32(0), v800)
	if v802 != v800 {
		goto L255
	} else {
		goto L258
	}
L258:
	;
	F_FreeX509(m, v792)
	mBase = m.M
	v806 = m.ExcPending
	if v806 != 0 {
		goto L22
	} else {
		goto L259
	}
L259:
	;
	F_wolfSSL_Free(m, v792)
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L22
	} else {
		goto L260
	}
L260:
	;
	goto L255
L261:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v811, int32(0))
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L22
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4)))
	if v817 == int32(0) {
		v1007 = v6
		goto L10
	} else {
		goto L265
	}
L264:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	goto L263
L265:
	;
	F_wolfSSL_Free(m, v817)
	mBase = m.M
	v821 = m.ExcPending
	if v821 != 0 {
		goto L22
	} else {
		goto L266
	}
L266:
	;
	v1007 = v6
	goto L10
L267:
	;
	if v835 == int32(0) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v839
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1440, 4)))
	v846 = F_d2i_evp_pkey(m, int32(18), l2, v16+int32(12), v844, int32(1))
	mBase = m.M
	v847 = m.ExcPending
	if v847 != 0 {
		goto L22
	} else {
		goto L271
	}
L269:
	;
	v850 = v822
	goto L270
L270:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1444, 4)))
	if v851 != 0 {
		goto L272
	} else {
		goto L273
	}
L271:
	;
	v850 = base.B2i32(v846 != int32(0))
	goto L270
L272:
	;
	F_wolfSSL_Free(m, v851)
	mBase = m.M
	v853 = m.ExcPending
	if v853 != 0 {
		goto L22
	} else {
		goto L275
	}
L273:
	;
	goto L274
L274:
	;
	if v850 == int32(0) {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	goto L274
L276:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	F_wolfSSL_X509_free(m, v856)
	mBase = m.M
	v858 = m.ExcPending
	if v858 != 0 {
		goto L22
	} else {
		goto L279
	}
L277:
	;
	goto L278
L278:
	;
	v872 = int32(1)
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v873 == int32(0) {
		v1007 = v872
		goto L10
	} else {
		goto L285
	}
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	if l4 != 0 {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v861, int32(0))
	mBase = m.M
	v864 = m.ExcPending
	if v864 != 0 {
		goto L22
	} else {
		goto L283
	}
L281:
	;
	goto L282
L282:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F_wolfSSL_EVP_PKEY_free(m, v867)
	mBase = m.M
	v869 = m.ExcPending
	if v869 != 0 {
		goto L22
	} else {
		goto L284
	}
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	goto L282
L284:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v1007 = v6
	goto L10
L285:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 8, 4))) = int32(0)
	v1007 = v872
	goto L10
L286:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 16, 4)))
	F_wolfSSL_Free(m, v878)
	mBase = m.M
	v893 = m.ExcPending
	if v893 != 0 {
		goto L22
	} else {
		goto L288
	}
L287:
	;
	goto L185
L288:
	;
	if v891 != 0 {
		v878 = v891
		goto L286
	} else {
		goto L289
	}
L289:
	;
	goto L287
L290:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 16, 4)))
	F_wolfSSL_Free(m, v894)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L22
	} else {
		goto L292
	}
L291:
	;
	goto L187
L292:
	;
	if v907 != 0 {
		v894 = v907
		goto L290
	} else {
		goto L293
	}
L293:
	;
	goto L291
L294:
	;
	v955 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v955
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1452, 4)))
	if v957 == v955 {
		v1007 = v6
		goto L10
	} else {
		goto L300
	}
L295:
	;
	v941 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 160, 1))))
	if v941 == int32(0) {
		goto L294
	} else {
		goto L296
	}
L296:
	;
	v946 = int32(1)
	v948 = base.AtomicRmwSub32(m, v938+int32(164), int32(0), v946)
	if v948 != v946 {
		goto L294
	} else {
		goto L297
	}
L297:
	;
	F_FreeX509(m, v938)
	mBase = m.M
	v952 = m.ExcPending
	if v952 != 0 {
		goto L22
	} else {
		goto L298
	}
L298:
	;
	F_wolfSSL_Free(m, v938)
	mBase = m.M
	v954 = m.ExcPending
	if v954 != 0 {
		goto L22
	} else {
		goto L299
	}
L299:
	;
	goto L294
L300:
	;
	F_wolfSSL_Free(m, v957)
	mBase = m.M
	v961 = m.ExcPending
	if v961 != 0 {
		goto L22
	} else {
		goto L301
	}
L301:
	;
	v1007 = v6
	goto L10
L302:
	;
	F_wolfSSL_Free(m, v990)
	mBase = m.M
	v994 = m.ExcPending
	if v994 != 0 {
		goto L22
	} else {
		goto L303
	}
L303:
	;
	v1007 = v6
	goto L10
}
func F_wolfSSL_SSLSetIOSend(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = l1
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		v6 = v4 | int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v6)
	} else {
	}
	return
}
func F_wolfSSL_SetCRL_Cb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	v5 = int32(-173)
	if l0 == int32(0) {
		v28 = v5
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
		if v8 != 0 {
			v20 = v8 + int32(4)
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 328, 4)))
			if v12 != 0 {
				v17 = v12 + int32(4)
			} else {
				v17 = v11 + int32(104)
			}
			v20 = v17
		}
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		if v21 == int32(0) {
			v28 = v5
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4))) = l1
			v28 = int32(1)
		}
	}
	return v28
}
func F_wolfSSL_SetIOWriteCtx(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_SetMaxDhKey_Sz(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = int32(-173)
	if l0 == int32(0) {
		v15 = v4
	} else {
		if base.Ui32(int32(16000)) < base.Ui32(l1) {
			v15 = v4
		} else {
			if l1&int32(7) != 0 {
				v15 = v4
			} else {
				v12 = int32(base.Ui32(l1) >> (uint(int32(3)) % 32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 838, 2))) = uint16(v12)
				v15 = int32(1)
			}
		}
	}
	return v15
}
func F_wolfSSL_SetMinRsaKey_Sz(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = int32(-173)
	if l0 == int32(0) {
		v15 = v4
	} else {
		if l1&int32(32775) != 0 {
			v15 = v4
		} else {
			v12 = int32(base.Ui32(l1&int32(65528)) >> (uint(int32(3)) % 32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 842, 2))) = uint16(v12)
			v15 = int32(1)
		}
	}
	return v15
}
func F_wolfSSL_SetTlsHmacInner(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v14 int64
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	v3 = l2
	v4 = l3
	v7 = int32(-173)
	if l0 == int32(0) {
		v79 = v7
	} else {
		if l1 == int32(0) {
			v79 = v7
		} else {
			if v4 == int32(25) {
				v79 = v7
			} else {
				v14 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 8))) = v14
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v14
				v18 = int32(0)
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
				if v20&int32(64) != 0 {
					v44 = v18
					v45 = v18
				} else {
					if l4 != 0 {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
						v25 = v23 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v25
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
						if v25 != 0 {
							v44 = v27
							v45 = v23
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v27 + int32(1)
							v40 = v27
							v44 = v40
							v45 = int32(-1)
						}
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
						v33 = v31 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v33
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
						if v33 != 0 {
							v44 = v35
							v45 = v31
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v35 + int32(1)
							v40 = v35
							v44 = v40
							v45 = int32(-1)
						}
					}
				}
				v46 = int32(16)
				v49 = int32(-16711936)
				v51 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(base.Ui32((v45^base.I32_rotr(v45, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v45, v51)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32((v44^base.I32_rotr(v44, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v44, v51)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v4)
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))) = uint8(v69)
				v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v3)
				v74 = int32(base.Ui32(v3) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))) = uint8(v74)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v71)
				v79 = int32(0)
			}
		}
	}
	return v79
}
func F_wolfSSL_UseKeyShare(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v4 = int32(-173)
	if l0 == int32(0) {
		v38 = v4
		return v38
	} else {
		if int32(1)<<(uint(l1)%32)&int32(60817408) != 0 {
			v14 = base.B2i32(base.Ui32(l1) <= base.Ui32(int32(25)))
		} else {
			v14 = int32(0)
		}
		if v14 == int32(0) {
			if l1 != int32(256) {
				v21 = int32(0)
			} else {
				v21 = int32(1)
			}
		} else {
			v21 = int32(1)
		}
		if v21 == int32(0) {
			v38 = v4
			return v38
		} else {
			v25 = int32(0)
			v30 = F_TLSX_KeyShare_Use(m, l0, l1, v25, v25, v25, l0+int32(4496))
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v30) <= base.Ui32(int32(1)) {
					v36 = int32(1)
				} else {
					v36 = v30
				}
				v38 = v36
				return v38
			}
		}
	}
}
func F_wolfSSL_alert_type_string_long(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	if base.Ui32(l0) <= base.Ui32(int32(120)) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32)+int32(18521424))), 0, 4)))
		v10 = v9
	} else {
		v10 = int32(0)
	}
	return v10
}
func F_wolfSSL_certs_clear(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	if l0 != 0 {
		v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))))
		if v2 != 0 {
			F_FreeDer(m, l0+int32(384))
			mBase = m.M
			v6 = m.ExcPending
			if v6 != 0 {
				return
			} else {
				v7 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))) = uint8(v7)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4))) = int32(0)
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 345, 1))))
				if v11 != 0 {
					F_FreeDer(m, l0+int32(404))
					mBase = m.M
					v15 = m.ExcPending
					if v15 != 0 {
						return
					} else {
						v16 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 345, 1))) = uint8(v16)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 8))) = int64(0)
						v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 346, 1))))
						if v20 != 0 {
							F_FreeDer(m, l0+int32(388))
							mBase = m.M
							v24 = m.ExcPending
							if v24 != 0 {
								return
							} else {
								v25 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 346, 1))) = uint8(v25)
								v27 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v27)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = v27
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 8))) = int64(0)
								v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))))
								v35 = v33 & int32(252)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))) = uint8(v35)
								return
							}
						} else {
							v27 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v27)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = v27
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 8))) = int64(0)
							v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))))
							v35 = v33 & int32(252)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))) = uint8(v35)
							return
						}
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 8))) = int64(0)
					v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 346, 1))))
					if v20 != 0 {
						F_FreeDer(m, l0+int32(388))
						mBase = m.M
						v24 = m.ExcPending
						if v24 != 0 {
							return
						} else {
							v25 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 346, 1))) = uint8(v25)
							v27 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v27)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = v27
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 8))) = int64(0)
							v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))))
							v35 = v33 & int32(252)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))) = uint8(v35)
							return
						}
					} else {
						v27 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v27)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = v27
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 8))) = int64(0)
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))))
						v35 = v33 & int32(252)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))) = uint8(v35)
						return
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4))) = int32(0)
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 345, 1))))
			if v11 != 0 {
				F_FreeDer(m, l0+int32(404))
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					v16 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 345, 1))) = uint8(v16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 8))) = int64(0)
					v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 346, 1))))
					if v20 != 0 {
						F_FreeDer(m, l0+int32(388))
						mBase = m.M
						v24 = m.ExcPending
						if v24 != 0 {
							return
						} else {
							v25 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 346, 1))) = uint8(v25)
							v27 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v27)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = v27
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 8))) = int64(0)
							v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))))
							v35 = v33 & int32(252)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))) = uint8(v35)
							return
						}
					} else {
						v27 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v27)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = v27
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 8))) = int64(0)
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))))
						v35 = v33 & int32(252)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))) = uint8(v35)
						return
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 8))) = int64(0)
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 346, 1))))
				if v20 != 0 {
					F_FreeDer(m, l0+int32(388))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return
					} else {
						v25 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 346, 1))) = uint8(v25)
						v27 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v27)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = v27
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 8))) = int64(0)
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))))
						v35 = v33 & int32(252)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))) = uint8(v35)
						return
					}
				} else {
					v27 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v27)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = v27
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 8))) = int64(0)
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))))
					v35 = v33 & int32(252)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))) = uint8(v35)
					return
				}
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_get0_CA_list(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
		if v7 != 0 {
			v10 = v7
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4)))
			v10 = v9
		}
		return v10
	}
}
func F_wolfSSL_get_ciphers_compat(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int64
	_ = v129
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v143 int32
	_ = v143
	var v148 int64
	_ = v148
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	v2 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l0 == v2 {
		v233 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v233
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v17 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 4)))
	if v21 == int32(0) {
		v233 = v2
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v24 = v17
	goto L5
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v25 != 0 {
		v233 = v25
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v24 = v21
	goto L5
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v28 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v229 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v229
	v233 = v229
	goto L1
L9:
	;
	return int32(0)
L10:
	;
	if v28 == int32(0) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v34, v34__h = 0x0, 0x0
	v35 = int32(0)
	base.Simd_p_v128_store(m, v28, v35, v34, v34__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 8))) = int64(21474836480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v28
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
	if v41 == v35 {
		v196 = v28
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	if v205 != 0 {
		v233 = v196
		goto L1
	} else {
		goto L59
	}
L13:
	;
	v53 = v2
	goto L14
L14:
	;
	v56 = v53 + (v24 + int32(4))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	v62 = int32(18520841)
	v63 = int32(0)
	goto L18
L15:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v193 != 0 {
		v196 = v193
		goto L12
	} else {
		goto L58
	}
L16:
	;
	v190 = v53 + int32(2)
	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
	if base.Ui32(v190) < base.Ui32(v191) {
		v53 = v190
		goto L14
	} else {
		goto L57
	}
L17:
	;
	if v63 == int32(37) {
		goto L16
	} else {
		goto L25
	}
L18:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62-int32(1))), 0, 1))))
	if v58 == v73 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L16
L20:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	if v75 == v57 {
		goto L17
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v80 = v63 + int32(1)
	if v80 != int32(37) {
		v62 = v62 + int32(16)
		v63 = v80
		goto L18
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	goto L19
L25:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63<<(uint(int32(4))%32)+int32(18520832))), 10, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))))
	if base.Ui32(v89) < base.Ui32(v90) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v112 != 0 {
		goto L16
	} else {
		goto L35
	}
L27:
	;
	v112 = base.B2i32(v89 == int32(0)) | base.B2i32(base.Ui32(int32(3)) < base.Ui32(v90))
	goto L26
L28:
	;
	goto L29
L29:
	;
	switch v89 {
	case 0:
		goto L34
	case 1:
		goto L33
	case 2:
		goto L32
	case 3:
		goto L31
	case 4:
		goto L30
	default:
		goto L16
	}
L30:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	v112 = v109 & int32(536870912)
	goto L26
L31:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	v112 = v106 & int32(134217728)
	goto L26
L32:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	v112 = v103 & int32(67108864)
	goto L26
L33:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	v112 = v100 & int32(8192)
	goto L26
L34:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	v112 = v97 & int32(4096)
	goto L26
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = int64(0)
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 1))) = uint8(v115)
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 9, 1))) = uint8(v117)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l0
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v120 == int32(0) {
		goto L8
	} else {
		goto L36
	}
L36:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	if v123 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 4)))
	if v126 == int32(5) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
	v140 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L9
	} else {
		goto L43
	}
L40:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 8))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(1)
	goto L16
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4))) = v13 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(1)
	goto L16
L43:
	;
	if v140 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v142, v142__h = 0x0, 0x0
	v143 = int32(0)
	base.Simd_p_v128_store(m, v140, v143, v142, v142__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4))) = v138
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 8))) = v148
	base.Simd_p_fx0(m, v120, v140)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 4)))
	if v154 == int32(5) {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	goto L46
L46:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v170 == int32(0) {
		goto L8
	} else {
		goto L52
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4))) = v140
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v163 + int32(1)
	if base.Ui32(v163) < base.Ui32(int32(2147483647)) {
		goto L16
	} else {
		goto L51
	}
L48:
	;
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 8))) = v157
	goto L47
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4))) = v13 + int32(8)
	goto L47
L51:
	;
	goto L46
L52:
	;
	v174 = v170
	goto L53
L53:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 16, 4)))
	F_wolfSSL_Free(m, v174)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L9
	} else {
		goto L55
	}
L54:
	;
	goto L8
L55:
	;
	if v183 != 0 {
		v174 = v183
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	goto L15
L58:
	;
	v233 = int32(0)
	goto L1
L59:
	;
	v207 = v196
	goto L60
L60:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 16, 4)))
	F_wolfSSL_Free(m, v207)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L9
	} else {
		goto L62
	}
L61:
	;
	goto L8
L62:
	;
	if v216 != 0 {
		v207 = v216
		goto L60
	} else {
		goto L63
	}
L63:
	;
	goto L61
}
func F_wolfSSL_get_locking_callback(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995964, 0, 4)))
	return v2
}
func F_wolfSSL_get_server_random(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	v4 = int32(0)
	if l2 == v4 {
		return int32(32)
	} else {
		if l0 == int32(0) {
			v26 = v4
		} else {
			if l1 == int32(0) {
				v26 = v4
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v13 == int32(0) {
					v26 = v4
				} else {
					v16 = int32(32)
					if base.Ui32(v16) <= base.Ui32(l2) {
						v19 = v16
					} else {
						v19 = l2
					}
					if v19 == int32(0) {
						v26 = v19
					} else {
						base.MemoryCopy(m, l1, v13+int32(52), v19)
						v26 = v19
					}
				}
			}
		}
		return v26
	}
}
func F_wolfSSL_i2c_ASN1_INTEGER(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v214 int32
	_ = v214
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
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
	var v340 int32
	_ = v340
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v362, v362__h uint64
	_, _ = v362, v362__h
	var v363, v363__h uint64
	_, _ = v363, v363__h
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v423 int32
	_ = v423
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(1)
	if l0 == v3 {
		v460 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v460
L2:
	;
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v23 == int32(0) {
		v460 = v3
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v28 = v15 + int32(8)
	v30 = v15 + int32(12)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v32 = int32(0)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v32
	v44 = int32(-132)
	v46 = v41 + int32(1)
	if base.Ui32(v31) < base.Ui32(v46) {
		v214 = v44
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L5
L7:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v233 < int32(0) {
		v460 = v234
		goto L1
	} else {
		goto L47
	}
L8:
	;
	v233 = v214
	goto L7
L9:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v41)), 0, 1))))
	v50 = base.I32_extend8_s(v49)
	if int32(0) <= v50 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L41
L11:
	;
	v190 = v49
	v193 = v46
	goto L10
L12:
	;
	goto L13
L13:
	;
	v54 = v49 & int32(127)
	if v50 != int32(-128) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v181 = int32(-140)
	if v173 < int32(0) {
		v214 = v181
		goto L8
	} else {
		goto L38
	}
L15:
	;
	v77 = int32(3)
	v78 = v49 & v77
	if base.Ui32(v77) <= base.Ui32(v54-int32(1)) {
		goto L28
	} else {
		goto L29
	}
L16:
	;
	v73 = v46 + v54
	if base.Ui32(v31) < base.Ui32(v73) {
		v214 = v44
		goto L8
	} else {
		goto L26
	}
L17:
	;
	if v54 == int32(1) {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	v68 = v32
	goto L19
L19:
	;
	v69 = v46 + v54
	if base.Ui32(v31) < base.Ui32(v69) {
		v214 = v44
		goto L8
	} else {
		goto L24
	}
L20:
	;
	if base.Ui32(int32(4)) < base.Ui32(v54) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v233 = int32(-140)
	goto L7
L22:
	;
	goto L23
L23:
	;
	v68 = int32(1) << (uint(v54<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L19
L24:
	;
	if v54 != 0 {
		v75 = v68
		v76 = v69
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v173 = int32(0)
	v176 = v46
	v179 = v68
	goto L14
L26:
	;
	v75 = int32(128)
	v76 = v73
	goto L15
L27:
	;
	v173 = v160
	v176 = v76
	v179 = v75
	goto L14
L28:
	;
	v85 = v49 & int32(124)
	v88 = v41 + v85 + int32(1)
	v94 = v85
	goto L31
L29:
	;
	v125 = int32(0)
	v128 = v46
	goto L30
L30:
	;
	v139 = v125
	v140 = v26 + v128
	v141 = v78
	goto L35
L31:
	;
	v103 = v94 - int32(4)
	if v103 != 0 {
		v94 = v103
		goto L31
	} else {
		goto L33
	}
L32:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v88-int32(4))), 0, 4)))
	v113 = int32(8)
	v117 = int32(base.Ui32((v107^base.I32_rotr(v107, int32(16)))&int32(-16711936))>>(uint(v113)%32)) ^ base.I32_rotr(v107, v113)
	if v78 == int32(0) {
		v160 = v117
		goto L27
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	v125 = v117
	v128 = v88
	goto L30
L35:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	v150 = v147 | v139<<(uint(int32(8))%32)
	v151 = int32(1)
	v154 = v141 - v151
	if v154 != 0 {
		v139 = v150
		v140 = v140 + v151
		v141 = v154
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v160 = v150
	goto L27
L37:
	;
	goto L36
L38:
	;
	if base.Ui32(v173) < base.Ui32(v179) {
		v214 = v181
		goto L8
	} else {
		goto L39
	}
L39:
	;
	v190 = v173
	v193 = v176
	goto L10
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v193
	if v190 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v233 = int32(0)
	goto L7
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v190
	v214 = v190
	goto L8
L47:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	if v234 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v320 = v234 + v311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v320
	if l1 == int32(0) {
		v460 = v320
		goto L1
	} else {
		goto L74
	}
L49:
	;
	v304 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v304)
	v311 = v301
	v312 = v3
	v314 = base.B2i32(v234 != v304)
	goto L48
L50:
	;
	v301 = int32(1)
	goto L49
L51:
	;
	goto L52
L52:
	;
	v242 = int32(1)
	v243 = v238 + v237
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	if v234 != v242 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v250 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	if v244&int32(255) != 0 {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v301 = int32(0)
	goto L49
L56:
	;
	if v250 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	if int32(0) <= base.I32_extend8_s(v244) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v311 = v242
	v312 = int32(0)
	v314 = v3
	goto L48
L59:
	;
	v262 = int32(0)
	v263 = int32(1)
	if v234 < int32(2) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	if base.Ui32(v244&int32(255)) <= base.Ui32(int32(128)) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v311 = v242
	v312 = int32(255)
	v314 = v3
	goto L48
L62:
	;
	v311 = v262
	v312 = int32(0)
	v314 = v263
	goto L48
L63:
	;
	goto L64
L64:
	;
	if v250 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v311 = v262
	v312 = int32(0)
	v314 = v263
	goto L48
L66:
	;
	goto L67
L67:
	;
	v270 = int32(0)
	if v244&int32(255) != int32(128) {
		v311 = v262
		v312 = v270
		v314 = v263
		goto L48
	} else {
		goto L68
	}
L68:
	;
	v275 = int32(1)
	v286 = v243 + v275
	v289 = v234 - v275
	goto L69
L69:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	v293 = base.B2i32(v291 == int32(0))
	if v291 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v311 = int32(1)
	v312 = int32(255)
	v314 = v293
	goto L48
L71:
	;
	goto L70
L72:
	;
	v294 = int32(1)
	v298 = v289 - v294
	if v298 != 0 {
		v286 = v286 + v294
		v289 = v298
		goto L69
	} else {
		goto L73
	}
L73:
	;
	v311 = int32(0)
	v312 = v270
	v314 = v293
	goto L48
L74:
	;
	if v314 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v329 = v238
	v330 = v237
	v331 = v320
	goto L77
L76:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))) = uint8(v312)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v329 = v327
	v330 = v326
	v331 = v328
	goto L77
L77:
	;
	v332 = v331 - v311
	if v332 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	base.MemoryCopy(m, v333+v311, v329+v330, v332)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v337 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v340 = v339 - v311
	if v340 <= int32(0) {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v454 + v455
	v460 = v454
	goto L1
L84:
	;
	v423 = v338 + v339 - int32(1)
	goto L96
L85:
	;
	if base.Ui32(int32(16)) <= base.Ui32(v340) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v348 = v340 & int32(2147483632)
	v349 = v348
	v351 = v311 + v338
	goto L89
L87:
	;
	v375 = int32(0)
	goto L88
L88:
	;
	v383 = v311 + v375
	v386 = v383 - v339
	v388 = v338 + v383
	goto L93
L89:
	;
	v361 = int32(0)
	base.Simd_p_fx3(m, v351)
	v366 = int32(16)
	v369 = v349 - v366
	if v369 != 0 {
		v349 = v369
		v351 = v351 + v366
		goto L89
	} else {
		goto L91
	}
L90:
	;
	if v348 == v340 {
		goto L84
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	v375 = v348
	goto L88
L93:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))))
	v400 = v398 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))) = uint8(v400)
	v402 = int32(1)
	v405 = v386 + v402
	if v405 != 0 {
		v386 = v405
		v388 = v388 + v402
		goto L93
	} else {
		goto L95
	}
L94:
	;
	goto L84
L95:
	;
	goto L94
L96:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))))
	v434 = int32(1)
	v435 = v433 + v434
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))) = uint8(v435)
	if v435&int32(255) != v435 {
		v423 = v423 - v434
		goto L96
	} else {
		goto L98
	}
L97:
	;
	goto L83
L98:
	;
	goto L97
}
func F_wolfSSL_make_eap_keys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v24 = int32(48)
	base.Simd_p_fx726(m, v13, v11)
	v31 = v13 + int32(165)
	v33 = F_strlen(m, l3)
	mBase = m.M
	v34 = int32(64)
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v35 == int32(3) {
		v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
		if base.Ui32(int32(2)) < base.Ui32(v39) {
			v43 = int32(1)
		} else {
			v43 = int32(0)
		}
	} else {
		v43 = int32(0)
	}
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	v48 = m.G0
	v50 = v48 - int32(128)
	m.G0 = v50
	if v43 != 0 {
		v52 = v33 + v34
		if base.Ui32(int32(128)) < base.Ui32(v52) {
			v70 = int32(-132)
		} else {
			if v33 != 0 {
				base.MemoryCopy(m, v50, l3, v33)
			} else {
			}
			base.MemoryCopy(m, v33+v50, v11, v34)
			v58 = int32(4)
			if v44 <= v58 {
				v62 = v58
			} else {
				v62 = v44
			}
			if v44 == int32(8) {
				v65 = v58
			} else {
				v65 = v62
			}
			v66 = F_wc_PRF(m, l1, l2, v31, v24, v50, v52, v65, v45, v46)
			mBase = m.M
			v70 = v66
		}
	} else {
		v67 = F_wc_PRF_TLSv1(m, l1, l2, v31, v24, l3, v33, v11, v34, v45, v46)
		mBase = m.M
		v70 = v67
	}
	m.G0 = v50 + int32(128)
	m.G0 = v11 - int32(-64)
	return v70
}
func F_wolfSSL_negotiate(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	if l0 == int32(0) {
		v53 = int32(-1)
		m.G0 = v6 + int32(16)
		return v53
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
		if v12&int32(3) != 0 {
			v32 = int32(-1)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			if v33&int32(768) != int32(256) {
				v53 = v32
				m.G0 = v6 + int32(16)
				return v53
			} else {
				v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 2))) = uint16(v38)
				v41 = v6 + int32(12)
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
				v43 = int32(3)
				v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
				if base.B2i32(v42 == v43)&base.B2i32(base.Ui32(v43) < base.Ui32(v45)) != 0 {
					v49 = F_wolfSSL_connect_TLSv13(m, l0)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						v53 = v49
						m.G0 = v6 + int32(16)
						return v53
					}
				} else {
					v51 = F_wolfSSL_connect(m, l0)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v53 = v51
						m.G0 = v6 + int32(16)
						return v53
					}
				}
			}
		} else {
			v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 14, 2))) = uint16(v15)
			v18 = v6 + int32(14)
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
			v20 = int32(3)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
			if base.B2i32(v19 == v20)&base.B2i32(base.Ui32(v20) < base.Ui32(v22)) != 0 {
				v26 = F_wolfSSL_accept_TLSv13(m, l0)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					v32 = v26
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					if v33&int32(768) != int32(256) {
						v53 = v32
						m.G0 = v6 + int32(16)
						return v53
					} else {
						v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 2))) = uint16(v38)
						v41 = v6 + int32(12)
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
						v43 = int32(3)
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
						if base.B2i32(v42 == v43)&base.B2i32(base.Ui32(v43) < base.Ui32(v45)) != 0 {
							v49 = F_wolfSSL_connect_TLSv13(m, l0)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								v53 = v49
								m.G0 = v6 + int32(16)
								return v53
							}
						} else {
							v51 = F_wolfSSL_connect(m, l0)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = v51
								m.G0 = v6 + int32(16)
								return v53
							}
						}
					}
				}
			} else {
				v30 = F_wolfSSL_accept(m, l0)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v32 = v30
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					if v33&int32(768) != int32(256) {
						v53 = v32
						m.G0 = v6 + int32(16)
						return v53
					} else {
						v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 2))) = uint16(v38)
						v41 = v6 + int32(12)
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
						v43 = int32(3)
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
						if base.B2i32(v42 == v43)&base.B2i32(base.Ui32(v43) < base.Ui32(v45)) != 0 {
							v49 = F_wolfSSL_connect_TLSv13(m, l0)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								v53 = v49
								m.G0 = v6 + int32(16)
								return v53
							}
						} else {
							v51 = F_wolfSSL_connect(m, l0)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = v51
								m.G0 = v6 + int32(16)
								return v53
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	v6 = int32(-173)
	if l0 == int32(0) {
		v29 = v6
		return v29
	} else {
		if l2 < int32(0) {
			v29 = v6
			return v29
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
			if v11 != 0 {
				m.T0[v11].(func(*base.Module, int32, int32, int32))(m, l0, int32(4), int32(1))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(4)
					if l1 == int32(0) {
						v29 = v6
						return v29
					} else {
						v23 = F_ReceiveData(m, l0, l1, l2, int32(0))
						mBase = m.M
						v24 = m.ExcPending
						if v24 != 0 {
							return int32(0)
						} else {
							v29 = v23 | v23>>(uint(int32(31))%32)
							return v29
						}
					}
				}
			} else {
				if l1 == int32(0) {
					v29 = v6
					return v29
				} else {
					v23 = F_ReceiveData(m, l0, l1, l2, int32(0))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						v29 = v23 | v23>>(uint(int32(31))%32)
						return v29
					}
				}
			}
		}
	}
}
func F_wolfSSL_recv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	v7 = int32(-173)
	if l0 == int32(0) {
		v32 = v7
		return v32
	} else {
		if l1 == int32(0) {
			v32 = v7
			return v32
		} else {
			if l2 < int32(0) {
				v32 = v7
				return v32
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4))) = l3
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
				if v16 != 0 {
					m.T0[v16].(func(*base.Module, int32, int32, int32))(m, l0, int32(4), int32(1))
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(4)
						v26 = F_ReceiveData(m, l0, l1, l2, int32(0))
						mBase = m.M
						v27 = m.ExcPending
						if v27 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4))) = v14
							v32 = v26 | v26>>(uint(int32(31))%32)
							return v32
						}
					}
				} else {
					v26 = F_ReceiveData(m, l0, l1, l2, int32(0))
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4))) = v14
						v32 = v26 | v26>>(uint(int32(31))%32)
						return v32
					}
				}
			}
		}
	}
}
func F_wolfSSL_set1_curves_list(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v3 = int32(0)
	if l0 == v3 {
		v14 = v3
		return v14
	} else {
		if l1 == int32(0) {
			v14 = v3
			return v14
		} else {
			v10 = F_set_curves_list(m, l0, int32(0), l1, int32(1))
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = v10
				return v14
			}
		}
	}
}
func F_wolfSSL_set1_host(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	v3 = int32(0)
	if l0 == v3 {
		v60 = v3
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 904, 4)))
		if v7 == int32(0) {
			v60 = v3
		} else {
			if l1 == int32(0) {
				base.MemoryFill(m, v7+int32(24), int32(0), int32(256))
			} else {
				v17 = F_strlen(m, l1)
				mBase = m.M
				if v17 == int32(0) {
					v49 = v3
				} else {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v17-int32(1))), 0, 1))))
					if v23 != 0 {
						v24 = int32(255)
						if base.Ui32(v24) <= base.Ui32(v17) {
							v27 = v24
						} else {
							v27 = v17
						}
						v36 = v27
						v39 = v7 + int32(24)
						if v36 != 0 {
							base.MemoryCopy(m, v39, l1, v36)
						} else {
						}
						v42 = int32(256) - v36
						if v42 == int32(0) {
							v49 = v36
						} else {
							base.MemoryFill(m, v36+v39, int32(0), v42)
							v49 = v36
						}
					} else {
						v28 = int32(255)
						v30 = v17 - int32(1)
						if base.Ui32(v28) <= base.Ui32(v30) {
							v33 = v28
						} else {
							v33 = v30
						}
						if v30 == int32(0) {
							v49 = v33
						} else {
							v36 = v33
							v39 = v7 + int32(24)
							if v36 != 0 {
								base.MemoryCopy(m, v39, l1, v36)
							} else {
							}
							v42 = int32(256) - v36
							if v42 == int32(0) {
								v49 = v36
							} else {
								base.MemoryFill(m, v36+v39, int32(0), v42)
								v49 = v36
							}
						}
					}
				}
				v52 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v49)), 24, 1))) = uint8(v52)
			}
			v60 = int32(1)
		}
	}
	return v60
}
