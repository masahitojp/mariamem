package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_d2i_PKCS8_PKEY(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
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
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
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
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v146 int32
	_ = v146
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(160)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = v4
	base.MemoryFill(m, v14+int32(16), v4, int32(140))
	if l1 == v4 {
		v146 = v4
		m.G0 = v14 + int32(160)
		return v146
	} else {
		if l2 <= int32(0) {
			v146 = v4
			m.G0 = v14 + int32(160)
			return v146
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v27 == int32(0) {
				v146 = v4
				m.G0 = v14 + int32(160)
				return v146
			} else {
				v33 = int32(0)
				v37 = F_PemToDer(m, v27, l2, int32(1), v14+int32(156), v33, v14+int32(16), v33)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					if v37 < int32(0) {
						v47 = F_AllocDer(m, v14+int32(156), l2, int32(1), int32(0))
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							if v47 != 0 {
								v122 = v4
								F_FreeDer(m, v14+int32(156))
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_EVP_PKEY_free(m, v122)
									mBase = m.M
									v132 = m.ExcPending
									if v132 != 0 {
										return int32(0)
									} else {
										v135 = int32(0)
										if l0 == int32(0) {
											v146 = v135
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
											v146 = v135
										}
										m.G0 = v14 + int32(160)
										return v146
									}
								}
							} else {
								if l2 != 0 {
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									base.MemoryCopy(m, v50, v51, l2)
								} else {
								}
								v55 = int32(0)
								v56 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v56
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
								v66 = F_ToTraditionalInline_ex2(m, v59, v14+int32(12), v62, v14+int32(8), v56)
								mBase = m.M
								if v66 < int32(0) {
									v122 = v4
									F_FreeDer(m, v14+int32(156))
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_EVP_PKEY_free(m, v122)
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											v135 = int32(0)
											if l0 == int32(0) {
												v146 = v135
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
												v146 = v135
											}
											m.G0 = v14 + int32(160)
											return v146
										}
									}
								} else {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
									v74 = F_wolfSSL_Malloc(m, int32(92))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										if v74 == int32(0) {
											v122 = v4
											F_FreeDer(m, v14+int32(156))
											mBase = m.M
											v130 = m.ExcPending
											if v130 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_EVP_PKEY_free(m, v122)
												mBase = m.M
												v132 = m.ExcPending
												if v132 != 0 {
													return int32(0)
												} else {
													v135 = int32(0)
													if l0 == int32(0) {
														v146 = v135
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
														v146 = v135
													}
													m.G0 = v14 + int32(160)
													return v146
												}
											}
										} else {
											v80 = int32(0)
											base.MemoryFill(m, v74+int32(8), v80, int32(84))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = int64(68719476736)
											v89 = F_wc_InitRng_ex(m, v74+int32(36), v80, int32(-2))
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												if v89 != 0 {
													F_wolfSSL_Free(m, v74)
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
														return int32(0)
													} else {
														v122 = v4
														F_FreeDer(m, v14+int32(156))
														mBase = m.M
														v130 = m.ExcPending
														if v130 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_EVP_PKEY_free(m, v122)
															mBase = m.M
															v132 = m.ExcPending
															if v132 != 0 {
																return int32(0)
															} else {
																v135 = int32(0)
																if l0 == int32(0) {
																	v146 = v135
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
																	v146 = v135
																}
																m.G0 = v14 + int32(160)
																return v146
															}
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(16))), 0, 4))) = int32(1)
													v97 = v66 + v70
													v99 = base.B2i32(v69 == int32(2058777635))
													if v69 == int32(2058777635) {
														v100 = v97
													} else {
														v100 = v66
													}
													v101 = F_wolfSSL_Malloc(m, v100)
													mBase = m.M
													v102 = m.ExcPending
													if v102 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4))) = v101
														if v101 == int32(0) {
															v122 = v74
															F_FreeDer(m, v14+int32(156))
															mBase = m.M
															v130 = m.ExcPending
															if v130 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_EVP_PKEY_free(m, v122)
																mBase = m.M
																v132 = m.ExcPending
																if v132 != 0 {
																	return int32(0)
																} else {
																	v135 = int32(0)
																	if l0 == int32(0) {
																		v146 = v135
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
																		v146 = v135
																	}
																	m.G0 = v14 + int32(160)
																	return v146
																}
															}
														} else {
															if v55 != 0 {
																v106 = v55
															} else {
																v106 = v97
															}
															if v100 != 0 {
																if v69 == int32(2058777635) {
																	v108 = int32(0)
																} else {
																	v108 = v70
																}
																base.MemoryCopy(m, v101, v72+v108, v100)
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v100
															F_FreeDer(m, v14+int32(156))
															mBase = m.M
															v115 = m.ExcPending
															if v115 != 0 {
																return int32(0)
															} else {
																v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v116 + v106
																v135 = v74
																if l0 == int32(0) {
																	v146 = v135
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
																	v146 = v135
																}
																m.G0 = v14 + int32(160)
																return v146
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
						if v37 != 0 {
							v122 = v4
							F_FreeDer(m, v14+int32(156))
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
								return int32(0)
							} else {
								F_wolfSSL_EVP_PKEY_free(m, v122)
								mBase = m.M
								v132 = m.ExcPending
								if v132 != 0 {
									return int32(0)
								} else {
									v135 = int32(0)
									if l0 == int32(0) {
										v146 = v135
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
										v146 = v135
									}
									m.G0 = v14 + int32(160)
									return v146
								}
							}
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
							v55 = v54
							v56 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v56
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
							v66 = F_ToTraditionalInline_ex2(m, v59, v14+int32(12), v62, v14+int32(8), v56)
							mBase = m.M
							if v66 < int32(0) {
								v122 = v4
								F_FreeDer(m, v14+int32(156))
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_EVP_PKEY_free(m, v122)
									mBase = m.M
									v132 = m.ExcPending
									if v132 != 0 {
										return int32(0)
									} else {
										v135 = int32(0)
										if l0 == int32(0) {
											v146 = v135
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
											v146 = v135
										}
										m.G0 = v14 + int32(160)
										return v146
									}
								}
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
								v74 = F_wolfSSL_Malloc(m, int32(92))
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									if v74 == int32(0) {
										v122 = v4
										F_FreeDer(m, v14+int32(156))
										mBase = m.M
										v130 = m.ExcPending
										if v130 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_EVP_PKEY_free(m, v122)
											mBase = m.M
											v132 = m.ExcPending
											if v132 != 0 {
												return int32(0)
											} else {
												v135 = int32(0)
												if l0 == int32(0) {
													v146 = v135
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
													v146 = v135
												}
												m.G0 = v14 + int32(160)
												return v146
											}
										}
									} else {
										v80 = int32(0)
										base.MemoryFill(m, v74+int32(8), v80, int32(84))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = int64(68719476736)
										v89 = F_wc_InitRng_ex(m, v74+int32(36), v80, int32(-2))
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return int32(0)
										} else {
											if v89 != 0 {
												F_wolfSSL_Free(m, v74)
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
													return int32(0)
												} else {
													v122 = v4
													F_FreeDer(m, v14+int32(156))
													mBase = m.M
													v130 = m.ExcPending
													if v130 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_EVP_PKEY_free(m, v122)
														mBase = m.M
														v132 = m.ExcPending
														if v132 != 0 {
															return int32(0)
														} else {
															v135 = int32(0)
															if l0 == int32(0) {
																v146 = v135
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
																v146 = v135
															}
															m.G0 = v14 + int32(160)
															return v146
														}
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(16))), 0, 4))) = int32(1)
												v97 = v66 + v70
												v99 = base.B2i32(v69 == int32(2058777635))
												if v69 == int32(2058777635) {
													v100 = v97
												} else {
													v100 = v66
												}
												v101 = F_wolfSSL_Malloc(m, v100)
												mBase = m.M
												v102 = m.ExcPending
												if v102 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4))) = v101
													if v101 == int32(0) {
														v122 = v74
														F_FreeDer(m, v14+int32(156))
														mBase = m.M
														v130 = m.ExcPending
														if v130 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_EVP_PKEY_free(m, v122)
															mBase = m.M
															v132 = m.ExcPending
															if v132 != 0 {
																return int32(0)
															} else {
																v135 = int32(0)
																if l0 == int32(0) {
																	v146 = v135
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
																	v146 = v135
																}
																m.G0 = v14 + int32(160)
																return v146
															}
														}
													} else {
														if v55 != 0 {
															v106 = v55
														} else {
															v106 = v97
														}
														if v100 != 0 {
															if v69 == int32(2058777635) {
																v108 = int32(0)
															} else {
																v108 = v70
															}
															base.MemoryCopy(m, v101, v72+v108, v100)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v100
														F_FreeDer(m, v14+int32(156))
														mBase = m.M
														v115 = m.ExcPending
														if v115 != 0 {
															return int32(0)
														} else {
															v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v116 + v106
															v135 = v74
															if l0 == int32(0) {
																v146 = v135
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
																v146 = v135
															}
															m.G0 = v14 + int32(160)
															return v146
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
func F_wolfSSL_d2i_X509_fp_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	v4 = int32(0)
	if l1 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	} else {
	}
	if l0 == int32(0) {
		v66 = v4
		return v66
	} else {
		v13 = F_fseek(m, l0, int32(0), int32(2))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 != 0 {
				v66 = v4
				return v66
			} else {
				v17 = F_ftell(m, l0)
				mBase = m.M
				v18 = int32(0)
				v20 = F_fseek(m, l0, v18, v18)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v20 != 0 {
						v66 = v4
						return v66
					} else {
						if base.Ui32(v17-int32(4194305)) < base.Ui32(int32(-4194304)) {
							v66 = v4
							return v66
						} else {
							v26 = F_wolfSSL_Malloc(m, v17)
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								return int32(0)
							} else {
								if v26 == int32(0) {
									v55 = int32(0)
									if l1 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v55
									} else {
									}
									if v26 == int32(0) {
										v66 = v55
										return v66
									} else {
										v60 = v55
										F_wolfSSL_Free(m, v26)
										mBase = m.M
										v62 = m.ExcPending
										if v62 != 0 {
											return int32(0)
										} else {
											v66 = v60
											return v66
										}
									}
								} else {
									v32 = F_fread(m, v26, int32(1), v17, l0)
									mBase = m.M
									v33 = m.ExcPending
									if v33 != 0 {
										return int32(0)
									} else {
										if v32 != v17 {
											v60 = v4
											F_wolfSSL_Free(m, v26)
											mBase = m.M
											v62 = m.ExcPending
											if v62 != 0 {
												return int32(0)
											} else {
												v66 = v60
												return v66
											}
										} else {
											switch l2 {
											case 0:
												v48 = int32(0)
												v50 = F_wolfSSL_X509_d2i_ex(m, v48, v26, v17, v48)
												mBase = m.M
												v51 = m.ExcPending
												if v51 != 0 {
													return int32(0)
												} else {
													v52 = v50
													if v52 == int32(0) {
														v60 = v4
														F_wolfSSL_Free(m, v26)
														mBase = m.M
														v62 = m.ExcPending
														if v62 != 0 {
															return int32(0)
														} else {
															v66 = v60
															return v66
														}
													} else {
														v55 = v52
														if l1 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v55
														} else {
														}
														if v26 == int32(0) {
															v66 = v55
															return v66
														} else {
															v60 = v55
															F_wolfSSL_Free(m, v26)
															mBase = m.M
															v62 = m.ExcPending
															if v62 != 0 {
																return int32(0)
															} else {
																v66 = v60
																return v66
															}
														}
													}
												}
											default:
												v60 = v4
												F_wolfSSL_Free(m, v26)
												mBase = m.M
												v62 = m.ExcPending
												if v62 != 0 {
													return int32(0)
												} else {
													v66 = v60
													return v66
												}
											case 5:
												v36 = F_wolfSSL_d2i_X509_CRL(m, int32(0), v26, v17)
												mBase = m.M
												v37 = m.ExcPending
												if v37 != 0 {
													return int32(0)
												} else {
													v52 = v36
													if v52 == int32(0) {
														v60 = v4
														F_wolfSSL_Free(m, v26)
														mBase = m.M
														v62 = m.ExcPending
														if v62 != 0 {
															return int32(0)
														} else {
															v66 = v60
															return v66
														}
													} else {
														v55 = v52
														if l1 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v55
														} else {
														}
														if v26 == int32(0) {
															v66 = v55
															return v66
														} else {
															v60 = v55
															F_wolfSSL_Free(m, v26)
															mBase = m.M
															v62 = m.ExcPending
															if v62 != 0 {
																return int32(0)
															} else {
																v66 = v60
																return v66
															}
														}
													}
												}
											case 21:
												v38 = F_wolfSSL_X509_NAME_ENTRY_new(m)
												mBase = m.M
												v39 = m.ExcPending
												if v39 != 0 {
													return int32(0)
												} else {
													if v38 == int32(0) {
														v60 = v4
														F_wolfSSL_Free(m, v26)
														mBase = m.M
														v62 = m.ExcPending
														if v62 != 0 {
															return int32(0)
														} else {
															v66 = v60
															return v66
														}
													} else {
														v42 = F_wc_d2i_PKCS12(m, v26, v17, v38)
														mBase = m.M
														v43 = m.ExcPending
														if v43 != 0 {
															return int32(0)
														} else {
															if int32(0) <= v42 {
																v55 = v38
																if l1 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v55
																} else {
																}
																if v26 == int32(0) {
																	v66 = v55
																	return v66
																} else {
																	v60 = v55
																	F_wolfSSL_Free(m, v26)
																	mBase = m.M
																	v62 = m.ExcPending
																	if v62 != 0 {
																		return int32(0)
																	} else {
																		v66 = v60
																		return v66
																	}
																}
															} else {
																F_wc_PKCS12_free(m, v38)
																mBase = m.M
																v47 = m.ExcPending
																if v47 != 0 {
																	return int32(0)
																} else {
																	v60 = v4
																	F_wolfSSL_Free(m, v26)
																	mBase = m.M
																	v62 = m.ExcPending
																	if v62 != 0 {
																		return int32(0)
																	} else {
																		v66 = v60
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
