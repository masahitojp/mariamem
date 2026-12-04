package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_Atomic_Int_Exchange(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	v4 = base.AtomicRmwXchg32(m, l0, int32(0), l1)
	return v4
}
func F_wolfSSL_BUF_MEM_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 8))) = int64(0)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_CertManagerEnableOCSPStapling(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(-174)
	} else {
		v4 = int32(-173)
	}
	return v4
}
func F_wolfSSL_CertManagerFree(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	if l0 == int32(0) {
		return
	} else {
		v7 = l0 + int32(128)
		v8 = int32(1)
		v10 = base.AtomicRmwSub32(m, v7, int32(0), v8)
		if v10 != v8 {
			return
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if v13 != 0 {
				F_FreeCRL(m, v13, int32(1))
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					F_FreeSignerTable(m, l0, int32(11), v18)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return
					} else {
						v25 = F_pthread_mutex_destroy(m, l0+int32(92))
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
						F_wolfSSL_Free(m, l0)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return
						} else {
							return
						}
					}
				}
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				F_FreeSignerTable(m, l0, int32(11), v18)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					v25 = F_pthread_mutex_destroy(m, l0+int32(92))
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(0)
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F_wolfSSL_CertManagerFreeCRL(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v7 == int32(0) {
			return int32(1)
		} else {
			F_FreeCRL(m, v7, int32(1))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
				return int32(1)
			}
		}
	}
}
func F_wolfSSL_CertManagerLoadCA(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	v8 = int32(-1)
	if l0 == int32(0) {
		v87 = v8
		return v87
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v12 = F_wolfTLSv1_client_method_ex(m, v11)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
			if v18 != 0 {
				if v12 == int32(0) {
					v87 = v8
					return v87
				} else {
					v32 = F_wolfSSL_Malloc(m, int32(364))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						if v32 == int32(0) {
							F_wolfSSL_Free(m, v12)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return int32(0)
							} else {
								return int32(-1)
							}
						} else {
							v36 = F_InitSSL_Ctx(m, v32, v12, v16)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								if int32(0) <= v36 {
									v40 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 212, 4))) = v40
									v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 125, 2))))
									v44 = v42 & int32(65520)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 125, 2))) = uint16(v44)
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
									if v46 == v40 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = l0
										v78 = F_wolfSSL_CTX_load_verify_locations_ex(m, v32, l1, l2, int32(0))
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = int32(0)
											v82 = v78
											F_FreeSSL_Ctx(m, v32)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return int32(0)
											} else {
												v87 = v82
												return v87
											}
										}
									} else {
										v50 = v46 + int32(128)
										v51 = int32(1)
										v53 = base.AtomicRmwSub32(m, v50, int32(0), v51)
										if v53 != v51 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = l0
											v78 = F_wolfSSL_CTX_load_verify_locations_ex(m, v32, l1, l2, int32(0))
											mBase = m.M
											v79 = m.ExcPending
											if v79 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = int32(0)
												v82 = v78
												F_FreeSSL_Ctx(m, v32)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
													return int32(0)
												} else {
													v87 = v82
													return v87
												}
											}
										} else {
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 4)))
											if v56 != 0 {
												F_FreeCRL(m, v56, int32(1))
												mBase = m.M
												v59 = m.ExcPending
												if v59 != 0 {
													return int32(0)
												} else {
													v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
													F_FreeSignerTable(m, v46, int32(11), v61)
													mBase = m.M
													v63 = m.ExcPending
													if v63 != 0 {
														return int32(0)
													} else {
														v68 = F_pthread_mutex_destroy(m, v46+int32(92))
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(0)
														F_wolfSSL_Free(m, v46)
														mBase = m.M
														v73 = m.ExcPending
														if v73 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = l0
															v78 = F_wolfSSL_CTX_load_verify_locations_ex(m, v32, l1, l2, int32(0))
															mBase = m.M
															v79 = m.ExcPending
															if v79 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = int32(0)
																v82 = v78
																F_FreeSSL_Ctx(m, v32)
																mBase = m.M
																v86 = m.ExcPending
																if v86 != 0 {
																	return int32(0)
																} else {
																	v87 = v82
																	return v87
																}
															}
														}
													}
												}
											} else {
												v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
												F_FreeSignerTable(m, v46, int32(11), v61)
												mBase = m.M
												v63 = m.ExcPending
												if v63 != 0 {
													return int32(0)
												} else {
													v68 = F_pthread_mutex_destroy(m, v46+int32(92))
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(0)
													F_wolfSSL_Free(m, v46)
													mBase = m.M
													v73 = m.ExcPending
													if v73 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = l0
														v78 = F_wolfSSL_CTX_load_verify_locations_ex(m, v32, l1, l2, int32(0))
														mBase = m.M
														v79 = m.ExcPending
														if v79 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = int32(0)
															v82 = v78
															F_FreeSSL_Ctx(m, v32)
															mBase = m.M
															v86 = m.ExcPending
															if v86 != 0 {
																return int32(0)
															} else {
																v87 = v82
																return v87
															}
														}
													}
												}
											}
										}
									}
								} else {
									v82 = v8
									F_FreeSSL_Ctx(m, v32)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return int32(0)
									} else {
										v87 = v82
										return v87
									}
								}
							}
						}
					}
				}
			} else {
				v19 = F_wolfSSL_Init(m)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v19 == int32(1) {
						if v12 == int32(0) {
							v87 = v8
							return v87
						} else {
							v32 = F_wolfSSL_Malloc(m, int32(364))
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return int32(0)
							} else {
								if v32 == int32(0) {
									F_wolfSSL_Free(m, v12)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										return int32(0)
									} else {
										return int32(-1)
									}
								} else {
									v36 = F_InitSSL_Ctx(m, v32, v12, v16)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										if int32(0) <= v36 {
											v40 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 212, 4))) = v40
											v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 125, 2))))
											v44 = v42 & int32(65520)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 125, 2))) = uint16(v44)
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
											if v46 == v40 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = l0
												v78 = F_wolfSSL_CTX_load_verify_locations_ex(m, v32, l1, l2, int32(0))
												mBase = m.M
												v79 = m.ExcPending
												if v79 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = int32(0)
													v82 = v78
													F_FreeSSL_Ctx(m, v32)
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
														return int32(0)
													} else {
														v87 = v82
														return v87
													}
												}
											} else {
												v50 = v46 + int32(128)
												v51 = int32(1)
												v53 = base.AtomicRmwSub32(m, v50, int32(0), v51)
												if v53 != v51 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = l0
													v78 = F_wolfSSL_CTX_load_verify_locations_ex(m, v32, l1, l2, int32(0))
													mBase = m.M
													v79 = m.ExcPending
													if v79 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = int32(0)
														v82 = v78
														F_FreeSSL_Ctx(m, v32)
														mBase = m.M
														v86 = m.ExcPending
														if v86 != 0 {
															return int32(0)
														} else {
															v87 = v82
															return v87
														}
													}
												} else {
													v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 4)))
													if v56 != 0 {
														F_FreeCRL(m, v56, int32(1))
														mBase = m.M
														v59 = m.ExcPending
														if v59 != 0 {
															return int32(0)
														} else {
															v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
															F_FreeSignerTable(m, v46, int32(11), v61)
															mBase = m.M
															v63 = m.ExcPending
															if v63 != 0 {
																return int32(0)
															} else {
																v68 = F_pthread_mutex_destroy(m, v46+int32(92))
																mBase = m.M
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(0)
																F_wolfSSL_Free(m, v46)
																mBase = m.M
																v73 = m.ExcPending
																if v73 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = l0
																	v78 = F_wolfSSL_CTX_load_verify_locations_ex(m, v32, l1, l2, int32(0))
																	mBase = m.M
																	v79 = m.ExcPending
																	if v79 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = int32(0)
																		v82 = v78
																		F_FreeSSL_Ctx(m, v32)
																		mBase = m.M
																		v86 = m.ExcPending
																		if v86 != 0 {
																			return int32(0)
																		} else {
																			v87 = v82
																			return v87
																		}
																	}
																}
															}
														}
													} else {
														v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
														F_FreeSignerTable(m, v46, int32(11), v61)
														mBase = m.M
														v63 = m.ExcPending
														if v63 != 0 {
															return int32(0)
														} else {
															v68 = F_pthread_mutex_destroy(m, v46+int32(92))
															mBase = m.M
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(0)
															F_wolfSSL_Free(m, v46)
															mBase = m.M
															v73 = m.ExcPending
															if v73 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = l0
																v78 = F_wolfSSL_CTX_load_verify_locations_ex(m, v32, l1, l2, int32(0))
																mBase = m.M
																v79 = m.ExcPending
																if v79 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = int32(0)
																	v82 = v78
																	F_FreeSSL_Ctx(m, v32)
																	mBase = m.M
																	v86 = m.ExcPending
																	if v86 != 0 {
																		return int32(0)
																	} else {
																		v87 = v82
																		return v87
																	}
																}
															}
														}
													}
												}
											}
										} else {
											v82 = v8
											F_FreeSSL_Ctx(m, v32)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return int32(0)
											} else {
												v87 = v82
												return v87
											}
										}
									}
								}
							}
						}
					} else {
						if v12 == int32(0) {
							v87 = v8
							return v87
						} else {
							F_wolfSSL_Free(m, v12)
							mBase = m.M
							v26 = m.ExcPending
							if v26 != 0 {
								return int32(0)
							} else {
								return int32(-1)
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CertManagerLoadCABuffer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v8 = F_wolfSSL_CertManagerLoadCABufferType(m, l0, l1, l2, l3, l4, l5, int32(1))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F_wolfSSL_CertManagerLoadCRLFile(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v10 = v8 - int32(1040)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v94 = v12
		m.G0 = v10 + int32(1040)
		return v94
	} else {
		if l1 == int32(0) {
			v94 = v12
			m.G0 = v10 + int32(1040)
			return v94
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if v17 == int32(0) {
				v21 = F_wolfSSL_Malloc(m, int32(44))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v21
					v26 = int32(-1)
					if v21 == int32(0) {
						v94 = v26
						m.G0 = v10 + int32(1040)
						return v94
					} else {
						v29 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4))) = v29
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 8))) = int64(0)
						v33, v33__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v21, int32(16), v33, v33__h)
						base.Simd_p_v128_store(m, v21, v29, v7, v7__h)
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						if l0 != 0 {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							v42 = v40
						} else {
							v42 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4))) = v42
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 8))) = int64(0)
						v50 = F_wc_InitMutex(m, v38+int32(12))
						mBase = m.M
						if v50 != 0 {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = int32(0)
						}
						if v50 != 0 {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							F_FreeCRL(m, v55, int32(1))
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
								v94 = v26
								m.G0 = v10 + int32(1040)
								return v94
							}
						} else {
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
							v63 = v61 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v63)
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							v66 = v65
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(1024)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
							v75 = F_wolfssl_read_file_static(m, l1, v10+int32(4), v10)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return int32(0)
							} else {
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
								if v75 == int32(0) {
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
									v82 = F_BufferLoadCRL(m, v66, v77, v80, l2, int32(1))
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int32(0)
									} else {
										v84 = v82
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										if v85 == int32(0) {
											v94 = v84
											m.G0 = v10 + int32(1040)
											return v94
										} else {
											if v77 == int32(0) {
												v94 = v84
												m.G0 = v10 + int32(1040)
												return v94
											} else {
												F_wolfSSL_Free(m, v77)
												mBase = m.M
												v91 = m.ExcPending
												if v91 != 0 {
													return int32(0)
												} else {
													v94 = v84
													m.G0 = v10 + int32(1040)
													return v94
												}
											}
										}
									}
								} else {
									v84 = v75
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									if v85 == int32(0) {
										v94 = v84
										m.G0 = v10 + int32(1040)
										return v94
									} else {
										if v77 == int32(0) {
											v94 = v84
											m.G0 = v10 + int32(1040)
											return v94
										} else {
											F_wolfSSL_Free(m, v77)
											mBase = m.M
											v91 = m.ExcPending
											if v91 != 0 {
												return int32(0)
											} else {
												v94 = v84
												m.G0 = v10 + int32(1040)
												return v94
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v66 = v17
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(1024)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
				v75 = F_wolfssl_read_file_static(m, l1, v10+int32(4), v10)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return int32(0)
				} else {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					if v75 == int32(0) {
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
						v82 = F_BufferLoadCRL(m, v66, v77, v80, l2, int32(1))
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							v84 = v82
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							if v85 == int32(0) {
								v94 = v84
								m.G0 = v10 + int32(1040)
								return v94
							} else {
								if v77 == int32(0) {
									v94 = v84
									m.G0 = v10 + int32(1040)
									return v94
								} else {
									F_wolfSSL_Free(m, v77)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										return int32(0)
									} else {
										v94 = v84
										m.G0 = v10 + int32(1040)
										return v94
									}
								}
							}
						}
					} else {
						v84 = v75
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						if v85 == int32(0) {
							v94 = v84
							m.G0 = v10 + int32(1040)
							return v94
						} else {
							if v77 == int32(0) {
								v94 = v84
								m.G0 = v10 + int32(1040)
								return v94
							} else {
								F_wolfSSL_Free(m, v77)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									return int32(0)
								} else {
									v94 = v84
									m.G0 = v10 + int32(1040)
									return v94
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CertManagerSetCRL_Cb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_CertManagerUnloadTypeCerts(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = l0 + int32(92)
		v12 = F___pthread_mutex_lock(m, v9)
		mBase = m.M
		if v12 != 0 {
			return int32(-106)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			F_FreeSignerTableType(m, l0, int32(11), l1, v17)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v24 = F___pthread_mutex_unlock(m, v9)
				mBase = m.M
				return int32(1)
			}
		}
	}
}
func F_wolfSSL_CondFree(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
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
	var v66 int32
	_ = v66
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = int32(0)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if int32(128) < v10 {
			v13 = int32(28)
		} else {
			v13 = v7
		}
		v15 = l0 + int32(24)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		if v18 == int32(0) {
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
			if v21 == int32(0) {
			} else {
				v25 = l0 + int32(36)
				for {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					v33 = base.AtomicRmwCmpxchg32(m, v25, int32(0), v29, v29|int32(-2147483648))
					if v29 != v33 {
						continue
					} else {
						break
					}
					break
				}
				v36 = l0 + int32(32)
				for {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v44 = base.AtomicRmwCmpxchg32(m, v36, int32(0), v40, v40+int32(1))
					if v40 != v44 {
						continue
					} else {
						break
					}
					break
				}
				v46 = int32(2147483647)
				F___wasilibc_futex_wake_wasix(m, v36, v46)
				mBase = m.M
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				if v48&v46 == int32(0) {
				} else {
					v54 = v48
					for {
						F___wait(m, v25, int32(0), v54)
						mBase = m.M
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
						if v58&int32(2147483647) != 0 {
							v54 = v58
							continue
						} else {
							break
						}
						break
					}
				}
			}
		}
		if v13|int32(0) != 0 {
			v66 = int32(-125)
		} else {
			v66 = v7
		}
		return v66
	}
}
func F_wolfSSL_KeepArrays(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	if l0 != 0 {
		v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v2 | int32(2048)
	} else {
	}
	return
}
func F_wolfSSL_METHOD_GetObjectSize(m *base.Module) int32 {
	return int32(4)
}
func F_wolfSSL_MakeTlsMasterSecret(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	v9 = int32(0)
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = int32(16)
	base.Simd_p_fx29(m, l4, v12, l5)
	v30 = int32(15921710)
	v31 = int32(13)
	v32 = int32(64)
	v34 = int32(-2)
	v36 = m.G0
	v38 = v36 - int32(128)
	m.G0 = v38
	if l6 != 0 {
		base.MemoryCopy(m, v38, v30, v31)
		base.MemoryCopy(m, v31+v38, v12, v32)
		v46 = int32(4)
		if l7 <= v46 {
			v50 = v46
		} else {
			v50 = l7
		}
		if l7 == int32(8) {
			v53 = v46
		} else {
			v53 = v50
		}
		v54 = F_wc_PRF(m, l0, l1, l2, l3, v38, int32(77), v53, v9, v34)
		v58 = v54
	} else {
		v55 = F_wc_PRF_TLSv1(m, l0, l1, l2, l3, v30, v31, v12, v32, v9, v34)
		v58 = v55
	}
	m.G0 = v38 + int32(128)
	m.G0 = v12 - int32(-64)
	return v58
}
func F_wolfSSL_PKCS12_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v135 int32
	_ = v135
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	v11 = int32(0)
	if l0 == v11 {
		v135 = v11
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F_wc_FreeCertList(m, v62, int32(0))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L12
	} else {
		goto L34
	}
L2:
	;
	F_wolfSSL_Free(m, v71)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L12
	} else {
		goto L33
	}
L3:
	;
	return v135
L4:
	;
	if l2 == int32(0) {
		v135 = v11
		goto L3
	} else {
		goto L5
	}
L5:
	;
	if l3 == int32(0) {
		v135 = v11
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v26 = F_strlen(m, l0)
	mBase = m.M
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 152, 4)))
	if v27 == int32(0) {
		v135 = v11
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v30 == int32(0) {
		v135 = v11
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if l4 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v38 = int32(0)
	v40 = F_wc_PKCS12_create(m, l0, v26, l1, v34, v33, v30, v35, v38, l5, l6, l7, l8, l9, v38)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v45 = int32(0)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v46 == v45 {
		v102 = v45
		goto L14
	} else {
		goto L15
	}
L12:
	;
	return int32(0)
L13:
	;
	return v40
L14:
	;
	v120 = F_wc_PKCS12_create(m, l0, v26, l1, v34, v33, v30, v35, v102, l5, l6, l7, l8, l9, int32(0))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L12
	} else {
		goto L31
	}
L15:
	;
	v55 = l4
	v61 = v46 - int32(1)
	v62 = v11
	goto L16
L16:
	;
	v71 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L12
	} else {
		goto L18
	}
L17:
	;
	v102 = v71
	goto L14
L18:
	;
	if v71 == int32(0) {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v75 == int32(0) {
		goto L2
	} else {
		goto L20
	}
L20:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 152, 4)))
	if v78 == int32(0) {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	if v81 == int32(0) {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4)))
	if v84 < int32(0) {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	v87 = F_wolfSSL_Malloc(m, v84)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L12
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v87
	if v87 == int32(0) {
		goto L2
	} else {
		goto L25
	}
L25:
	;
	if v84 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	base.MemoryCopy(m, v87, v81, v84)
	goto L28
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v84
	if v61 == int32(0) {
		v102 = v71
		goto L14
	} else {
		goto L29
	}
L29:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4)))
	if v99 != 0 {
		v55 = v99
		v61 = v61 - int32(1)
		v62 = v71
		goto L16
	} else {
		goto L30
	}
L30:
	;
	goto L17
L31:
	;
	F_wc_FreeCertList(m, v102, int32(0))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L12
	} else {
		goto L32
	}
L32:
	;
	v135 = v120
	goto L3
L33:
	;
	goto L1
L34:
	;
	return int32(0)
}
func F_wolfSSL_RefWithMutexDec2(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	v5 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	if v5 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(-1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(-106)
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if int32(0) < v10 {
			v14 = v10 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v14
			v16 = v14
		} else {
			v16 = v10
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v16
		v18 = F___pthread_mutex_unlock(m, l0)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
		return
	}
}
func F_wolfSSL_RefWithMutexFree(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	return
}
func F_wolfSSL_SHA224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v129 int64
	_ = v129
	var v131 int32
	_ = v131
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	if v8 == v4 {
		v27 = int32(-173)
	} else {
		v15 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v15
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 8))) = int64(0)
		v19, v19__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
		base.Simd_p_v128_store(m, v8, int32(16), v19, v19__h)
		v22, v22__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
		base.Simd_p_v128_store(m, v8, v15, v22, v22__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4))) = v4
		v27 = v15
	}
	if v27 == int32(0) {
		v30 = F_wc_Sha256Update(m, v8, l0, l1)
		mBase = m.M
		if v30 == int32(0) {
			if l2 != 0 {
				v36 = l2
			} else {
				v36 = int32(18972800)
			}
			v38 = int32(-173)
			if v8 == int32(0) {
				v146 = v38
			} else {
				if v36 == int32(0) {
					v146 = v38
				} else {
					v43 = F_Sha256Final(m, v8)
					mBase = m.M
					if v43 != 0 {
						v146 = v43
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
						v45 = int32(16)
						v48 = int32(-16711936)
						v50 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(base.Ui32((v44^base.I32_rotr(v44, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v44, v50)
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(base.Ui32((v56^base.I32_rotr(v56, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v56, v50)
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(base.Ui32((v68^base.I32_rotr(v68, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v68, v50)
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(base.Ui32((v80^base.I32_rotr(v80, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v80, v50)
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(base.Ui32((v92^base.I32_rotr(v92, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v92, v50)
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(base.Ui32((v104^base.I32_rotr(v104, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v104, v50)
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
						v126 = int32(base.Ui32((v116^base.I32_rotr(v116, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v116, v50)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v126
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4))) = v126
						v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 8))) = v129
						v131 = int32(0)
						base.Simd_p_fx0(m, v8, v36)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v131
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 8))) = int64(0)
						v140, v140__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
						base.Simd_p_v128_store(m, v8, v131, v140, v140__h)
						v143, v143__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
						base.Simd_p_v128_store(m, v8, v45, v143, v143__h)
						v146 = v131
					}
				}
			}
			if v146 != 0 {
				v147 = int32(0)
			} else {
				v147 = v36
			}
			v148 = v147
		} else {
			v148 = v4
		}
		if v8 != 0 {
			v151 = base.AtomicFence(m)
			v153 = v8 & int32(3)
			if v153 == int32(0) {
				base.MemoryFill(m, v8, int32(0), int32(112))
			} else {
				v160 = int32(4) - v153
				if v160 != 0 {
					base.MemoryFill(m, v8, int32(0), v160)
				} else {
				}
				v163 = v8 + v160
				v164 = int32(0)
				base.MemoryFill(m, v163, v164, int32(108))
				if v153 == v164 {
				} else {
					if v153 == int32(0) {
					} else {
						base.MemoryFill(m, v163+int32(108), int32(0), v153)
					}
				}
			}
			v177 = base.AtomicFence(m)
		} else {
		}
		v181 = v148
	} else {
		v181 = v4
	}
	m.G0 = v8 + int32(112)
	return v181
}
func F_wolfSSL_SHA384_Init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v15 int32
	_ = v15
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v25 int32
	_ = v25
	if l0 == int32(0) {
		v25 = int32(-173)
	} else {
		v5, v5__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
		base.Simd_p_v128_store(m, l0, int32(48), v5, v5__h)
		v8, v8__h = 0x67332667ffc00b31, 0x8eb44a8768581511
		base.Simd_p_v128_store(m, l0, int32(32), v8, v8__h)
		v11, v11__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
		base.Simd_p_v128_store(m, l0, int32(16), v11, v11__h)
		v14, v14__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
		v15 = int32(0)
		base.Simd_p_v128_store(m, l0, v15, v14, v14__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v15
		v21, v21__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v21, v21__h)
		v25 = v15
	}
	return base.B2i32(v25 == int32(0))
}
func F_wolfSSL_SSLEnableRead(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	if l0 != 0 {
		v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v2 & int32(-1073741825)
	} else {
	}
	return
}
func F_wolfSSL_SetEnableDhKeyTest(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		if l1 != 0 {
			v12 = int32(16777216)
		} else {
			v12 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v7&int32(-16777217) | v12
		return int32(1)
	}
}
func F_wolfSSL_SetIOReadFlags(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_SetServerID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == int32(0) {
		v70 = v11
		m.G0 = v9 + int32(32)
		return v70
	} else {
		if l1 == int32(0) {
			v70 = v11
			m.G0 = v9 + int32(32)
			return v70
		} else {
			if l2 <= int32(0) {
				v70 = v11
				m.G0 = v9 + int32(32)
				return v70
			} else {
				if base.Ui32(int32(21)) <= base.Ui32(l2) {
					v20 = int32(0)
					v22 = m.G0
					v24 = v22 - int32(112)
					m.G0 = v24
					v28 = F_wc_InitSha_ex(m, v24, v20, int32(-2))
					mBase = m.M
					if v28 == v20 {
						v31 = F_wc_ShaUpdate(m, v24, l1, l2)
						mBase = m.M
						if v31 == int32(0) {
							v34 = F_wc_ShaFinal(m, v24, v9)
							mBase = m.M
							v35 = v34
						} else {
							v35 = v31
						}
						v36 = v35
					} else {
						v36 = v28
					}
					m.G0 = v24 + int32(112)
					if v36 != 0 {
						v70 = int32(0)
						m.G0 = v9 + int32(32)
						return v70
					} else {
						v42 = v9
						v43 = int32(20)
						if l3 != 0 {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 156, 2))) = uint16(v43)
							if v43 == int32(0) {
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
								base.MemoryCopy(m, v60+int32(158), v42, v43)
							}
							v70 = int32(1)
							m.G0 = v9 + int32(32)
							return v70
						} else {
							v44 = F_wolfSSL_GetSessionClient(m, l0, v42, v43)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								if v44 == int32(0) {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 156, 2))) = uint16(v43)
									if v43 == int32(0) {
									} else {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
										base.MemoryCopy(m, v60+int32(158), v42, v43)
									}
									v70 = int32(1)
									m.G0 = v9 + int32(32)
									return v70
								} else {
									v50 = F_wolfSSL_SetSession(m, l0, v44)
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_FreeSession(m, v43, v44)
										mBase = m.M
										v53 = m.ExcPending
										if v53 != 0 {
											return int32(0)
										} else {
											if v50 != 0 {
											} else {
												v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 156, 2))) = uint16(v43)
												if v43 == int32(0) {
												} else {
													v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
													base.MemoryCopy(m, v60+int32(158), v42, v43)
												}
											}
											v70 = int32(1)
											m.G0 = v9 + int32(32)
											return v70
										}
									}
								}
							}
						}
					}
				} else {
					v42 = l1
					v43 = l2
					if l3 != 0 {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 156, 2))) = uint16(v43)
						if v43 == int32(0) {
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
							base.MemoryCopy(m, v60+int32(158), v42, v43)
						}
						v70 = int32(1)
						m.G0 = v9 + int32(32)
						return v70
					} else {
						v44 = F_wolfSSL_GetSessionClient(m, l0, v42, v43)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							if v44 == int32(0) {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 156, 2))) = uint16(v43)
								if v43 == int32(0) {
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
									base.MemoryCopy(m, v60+int32(158), v42, v43)
								}
								v70 = int32(1)
								m.G0 = v9 + int32(32)
								return v70
							} else {
								v50 = F_wolfSSL_SetSession(m, l0, v44)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_FreeSession(m, v43, v44)
									mBase = m.M
									v53 = m.ExcPending
									if v53 != 0 {
										return int32(0)
									} else {
										if v50 != 0 {
										} else {
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 156, 2))) = uint16(v43)
											if v43 == int32(0) {
											} else {
												v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
												base.MemoryCopy(m, v60+int32(158), v42, v43)
											}
										}
										v70 = int32(1)
										m.G0 = v9 + int32(32)
										return v70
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
func F_wolfSSL_SetSession(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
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
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331, v331__h uint64
	_, _ = v331, v331__h
	var v334 int32
	_ = v334
	var v335, v335__h uint64
	_, _ = v335, v335__h
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v436 int32
	_ = v436
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v17 = m.G0
	v19 = v17 + int32(-64)
	m.G0 = v19
	if l1 == v3 {
		v83 = v3
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l0 == int32(0) {
		v436 = v3
		goto L21
	} else {
		goto L22
	}
L2:
	;
	m.G0 = v19 - int32(-64)
	goto L1
L3:
	;
	if base.Ui32(l1) < base.Ui32(int32(18980256)) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v83 = l1
	goto L2
L5:
	;
	goto L6
L6:
	;
	if base.Ui32(int32(18997856)) <= base.Ui32(l1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v83 = l1
	goto L2
L8:
	;
	goto L9
L9:
	;
	v28 = F_wc_LockMutex(m, int32(18980224))
	mBase = m.M
	if v28 != 0 {
		v83 = v3
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v29) {
		v77 = v3
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v81 = F_wc_UnLockMutex(m, int32(18980224))
	mBase = m.M
	v83 = v77
	goto L2
L12:
	;
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v32) {
		v77 = v3
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v35 = base.AtomicFence(m)
	v37 = F_wc_LockMutex(m, int32(18972976))
	mBase = m.M
	if v37 != 0 {
		v77 = v3
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v39 = base.AtomicFence(m)
	v46 = v29*int32(656) + int32(18973008) + v38*int32(216)
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 108, 1))))
	if v47 == int32(0) {
		v72 = v3
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v75 = F_wc_UnLockMutex(m, int32(18972976))
	mBase = m.M
	v77 = v72
	goto L11
L16:
	;
	v55 = F_wc_Md5Hash(m, v46+int32(76), int32(32), v19)
	mBase = m.M
	if v55 != 0 {
		v72 = v3
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v64 = int32(8)
	if v57 == int32(base.Ui32((v58^base.I32_rotr(v58, int32(16)))&int32(-16711936))>>(uint(v64)%32))^base.I32_rotr(v58, v64) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v70 = v46 + int32(8)
	goto L20
L19:
	;
	v70 = int32(0)
	goto L20
L20:
	;
	v72 = v70
	goto L15
L21:
	;
	m.G0 = v11 + int32(16)
	return v436
L22:
	;
	if v83 == int32(0) {
		v436 = v3
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v93 = int32(1)
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 214, 1))))
	if v94&v93 == int32(0) {
		v436 = v3
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v99 != int32(2) {
		v113 = v93
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	v115 = int32(3)
	v116 = v114 & v115
	if v116 != v115 {
		goto L34
	} else {
		goto L35
	}
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	if int32(10) < v102 {
		v113 = v93
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v105 = int32(0)
	v109 = F___pthread_mutex_lock(m, int32(18972976))
	mBase = m.M
	if v109 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v110 == int32(0) {
		v113 = v105
		goto L25
	} else {
		goto L32
	}
L29:
	;
	v110 = int32(-106)
	goto L31
L30:
	;
	v110 = v105
	goto L31
L31:
	;
	goto L28
L32:
	;
	v436 = v3
	goto L21
L33:
	;
	if v113 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L34:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 56, 1))))
	if v116 != v120 {
		v340 = int32(1)
		goto L33
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	if v123 == v83 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	v317 = int32(0)
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 44, 1))))
	if v318&int32(1) == v317 {
		v340 = v317
		goto L33
	} else {
		goto L91
	}
L39:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v126 = int32(0)
	v130 = m.G0
	v132 = v130 + int32(-64)
	m.G0 = v132
	if v83 == v126 {
		v196 = v126
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v125 != int32(2) {
		goto L60
	} else {
		goto L61
	}
L41:
	;
	m.G0 = v132 - int32(-64)
	goto L40
L42:
	;
	if base.Ui32(v83) < base.Ui32(int32(18980256)) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v196 = v83
	goto L41
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(int32(18997856)) <= base.Ui32(v83) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v196 = v83
	goto L41
L47:
	;
	goto L48
L48:
	;
	v141 = F_wc_LockMutex(m, int32(18980224))
	mBase = m.M
	if v141 != 0 {
		v196 = v126
		goto L41
	} else {
		goto L49
	}
L49:
	;
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v142) {
		v190 = v126
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v194 = F_wc_UnLockMutex(m, int32(18980224))
	mBase = m.M
	v196 = v190
	goto L41
L51:
	;
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v145) {
		v190 = v126
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v148 = base.AtomicFence(m)
	v150 = F_wc_LockMutex(m, int32(18972976))
	mBase = m.M
	if v150 != 0 {
		v190 = v126
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 2, 2))))
	v152 = base.AtomicFence(m)
	v159 = v142*int32(656) + int32(18973008) + v151*int32(216)
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 108, 1))))
	if v160 == int32(0) {
		v185 = v126
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v188 = F_wc_UnLockMutex(m, int32(18972976))
	mBase = m.M
	v190 = v185
	goto L50
L55:
	;
	v168 = F_wc_Md5Hash(m, v159+int32(76), int32(32), v132)
	mBase = m.M
	if v168 != 0 {
		v185 = v126
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v177 = int32(8)
	if v170 == int32(base.Ui32((v171^base.I32_rotr(v171, int32(16)))&int32(-16711936))>>(uint(v177)%32))^base.I32_rotr(v171, v177) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v183 = v159 + int32(8)
	goto L59
L58:
	;
	v183 = int32(0)
	goto L59
L59:
	;
	v185 = v183
	goto L54
L60:
	;
	v204 = int32(1)
	if v196 == int32(0) {
		v340 = v204
		goto L33
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v221 = int32(1)
	v222 = int32(0)
	v226 = m.G0
	v228 = v226 + int32(-64)
	m.G0 = v228
	if v123 == v222 {
		v292 = v222
		goto L68
	} else {
		goto L69
	}
L63:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	if v207 != int32(3) {
		v340 = v204
		goto L33
	} else {
		goto L64
	}
L64:
	;
	v214 = base.AtomicRmwAdd32(m, v196+int32(8), int32(0), int32(1))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	F_wolfSSL_FreeSession(m, v83, v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	return int32(0)
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v83
	goto L38
L67:
	;
	if v196 == int32(0) {
		v340 = v221
		goto L33
	} else {
		goto L87
	}
L68:
	;
	m.G0 = v228 - int32(-64)
	goto L67
L69:
	;
	if base.Ui32(v123) < base.Ui32(int32(18980256)) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v292 = v123
	goto L68
L71:
	;
	goto L72
L72:
	;
	if base.Ui32(int32(18997856)) <= base.Ui32(v123) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v292 = v123
	goto L68
L74:
	;
	goto L75
L75:
	;
	v237 = F_wc_LockMutex(m, int32(18980224))
	mBase = m.M
	if v237 != 0 {
		v292 = v222
		goto L68
	} else {
		goto L76
	}
L76:
	;
	v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v238) {
		v286 = v222
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v290 = F_wc_UnLockMutex(m, int32(18980224))
	mBase = m.M
	v292 = v286
	goto L68
L78:
	;
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v241) {
		v286 = v222
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v244 = base.AtomicFence(m)
	v246 = F_wc_LockMutex(m, int32(18972976))
	mBase = m.M
	if v246 != 0 {
		v286 = v222
		goto L77
	} else {
		goto L80
	}
L80:
	;
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 2))))
	v248 = base.AtomicFence(m)
	v255 = v238*int32(656) + int32(18973008) + v247*int32(216)
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 108, 1))))
	if v256 == int32(0) {
		v281 = v222
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v284 = F_wc_UnLockMutex(m, int32(18972976))
	mBase = m.M
	v286 = v281
	goto L77
L82:
	;
	v264 = F_wc_Md5Hash(m, v255+int32(76), int32(32), v228)
	mBase = m.M
	if v264 != 0 {
		v281 = v222
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v273 = int32(8)
	if v266 == int32(base.Ui32((v267^base.I32_rotr(v267, int32(16)))&int32(-16711936))>>(uint(v273)%32))^base.I32_rotr(v267, v273) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v279 = v255 + int32(8)
	goto L86
L85:
	;
	v279 = int32(0)
	goto L86
L86:
	;
	v281 = v279
	goto L81
L87:
	;
	if v292 == int32(0) {
		v340 = v221
		goto L33
	} else {
		goto L88
	}
L88:
	;
	if v196 == v292 {
		v340 = v221
		goto L33
	} else {
		goto L89
	}
L89:
	;
	v303 = int32(56)
	base.MemoryCopy(m, v292+v303, v196+v303, int32(160))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	if v309 == int32(2) {
		goto L38
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4))) = int32(-1)
	goto L38
L91:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	if v323 == v83 {
		v340 = v317
		goto L33
	} else {
		goto L92
	}
L92:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 44, 1))))
	v327 = v325 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 44, 1))) = uint8(v327)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v330 = int32(28)
	v334 = int32(12)
	base.Simd_p_fx33(m, v83, v329)
	v340 = v317
	goto L33
L93:
	;
	v346 = F___pthread_mutex_unlock(m, int32(18972976))
	mBase = m.M
	goto L97
L94:
	;
	goto L95
L95:
	;
	if v340 != 0 {
		v436 = v3
		goto L21
	} else {
		goto L100
	}
L96:
	;
	goto L95
L97:
	;
	goto L99
L99:
	;
	goto L96
L100:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 1))))
	if v348 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v354 = int32(0)
	if v348 == v354 {
		v378 = v354
		goto L105
	} else {
		goto L106
	}
L102:
	;
	goto L103
L103:
	;
	v381 = F_LowResTimer(m)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L65
	} else {
		goto L114
	}
L104:
	;
	if v378 != 0 {
		v436 = v3
		goto L21
	} else {
		goto L113
	}
L105:
	;
	goto L104
L106:
	;
	v359 = l0 + int32(848)
	v360 = v351 + int32(179)
	v361 = v348
	goto L107
L107:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	if v365 == v366 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v378 = v365 - v366
	goto L105
L109:
	;
	v368 = int32(1)
	v373 = v361 - v368
	if v373 != 0 {
		v359 = v359 + v368
		v360 = v360 + v368
		v361 = v373
		goto L107
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	goto L108
L112:
	;
	v378 = v354
	goto L105
L113:
	;
	goto L103
L114:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 64, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 60, 4)))
	if base.Ui32(v384+v385) <= base.Ui32(v381) {
		v436 = v3
		goto L21
	} else {
		goto L115
	}
L115:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v388 | int32(32768)
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 150, 2))))
	if v397 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v398 = int32(16384)
	goto L118
L117:
	;
	v398 = int32(0)
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v392&int32(-16385) | v398
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 152, 1))))
	if v401 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 154, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))) = uint8(v424)
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 155, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))) = uint8(v426)
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 211, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = v428
	v436 = int32(1)
	goto L21
L120:
	;
	v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 152, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))) = uint16(v404)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v404)
	v408 = v11 + int32(14)
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	v410 = int32(3)
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 1, 1))))
	goto L121
L121:
	;
	if base.B2i32(v409 == v410)&base.B2i32(base.Ui32(v410) < base.Ui32(v412)) == int32(0) {
		goto L119
	} else {
		goto L122
	}
L122:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v418 | int32(2097152)
	goto L119
}
func F_wolfSSL_SetTmpDH_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_ws_ctx_ssl_set_tmp_dh(m, int32(0), l0, l1, l2, l3)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wolfSSL_clear_options(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
		v10 = v7 & (l1 ^ int32(-1))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v10
		return v10
	}
}
func F_wolfSSL_dtls_set_peer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return int32(-464)
}
func F_wolfSSL_get_error(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v3 = int32(0)
	if v3 < l1 {
		v27 = v3
		return v27
	} else {
		if l0 == int32(0) {
			return int32(-173)
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
			switch v11 + int32(343) {
			case 0:
				return int32(6)
			default:
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 814, 1))))
				if v16 == int32(0) {
					v21 = int32(5)
					if v11 == int32(-501) {
						v27 = v21
					} else {
						if v11 == int32(-397) {
							v27 = v21
						} else {
							v27 = v11
						}
					}
					return v27
				} else {
					return int32(6)
				}
			case 16:
				return int32(3)
			case 20:
				v27 = int32(2)
				return v27
			}
		}
	}
}
func F_wolfSSL_get_verify_result(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
		return v6
	}
}
func F_wolfSSL_i2a_ASN1_INTEGER(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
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
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v199 int32
	_ = v199
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291, v291__h uint64
	_, _ = v291, v291__h
	var v292 int32
	_ = v292
	var v293, v293__h uint64
	_, _ = v293, v293__h
	var v294, v294__h uint64
	_, _ = v294, v294__h
	var v295, v295__h uint64
	_, _ = v295, v295__h
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v308, v308__h uint64
	_, _ = v308, v308__h
	var v321, v321__h uint64
	_, _ = v321, v321__h
	var v322, v322__h uint64
	_, _ = v322, v322__h
	var v335, v335__h uint64
	_, _ = v335, v335__h
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v352, v352__h uint64
	_, _ = v352, v352__h
	var v355, v355__h uint64
	_, _ = v355, v355__h
	var v358, v358__h uint64
	_, _ = v358, v358__h
	var v361, v361__h uint64
	_, _ = v361, v361__h
	var v363 int32
	_ = v363
	var v364, v364__h uint64
	_, _ = v364, v364__h
	var v366 int32
	_ = v366
	var v367, v367__h uint64
	_, _ = v367, v367__h
	var v369 int32
	_ = v369
	var v370, v370__h uint64
	_, _ = v370, v370__h
	var v372 int32
	_ = v372
	var v373, v373__h uint64
	_, _ = v373, v373__h
	var v375 int32
	_ = v375
	var v376, v376__h uint64
	_, _ = v376, v376__h
	var v378 int32
	_ = v378
	var v379, v379__h uint64
	_, _ = v379, v379__h
	var v381 int32
	_ = v381
	var v382, v382__h uint64
	_, _ = v382, v382__h
	var v384 int32
	_ = v384
	var v385, v385__h uint64
	_, _ = v385, v385__h
	var v387 int32
	_ = v387
	var v388, v388__h uint64
	_, _ = v388, v388__h
	var v390 int32
	_ = v390
	var v391, v391__h uint64
	_, _ = v391, v391__h
	var v393 int32
	_ = v393
	var v394, v394__h uint64
	_, _ = v394, v394__h
	var v396, v396__h uint64
	_, _ = v396, v396__h
	var v397, v397__h uint64
	_, _ = v397, v397__h
	var v398, v398__h uint64
	_, _ = v398, v398__h
	var v411, v411__h uint64
	_, _ = v411, v411__h
	var v424, v424__h uint64
	_, _ = v424, v424__h
	var v425, v425__h uint64
	_, _ = v425, v425__h
	var v438, v438__h uint64
	_, _ = v438, v438__h
	var v452, v452__h uint64
	_, _ = v452, v452__h
	var v455, v455__h uint64
	_, _ = v455, v455__h
	var v458, v458__h uint64
	_, _ = v458, v458__h
	var v461, v461__h uint64
	_, _ = v461, v461__h
	var v464, v464__h uint64
	_, _ = v464, v464__h
	var v467, v467__h uint64
	_, _ = v467, v467__h
	var v470, v470__h uint64
	_, _ = v470, v470__h
	var v473, v473__h uint64
	_, _ = v473, v473__h
	var v476, v476__h uint64
	_, _ = v476, v476__h
	var v479, v479__h uint64
	_, _ = v479, v479__h
	var v482, v482__h uint64
	_, _ = v482, v482__h
	var v485, v485__h uint64
	_, _ = v485, v485__h
	var v488, v488__h uint64
	_, _ = v488, v488__h
	var v491, v491__h uint64
	_, _ = v491, v491__h
	var v494, v494__h uint64
	_, _ = v494, v494__h
	var v497, v497__h uint64
	_, _ = v497, v497__h
	var v499, v499__h uint64
	_, _ = v499, v499__h
	var v500 int32
	_ = v500
	var v503, v503__h uint64
	_, _ = v503, v503__h
	var v511 int32
	_ = v511
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v571 int32
	_ = v571
	var v578 int32
	_ = v578
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v639 int32
	_ = v639
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(80)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v3
	if l0 == v3 {
		v639 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(80)
	return v639
L2:
	;
	if l1 == int32(0) {
		v639 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v21 = v9 + int32(76)
	v23 = v9 + int32(72)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v25 = int32(0)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v25
	v36 = int32(-132)
	v38 = v33 + int32(1)
	if base.Ui32(v24) < base.Ui32(v38) {
		v199 = v36
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v217 <= int32(0) {
		v639 = v3
		goto L1
	} else {
		goto L41
	}
L5:
	;
	v217 = v199
	goto L4
L6:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v33)), 0, 1))))
	v42 = base.I32_extend8_s(v41)
	if int32(0) <= v42 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if base.Ui32(v24) < base.Ui32(v177+v180) {
		v199 = int32(-132)
		goto L5
	} else {
		goto L37
	}
L8:
	;
	v177 = v41
	v180 = v38
	goto L7
L9:
	;
	goto L10
L10:
	;
	v46 = v41 & int32(127)
	if v42 != int32(-128) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v169 = int32(-140)
	if v161 < int32(0) {
		v199 = v169
		goto L5
	} else {
		goto L35
	}
L12:
	;
	v70 = int32(3)
	v71 = v41 & v70
	if base.Ui32(v70) <= base.Ui32(v46-int32(1)) {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	v66 = v33 + int32(2)
	if base.Ui32(v24) < base.Ui32(v66) {
		v199 = v36
		goto L5
	} else {
		goto L23
	}
L14:
	;
	if v46 == int32(1) {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	v60 = v25
	goto L16
L16:
	;
	v61 = v38 + v46
	if base.Ui32(v24) < base.Ui32(v61) {
		v199 = v36
		goto L5
	} else {
		goto L21
	}
L17:
	;
	if base.Ui32(int32(4)) < base.Ui32(v46) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v217 = int32(-140)
	goto L4
L19:
	;
	goto L20
L20:
	;
	v60 = int32(1) << (uint(v46<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L16
L21:
	;
	if v46 != 0 {
		v68 = v60
		v69 = v61
		goto L12
	} else {
		goto L22
	}
L22:
	;
	v161 = int32(0)
	v164 = v38
	v167 = v60
	goto L11
L23:
	;
	v68 = int32(128)
	v69 = v66
	goto L12
L24:
	;
	v161 = v149
	v164 = v69
	v167 = v68
	goto L11
L25:
	;
	v78 = v41 & int32(124)
	v81 = v33 + v78 + int32(1)
	v86 = v78
	goto L28
L26:
	;
	v116 = int32(0)
	v119 = v38
	goto L27
L27:
	;
	v129 = v116
	v130 = v19 + v119
	v131 = v71
	goto L32
L28:
	;
	v95 = v86 - int32(4)
	if v95 != 0 {
		v86 = v95
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v81-int32(4))), 0, 4)))
	v105 = int32(8)
	v109 = int32(base.Ui32((v99^base.I32_rotr(v99, int32(16)))&int32(-16711936))>>(uint(v105)%32)) ^ base.I32_rotr(v99, v105)
	if v71 == int32(0) {
		v149 = v109
		goto L24
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	v116 = v109
	v119 = v81
	goto L27
L32:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	v140 = v137 | v129<<(uint(int32(8))%32)
	v141 = int32(1)
	v144 = v131 - v141
	if v144 != 0 {
		v129 = v140
		v130 = v130 + v141
		v131 = v144
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v149 = v140
	goto L24
L34:
	;
	goto L33
L35:
	;
	if base.Ui32(v161) < base.Ui32(v167) {
		v199 = v169
		goto L5
	} else {
		goto L36
	}
L36:
	;
	v177 = v161
	v180 = v164
	goto L7
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v180
	if v177 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v217 = int32(0)
	goto L4
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v177
	v199 = v177
	goto L5
L41:
	;
	goto L42
L42:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
	if base.Ui32(v227) < base.Ui32(v226) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
	v639 = v632 << (uint(int32(1)) % 32)
	goto L1
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(41)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v232 = v231 + v227
	v233 = int32(20)
	v234 = v226 - v227
	if v233 <= v234 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	goto L43
L47:
	;
	v237 = v233
	goto L49
L48:
	;
	v237 = v234
	goto L49
L49:
	;
	v239 = v9 + int32(16)
	v241 = v9 + int32(12)
	v242 = int32(0)
	if v232 == v242 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v616 + v237
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v624 = F_wolfSSL_BIO_write(m, l0, v9+int32(16), v621-int32(1))
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L79
	} else {
		goto L80
	}
L51:
	;
	goto L50
L52:
	;
	if v239 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	if v241 == int32(0) {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v261 = v237 << (uint(int32(1)) % 32)
	if base.Ui32(v259) < base.Ui32(v261) {
		goto L51
	} else {
		goto L55
	}
L55:
	;
	if v237 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if base.Ui32(v586) < base.Ui32(v585) {
		goto L76
	} else {
		goto L77
	}
L57:
	;
	v585 = v259
	v586 = v242
	goto L56
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v237) < base.Ui32(int32(16)) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v585 = v578
	v586 = v571
	goto L56
L61:
	;
	v533 = v232 + v522
	v535 = v237 - v522
	v536 = v520
	goto L73
L62:
	;
	v520 = v242
	v522 = v242
	goto L61
L63:
	;
	goto L64
L64:
	;
	if base.Ui32(v239) < base.Ui32(v232+v237) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	if base.Ui32(v232) < base.Ui32(v239+v261) {
		v520 = v242
		v522 = v242
		goto L61
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v272 = v237 & int32(-16)
	v274 = v272 << (uint(int32(1)) % 32)
	v281 = v239
	v283 = v232
	v287 = v272
	goto L69
L68:
	;
	goto L67
L69:
	;
	v289 = int32(15943264)
	v290 = int32(0)
	v291, v291__h = base.Simd_p_v128_load(m, v283, v290)
	v292 = int32(4)
	v293, v293__h = base.Simd_p_i8x16_shr_u(v291, v291__h, v292)
	v296 = int32(3)
	v299 = int32(2)
	v302 = int32(1)
	v295, v295__h, v308, v308__h, v322, v322__h, v335, v335__h = base.Simd_p_fx34(m, v293, v293__h)
	v349, v349__h = base.Simd_p_v128_load8_splat(m, v289+base.Simd_p_i32x4_extract_lane(v335, v335__h, v290), v290)
	v352, v352__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v335, v335__h, v302), v290, v302, v349, v349__h)
	v355, v355__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v335, v335__h, v299), v290, v299, v352, v352__h)
	v358, v358__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v335, v335__h, v296), v290, v296, v355, v355__h)
	v361, v361__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v322, v322__h, v290), v290, v292, v358, v358__h)
	v363 = int32(5)
	v364, v364__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v322, v322__h, v302), v290, v363, v361, v361__h)
	v366 = int32(6)
	v367, v367__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v322, v322__h, v299), v290, v366, v364, v364__h)
	v369 = int32(7)
	v370, v370__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v322, v322__h, v296), v290, v369, v367, v367__h)
	v372 = int32(8)
	v373, v373__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v308, v308__h, v290), v290, v372, v370, v370__h)
	v375 = int32(9)
	v376, v376__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v308, v308__h, v302), v290, v375, v373, v373__h)
	v378 = int32(10)
	v379, v379__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v308, v308__h, v299), v290, v378, v376, v376__h)
	v381 = int32(11)
	v382, v382__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v308, v308__h, v296), v290, v381, v379, v379__h)
	v384 = int32(12)
	v385, v385__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v295, v295__h, v290), v290, v384, v382, v382__h)
	v387 = int32(13)
	v388, v388__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v295, v295__h, v302), v290, v387, v385, v385__h)
	v390 = int32(14)
	v391, v391__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v295, v295__h, v299), v290, v390, v388, v388__h)
	v393 = int32(15)
	v394, v394__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v295, v295__h, v296), v290, v393, v391, v391__h)
	v398, v398__h, v411, v411__h, v425, v425__h, v438, v438__h = base.Simd_p_fx35(m, v291, v291__h, 0xf0f0f0f0f0f0f0f, 0xf0f0f0f0f0f0f0f)
	v452, v452__h = base.Simd_p_v128_load8_splat(m, v289+base.Simd_p_i32x4_extract_lane(v438, v438__h, v290), v290)
	v455, v455__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v438, v438__h, v302), v290, v302, v452, v452__h)
	v458, v458__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v438, v438__h, v299), v290, v299, v455, v455__h)
	v461, v461__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v438, v438__h, v296), v290, v296, v458, v458__h)
	v464, v464__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v425, v425__h, v290), v290, v292, v461, v461__h)
	v467, v467__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v425, v425__h, v302), v290, v363, v464, v464__h)
	v470, v470__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v425, v425__h, v299), v290, v366, v467, v467__h)
	v473, v473__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v425, v425__h, v296), v290, v369, v470, v470__h)
	v476, v476__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v411, v411__h, v290), v290, v372, v473, v473__h)
	v479, v479__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v411, v411__h, v302), v290, v375, v476, v476__h)
	v482, v482__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v411, v411__h, v299), v290, v378, v479, v479__h)
	v485, v485__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v411, v411__h, v296), v290, v381, v482, v482__h)
	v488, v488__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v398, v398__h, v290), v290, v384, v485, v485__h)
	v491, v491__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v398, v398__h, v302), v290, v387, v488, v488__h)
	v494, v494__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v398, v398__h, v299), v290, v390, v491, v491__h)
	v497, v497__h = base.Simd_p_v128_load8_lane(m, v289+base.Simd_p_i32x4_extract_lane(v398, v398__h, v296), v290, v393, v494, v494__h)
	v500 = int32(16)
	base.Simd_p_fx36(m, v281, v394, v394__h, v497, v497__h)
	v511 = v287 - v500
	if v511 != 0 {
		v281 = v281 + int32(32)
		v283 = v283 + v500
		v287 = v511
		goto L69
	} else {
		goto L71
	}
L70:
	;
	if v237 == v272 {
		v571 = v274
		goto L60
	} else {
		goto L72
	}
L71:
	;
	goto L70
L72:
	;
	v520 = v274
	v522 = v272
	goto L61
L73:
	;
	v543 = v239 + v536
	v544 = int32(1)
	v546 = int32(15943264)
	v547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 1))))
	v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546+v547&int32(15))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+v544)), 0, 1))) = uint8(v551)
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546+int32(base.Ui32(v547)>>(uint(int32(4))%32)))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 1))) = uint8(v556)
	v561 = v536 + int32(2)
	v563 = v535 - v544
	if v563 != 0 {
		v533 = v533 + v544
		v535 = v563
		v536 = v561
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v571 = v561
	goto L60
L75:
	;
	goto L74
L76:
	;
	v595 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v586)), 0, 1))) = uint8(v595)
	v599 = v586 | int32(1)
	goto L78
L77:
	;
	v599 = v586
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = v599
	goto L51
L79:
	;
	return int32(0)
L80:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if v624 == v628-int32(1) {
		goto L42
	} else {
		goto L81
	}
L81:
	;
	v639 = v3
	goto L1
}
func F_wolfSSL_inject(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	v6 = int32(-173)
	if l0 == int32(0) {
		v36 = v6
		return v36
	} else {
		if l1 == int32(0) {
			v36 = v6
			return v36
		} else {
			if l2 <= int32(0) {
				v36 = v6
				return v36
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
				v16 = v14 - v15
				if v13-v16 < l2 {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
					if v20 != 0 {
						v36 = int32(-441)
						return v36
					} else {
						v21 = F_GrowInputBuffer(m, l0, l2, v16)
						mBase = m.M
						v24 = m.ExcPending
						if v24 != 0 {
							return int32(0)
						} else {
							if v21 < int32(0) {
								v36 = v21
							} else {
								v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
								v28 = v27
								if l2 != 0 {
									v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
									base.MemoryCopy(m, v29+v28, l1, l2)
								} else {
								}
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v32 + l2
								v36 = int32(1)
							}
							return v36
						}
					}
				} else {
					v28 = v15
					if l2 != 0 {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
						base.MemoryCopy(m, v29+v28, l1, l2)
					} else {
					}
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v32 + l2
					v36 = int32(1)
					return v36
				}
			}
		}
	}
}
func F_wolfSSL_no_dhe_psk(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	if l0 != 0 {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v7)
		v12 = v5 + int32(14)
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
		v14 = int32(3)
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
		if base.B2i32(v13 == v14)&base.B2i32(base.Ui32(v14) < base.Ui32(v16)) != 0 {
			v20 = int32(0)
		} else {
			v20 = int32(-173)
		}
		v22 = v20
	} else {
		v22 = int32(-173)
	}
	m.G0 = v5 + int32(16)
	return v22
}
func F_wolfSSL_set_info_callback(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_set_verify_result(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_use_RSAPrivateKey_ASN1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v4 {
		v31 = v4
		m.G0 = v8 + int32(16)
		return v31
	} else {
		if l1 == int32(0) {
			v31 = v4
			m.G0 = v8 + int32(16)
			return v31
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v16 = int32(1)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			v27 = F_ProcessBuffer(m, v14, l1, l2, int32(2), v16, l0, v8+int32(12), int32(0), int32(base.Ui32(v20^int32(-1))>>(uint(int32(11))%32))&v16, l0)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = v27
				m.G0 = v8 + int32(16)
				return v31
			}
		}
	}
}
func F_wolfSSL_want_write(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	return base.B2i32(v2 == int32(-327))
}
func F_wolfssl_get_global_rng(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v4 != 0 {
		v5 = int32(18997860)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wolfssl_read_file_static(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	v4 = int32(0)
	v8 = int32(-463)
	if l0 == v4 {
		v70 = v4
		v71 = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
		return v71
	} else {
		v12 = F_fopen(m, l0, int32(8707663))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 == int32(0) {
				v70 = v4
				v71 = v8
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
				return v71
			} else {
				v18 = F_ftell(m, v12)
				mBase = m.M
				if v18 < int32(0) {
					v21 = m.G1
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					if v22 != int32(70) {
						v64 = v4
						v65 = v8
					} else {
						v64 = v4
						v65 = int32(-462)
					}
					v66 = F_fclose(m, v12)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						v70 = v64
						v71 = v65
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
						return v71
					}
				} else {
					v28 = F_fseek(m, v12, int32(0), int32(2))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						if v28 != 0 {
							v64 = v4
							v65 = v8
							v66 = F_fclose(m, v12)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v70 = v64
								v71 = v65
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
								return v71
							}
						} else {
							v30 = F_ftell(m, v12)
							mBase = m.M
							v31 = v30 - v18
							if v31 < int32(0) {
								v64 = v4
								v65 = v8
								v66 = F_fclose(m, v12)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v70 = v64
									v71 = v65
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
									return v71
								}
							} else {
								v35 = F_fseek(m, v12, v18, int32(0))
								mBase = m.M
								v36 = m.ExcPending
								if v36 != 0 {
									return int32(0)
								} else {
									if v35 != 0 {
										v64 = v4
										v65 = v8
										v66 = F_fclose(m, v12)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											return int32(0)
										} else {
											v70 = v64
											v71 = v65
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
											return v71
										}
									} else {
										if base.Ui32(v31-int32(4194305)) < base.Ui32(int32(-4194304)) {
											v64 = v4
											v65 = v8
											v66 = F_fclose(m, v12)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return int32(0)
											} else {
												v70 = v64
												v71 = v65
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
												return v71
											}
										} else {
											v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											if base.Ui32(v31) <= base.Ui32(v41) {
												v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												v53 = v43
												v57 = F_fread(m, v53, int32(1), v31, v12)
												mBase = m.M
												v58 = m.ExcPending
												if v58 != 0 {
													return int32(0)
												} else {
													if v57 != v31 {
														v60 = int32(-463)
													} else {
														v60 = int32(0)
													}
													v62 = v60
													v64 = v31
													v65 = v62
													v66 = F_fclose(m, v12)
													mBase = m.M
													v67 = m.ExcPending
													if v67 != 0 {
														return int32(0)
													} else {
														v70 = v64
														v71 = v65
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
														return v71
													}
												}
											} else {
												v45 = F_wolfSSL_Malloc(m, v31)
												mBase = m.M
												v46 = m.ExcPending
												if v46 != 0 {
													return int32(0)
												} else {
													if v45 == int32(0) {
														v62 = int32(-125)
														v64 = v31
														v65 = v62
														v66 = F_fclose(m, v12)
														mBase = m.M
														v67 = m.ExcPending
														if v67 != 0 {
															return int32(0)
														} else {
															v70 = v64
															v71 = v65
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
															return v71
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v45
														v53 = v45
														v57 = F_fread(m, v53, int32(1), v31, v12)
														mBase = m.M
														v58 = m.ExcPending
														if v58 != 0 {
															return int32(0)
														} else {
															if v57 != v31 {
																v60 = int32(-463)
															} else {
																v60 = int32(0)
															}
															v62 = v60
															v64 = v31
															v65 = v62
															v66 = F_fclose(m, v12)
															mBase = m.M
															v67 = m.ExcPending
															if v67 != 0 {
																return int32(0)
															} else {
																v70 = v64
																v71 = v65
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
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
						}
					}
				}
			}
		}
	}
}
