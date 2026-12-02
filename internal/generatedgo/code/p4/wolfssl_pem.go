package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_PEM_def_callback(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v5 {
		v31 = v5
	} else {
		if l3 == int32(0) {
			v31 = v5
		} else {
			v17 = F_strlen(m, l3)
			mBase = m.M
			if base.Ui32(l1) <= base.Ui32(v17) {
				v19 = int32(-1)
			} else {
				v19 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v19
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v27 = v21&l1 | v17&(v23^int32(-1))
			if v27 == int32(0) {
				v31 = v27
			} else {
				base.MemoryCopy(m, l0, l3, v27)
				v31 = v27
			}
		}
	}
	m.G0 = v8 + int32(16)
	return v31
}
func F_wolfSSL_PEM_read_bio(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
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
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(1)
	if l0 == v6 {
		v75 = v6
		m.G0 = v11 + int32(16)
		return v75
	} else {
		if l1 == int32(0) {
			v75 = v6
			m.G0 = v11 + int32(16)
			return v75
		} else {
			if l2 == int32(0) {
				v75 = v6
				m.G0 = v11 + int32(16)
				return v75
			} else {
				if l3 == int32(0) {
					v75 = v6
					m.G0 = v11 + int32(16)
					return v75
				} else {
					if l4 == int32(0) {
						v75 = v6
						m.G0 = v11 + int32(16)
						return v75
					} else {
						v35 = F_wolfssl_read_bio(m, l0, v11+int32(12), v11+int32(8), v11+int32(4))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
							if v35|v39 == int32(0) {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								v44 = F_wolfSSL_Malloc(m, v43)
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
									return int32(0)
								} else {
									if v44 == int32(0) {
										v75 = v6
										m.G0 = v11 + int32(16)
										return v75
									} else {
										if v43 != 0 {
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
											base.MemoryCopy(m, v44, v48, v43)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v44
										v53 = v43
										v54 = v44
										v55 = F_pem_read_data(m, v54, v53, l1, l2, l3, l4)
										mBase = m.M
										v56 = m.ExcPending
										if v56 != 0 {
											return int32(0)
										} else {
											if v55 == int32(0) {
												v75 = int32(1)
												m.G0 = v11 + int32(16)
												return v75
											} else {
												v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
												if v60 != 0 {
													F_wolfSSL_Free(m, v60)
													mBase = m.M
													v62 = m.ExcPending
													if v62 != 0 {
														return int32(0)
													} else {
														v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														if v63 != 0 {
															F_wolfSSL_Free(m, v63)
															mBase = m.M
															v65 = m.ExcPending
															if v65 != 0 {
																return int32(0)
															} else {
																v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																if v66 != 0 {
																	F_wolfSSL_Free(m, v66)
																	mBase = m.M
																	v68 = m.ExcPending
																	if v68 != 0 {
																		return int32(0)
																	} else {
																		v69 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																		v75 = v6
																		m.G0 = v11 + int32(16)
																		return v75
																	}
																} else {
																	v69 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																	v75 = v6
																	m.G0 = v11 + int32(16)
																	return v75
																}
															}
														} else {
															v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															if v66 != 0 {
																F_wolfSSL_Free(m, v66)
																mBase = m.M
																v68 = m.ExcPending
																if v68 != 0 {
																	return int32(0)
																} else {
																	v69 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																	v75 = v6
																	m.G0 = v11 + int32(16)
																	return v75
																}
															} else {
																v69 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																v75 = v6
																m.G0 = v11 + int32(16)
																return v75
															}
														}
													}
												} else {
													v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													if v63 != 0 {
														F_wolfSSL_Free(m, v63)
														mBase = m.M
														v65 = m.ExcPending
														if v65 != 0 {
															return int32(0)
														} else {
															v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															if v66 != 0 {
																F_wolfSSL_Free(m, v66)
																mBase = m.M
																v68 = m.ExcPending
																if v68 != 0 {
																	return int32(0)
																} else {
																	v69 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																	v75 = v6
																	m.G0 = v11 + int32(16)
																	return v75
																}
															} else {
																v69 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																v75 = v6
																m.G0 = v11 + int32(16)
																return v75
															}
														}
													} else {
														v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														if v66 != 0 {
															F_wolfSSL_Free(m, v66)
															mBase = m.M
															v68 = m.ExcPending
															if v68 != 0 {
																return int32(0)
															} else {
																v69 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																v75 = v6
																m.G0 = v11 + int32(16)
																return v75
															}
														} else {
															v69 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
															v75 = v6
															m.G0 = v11 + int32(16)
															return v75
														}
													}
												}
											}
										}
									}
								}
							} else {
								if v35 != 0 {
									v75 = v6
									m.G0 = v11 + int32(16)
									return v75
								} else {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									v53 = v51
									v54 = v52
									v55 = F_pem_read_data(m, v54, v53, l1, l2, l3, l4)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										if v55 == int32(0) {
											v75 = int32(1)
											m.G0 = v11 + int32(16)
											return v75
										} else {
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
											if v60 != 0 {
												F_wolfSSL_Free(m, v60)
												mBase = m.M
												v62 = m.ExcPending
												if v62 != 0 {
													return int32(0)
												} else {
													v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													if v63 != 0 {
														F_wolfSSL_Free(m, v63)
														mBase = m.M
														v65 = m.ExcPending
														if v65 != 0 {
															return int32(0)
														} else {
															v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															if v66 != 0 {
																F_wolfSSL_Free(m, v66)
																mBase = m.M
																v68 = m.ExcPending
																if v68 != 0 {
																	return int32(0)
																} else {
																	v69 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																	v75 = v6
																	m.G0 = v11 + int32(16)
																	return v75
																}
															} else {
																v69 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																v75 = v6
																m.G0 = v11 + int32(16)
																return v75
															}
														}
													} else {
														v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														if v66 != 0 {
															F_wolfSSL_Free(m, v66)
															mBase = m.M
															v68 = m.ExcPending
															if v68 != 0 {
																return int32(0)
															} else {
																v69 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																v75 = v6
																m.G0 = v11 + int32(16)
																return v75
															}
														} else {
															v69 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
															v75 = v6
															m.G0 = v11 + int32(16)
															return v75
														}
													}
												}
											} else {
												v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if v63 != 0 {
													F_wolfSSL_Free(m, v63)
													mBase = m.M
													v65 = m.ExcPending
													if v65 != 0 {
														return int32(0)
													} else {
														v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														if v66 != 0 {
															F_wolfSSL_Free(m, v66)
															mBase = m.M
															v68 = m.ExcPending
															if v68 != 0 {
																return int32(0)
															} else {
																v69 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
																v75 = v6
																m.G0 = v11 + int32(16)
																return v75
															}
														} else {
															v69 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
															v75 = v6
															m.G0 = v11 + int32(16)
															return v75
														}
													}
												} else {
													v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													if v66 != 0 {
														F_wolfSSL_Free(m, v66)
														mBase = m.M
														v68 = m.ExcPending
														if v68 != 0 {
															return int32(0)
														} else {
															v69 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
															v75 = v6
															m.G0 = v11 + int32(16)
															return v75
														}
													} else {
														v69 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
														v75 = v6
														m.G0 = v11 + int32(16)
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
		}
	}
}
func F_wolfSSL_PEM_read_bio_PKCS8_PRIV_KEY_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_wolfSSL_PEM_read_bio_PrivateKey(m, l0, l1, l2, l3)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_PEM_read_bio_X509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_loadX509orX509REQFromPemBio(m, l0, l1, l2, l3, int32(0))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
