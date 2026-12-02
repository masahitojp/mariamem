package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_d2i_PUBKEY_bio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l0 == v3 {
		v40 = v3
		m.G0 = v9 + int32(16)
		return v40
	} else {
		v13 = F_wolfSSL_BIO_get_len(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 <= int32(0) {
				v40 = v3
				m.G0 = v9 + int32(16)
				return v40
			} else {
				v19 = F_wolfSSL_Malloc(m, v13)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v19
					if v19 == int32(0) {
						v40 = v3
						m.G0 = v9 + int32(16)
						return v40
					} else {
						v24 = F_wolfSSL_BIO_read(m, l0, v19, v13)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return int32(0)
						} else {
							if v24 != v13 {
								v37 = v3
								F_wolfSSL_Free(m, v19)
								mBase = m.M
								v39 = m.ExcPending
								if v39 != 0 {
									return int32(0)
								} else {
									v40 = v37
									m.G0 = v9 + int32(16)
									return v40
								}
							} else {
								v30 = F_wolfSSL_d2i_PUBKEY(m, int32(0), v9+int32(12), v13)
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									if l1 == int32(0) {
										v37 = v30
									} else {
										if v30 == int32(0) {
											v37 = v30
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v30
											v37 = v30
										}
									}
									F_wolfSSL_Free(m, v19)
									mBase = m.M
									v39 = m.ExcPending
									if v39 != 0 {
										return int32(0)
									} else {
										v40 = v37
										m.G0 = v9 + int32(16)
										return v40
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
func F_wolfSSL_d2i_SSL_SESSION(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	if l1 == int32(0) {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v11 == int32(0) {
			return int32(0)
		} else {
			v15 = F_wolfSSL_Malloc(m, int32(216))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if v15 == int32(0) {
					return int32(0)
				} else {
					v21 = int32(0)
					base.MemoryFill(m, v15, v21, int32(216))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(8))), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v21
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = int64(-4294967293)
					if l2 < int32(10) {
						if l0 == int32(0) {
							F_wolfSSL_FreeSession(m, l1, v15)
							mBase = m.M
							v219 = m.ExcPending
							if v219 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						} else {
							v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v215 != v15 {
								F_wolfSSL_FreeSession(m, l1, v15)
								mBase = m.M
								v219 = m.ExcPending
								if v219 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								return v15
							}
						}
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 1))) = uint8(v35)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 4)))
						v38 = int32(16)
						v41 = int32(-16711936)
						v43 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = int32(base.Ui32((v37^base.I32_rotr(v37, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v37, v43)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 5, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = int32(base.Ui32((v49^base.I32_rotr(v49, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v49, v43)
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 9, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 1))) = uint8(v61)
						if base.Ui32(int32(32)) < base.Ui32(v61) {
							if l0 == int32(0) {
								F_wolfSSL_FreeSession(m, l1, v15)
								mBase = m.M
								v219 = m.ExcPending
								if v219 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v215 != v15 {
									F_wolfSSL_FreeSession(m, l1, v15)
									mBase = m.M
									v219 = m.ExcPending
									if v219 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								} else {
									return v15
								}
							}
						} else {
							if base.Ui32(l2-int32(10)) < base.Ui32(v61+int32(50)) {
								if l0 == int32(0) {
									F_wolfSSL_FreeSession(m, l1, v15)
									mBase = m.M
									v219 = m.ExcPending
									if v219 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								} else {
									v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v215 != v15 {
										F_wolfSSL_FreeSession(m, l1, v15)
										mBase = m.M
										v219 = m.ExcPending
										if v219 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										return v15
									}
								}
							} else {
								if v61 != 0 {
									base.MemoryCopy(m, v15+int32(68), v34+int32(10), v61)
								} else {
								}
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 1))))
								v76 = v34 + v75
								base.Simd_p_fx871(m, v76, v15)
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 58, 1))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 150, 2))) = uint16(v89)
								v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 59, 1))))
								v92 = int32(32)
								if v91|v92 != v92 {
									if l0 == int32(0) {
										F_wolfSSL_FreeSession(m, l1, v15)
										mBase = m.M
										v219 = m.ExcPending
										if v219 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										if v215 != v15 {
											F_wolfSSL_FreeSession(m, l1, v15)
											mBase = m.M
											v219 = m.ExcPending
											if v219 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											return v15
										}
									}
								} else {
									v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))))
									v100 = base.B2i32(v91 == int32(32))
									v101 = v96&int32(254) | v100
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 1))) = uint8(v101)
									v104 = v75 + int32(60)
									if v91 == int32(32) {
										if l2-v104 < int32(32) {
											if l0 == int32(0) {
												F_wolfSSL_FreeSession(m, l1, v15)
												mBase = m.M
												v219 = m.ExcPending
												if v219 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											} else {
												v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												if v215 != v15 {
													F_wolfSSL_FreeSession(m, l1, v15)
													mBase = m.M
													v219 = m.ExcPending
													if v219 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												} else {
													return v15
												}
											}
										} else {
											v110 = v104 + v34
											base.Simd_p_fx93(m, v110, v15)
											v121 = v75 + int32(92)
											if l2-v121 < int32(2) {
												if l0 == int32(0) {
													F_wolfSSL_FreeSession(m, l1, v15)
													mBase = m.M
													v219 = m.ExcPending
													if v219 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												} else {
													v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													if v215 != v15 {
														F_wolfSSL_FreeSession(m, l1, v15)
														mBase = m.M
														v219 = m.ExcPending
														if v219 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													} else {
														return v15
													}
												}
											} else {
												v125 = v121 + v34
												v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 1))) = uint8(v126)
												v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 1, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 153, 1))) = uint8(v128)
												v130 = int32(2)
												v131 = v121 + v130
												if l2-v131 < v130 {
													if l0 == int32(0) {
														F_wolfSSL_FreeSession(m, l1, v15)
														mBase = m.M
														v219 = m.ExcPending
														if v219 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													} else {
														v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														if v215 != v15 {
															F_wolfSSL_FreeSession(m, l1, v15)
															mBase = m.M
															v219 = m.ExcPending
															if v219 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														} else {
															return v15
														}
													}
												} else {
													v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v131)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 154, 1))) = uint8(v136)
													v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 3, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 155, 1))) = uint8(v138)
													v141 = v121 + int32(4)
													if l2-v141 < int32(2) {
														if l0 == int32(0) {
															F_wolfSSL_FreeSession(m, l1, v15)
															mBase = m.M
															v219 = m.ExcPending
															if v219 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														} else {
															v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															if v215 != v15 {
																F_wolfSSL_FreeSession(m, l1, v15)
																mBase = m.M
																v219 = m.ExcPending
																if v219 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															} else {
																return v15
															}
														}
													} else {
														v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+v34)), 0, 2))))
														v147 = int32(8)
														v151 = v146<<(uint(v147)%32) | int32(base.Ui32(v146)>>(uint(v147)%32))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 2))) = uint16(v151)
														v154 = v151 & int32(65535)
														if base.Ui32(int32(20)) < base.Ui32(v154) {
															if l0 == int32(0) {
																F_wolfSSL_FreeSession(m, l1, v15)
																mBase = m.M
																v219 = m.ExcPending
																if v219 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															} else {
																v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																if v215 != v15 {
																	F_wolfSSL_FreeSession(m, l1, v15)
																	mBase = m.M
																	v219 = m.ExcPending
																	if v219 != 0 {
																		return int32(0)
																	} else {
																		return int32(0)
																	}
																} else {
																	return v15
																}
															}
														} else {
															v158 = v121 + int32(6)
															if l2-v158 < v154 {
																if l0 == int32(0) {
																	F_wolfSSL_FreeSession(m, l1, v15)
																	mBase = m.M
																	v219 = m.ExcPending
																	if v219 != 0 {
																		return int32(0)
																	} else {
																		return int32(0)
																	}
																} else {
																	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																	if v215 != v15 {
																		F_wolfSSL_FreeSession(m, l1, v15)
																		mBase = m.M
																		v219 = m.ExcPending
																		if v219 != 0 {
																			return int32(0)
																		} else {
																			return int32(0)
																		}
																	} else {
																		return v15
																	}
																}
															} else {
																if v154 != 0 {
																	base.MemoryCopy(m, v15+int32(158), v158+v34, v154)
																} else {
																}
																v165 = v158 + v154
																if base.Ui32(l2) <= base.Ui32(v165) {
																	if l0 == int32(0) {
																		F_wolfSSL_FreeSession(m, l1, v15)
																		mBase = m.M
																		v219 = m.ExcPending
																		if v219 != 0 {
																			return int32(0)
																		} else {
																			return int32(0)
																		}
																	} else {
																		v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																		if v215 != v15 {
																			F_wolfSSL_FreeSession(m, l1, v15)
																			mBase = m.M
																			v219 = m.ExcPending
																			if v219 != 0 {
																				return int32(0)
																			} else {
																				return int32(0)
																			}
																		} else {
																			return v15
																		}
																	}
																} else {
																	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v34)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 178, 1))) = uint8(v168)
																	if base.Ui32(int32(32)) < base.Ui32(v168) {
																		if l0 == int32(0) {
																			F_wolfSSL_FreeSession(m, l1, v15)
																			mBase = m.M
																			v219 = m.ExcPending
																			if v219 != 0 {
																				return int32(0)
																			} else {
																				return int32(0)
																			}
																		} else {
																			v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																			if v215 != v15 {
																				F_wolfSSL_FreeSession(m, l1, v15)
																				mBase = m.M
																				v219 = m.ExcPending
																				if v219 != 0 {
																					return int32(0)
																				} else {
																					return int32(0)
																				}
																			} else {
																				return v15
																			}
																		}
																	} else {
																		v173 = v165 + int32(1)
																		if l2-v173 < v168 {
																			if l0 == int32(0) {
																				F_wolfSSL_FreeSession(m, l1, v15)
																				mBase = m.M
																				v219 = m.ExcPending
																				if v219 != 0 {
																					return int32(0)
																				} else {
																					return int32(0)
																				}
																			} else {
																				v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																				if v215 != v15 {
																					F_wolfSSL_FreeSession(m, l1, v15)
																					mBase = m.M
																					v219 = m.ExcPending
																					if v219 != 0 {
																						return int32(0)
																					} else {
																						return int32(0)
																					}
																				} else {
																					return v15
																				}
																			}
																		} else {
																			if v168 != 0 {
																				base.MemoryCopy(m, v15+int32(179), v173+v34, v168)
																			} else {
																			}
																			v180 = v168 + v173
																			if base.Ui32(l2) <= base.Ui32(v180) {
																				if l0 == int32(0) {
																					F_wolfSSL_FreeSession(m, l1, v15)
																					mBase = m.M
																					v219 = m.ExcPending
																					if v219 != 0 {
																						return int32(0)
																					} else {
																						return int32(0)
																					}
																				} else {
																					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																					if v215 != v15 {
																						F_wolfSSL_FreeSession(m, l1, v15)
																						mBase = m.M
																						v219 = m.ExcPending
																						if v219 != 0 {
																							return int32(0)
																						} else {
																							return int32(0)
																						}
																					} else {
																						return v15
																					}
																				}
																			} else {
																				v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v34)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 211, 1))) = uint8(v183)
																				v186 = v180 + int32(1)
																				if l2-v186 < int32(2) {
																					if l0 == int32(0) {
																						F_wolfSSL_FreeSession(m, l1, v15)
																						mBase = m.M
																						v219 = m.ExcPending
																						if v219 != 0 {
																							return int32(0)
																						} else {
																							return int32(0)
																						}
																					} else {
																						v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																						if v215 != v15 {
																							F_wolfSSL_FreeSession(m, l1, v15)
																							mBase = m.M
																							v219 = m.ExcPending
																							if v219 != 0 {
																								return int32(0)
																							} else {
																								return int32(0)
																							}
																						} else {
																							return v15
																						}
																					}
																				} else {
																					v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+v34)), 0, 2))))
																					v192 = int32(8)
																					v196 = v191<<(uint(v192)%32) | int32(base.Ui32(v191)>>(uint(v192)%32))
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 2))) = uint16(v196)
																					if l0 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
																					} else {
																					}
																					v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 214, 1))))
																					v201 = v199 | int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 214, 1))) = uint8(v201)
																					v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v203 + v180 + int32(3)
																					return v15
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
										v121 = v104
										if l2-v121 < int32(2) {
											if l0 == int32(0) {
												F_wolfSSL_FreeSession(m, l1, v15)
												mBase = m.M
												v219 = m.ExcPending
												if v219 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											} else {
												v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												if v215 != v15 {
													F_wolfSSL_FreeSession(m, l1, v15)
													mBase = m.M
													v219 = m.ExcPending
													if v219 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												} else {
													return v15
												}
											}
										} else {
											v125 = v121 + v34
											v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 1))) = uint8(v126)
											v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 1, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 153, 1))) = uint8(v128)
											v130 = int32(2)
											v131 = v121 + v130
											if l2-v131 < v130 {
												if l0 == int32(0) {
													F_wolfSSL_FreeSession(m, l1, v15)
													mBase = m.M
													v219 = m.ExcPending
													if v219 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												} else {
													v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													if v215 != v15 {
														F_wolfSSL_FreeSession(m, l1, v15)
														mBase = m.M
														v219 = m.ExcPending
														if v219 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													} else {
														return v15
													}
												}
											} else {
												v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v131)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 154, 1))) = uint8(v136)
												v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 3, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 155, 1))) = uint8(v138)
												v141 = v121 + int32(4)
												if l2-v141 < int32(2) {
													if l0 == int32(0) {
														F_wolfSSL_FreeSession(m, l1, v15)
														mBase = m.M
														v219 = m.ExcPending
														if v219 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													} else {
														v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														if v215 != v15 {
															F_wolfSSL_FreeSession(m, l1, v15)
															mBase = m.M
															v219 = m.ExcPending
															if v219 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														} else {
															return v15
														}
													}
												} else {
													v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+v34)), 0, 2))))
													v147 = int32(8)
													v151 = v146<<(uint(v147)%32) | int32(base.Ui32(v146)>>(uint(v147)%32))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 2))) = uint16(v151)
													v154 = v151 & int32(65535)
													if base.Ui32(int32(20)) < base.Ui32(v154) {
														if l0 == int32(0) {
															F_wolfSSL_FreeSession(m, l1, v15)
															mBase = m.M
															v219 = m.ExcPending
															if v219 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														} else {
															v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															if v215 != v15 {
																F_wolfSSL_FreeSession(m, l1, v15)
																mBase = m.M
																v219 = m.ExcPending
																if v219 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															} else {
																return v15
															}
														}
													} else {
														v158 = v121 + int32(6)
														if l2-v158 < v154 {
															if l0 == int32(0) {
																F_wolfSSL_FreeSession(m, l1, v15)
																mBase = m.M
																v219 = m.ExcPending
																if v219 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															} else {
																v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																if v215 != v15 {
																	F_wolfSSL_FreeSession(m, l1, v15)
																	mBase = m.M
																	v219 = m.ExcPending
																	if v219 != 0 {
																		return int32(0)
																	} else {
																		return int32(0)
																	}
																} else {
																	return v15
																}
															}
														} else {
															if v154 != 0 {
																base.MemoryCopy(m, v15+int32(158), v158+v34, v154)
															} else {
															}
															v165 = v158 + v154
															if base.Ui32(l2) <= base.Ui32(v165) {
																if l0 == int32(0) {
																	F_wolfSSL_FreeSession(m, l1, v15)
																	mBase = m.M
																	v219 = m.ExcPending
																	if v219 != 0 {
																		return int32(0)
																	} else {
																		return int32(0)
																	}
																} else {
																	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																	if v215 != v15 {
																		F_wolfSSL_FreeSession(m, l1, v15)
																		mBase = m.M
																		v219 = m.ExcPending
																		if v219 != 0 {
																			return int32(0)
																		} else {
																			return int32(0)
																		}
																	} else {
																		return v15
																	}
																}
															} else {
																v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v34)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 178, 1))) = uint8(v168)
																if base.Ui32(int32(32)) < base.Ui32(v168) {
																	if l0 == int32(0) {
																		F_wolfSSL_FreeSession(m, l1, v15)
																		mBase = m.M
																		v219 = m.ExcPending
																		if v219 != 0 {
																			return int32(0)
																		} else {
																			return int32(0)
																		}
																	} else {
																		v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																		if v215 != v15 {
																			F_wolfSSL_FreeSession(m, l1, v15)
																			mBase = m.M
																			v219 = m.ExcPending
																			if v219 != 0 {
																				return int32(0)
																			} else {
																				return int32(0)
																			}
																		} else {
																			return v15
																		}
																	}
																} else {
																	v173 = v165 + int32(1)
																	if l2-v173 < v168 {
																		if l0 == int32(0) {
																			F_wolfSSL_FreeSession(m, l1, v15)
																			mBase = m.M
																			v219 = m.ExcPending
																			if v219 != 0 {
																				return int32(0)
																			} else {
																				return int32(0)
																			}
																		} else {
																			v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																			if v215 != v15 {
																				F_wolfSSL_FreeSession(m, l1, v15)
																				mBase = m.M
																				v219 = m.ExcPending
																				if v219 != 0 {
																					return int32(0)
																				} else {
																					return int32(0)
																				}
																			} else {
																				return v15
																			}
																		}
																	} else {
																		if v168 != 0 {
																			base.MemoryCopy(m, v15+int32(179), v173+v34, v168)
																		} else {
																		}
																		v180 = v168 + v173
																		if base.Ui32(l2) <= base.Ui32(v180) {
																			if l0 == int32(0) {
																				F_wolfSSL_FreeSession(m, l1, v15)
																				mBase = m.M
																				v219 = m.ExcPending
																				if v219 != 0 {
																					return int32(0)
																				} else {
																					return int32(0)
																				}
																			} else {
																				v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																				if v215 != v15 {
																					F_wolfSSL_FreeSession(m, l1, v15)
																					mBase = m.M
																					v219 = m.ExcPending
																					if v219 != 0 {
																						return int32(0)
																					} else {
																						return int32(0)
																					}
																				} else {
																					return v15
																				}
																			}
																		} else {
																			v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v34)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 211, 1))) = uint8(v183)
																			v186 = v180 + int32(1)
																			if l2-v186 < int32(2) {
																				if l0 == int32(0) {
																					F_wolfSSL_FreeSession(m, l1, v15)
																					mBase = m.M
																					v219 = m.ExcPending
																					if v219 != 0 {
																						return int32(0)
																					} else {
																						return int32(0)
																					}
																				} else {
																					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																					if v215 != v15 {
																						F_wolfSSL_FreeSession(m, l1, v15)
																						mBase = m.M
																						v219 = m.ExcPending
																						if v219 != 0 {
																							return int32(0)
																						} else {
																							return int32(0)
																						}
																					} else {
																						return v15
																					}
																				}
																			} else {
																				v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+v34)), 0, 2))))
																				v192 = int32(8)
																				v196 = v191<<(uint(v192)%32) | int32(base.Ui32(v191)>>(uint(v192)%32))
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 2))) = uint16(v196)
																				if l0 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
																				} else {
																				}
																				v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 214, 1))))
																				v201 = v199 | int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 214, 1))) = uint8(v201)
																				v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v203 + v180 + int32(3)
																				return v15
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
