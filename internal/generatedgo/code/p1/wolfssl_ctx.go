package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CTX_LoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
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
	var v71 int32
	_ = v71
	v7, v7__h = 0x0, 0x0
	v8 = int32(-173)
	if l0 == int32(0) {
		v71 = v8
		return v71
	} else {
		if l1 == int32(0) {
			v71 = v8
			return v71
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			if v13 == int32(0) {
				v71 = v8
				return v71
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
				if v16 != 0 {
					v67 = v16
					v68 = F_LoadCRL(m, v67, l1, l2, l3)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v71 = v68
						return v71
					}
				} else {
					v18 = F_wolfSSL_Malloc(m, int32(44))
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v18
						if v18 == int32(0) {
							v71 = int32(-1)
							return v71
						} else {
							v26 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v26
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 8))) = int64(0)
							v30, v30__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v18, int32(16), v30, v30__h)
							base.Simd_p_v128_store(m, v18, v26, v7, v7__h)
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
							if v13 != 0 {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
								v39 = v37
							} else {
								v39 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v13
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4))) = v39
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 8))) = int64(0)
							v47 = F_wc_InitMutex(m, v35+int32(12))
							mBase = m.M
							if v47 != 0 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4))) = int32(0)
							}
							if v47 != 0 {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
								F_FreeCRL(m, v52, int32(1))
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = int32(0)
									return int32(-1)
								}
							} else {
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 1))))
								v62 = v60 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 1))) = uint8(v62)
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
								v67 = v64
								v68 = F_LoadCRL(m, v67, l1, l2, l3)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									v71 = v68
									return v71
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CTX_SetCertCbCtx(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_CTX_SetTmpDH(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v9 = int32(-173)
	if l0 == int32(0) {
		v44 = v9
		return v44
	} else {
		if l1 == int32(0) {
			v44 = v9
			return v44
		} else {
			if l3 == int32(0) {
				v44 = v9
				return v44
			} else {
				v16 = int32(-125)
				v17 = F_wolfSSL_Malloc(m, l2)
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v21 = F_wolfSSL_Malloc(m, l4)
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						if v17 == int32(0) {
							v31 = v16
							if l0 == int32(0) {
								v44 = v31
								return v44
							} else {
								if v31 == int32(1) {
									v44 = v31
									return v44
								} else {
									if v17 != 0 {
										F_wolfSSL_Free(m, v17)
										v37 = m.ExcPending
										if v37 != 0 {
											return int32(0)
										} else {
											if v21 == int32(0) {
												v44 = v31
												return v44
											} else {
												F_wolfSSL_Free(m, v21)
												v41 = m.ExcPending
												if v41 != 0 {
													return int32(0)
												} else {
													v44 = v31
													return v44
												}
											}
										}
									} else {
										if v21 == int32(0) {
											v44 = v31
											return v44
										} else {
											F_wolfSSL_Free(m, v21)
											v41 = m.ExcPending
											if v41 != 0 {
												return int32(0)
											} else {
												v44 = v31
												return v44
											}
										}
									}
								}
							}
						} else {
							if v21 == int32(0) {
								v31 = v16
								if l0 == int32(0) {
									v44 = v31
									return v44
								} else {
									if v31 == int32(1) {
										v44 = v31
										return v44
									} else {
										if v17 != 0 {
											F_wolfSSL_Free(m, v17)
											v37 = m.ExcPending
											if v37 != 0 {
												return int32(0)
											} else {
												if v21 == int32(0) {
													v44 = v31
													return v44
												} else {
													F_wolfSSL_Free(m, v21)
													v41 = m.ExcPending
													if v41 != 0 {
														return int32(0)
													} else {
														v44 = v31
														return v44
													}
												}
											}
										} else {
											if v21 == int32(0) {
												v44 = v31
												return v44
											} else {
												F_wolfSSL_Free(m, v21)
												v41 = m.ExcPending
												if v41 != 0 {
													return int32(0)
												} else {
													v44 = v31
													return v44
												}
											}
										}
									}
								}
							} else {
								if l2 != 0 {
									base.MemoryCopy(m, v17, l1, l2)
								} else {
								}
								if l4 != 0 {
									base.MemoryCopy(m, v21, l3, l4)
								} else {
								}
								v29 = F_wolfssl_ctx_set_tmp_dh(m, l0, v17, l2, v21, l4)
								v30 = m.ExcPending
								if v30 != 0 {
									return int32(0)
								} else {
									v31 = v29
									if l0 == int32(0) {
										v44 = v31
										return v44
									} else {
										if v31 == int32(1) {
											v44 = v31
											return v44
										} else {
											if v17 != 0 {
												F_wolfSSL_Free(m, v17)
												v37 = m.ExcPending
												if v37 != 0 {
													return int32(0)
												} else {
													if v21 == int32(0) {
														v44 = v31
														return v44
													} else {
														F_wolfSSL_Free(m, v21)
														v41 = m.ExcPending
														if v41 != 0 {
															return int32(0)
														} else {
															v44 = v31
															return v44
														}
													}
												}
											} else {
												if v21 == int32(0) {
													v44 = v31
													return v44
												} else {
													F_wolfSSL_Free(m, v21)
													v41 = m.ExcPending
													if v41 != 0 {
														return int32(0)
													} else {
														v44 = v31
														return v44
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
func F_wolfSSL_CTX_SetTmpDH_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	v7 = m.G0
	v9 = v7 - int32(1040)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
	v14 = v9 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v14
	v16 = int32(-173)
	if l0 == int32(0) {
		v34 = v16
		v35 = v14
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		if v36 == int32(0) {
			m.G0 = v9 + int32(1040)
			return v34
		} else {
			if v35 == int32(0) {
				m.G0 = v9 + int32(1040)
				return v34
			} else {
				F_wolfSSL_Free(m, v35)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(1040)
					return v34
				}
			}
		}
	} else {
		if l1 == int32(0) {
			v34 = v16
			v35 = v14
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			if v36 == int32(0) {
				m.G0 = v9 + int32(1040)
				return v34
			} else {
				if v35 == int32(0) {
					m.G0 = v9 + int32(1040)
					return v34
				} else {
					F_wolfSSL_Free(m, v35)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(1040)
						return v34
					}
				}
			}
		} else {
			v25 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				if v25 != 0 {
					v34 = v25
					v35 = v29
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					if v36 == int32(0) {
						m.G0 = v9 + int32(1040)
						return v34
					} else {
						if v35 == int32(0) {
							m.G0 = v9 + int32(1040)
							return v34
						} else {
							F_wolfSSL_Free(m, v35)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								m.G0 = v9 + int32(1040)
								return v34
							}
						}
					}
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
					v32 = F_ws_ctx_ssl_set_tmp_dh(m, l0, int32(0), v29, v31, l2)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						v34 = v32
						v35 = v29
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						if v36 == int32(0) {
							m.G0 = v9 + int32(1040)
							return v34
						} else {
							if v35 == int32(0) {
								m.G0 = v9 + int32(1040)
								return v34
							} else {
								F_wolfSSL_Free(m, v35)
								mBase = m.M
								v42 = m.ExcPending
								if v42 != 0 {
									return int32(0)
								} else {
									m.G0 = v9 + int32(1040)
									return v34
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CTX_UnloadCAs(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	v4 = int32(-173)
	if l0 == int32(0) {
		v29 = v4
		return v29
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		if v7 == int32(0) {
			v29 = v4
			return v29
		} else {
			v12 = v7 + int32(92)
			v15 = F___pthread_mutex_lock(m, v12)
			mBase = m.M
			if v15 != 0 {
				v29 = int32(-106)
				return v29
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
				F_FreeSignerTable(m, v7, int32(11), v18)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					v25 = F___pthread_mutex_unlock(m, v12)
					mBase = m.M
					v29 = int32(1)
					return v29
				}
			}
		}
	}
}
func F_wolfSSL_CTX_add0_chain_cert(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v3 = F_wolfSSL_CTX_add1_chain_cert(m, l0, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if l1 == int32(0) {
			return v3
		} else {
			if v3 == int32(0) {
				return v3
			} else {
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
				if v11 == int32(0) {
					return v3
				} else {
					v16 = int32(1)
					v18 = base.AtomicRmwSub32(m, l1+int32(164), int32(0), v16)
					if v18 != v16 {
						return v3
					} else {
						F_FreeX509(m, l1)
						mBase = m.M
						v22 = m.ExcPending
						if v22 != 0 {
							return int32(0)
						} else {
							F_wolfSSL_Free(m, l1)
							mBase = m.M
							v24 = m.ExcPending
							if v24 != 0 {
								return int32(0)
							} else {
								return v3
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CTX_add1_chain_cert(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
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
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v59 int32
	_ = v59
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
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
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l0 == v3 {
		v214 = v3
		m.G0 = v12 + int32(16)
		return v214
	} else {
		if l1 == int32(0) {
			v214 = v3
			m.G0 = v12 + int32(16)
			return v214
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
			if v18 == int32(0) {
				v214 = v3
				m.G0 = v12 + int32(16)
				return v214
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				if v21 == int32(0) {
					v24 = F_wolfSSL_CTX_use_certificate(m, l0, l1)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						v214 = v24
						m.G0 = v12 + int32(16)
						return v214
					}
				} else {
					v29 = l1 + int32(164)
					v31 = int32(0)
					v32 = base.AtomicRmwAdd32(m, v29, v31, int32(1))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
					v36 = int32(2)
					v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
					v46 = F_ProcessBuffer(m, l0, v34, v35, v36, int32(6), v31, v31, v31, base.B2i32(v41&v36 == v31), l1)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						if v46 != int32(1) {
							v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
							if v198 == int32(0) {
								v214 = int32(0)
								m.G0 = v12 + int32(16)
								return v214
							} else {
								v201 = int32(1)
								v203 = base.AtomicRmwSub32(m, v29, int32(0), v201)
								if v203 != v201 {
									v214 = int32(0)
									m.G0 = v12 + int32(16)
									return v214
								} else {
									F_FreeX509(m, l1)
									mBase = m.M
									v207 = m.ExcPending
									if v207 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, l1)
										mBase = m.M
										v209 = m.ExcPending
										if v209 != 0 {
											return int32(0)
										} else {
											v214 = int32(0)
											m.G0 = v12 + int32(16)
											return v214
										}
									}
								}
							}
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
							v55 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
							if v50 != 0 {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
								v59 = v58
							} else {
								v59 = v55
							}
							if base.Ui32(int32(-4)) < base.Ui32(v59) {
								v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
								if v198 == int32(0) {
									v214 = int32(0)
									m.G0 = v12 + int32(16)
									return v214
								} else {
									v201 = int32(1)
									v203 = base.AtomicRmwSub32(m, v29, int32(0), v201)
									if v203 != v201 {
										v214 = int32(0)
										m.G0 = v12 + int32(16)
										return v214
									} else {
										F_FreeX509(m, l1)
										mBase = m.M
										v207 = m.ExcPending
										if v207 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, l1)
											mBase = m.M
											v209 = m.ExcPending
											if v209 != 0 {
												return int32(0)
											} else {
												v214 = int32(0)
												m.G0 = v12 + int32(16)
												return v214
											}
										}
									}
								}
							} else {
								if base.Ui32(int32(-4)-v59) < base.Ui32(v53) {
									v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
									if v198 == int32(0) {
										v214 = int32(0)
										m.G0 = v12 + int32(16)
										return v214
									} else {
										v201 = int32(1)
										v203 = base.AtomicRmwSub32(m, v29, int32(0), v201)
										if v203 != v201 {
											v214 = int32(0)
											m.G0 = v12 + int32(16)
											return v214
										} else {
											F_FreeX509(m, l1)
											mBase = m.M
											v207 = m.ExcPending
											if v207 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, l1)
												mBase = m.M
												v209 = m.ExcPending
												if v209 != 0 {
													return int32(0)
												} else {
													v214 = int32(0)
													m.G0 = v12 + int32(16)
													return v214
												}
											}
										}
									}
								} else {
									v71 = F_AllocDer(m, v12+int32(12), v59+v53+int32(3), int32(0), v51)
									mBase = m.M
									v72 = m.ExcPending
									if v72 != 0 {
										return int32(0)
									} else {
										if v71 != 0 {
											v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
											if v198 == int32(0) {
												v214 = int32(0)
												m.G0 = v12 + int32(16)
												return v214
											} else {
												v201 = int32(1)
												v203 = base.AtomicRmwSub32(m, v29, int32(0), v201)
												if v203 != v201 {
													v214 = int32(0)
													m.G0 = v12 + int32(16)
													return v214
												} else {
													F_FreeX509(m, l1)
													mBase = m.M
													v207 = m.ExcPending
													if v207 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, l1)
														mBase = m.M
														v209 = m.ExcPending
														if v209 != 0 {
															return int32(0)
														} else {
															v214 = int32(0)
															m.G0 = v12 + int32(16)
															return v214
														}
													}
												}
											}
										} else {
											if v50 == int32(0) {
											} else {
												if v59 == int32(0) {
												} else {
													v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
													v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
													v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
													base.MemoryCopy(m, v78, v79, v59)
												}
											}
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
											v85 = v84 + v59
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2, 1))) = uint8(v53)
											v88 = int32(base.Ui32(v53) >> (uint(int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1, 1))) = uint8(v88)
											v91 = int32(base.Ui32(v53) >> (uint(int32(16)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v91)
											if v53 != 0 {
												v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
												base.MemoryCopy(m, v94+v59+int32(3), v54, v53)
											} else {
											}
											F_FreeDer(m, l0+int32(56))
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
												return int32(0)
											} else {
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v101
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
												if v103 == int32(0) {
													v107 = F_wolfSSL_Malloc(m, int32(24))
													mBase = m.M
													v108 = m.ExcPending
													if v108 != 0 {
														return int32(0)
													} else {
														if v107 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(0)
															v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
															if v198 == int32(0) {
																v214 = int32(0)
																m.G0 = v12 + int32(16)
																return v214
															} else {
																v201 = int32(1)
																v203 = base.AtomicRmwSub32(m, v29, int32(0), v201)
																if v203 != v201 {
																	v214 = int32(0)
																	m.G0 = v12 + int32(16)
																	return v214
																} else {
																	F_FreeX509(m, l1)
																	mBase = m.M
																	v207 = m.ExcPending
																	if v207 != 0 {
																		return int32(0)
																	} else {
																		F_wolfSSL_Free(m, l1)
																		mBase = m.M
																		v209 = m.ExcPending
																		if v209 != 0 {
																			return int32(0)
																		} else {
																			v214 = int32(0)
																			m.G0 = v12 + int32(16)
																			return v214
																		}
																	}
																}
															}
														} else {
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 16, 8))) = int64(0)
															v113, v113__h = 0x0, 0x0
															base.Simd_p_v128_store(m, v107, int32(0), v113, v113__h)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v107
															v117 = v107
															v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
															if v118 == int32(0) {
																v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4)))
																if v121 == int32(5) {
																	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 8))) = v124
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = l1
																}
																v127 = int32(1)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v127
																v214 = v127
																m.G0 = v12 + int32(16)
																return v214
															} else {
																v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4)))
																v132 = F_wolfSSL_Malloc(m, int32(24))
																mBase = m.M
																v133 = m.ExcPending
																if v133 != 0 {
																	return int32(0)
																} else {
																	if v132 == int32(0) {
																		v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
																		if v198 == int32(0) {
																			v214 = int32(0)
																			m.G0 = v12 + int32(16)
																			return v214
																		} else {
																			v201 = int32(1)
																			v203 = base.AtomicRmwSub32(m, v29, int32(0), v201)
																			if v203 != v201 {
																				v214 = int32(0)
																				m.G0 = v12 + int32(16)
																				return v214
																			} else {
																				F_FreeX509(m, l1)
																				mBase = m.M
																				v207 = m.ExcPending
																				if v207 != 0 {
																					return int32(0)
																				} else {
																					F_wolfSSL_Free(m, l1)
																					mBase = m.M
																					v209 = m.ExcPending
																					if v209 != 0 {
																						return int32(0)
																					} else {
																						v214 = int32(0)
																						m.G0 = v12 + int32(16)
																						return v214
																					}
																				}
																			}
																		}
																	} else {
																		v136, v136__h = 0x0, 0x0
																		base.Simd_p_v128_store(m, v132, int32(0), v136, v136__h)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 8))) = int64(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4))) = v130
																		v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
																		v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 20, 4))) = v143
																		if v143 == int32(5) {
																			v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 8))) = v147
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = l1
																		}
																		v150 = int32(1)
																		v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v151 + v150
																		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4)))
																		if v155 == int32(0) {
																			v171 = v142
																			v175 = v117
																		} else {
																			v158 = v142
																			v164 = v155
																			for {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v158
																				v169 = v158 - int32(1)
																				v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4)))
																				if v170 != 0 {
																					v158 = v169
																					v164 = v170
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v171 = v169
																			v175 = v164
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v171
																		v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 4))) = v181
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 4))) = v132
																		v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
																		if int32(0) < v184 {
																			v214 = v150
																			m.G0 = v12 + int32(16)
																			return v214
																		} else {
																			v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
																			if v198 == int32(0) {
																				v214 = int32(0)
																				m.G0 = v12 + int32(16)
																				return v214
																			} else {
																				v201 = int32(1)
																				v203 = base.AtomicRmwSub32(m, v29, int32(0), v201)
																				if v203 != v201 {
																					v214 = int32(0)
																					m.G0 = v12 + int32(16)
																					return v214
																				} else {
																					F_FreeX509(m, l1)
																					mBase = m.M
																					v207 = m.ExcPending
																					if v207 != 0 {
																						return int32(0)
																					} else {
																						F_wolfSSL_Free(m, l1)
																						mBase = m.M
																						v209 = m.ExcPending
																						if v209 != 0 {
																							return int32(0)
																						} else {
																							v214 = int32(0)
																							m.G0 = v12 + int32(16)
																							return v214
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
													v117 = v103
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
													if v118 == int32(0) {
														v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4)))
														if v121 == int32(5) {
															v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 8))) = v124
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = l1
														}
														v127 = int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v127
														v214 = v127
														m.G0 = v12 + int32(16)
														return v214
													} else {
														v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4)))
														v132 = F_wolfSSL_Malloc(m, int32(24))
														mBase = m.M
														v133 = m.ExcPending
														if v133 != 0 {
															return int32(0)
														} else {
															if v132 == int32(0) {
																v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
																if v198 == int32(0) {
																	v214 = int32(0)
																	m.G0 = v12 + int32(16)
																	return v214
																} else {
																	v201 = int32(1)
																	v203 = base.AtomicRmwSub32(m, v29, int32(0), v201)
																	if v203 != v201 {
																		v214 = int32(0)
																		m.G0 = v12 + int32(16)
																		return v214
																	} else {
																		F_FreeX509(m, l1)
																		mBase = m.M
																		v207 = m.ExcPending
																		if v207 != 0 {
																			return int32(0)
																		} else {
																			F_wolfSSL_Free(m, l1)
																			mBase = m.M
																			v209 = m.ExcPending
																			if v209 != 0 {
																				return int32(0)
																			} else {
																				v214 = int32(0)
																				m.G0 = v12 + int32(16)
																				return v214
																			}
																		}
																	}
																}
															} else {
																v136, v136__h = 0x0, 0x0
																base.Simd_p_v128_store(m, v132, int32(0), v136, v136__h)
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 8))) = int64(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4))) = v130
																v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
																v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 20, 4))) = v143
																if v143 == int32(5) {
																	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 8))) = v147
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = l1
																}
																v150 = int32(1)
																v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v151 + v150
																v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4)))
																if v155 == int32(0) {
																	v171 = v142
																	v175 = v117
																} else {
																	v158 = v142
																	v164 = v155
																	for {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v158
																		v169 = v158 - int32(1)
																		v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4)))
																		if v170 != 0 {
																			v158 = v169
																			v164 = v170
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v171 = v169
																	v175 = v164
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v171
																v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 4))) = v181
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 4))) = v132
																v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
																if int32(0) < v184 {
																	v214 = v150
																	m.G0 = v12 + int32(16)
																	return v214
																} else {
																	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
																	if v198 == int32(0) {
																		v214 = int32(0)
																		m.G0 = v12 + int32(16)
																		return v214
																	} else {
																		v201 = int32(1)
																		v203 = base.AtomicRmwSub32(m, v29, int32(0), v201)
																		if v203 != v201 {
																			v214 = int32(0)
																			m.G0 = v12 + int32(16)
																			return v214
																		} else {
																			F_FreeX509(m, l1)
																			mBase = m.M
																			v207 = m.ExcPending
																			if v207 != 0 {
																				return int32(0)
																			} else {
																				F_wolfSSL_Free(m, l1)
																				mBase = m.M
																				v209 = m.ExcPending
																				if v209 != 0 {
																					return int32(0)
																				} else {
																					v214 = int32(0)
																					m.G0 = v12 + int32(16)
																					return v214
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
func F_wolfSSL_CTX_add_extra_chain_cert(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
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
	var v71 int32
	_ = v71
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
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l0 == v3 {
		v144 = v3
		m.G0 = v11 + int32(16)
		return v144
	} else {
		if l1 == int32(0) {
			v144 = v3
			m.G0 = v11 + int32(16)
			return v144
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
			if v17 == int32(0) {
				v144 = v3
				m.G0 = v11 + int32(16)
				return v144
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				if v20 == int32(0) {
					v144 = v3
					m.G0 = v11 + int32(16)
					return v144
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
					if v23 <= int32(0) {
						v144 = v3
						m.G0 = v11 + int32(16)
						return v144
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						if v26 == int32(0) {
							v29 = int32(2)
							v30 = int32(0)
							v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
							v39 = F_ProcessBuffer(m, l0, v20, v23, v29, v30, v30, v30, int32(1), base.B2i32(v34&v29 == v30), l0)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								if v39 == int32(1) {
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
									if v122 == int32(0) {
										v144 = int32(1)
										m.G0 = v11 + int32(16)
										return v144
									} else {
										v126 = int32(1)
										v131 = base.AtomicRmwSub32(m, l1+int32(164), int32(0), v126)
										if v131 != v126 {
											v144 = v126
											m.G0 = v11 + int32(16)
											return v144
										} else {
											F_FreeX509(m, l1)
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, l1)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													v144 = v126
													m.G0 = v11 + int32(16)
													return v144
												}
											}
										}
									}
								} else {
									v144 = v3
									m.G0 = v11 + int32(16)
									return v144
								}
							}
						} else {
							v45 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v45
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
							v51 = F_AllocCopyDer(m, v11+int32(8), v20, v23, v45, v50)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								if v51 != 0 {
									v144 = v3
									m.G0 = v11 + int32(16)
									return v144
								} else {
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
									v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
									v62 = F_AddCA(m, v53, v11+int32(8), int32(1), base.B2i32(v57&int32(2) == int32(0)))
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										return int32(0)
									} else {
										if v62 != int32(1) {
											v144 = v3
											m.G0 = v11 + int32(16)
											return v144
										} else {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
											if v66 != 0 {
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
												v71 = v70
											} else {
												v71 = v3
											}
											if base.Ui32(int32(-4)) < base.Ui32(v71) {
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v138 + int32(1)
												v144 = int32(0)
												m.G0 = v11 + int32(16)
												return v144
											} else {
												if base.Ui32(int32(-4)-v71) < base.Ui32(v23) {
													v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v138 + int32(1)
													v144 = int32(0)
													m.G0 = v11 + int32(16)
													return v144
												} else {
													v83 = F_AllocDer(m, v11+int32(12), v23+v71+int32(3), int32(0), v67)
													mBase = m.M
													v84 = m.ExcPending
													if v84 != 0 {
														return int32(0)
													} else {
														if v83 != 0 {
															v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v138 + int32(1)
															v144 = int32(0)
															m.G0 = v11 + int32(16)
															return v144
														} else {
															if v66 == int32(0) {
															} else {
																if v71 == int32(0) {
																} else {
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
																	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
																	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
																	base.MemoryCopy(m, v90, v91, v71)
																}
															}
															v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
															v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
															v97 = v96 + v71
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))) = uint8(v23)
															v100 = int32(base.Ui32(v23) >> (uint(int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 1))) = uint8(v100)
															v103 = int32(base.Ui32(v23) >> (uint(int32(16)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v103)
															if v23 != 0 {
																v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
																v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
																base.MemoryCopy(m, v106+v71+int32(3), v20, v23)
															} else {
															}
															F_FreeDer(m, l0+int32(56))
															mBase = m.M
															v112 = m.ExcPending
															if v112 != 0 {
																return int32(0)
															} else {
																v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v113
																v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v115 + int32(1)
																v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
																if v122 == int32(0) {
																	v144 = int32(1)
																	m.G0 = v11 + int32(16)
																	return v144
																} else {
																	v126 = int32(1)
																	v131 = base.AtomicRmwSub32(m, l1+int32(164), int32(0), v126)
																	if v131 != v126 {
																		v144 = v126
																		m.G0 = v11 + int32(16)
																		return v144
																	} else {
																		F_FreeX509(m, l1)
																		mBase = m.M
																		v135 = m.ExcPending
																		if v135 != 0 {
																			return int32(0)
																		} else {
																			F_wolfSSL_Free(m, l1)
																			mBase = m.M
																			v137 = m.ExcPending
																			if v137 != 0 {
																				return int32(0)
																			} else {
																				v144 = v126
																				m.G0 = v11 + int32(16)
																				return v144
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
func F_wolfSSL_CTX_check_private_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v22 int32
	_ = v22
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	v5 = m.G0
	v7 = v5 - int32(1424)
	m.G0 = v7
	if l0 == int32(0) {
		v80 = int32(0)
		F_WOLFSSL_ERROR_LINE(m, int32(-166), int32(8415983), int32(429), int32(8706933), v80)
		mBase = m.M
		v87 = m.ExcPending
		if v87 != 0 {
			return int32(0)
		} else {
			v88 = v80
			m.G0 = v7 + int32(1424)
			return v88
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		if v11 == int32(0) {
			v80 = int32(0)
			F_WOLFSSL_ERROR_LINE(m, int32(-166), int32(8415983), int32(429), int32(8706933), v80)
			mBase = m.M
			v87 = m.ExcPending
			if v87 != 0 {
				return int32(0)
			} else {
				v88 = v80
				m.G0 = v7 + int32(1424)
				return v88
			}
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			if v14 == int32(0) {
				v80 = int32(0)
				F_WOLFSSL_ERROR_LINE(m, int32(-166), int32(8415983), int32(429), int32(8706933), v80)
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					return int32(0)
				} else {
					v88 = v80
					m.G0 = v7 + int32(1424)
					return v88
				}
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
				v21, v21__h = 0x0, 0x0
				if v7 != 0 {
					v22 = int32(0)
					base.MemoryFill(m, v7, v22, int32(1420))
					v25, v25__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v7, int32(1272), v25, v25__h)
					v28 = int32(12)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1148, 1))) = uint8(v28)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1136, 1))) = uint8(v28)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1124, 1))) = uint8(v28)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1112, 1))) = uint8(v28)
					v36 = int32(19)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1100, 1))) = uint8(v36)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1088, 1))) = uint8(v28)
					v40 = int32(127)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1006, 2))) = uint16(v40)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 856, 4))) = v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 852, 4))) = v18
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 844, 4))) = v17
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 477, 1))) = uint8(v22)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 1))) = uint8(v28)
					base.Simd_p_v128_store(m, v7, int32(1256), v21, v21__h)
					base.Simd_p_v128_store(m, v7, int32(1288), v21, v21__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1304, 4))) = v22
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1252, 4))) = v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1276, 4))) = v20
				} else {
				}
				v57 = int32(0)
				v61 = F_ParseCertRelative(m, v7, v57, v57, v57, v57)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					if v61 != 0 {
						F_FreeDecodedCert(m, v7)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v80 = int32(0)
							F_WOLFSSL_ERROR_LINE(m, int32(-166), int32(8415983), int32(429), int32(8706933), v80)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int32(0)
							} else {
								v88 = v80
								m.G0 = v7 + int32(1424)
								return v88
							}
						}
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						v71 = F_wc_CheckPrivateKeyCert(m, v68, v69, v7, int32(0), v19)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							F_FreeDecodedCert(m, v7)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								if v71 == int32(1) {
									v88 = int32(1)
									m.G0 = v7 + int32(1424)
									return v88
								} else {
									v80 = int32(0)
									F_WOLFSSL_ERROR_LINE(m, int32(-166), int32(8415983), int32(429), int32(8706933), v80)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										return int32(0)
									} else {
										v88 = v80
										m.G0 = v7 + int32(1424)
										return v88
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
func F_wolfSSL_CTX_get_default_passwd_cb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
		return v6
	}
}
func F_wolfSSL_CTX_get_verify_callback(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
		return v6
	}
}
func F_wolfSSL_CTX_load_verify_chain_buffer_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F_wolfSSL_CTX_load_verify_buffer_ex(m, l0, l1, l2, l3, int32(1), int32(0))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_wolfSSL_CTX_set0_CA_list(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v6 == int32(0) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = l1
	goto L3
L5:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v9) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v39 = v6
	goto L18
L7:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v9)%32))&int32(1) == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v25 = v6
	goto L9
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	if v29 != int32(5) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L4
L11:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	m.T0[v22].(func(*base.Module, int32))(m, v32)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	F_wolfSSL_Free(m, v25)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L14
	} else {
		goto L16
	}
L14:
	;
	return
L15:
	;
	goto L13
L16:
	;
	if v28 != 0 {
		v25 = v28
		goto L9
	} else {
		goto L17
	}
L17:
	;
	goto L10
L18:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	F_wolfSSL_Free(m, v39)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L14
	} else {
		goto L20
	}
L19:
	;
	goto L4
L20:
	;
	if v42 != 0 {
		v39 = v42
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
}
func F_wolfSSL_CTX_set_cipher_list_bytes(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	v4 = int32(0)
	if l0 == v4 {
		v211 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v211
L2:
	;
	v7 = F_AllocateCtxSuites(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v7 != 0 {
		v211 = v4
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v12 = int32(0)
	if v11 == v12 {
		v185 = v12
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v211 = base.B2i32(v208 != int32(0))
	goto L1
L7:
	;
	v208 = v185
	goto L6
L8:
	;
	if l1 == int32(0) {
		v185 = v12
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if l2&int32(1) != 0 {
		v185 = v12
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if l2 < int32(2) {
		v185 = v12
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v36 = v12
	v37 = v12
	v38 = v12
	v39 = v12
	v42 = v12
	goto L12
L12:
	;
	v46 = int32(0)
	v47 = l1 + v39
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1, 1))))
	v50 = F_GetCipherNameInternal(m, v48, v49)
	mBase = m.M
	v53 = F_strcmp(m, v50, int32(8632405))
	mBase = m.M
	if v53 == v46 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if v152 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L14:
	;
	if v39+int32(3) < l2 {
		v36 = v146
		v37 = v147
		v38 = v148
		v39 = v39 + int32(2)
		v42 = v152
		goto L12
	} else {
		goto L41
	}
L15:
	;
	v146 = v36
	v147 = v37
	v148 = v38
	v152 = v42
	goto L14
L16:
	;
	if v37 <= int32(0) {
		v88 = v46
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v88 != v37 {
		goto L15
	} else {
		goto L26
	}
L18:
	;
	v62 = v46
	goto L19
L19:
	;
	v72 = v11 + v62
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(4))), 0, 1))))
	if v48 == v75 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v88 = v82
	goto L17
L21:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(5))), 0, 1))))
	if v79 == v49 {
		v88 = v62
		goto L17
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v82 = v62 + int32(2)
	if v82 < v37 {
		v62 = v82
		goto L19
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	goto L20
L26:
	;
	if int32(298) < v37 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v208 = int32(0)
	goto L6
L28:
	;
	goto L29
L29:
	;
	v102 = v37 + (v11 + int32(4))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v48)
	v104 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v104)), 0, 1))) = uint8(v49)
	v109 = v37 + int32(2)
	switch v48 {
	case 0:
		goto L33
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto L31
	case 19:
		v146 = v104
		v147 = v109
		v148 = v104
		v152 = v104
		goto L14
	default:
		goto L34
	}
L30:
	;
	v146 = v104
	v147 = v109
	v148 = v127
	v152 = v104
	goto L14
L31:
	;
	if v38 != 0 {
		goto L38
	} else {
		goto L39
	}
L32:
	;
	v127 = int32(1)
	goto L30
L33:
	;
	if v49&int32(254) != int32(198) {
		goto L31
	} else {
		goto L37
	}
L34:
	;
	if v48 != int32(192) {
		goto L31
	} else {
		goto L35
	}
L35:
	;
	if v49&int32(254) == int32(180) {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	goto L32
L38:
	;
	v127 = v38
	goto L30
L39:
	;
	v124 = F_strstr(m, v50, int32(8799195))
	mBase = m.M
	if v124 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v146 = v36
	v147 = v109
	v148 = v104
	v152 = v104
	goto L14
L41:
	;
	goto L13
L42:
	;
	v208 = int32(0)
	goto L6
L43:
	;
	goto L44
L44:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v147)
	if v146 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v170 = int32(2)
	goto L47
L46:
	;
	v170 = int32(0)
	goto L47
L47:
	;
	v172 = int32(1)
	F_InitSuitesHashSigAlgo(m, v11+int32(304), v170|v148, v172, v146, v146, v11+int32(2))
	mBase = m.M
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 348, 1))))
	v178 = v176 | v172
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 348, 1))) = uint8(v178)
	v185 = int32(1)
	goto L7
}
func F_wolfSSL_CTX_set_min_proto_version(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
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
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	v3 = int32(0)
	if l0 == v3 {
		return int32(0)
	} else {
		if l1 != 0 {
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
			v13 = v11 & int32(-65)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v13)
			switch l1 - int32(768) {
			case 0:
				v111 = l1
				v113 = v3
				v114 = v13
			case 1:
				v111 = l1
				v113 = int32(1)
				v114 = v13
			case 2:
				v111 = l1
				v113 = int32(2)
				v114 = v13
			case 3:
				v111 = l1
				v113 = int32(3)
				v114 = v13
			case 4:
				v111 = l1
				v113 = int32(4)
				v114 = v13
			default:
				switch l1 - int32(65277) {
				case 0:
					v111 = l1
					v113 = int32(6)
					v114 = v13
				default:
					v111 = l1
					v113 = int32(7)
					v114 = v13
				case 2:
					v111 = l1
					v113 = int32(5)
					v114 = v13
				}
			}
		} else {
			v20 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v20)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			v24 = int32(738205696)
			if v23&v24 == v24 {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v34 | int32(4096)
				v38 = int32(738205696)
				if v34&v38 == v38 {
					v47 = int32(2)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v47)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					v52 = v50 | int32(12288)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v52
					v54 = int32(738205696)
					if v52&v54 == v54 {
						v63 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v63)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						v68 = v66 | int32(67121152)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v68
						v70 = int32(738205696)
						if v68&v70 == v70 {
							v79 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							v84 = v82 | int32(201338880)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
							v86 = int32(738205696)
							if v84&v86 == v86 {
								v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
								v111 = int32(0)
								v113 = int32(7)
								v114 = v95
							} else {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
								if v91 != int32(3) {
									v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v111 = int32(0)
									v113 = int32(7)
									v114 = v95
								} else {
									v104 = int32(772)
									v106 = v79
									v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v109 = v107 | int32(64)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
									v111 = v104
									v113 = v106
									v114 = v109
								}
							}
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
							if v75 != int32(3) {
								v79 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v84 = v82 | int32(201338880)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
								v86 = int32(738205696)
								if v84&v86 == v86 {
									v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v111 = int32(0)
									v113 = int32(7)
									v114 = v95
								} else {
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
									if v91 != int32(3) {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v111 = int32(0)
										v113 = int32(7)
										v114 = v95
									} else {
										v104 = int32(772)
										v106 = v79
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v109 = v107 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
										v111 = v104
										v113 = v106
										v114 = v109
									}
								}
							} else {
								v104 = int32(771)
								v106 = v63
								v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
								v109 = v107 | int32(64)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
								v111 = v104
								v113 = v106
								v114 = v109
							}
						}
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
						if v59 != int32(3) {
							v63 = int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v63)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							v68 = v66 | int32(67121152)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v68
							v70 = int32(738205696)
							if v68&v70 == v70 {
								v79 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v84 = v82 | int32(201338880)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
								v86 = int32(738205696)
								if v84&v86 == v86 {
									v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v111 = int32(0)
									v113 = int32(7)
									v114 = v95
								} else {
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
									if v91 != int32(3) {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v111 = int32(0)
										v113 = int32(7)
										v114 = v95
									} else {
										v104 = int32(772)
										v106 = v79
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v109 = v107 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
										v111 = v104
										v113 = v106
										v114 = v109
									}
								}
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
								if v75 != int32(3) {
									v79 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v84 = v82 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
									v86 = int32(738205696)
									if v84&v86 == v86 {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v111 = int32(0)
										v113 = int32(7)
										v114 = v95
									} else {
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
										if v91 != int32(3) {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v111 = int32(0)
											v113 = int32(7)
											v114 = v95
										} else {
											v104 = int32(772)
											v106 = v79
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v109 = v107 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
											v111 = v104
											v113 = v106
											v114 = v109
										}
									}
								} else {
									v104 = int32(771)
									v106 = v63
									v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v109 = v107 | int32(64)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
									v111 = v104
									v113 = v106
									v114 = v109
								}
							}
						} else {
							v104 = int32(770)
							v106 = v47
							v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
							v109 = v107 | int32(64)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
							v111 = v104
							v113 = v106
							v114 = v109
						}
					}
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
					if v43 != int32(3) {
						v47 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v47)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						v52 = v50 | int32(12288)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v52
						v54 = int32(738205696)
						if v52&v54 == v54 {
							v63 = int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v63)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							v68 = v66 | int32(67121152)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v68
							v70 = int32(738205696)
							if v68&v70 == v70 {
								v79 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v84 = v82 | int32(201338880)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
								v86 = int32(738205696)
								if v84&v86 == v86 {
									v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v111 = int32(0)
									v113 = int32(7)
									v114 = v95
								} else {
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
									if v91 != int32(3) {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v111 = int32(0)
										v113 = int32(7)
										v114 = v95
									} else {
										v104 = int32(772)
										v106 = v79
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v109 = v107 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
										v111 = v104
										v113 = v106
										v114 = v109
									}
								}
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
								if v75 != int32(3) {
									v79 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v84 = v82 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
									v86 = int32(738205696)
									if v84&v86 == v86 {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v111 = int32(0)
										v113 = int32(7)
										v114 = v95
									} else {
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
										if v91 != int32(3) {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v111 = int32(0)
											v113 = int32(7)
											v114 = v95
										} else {
											v104 = int32(772)
											v106 = v79
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v109 = v107 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
											v111 = v104
											v113 = v106
											v114 = v109
										}
									}
								} else {
									v104 = int32(771)
									v106 = v63
									v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v109 = v107 | int32(64)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
									v111 = v104
									v113 = v106
									v114 = v109
								}
							}
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
							if v59 != int32(3) {
								v63 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v63)
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v68 = v66 | int32(67121152)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v68
								v70 = int32(738205696)
								if v68&v70 == v70 {
									v79 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v84 = v82 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
									v86 = int32(738205696)
									if v84&v86 == v86 {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v111 = int32(0)
										v113 = int32(7)
										v114 = v95
									} else {
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
										if v91 != int32(3) {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v111 = int32(0)
											v113 = int32(7)
											v114 = v95
										} else {
											v104 = int32(772)
											v106 = v79
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v109 = v107 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
											v111 = v104
											v113 = v106
											v114 = v109
										}
									}
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
									if v75 != int32(3) {
										v79 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v84 = v82 | int32(201338880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
										v86 = int32(738205696)
										if v84&v86 == v86 {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v111 = int32(0)
											v113 = int32(7)
											v114 = v95
										} else {
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
											if v91 != int32(3) {
												v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v111 = int32(0)
												v113 = int32(7)
												v114 = v95
											} else {
												v104 = int32(772)
												v106 = v79
												v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v109 = v107 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
												v111 = v104
												v113 = v106
												v114 = v109
											}
										}
									} else {
										v104 = int32(771)
										v106 = v63
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v109 = v107 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
										v111 = v104
										v113 = v106
										v114 = v109
									}
								}
							} else {
								v104 = int32(770)
								v106 = v47
								v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
								v109 = v107 | int32(64)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
								v111 = v104
								v113 = v106
								v114 = v109
							}
						}
					} else {
						v104 = int32(769)
						v106 = v20
						v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
						v109 = v107 | int32(64)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
						v111 = v104
						v113 = v106
						v114 = v109
					}
				}
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
				if v29 != int32(3) {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v34 | int32(4096)
					v38 = int32(738205696)
					if v34&v38 == v38 {
						v47 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v47)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						v52 = v50 | int32(12288)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v52
						v54 = int32(738205696)
						if v52&v54 == v54 {
							v63 = int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v63)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							v68 = v66 | int32(67121152)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v68
							v70 = int32(738205696)
							if v68&v70 == v70 {
								v79 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v84 = v82 | int32(201338880)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
								v86 = int32(738205696)
								if v84&v86 == v86 {
									v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v111 = int32(0)
									v113 = int32(7)
									v114 = v95
								} else {
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
									if v91 != int32(3) {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v111 = int32(0)
										v113 = int32(7)
										v114 = v95
									} else {
										v104 = int32(772)
										v106 = v79
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v109 = v107 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
										v111 = v104
										v113 = v106
										v114 = v109
									}
								}
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
								if v75 != int32(3) {
									v79 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v84 = v82 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
									v86 = int32(738205696)
									if v84&v86 == v86 {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v111 = int32(0)
										v113 = int32(7)
										v114 = v95
									} else {
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
										if v91 != int32(3) {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v111 = int32(0)
											v113 = int32(7)
											v114 = v95
										} else {
											v104 = int32(772)
											v106 = v79
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v109 = v107 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
											v111 = v104
											v113 = v106
											v114 = v109
										}
									}
								} else {
									v104 = int32(771)
									v106 = v63
									v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v109 = v107 | int32(64)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
									v111 = v104
									v113 = v106
									v114 = v109
								}
							}
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
							if v59 != int32(3) {
								v63 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v63)
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v68 = v66 | int32(67121152)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v68
								v70 = int32(738205696)
								if v68&v70 == v70 {
									v79 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v84 = v82 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
									v86 = int32(738205696)
									if v84&v86 == v86 {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v111 = int32(0)
										v113 = int32(7)
										v114 = v95
									} else {
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
										if v91 != int32(3) {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v111 = int32(0)
											v113 = int32(7)
											v114 = v95
										} else {
											v104 = int32(772)
											v106 = v79
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v109 = v107 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
											v111 = v104
											v113 = v106
											v114 = v109
										}
									}
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
									if v75 != int32(3) {
										v79 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v84 = v82 | int32(201338880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
										v86 = int32(738205696)
										if v84&v86 == v86 {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v111 = int32(0)
											v113 = int32(7)
											v114 = v95
										} else {
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
											if v91 != int32(3) {
												v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v111 = int32(0)
												v113 = int32(7)
												v114 = v95
											} else {
												v104 = int32(772)
												v106 = v79
												v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v109 = v107 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
												v111 = v104
												v113 = v106
												v114 = v109
											}
										}
									} else {
										v104 = int32(771)
										v106 = v63
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v109 = v107 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
										v111 = v104
										v113 = v106
										v114 = v109
									}
								}
							} else {
								v104 = int32(770)
								v106 = v47
								v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
								v109 = v107 | int32(64)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
								v111 = v104
								v113 = v106
								v114 = v109
							}
						}
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
						if v43 != int32(3) {
							v47 = int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v47)
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							v52 = v50 | int32(12288)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v52
							v54 = int32(738205696)
							if v52&v54 == v54 {
								v63 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v63)
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v68 = v66 | int32(67121152)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v68
								v70 = int32(738205696)
								if v68&v70 == v70 {
									v79 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v84 = v82 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
									v86 = int32(738205696)
									if v84&v86 == v86 {
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v111 = int32(0)
										v113 = int32(7)
										v114 = v95
									} else {
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
										if v91 != int32(3) {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v111 = int32(0)
											v113 = int32(7)
											v114 = v95
										} else {
											v104 = int32(772)
											v106 = v79
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v109 = v107 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
											v111 = v104
											v113 = v106
											v114 = v109
										}
									}
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
									if v75 != int32(3) {
										v79 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v84 = v82 | int32(201338880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
										v86 = int32(738205696)
										if v84&v86 == v86 {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v111 = int32(0)
											v113 = int32(7)
											v114 = v95
										} else {
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
											if v91 != int32(3) {
												v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v111 = int32(0)
												v113 = int32(7)
												v114 = v95
											} else {
												v104 = int32(772)
												v106 = v79
												v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v109 = v107 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
												v111 = v104
												v113 = v106
												v114 = v109
											}
										}
									} else {
										v104 = int32(771)
										v106 = v63
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v109 = v107 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
										v111 = v104
										v113 = v106
										v114 = v109
									}
								}
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
								if v59 != int32(3) {
									v63 = int32(3)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v63)
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v68 = v66 | int32(67121152)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v68
									v70 = int32(738205696)
									if v68&v70 == v70 {
										v79 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v84 = v82 | int32(201338880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
										v86 = int32(738205696)
										if v84&v86 == v86 {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v111 = int32(0)
											v113 = int32(7)
											v114 = v95
										} else {
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
											if v91 != int32(3) {
												v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v111 = int32(0)
												v113 = int32(7)
												v114 = v95
											} else {
												v104 = int32(772)
												v106 = v79
												v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v109 = v107 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
												v111 = v104
												v113 = v106
												v114 = v109
											}
										}
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
										if v75 != int32(3) {
											v79 = int32(4)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v79)
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
											v84 = v82 | int32(201338880)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v84
											v86 = int32(738205696)
											if v84&v86 == v86 {
												v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v111 = int32(0)
												v113 = int32(7)
												v114 = v95
											} else {
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
												if v91 != int32(3) {
													v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v111 = int32(0)
													v113 = int32(7)
													v114 = v95
												} else {
													v104 = int32(772)
													v106 = v79
													v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v109 = v107 | int32(64)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
													v111 = v104
													v113 = v106
													v114 = v109
												}
											}
										} else {
											v104 = int32(771)
											v106 = v63
											v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v109 = v107 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
											v111 = v104
											v113 = v106
											v114 = v109
										}
									}
								} else {
									v104 = int32(770)
									v106 = v47
									v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v109 = v107 | int32(64)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
									v111 = v104
									v113 = v106
									v114 = v109
								}
							}
						} else {
							v104 = int32(769)
							v106 = v20
							v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
							v109 = v107 | int32(64)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
							v111 = v104
							v113 = v106
							v114 = v109
						}
					}
				} else {
					v104 = int32(768)
					v106 = int32(0)
					v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
					v109 = v107 | int32(64)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v109)
					v111 = v104
					v113 = v106
					v114 = v109
				}
			}
		}
		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
		if base.I32_extend8_s(v114) < int32(0) {
			v142 = v115
		} else {
			if v115&int32(536870912) == int32(0) {
				v137 = int32(4)
				if base.Ui32(v113) <= base.Ui32(v137) {
					v142 = v115
				} else {
					v140 = v115 & int32(-738205697)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v140
					v142 = v140
				}
			} else {
				if v115&int32(134217728) == int32(0) {
					v137 = int32(3)
					if base.Ui32(v113) <= base.Ui32(v137) {
						v142 = v115
					} else {
						v140 = v115 & int32(-738205697)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v140
						v142 = v140
					}
				} else {
					if v115&int32(67108864) == int32(0) {
						v137 = int32(2)
						if base.Ui32(v113) <= base.Ui32(v137) {
							v142 = v115
						} else {
							v140 = v115 & int32(-738205697)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v140
							v142 = v140
						}
					} else {
						if v115&int32(8192) != 0 {
							v142 = v115
						} else {
							v137 = int32(1)
							if base.Ui32(v113) <= base.Ui32(v137) {
								v142 = v115
							} else {
								v140 = v115 & int32(-738205697)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v140
								v142 = v140
							}
						}
					}
				}
			}
		}
		switch v111 - int32(768) {
		case 0, 1:
			v151 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v151)
			if v111 != int32(768) {
				v163 = v142
				v165 = v163 | int32(4096)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v165
				v167 = v165
			} else {
				v167 = v142
			}
			v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
			v172 = int32(738205696)
			v178 = base.B2i32(v169 == int32(3)) & base.B2i32(v167&v172 != v172)
		case 2:
			v145 = int32(2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v145)
			v160 = v142
			v163 = v160 | int32(8192)
			v165 = v163 | int32(4096)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v165
			v167 = v165
			v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
			v172 = int32(738205696)
			v178 = base.B2i32(v169 == int32(3)) & base.B2i32(v167&v172 != v172)
		case 3:
			v155 = int32(3)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v155)
			v157 = v142
			v160 = v157 | int32(67108864)
			v163 = v160 | int32(8192)
			v165 = v163 | int32(4096)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v165
			v167 = v165
			v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
			v172 = int32(738205696)
			v178 = base.B2i32(v169 == int32(3)) & base.B2i32(v167&v172 != v172)
		case 4:
			v147 = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v147)
			v157 = v142 | int32(134217728)
			v160 = v157 | int32(67108864)
			v163 = v160 | int32(8192)
			v165 = v163 | int32(4096)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v165
			v167 = v165
			v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
			v172 = int32(738205696)
			v178 = base.B2i32(v169 == int32(3)) & base.B2i32(v167&v172 != v172)
		default:
			v178 = v3
		}
		return v178
	}
}
func F_wolfSSL_CTX_set_verify(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = l2
		if l1 != 0 {
			if l1 == int32(512) {
				v21 = int32(0)
			} else {
				v8 = int32(1)
				v21 = l1<<(uint(v8)%32)&int32(4) | (int32(base.Ui32(l1)>>(uint(v8)%32))&int32(8) | l1&v8)
			}
		} else {
			v21 = int32(2)
		}
		v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		v36 = v21&int32(8) | (v21&int32(4) | (v21&int32(1) | (v28&int32(65520) | v21&int32(2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v36)
	} else {
	}
	return
}
func F_wolfSSL_CTX_use_certificate_chain_buffer_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	if l0 == int32(0) {
		v7 = int32(0)
		v11 = int32(1)
		v13 = F_ProcessBuffer(m, v7, l1, l2, l3, v7, v7, v7, v11, v11, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v13
		}
	} else {
		v18 = int32(0)
		v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		v27 = F_ProcessBuffer(m, l0, l1, l2, l3, v18, v18, v18, int32(1), base.B2i32(v22&int32(2) == v18), l0)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			return v27
		}
	}
}
