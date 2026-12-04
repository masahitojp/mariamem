package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CertManagerLoadCRLBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	v7, v7__h = 0x0, 0x0
	v8 = int32(-173)
	if l0 == int32(0) {
		v70 = v8
		return v70
	} else {
		if l1 == int32(0) {
			v70 = v8
			return v70
		} else {
			if l2 <= int32(0) {
				v70 = v8
				return v70
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				if v15 != 0 {
					v66 = v15
					v68 = F_BufferLoadCRL(m, v66, l1, l2, l3, int32(1))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = v68
						return v70
					}
				} else {
					v17 = F_wolfSSL_Malloc(m, int32(44))
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v17
						if v17 == int32(0) {
							v70 = int32(-1)
							return v70
						} else {
							v25 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v25
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 8))) = int64(0)
							v29, v29__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v17, int32(16), v29, v29__h)
							base.Simd_p_v128_store(m, v17, v25, v7, v7__h)
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							if l0 != 0 {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
								v38 = v36
							} else {
								v38 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 40, 4))) = v38
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 8))) = int64(0)
							v46 = F_wc_InitMutex(m, v34+int32(12))
							mBase = m.M
							if v46 != 0 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4))) = int32(0)
							}
							if v46 != 0 {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
								F_FreeCRL(m, v51, int32(1))
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
									return int32(-1)
								}
							} else {
								v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
								v61 = v59 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v61)
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
								v66 = v63
								v68 = F_BufferLoadCRL(m, v66, l1, l2, l3, int32(1))
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									v70 = v68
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
func F_wolfSSL_CertManagerSetCRL_ErrorCb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_CertManagerVerify(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	v9 = m.G0
	v11 = v9 - int32(1024)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v89 = v13
		m.G0 = v11 + int32(1024)
		return v89
	} else {
		if l1 == int32(0) {
			v89 = v13
			m.G0 = v11 + int32(1024)
			return v89
		} else {
			v19 = F_fopen(m, l1, int32(8707663))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v19 == int32(0) {
					v89 = int32(-463)
					m.G0 = v11 + int32(1024)
					return v89
				} else {
					v26 = F_ftell(m, v19)
					mBase = m.M
					if v26 < int32(0) {
						v29 = m.G1
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						if v30 != int32(70) {
							v34 = F_fclose(m, v19)
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return int32(0)
							} else {
								v80 = int32(-463)
								v81 = v11
								if v81 == v11 {
									v89 = v80
									m.G0 = v11 + int32(1024)
									return v89
								} else {
									if v81 == int32(0) {
										v89 = v80
										m.G0 = v11 + int32(1024)
										return v89
									} else {
										F_wolfSSL_Free(m, v81)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											return int32(0)
										} else {
											v89 = v80
											m.G0 = v11 + int32(1024)
											return v89
										}
									}
								}
							}
						} else {
							v37 = F_fclose(m, v19)
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								v80 = int32(-462)
								v81 = v11
								if v81 == v11 {
									v89 = v80
									m.G0 = v11 + int32(1024)
									return v89
								} else {
									if v81 == int32(0) {
										v89 = v80
										m.G0 = v11 + int32(1024)
										return v89
									} else {
										F_wolfSSL_Free(m, v81)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											return int32(0)
										} else {
											v89 = v80
											m.G0 = v11 + int32(1024)
											return v89
										}
									}
								}
							}
						}
					} else {
						v42 = F_fseek(m, v19, int32(0), int32(2))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							if v42 != 0 {
								v60 = v11
								v62 = F_fclose(m, v19)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									v80 = int32(-463)
									v81 = v60
									if v81 == v11 {
										v89 = v80
										m.G0 = v11 + int32(1024)
										return v89
									} else {
										if v81 == int32(0) {
											v89 = v80
											m.G0 = v11 + int32(1024)
											return v89
										} else {
											F_wolfSSL_Free(m, v81)
											mBase = m.M
											v87 = m.ExcPending
											if v87 != 0 {
												return int32(0)
											} else {
												v89 = v80
												m.G0 = v11 + int32(1024)
												return v89
											}
										}
									}
								}
							} else {
								v44 = F_ftell(m, v19)
								mBase = m.M
								v45 = v44 - v26
								if v45 < int32(0) {
									v60 = v11
									v62 = F_fclose(m, v19)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										return int32(0)
									} else {
										v80 = int32(-463)
										v81 = v60
										if v81 == v11 {
											v89 = v80
											m.G0 = v11 + int32(1024)
											return v89
										} else {
											if v81 == int32(0) {
												v89 = v80
												m.G0 = v11 + int32(1024)
												return v89
											} else {
												F_wolfSSL_Free(m, v81)
												mBase = m.M
												v87 = m.ExcPending
												if v87 != 0 {
													return int32(0)
												} else {
													v89 = v80
													m.G0 = v11 + int32(1024)
													return v89
												}
											}
										}
									}
								} else {
									v49 = F_fseek(m, v19, v26, int32(0))
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										if v49 != 0 {
											v60 = v11
											v62 = F_fclose(m, v19)
											mBase = m.M
											v63 = m.ExcPending
											if v63 != 0 {
												return int32(0)
											} else {
												v80 = int32(-463)
												v81 = v60
												if v81 == v11 {
													v89 = v80
													m.G0 = v11 + int32(1024)
													return v89
												} else {
													if v81 == int32(0) {
														v89 = v80
														m.G0 = v11 + int32(1024)
														return v89
													} else {
														F_wolfSSL_Free(m, v81)
														mBase = m.M
														v87 = m.ExcPending
														if v87 != 0 {
															return int32(0)
														} else {
															v89 = v80
															m.G0 = v11 + int32(1024)
															return v89
														}
													}
												}
											}
										} else {
											if base.Ui32(v45-int32(4194305)) < base.Ui32(int32(-4194304)) {
												v60 = v11
												v62 = F_fclose(m, v19)
												mBase = m.M
												v63 = m.ExcPending
												if v63 != 0 {
													return int32(0)
												} else {
													v80 = int32(-463)
													v81 = v60
													if v81 == v11 {
														v89 = v80
														m.G0 = v11 + int32(1024)
														return v89
													} else {
														if v81 == int32(0) {
															v89 = v80
															m.G0 = v11 + int32(1024)
															return v89
														} else {
															F_wolfSSL_Free(m, v81)
															mBase = m.M
															v87 = m.ExcPending
															if v87 != 0 {
																return int32(0)
															} else {
																v89 = v80
																m.G0 = v11 + int32(1024)
																return v89
															}
														}
													}
												}
											} else {
												if base.Ui32(v45) < base.Ui32(int32(1025)) {
													v64 = v11
													v66 = F_fread(m, v64, int32(1), v45, v19)
													mBase = m.M
													v67 = m.ExcPending
													if v67 != 0 {
														return int32(0)
													} else {
														v68 = F_fclose(m, v19)
														mBase = m.M
														v69 = m.ExcPending
														if v69 != 0 {
															return int32(0)
														} else {
															if v66 != v45 {
																v80 = int32(-463)
																v81 = v64
																if v81 == v11 {
																	v89 = v80
																	m.G0 = v11 + int32(1024)
																	return v89
																} else {
																	if v81 == int32(0) {
																		v89 = v80
																		m.G0 = v11 + int32(1024)
																		return v89
																	} else {
																		F_wolfSSL_Free(m, v81)
																		mBase = m.M
																		v87 = m.ExcPending
																		if v87 != 0 {
																			return int32(0)
																		} else {
																			v89 = v80
																			m.G0 = v11 + int32(1024)
																			return v89
																		}
																	}
																}
															} else {
																if base.Ui32(l2-int32(3)) < base.Ui32(int32(-2)) {
																	v80 = int32(-462)
																	v81 = v64
																	if v81 == v11 {
																		v89 = v80
																		m.G0 = v11 + int32(1024)
																		return v89
																	} else {
																		if v81 == int32(0) {
																			v89 = v80
																			m.G0 = v11 + int32(1024)
																			return v89
																		} else {
																			F_wolfSSL_Free(m, v81)
																			mBase = m.M
																			v87 = m.ExcPending
																			if v87 != 0 {
																				return int32(0)
																			} else {
																				v89 = v80
																				m.G0 = v11 + int32(1024)
																				return v89
																			}
																		}
																	}
																} else {
																	v78 = F_CM_VerifyBuffer_ex(m, l0, v64, v45, l2, int32(0))
																	mBase = m.M
																	v79 = m.ExcPending
																	if v79 != 0 {
																		return int32(0)
																	} else {
																		v80 = v78
																		v81 = v64
																		if v81 == v11 {
																			v89 = v80
																			m.G0 = v11 + int32(1024)
																			return v89
																		} else {
																			if v81 == int32(0) {
																				v89 = v80
																				m.G0 = v11 + int32(1024)
																				return v89
																			} else {
																				F_wolfSSL_Free(m, v81)
																				mBase = m.M
																				v87 = m.ExcPending
																				if v87 != 0 {
																					return int32(0)
																				} else {
																					v89 = v80
																					m.G0 = v11 + int32(1024)
																					return v89
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v57 = F_wolfSSL_Malloc(m, v45)
													mBase = m.M
													v58 = m.ExcPending
													if v58 != 0 {
														return int32(0)
													} else {
														if v57 != 0 {
															v64 = v57
															v66 = F_fread(m, v64, int32(1), v45, v19)
															mBase = m.M
															v67 = m.ExcPending
															if v67 != 0 {
																return int32(0)
															} else {
																v68 = F_fclose(m, v19)
																mBase = m.M
																v69 = m.ExcPending
																if v69 != 0 {
																	return int32(0)
																} else {
																	if v66 != v45 {
																		v80 = int32(-463)
																		v81 = v64
																		if v81 == v11 {
																			v89 = v80
																			m.G0 = v11 + int32(1024)
																			return v89
																		} else {
																			if v81 == int32(0) {
																				v89 = v80
																				m.G0 = v11 + int32(1024)
																				return v89
																			} else {
																				F_wolfSSL_Free(m, v81)
																				mBase = m.M
																				v87 = m.ExcPending
																				if v87 != 0 {
																					return int32(0)
																				} else {
																					v89 = v80
																					m.G0 = v11 + int32(1024)
																					return v89
																				}
																			}
																		}
																	} else {
																		if base.Ui32(l2-int32(3)) < base.Ui32(int32(-2)) {
																			v80 = int32(-462)
																			v81 = v64
																			if v81 == v11 {
																				v89 = v80
																				m.G0 = v11 + int32(1024)
																				return v89
																			} else {
																				if v81 == int32(0) {
																					v89 = v80
																					m.G0 = v11 + int32(1024)
																					return v89
																				} else {
																					F_wolfSSL_Free(m, v81)
																					mBase = m.M
																					v87 = m.ExcPending
																					if v87 != 0 {
																						return int32(0)
																					} else {
																						v89 = v80
																						m.G0 = v11 + int32(1024)
																						return v89
																					}
																				}
																			}
																		} else {
																			v78 = F_CM_VerifyBuffer_ex(m, l0, v64, v45, l2, int32(0))
																			mBase = m.M
																			v79 = m.ExcPending
																			if v79 != 0 {
																				return int32(0)
																			} else {
																				v80 = v78
																				v81 = v64
																				if v81 == v11 {
																					v89 = v80
																					m.G0 = v11 + int32(1024)
																					return v89
																				} else {
																					if v81 == int32(0) {
																						v89 = v80
																						m.G0 = v11 + int32(1024)
																						return v89
																					} else {
																						F_wolfSSL_Free(m, v81)
																						mBase = m.M
																						v87 = m.ExcPending
																						if v87 != 0 {
																							return int32(0)
																						} else {
																							v89 = v80
																							m.G0 = v11 + int32(1024)
																							return v89
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v60 = int32(0)
															v62 = F_fclose(m, v19)
															mBase = m.M
															v63 = m.ExcPending
															if v63 != 0 {
																return int32(0)
															} else {
																v80 = int32(-463)
																v81 = v60
																if v81 == v11 {
																	v89 = v80
																	m.G0 = v11 + int32(1024)
																	return v89
																} else {
																	if v81 == int32(0) {
																		v89 = v80
																		m.G0 = v11 + int32(1024)
																		return v89
																	} else {
																		F_wolfSSL_Free(m, v81)
																		mBase = m.M
																		v87 = m.ExcPending
																		if v87 != 0 {
																			return int32(0)
																		} else {
																			v89 = v80
																			m.G0 = v11 + int32(1024)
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
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CertManager_up_ref(m *base.Module, l0 int32) int32 {
	var v6 int32
	_ = v6
	if l0 != 0 {
		v6 = base.AtomicRmwAdd32(m, l0+int32(128), int32(0), int32(1))
	} else {
	}
	return base.B2i32(l0 != int32(0))
}
func F_wolfSSL_CondStart(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = F___pthread_mutex_lock(m, l0)
		if v8 != 0 {
			v9 = int32(-106)
		} else {
			v9 = int32(0)
		}
		return v9
	}
}
func F_wolfSSL_DisableExtendedMasterSecret(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v6 & int32(-16385)
		return int32(1)
	}
}
func F_wolfSSL_ECPoint_i2d(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	v5 = int32(0)
	if l0 == v5 {
		v265 = v5
		return v265
	} else {
		if l1 == int32(0) {
			v265 = v5
			return v265
		} else {
			if l3 == int32(0) {
				v265 = v5
				return v265
			} else {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
				if v13 == int32(0) {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if v16 == int32(0) {
						v265 = v5
						return v265
					} else {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v19 != 0 {
							v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
							if v20 == int32(0) {
								v159 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
								return v159
							} else {
								v23 = int32(0)
								v32 = base.B2i32(v20 == v23) | base.B2i32(v16 == v23)
								if v32 != 0 {
									v33 = int32(-98)
								} else {
									v33 = v23
								}
								v35 = base.B2i32(v20 == v16)
								if v20 == v16 {
									v36 = v33
								} else {
									v36 = int32(-98)
								}
								if v20 == v16 {
									v60 = v36
								} else {
									if v32 != 0 {
										v60 = v36
									} else {
										v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))))
										v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 2))))
										if base.Ui32(v39) < base.Ui32(v38) {
											v60 = int32(-98)
										} else {
											if v38 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(0)
											} else {
												v46 = v38 << (uint(int32(2)) % 32)
												if v46 == int32(0) {
												} else {
													v49 = int32(8)
													base.MemoryCopy(m, v16+v49, v20+v49, v46)
												}
											}
											v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v55)
											v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v57)
											v60 = int32(0)
										}
									}
								}
								if v60 != 0 {
									v159 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
									return v159
								} else {
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									if v63 != 0 {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
										if v64 == int32(0) {
											v159 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
											return v159
										} else {
											v68 = v16 + int32(2060)
											v69 = int32(0)
											v78 = base.B2i32(v64 == v69) | base.B2i32(v68 == v69)
											if v78 != 0 {
												v79 = int32(-98)
											} else {
												v79 = v69
											}
											v81 = base.B2i32(v64 == v68)
											if v64 == v68 {
												v82 = v79
											} else {
												v82 = int32(-98)
											}
											if v64 == v68 {
												v106 = v82
											} else {
												if v78 != 0 {
													v106 = v82
												} else {
													v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
													v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 2, 2))))
													if base.Ui32(v85) < base.Ui32(v84) {
														v106 = int32(-98)
													} else {
														if v84 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = int32(0)
														} else {
															v92 = v84 << (uint(int32(2)) % 32)
															if v92 == int32(0) {
															} else {
																base.MemoryCopy(m, v16+int32(2068), v64+int32(8), v92)
															}
														}
														v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))) = uint16(v101)
														v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 1))) = uint8(v103)
														v106 = int32(0)
													}
												}
											}
											if v106 != 0 {
												v159 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
												return v159
											} else {
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												if v109 == int32(0) {
													v164 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v164)
													v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
													v174 = m.G0
													v176 = v174 - int32(272)
													m.G0 = v176
													v178 = int32(-170)
													if base.Ui32(int32(4)) < base.Ui32(v168) {
														v250 = v178
													} else {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168*int32(52)+int32(18537440))), 0, 4)))
														if l2 != 0 {
															if l2 == int32(0) {
																v250 = v178
															} else {
																if v169 == int32(0) {
																	v250 = v178
																} else {
																	if l3 == int32(0) {
																		v250 = v178
																	} else {
																		v201 = v185 << (uint(int32(1)) % 32)
																		v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																		if base.Ui32(v202) <= base.Ui32(v201) {
																			v241 = v201
																			v243 = int32(-132)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																			v250 = v243
																		} else {
																			v204 = F_sp_unsigned_bin_size(m, v169)
																			mBase = m.M
																			if base.Ui32(v185) < base.Ui32(v204) {
																				v250 = v178
																			} else {
																				v207 = v169 + int32(2060)
																				v208 = F_sp_unsigned_bin_size(m, v207)
																				mBase = m.M
																				if base.Ui32(v185) < base.Ui32(v208) {
																					v250 = v178
																				} else {
																					v210 = int32(4)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																					base.MemoryFill(m, v176, int32(0), int32(257))
																					v215 = F_sp_unsigned_bin_size(m, v169)
																					mBase = m.M
																					v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																					mBase = m.M
																					if v218 != 0 {
																						v250 = v218
																					} else {
																						v220 = l2 + int32(1)
																						v221 = int32(0)
																						v222 = base.B2i32(v185 == v221)
																						if v222 == v221 {
																							base.MemoryCopy(m, v220, v176, v185)
																						} else {
																						}
																						base.MemoryFill(m, v176, int32(0), int32(257))
																						v229 = F_sp_unsigned_bin_size(m, v207)
																						mBase = m.M
																						v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																						mBase = m.M
																						if v232 != 0 {
																							v250 = v232
																						} else {
																							if v222 == int32(0) {
																								base.MemoryCopy(m, v185+v220, v176, v185)
																							} else {
																							}
																							v241 = v201
																							v243 = int32(0)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																							v250 = v243
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														} else {
															if v169 == int32(0) {
																if l2 == int32(0) {
																	v250 = v178
																} else {
																	if v169 == int32(0) {
																		v250 = v178
																	} else {
																		if l3 == int32(0) {
																			v250 = v178
																		} else {
																			v201 = v185 << (uint(int32(1)) % 32)
																			v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																			if base.Ui32(v202) <= base.Ui32(v201) {
																				v241 = v201
																				v243 = int32(-132)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																				v250 = v243
																			} else {
																				v204 = F_sp_unsigned_bin_size(m, v169)
																				mBase = m.M
																				if base.Ui32(v185) < base.Ui32(v204) {
																					v250 = v178
																				} else {
																					v207 = v169 + int32(2060)
																					v208 = F_sp_unsigned_bin_size(m, v207)
																					mBase = m.M
																					if base.Ui32(v185) < base.Ui32(v208) {
																						v250 = v178
																					} else {
																						v210 = int32(4)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																						base.MemoryFill(m, v176, int32(0), int32(257))
																						v215 = F_sp_unsigned_bin_size(m, v169)
																						mBase = m.M
																						v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																						mBase = m.M
																						if v218 != 0 {
																							v250 = v218
																						} else {
																							v220 = l2 + int32(1)
																							v221 = int32(0)
																							v222 = base.B2i32(v185 == v221)
																							if v222 == v221 {
																								base.MemoryCopy(m, v220, v176, v185)
																							} else {
																							}
																							base.MemoryFill(m, v176, int32(0), int32(257))
																							v229 = F_sp_unsigned_bin_size(m, v207)
																							mBase = m.M
																							v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																							mBase = m.M
																							if v232 != 0 {
																								v250 = v232
																							} else {
																								if v222 == int32(0) {
																									base.MemoryCopy(m, v185+v220, v176, v185)
																								} else {
																								}
																								v241 = v201
																								v243 = int32(0)
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																								v250 = v243
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																if l3 == int32(0) {
																	if l2 == int32(0) {
																		v250 = v178
																	} else {
																		if v169 == int32(0) {
																			v250 = v178
																		} else {
																			if l3 == int32(0) {
																				v250 = v178
																			} else {
																				v201 = v185 << (uint(int32(1)) % 32)
																				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																				if base.Ui32(v202) <= base.Ui32(v201) {
																					v241 = v201
																					v243 = int32(-132)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																					v250 = v243
																				} else {
																					v204 = F_sp_unsigned_bin_size(m, v169)
																					mBase = m.M
																					if base.Ui32(v185) < base.Ui32(v204) {
																						v250 = v178
																					} else {
																						v207 = v169 + int32(2060)
																						v208 = F_sp_unsigned_bin_size(m, v207)
																						mBase = m.M
																						if base.Ui32(v185) < base.Ui32(v208) {
																							v250 = v178
																						} else {
																							v210 = int32(4)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																							base.MemoryFill(m, v176, int32(0), int32(257))
																							v215 = F_sp_unsigned_bin_size(m, v169)
																							mBase = m.M
																							v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																							mBase = m.M
																							if v218 != 0 {
																								v250 = v218
																							} else {
																								v220 = l2 + int32(1)
																								v221 = int32(0)
																								v222 = base.B2i32(v185 == v221)
																								if v222 == v221 {
																									base.MemoryCopy(m, v220, v176, v185)
																								} else {
																								}
																								base.MemoryFill(m, v176, int32(0), int32(257))
																								v229 = F_sp_unsigned_bin_size(m, v207)
																								mBase = m.M
																								v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																								mBase = m.M
																								if v232 != 0 {
																									v250 = v232
																								} else {
																									if v222 == int32(0) {
																										base.MemoryCopy(m, v185+v220, v176, v185)
																									} else {
																									}
																									v241 = v201
																									v243 = int32(0)
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																									v250 = v243
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v241 = v185 << (uint(int32(1)) % 32)
																	v243 = int32(-202)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																	v250 = v243
																}
															}
														}
													}
													m.G0 = v176 + int32(272)
													v256 = int32(0)
													v265 = base.B2i32(v250 == v256) | base.B2i32(l2 == v256)&base.B2i32(v250 == int32(-202))
													return v265
												} else {
													v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
													if v112 == int32(0) {
														v159 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
														return v159
													} else {
														v116 = v16 + int32(4120)
														v117 = int32(0)
														v126 = base.B2i32(v112 == v117) | base.B2i32(v116 == v117)
														if v126 != 0 {
															v127 = int32(-98)
														} else {
															v127 = v117
														}
														v129 = base.B2i32(v112 == v116)
														if v112 == v116 {
															v130 = v127
														} else {
															v130 = int32(-98)
														}
														if v112 == v116 {
															v154 = v130
														} else {
															if v126 != 0 {
																v154 = v130
															} else {
																v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
																v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 2, 2))))
																if base.Ui32(v133) < base.Ui32(v132) {
																	v154 = int32(-98)
																} else {
																	if v132 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = int32(0)
																	} else {
																		v140 = v132 << (uint(int32(2)) % 32)
																		if v140 == int32(0) {
																		} else {
																			base.MemoryCopy(m, v16+int32(4128), v112+int32(8), v140)
																		}
																	}
																	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 2))) = uint16(v149)
																	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 1))) = uint8(v151)
																	v154 = int32(0)
																}
															}
														}
														if v154 == int32(0) {
															v164 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v164)
															v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
															v174 = m.G0
															v176 = v174 - int32(272)
															m.G0 = v176
															v178 = int32(-170)
															if base.Ui32(int32(4)) < base.Ui32(v168) {
																v250 = v178
															} else {
																v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168*int32(52)+int32(18537440))), 0, 4)))
																if l2 != 0 {
																	if l2 == int32(0) {
																		v250 = v178
																	} else {
																		if v169 == int32(0) {
																			v250 = v178
																		} else {
																			if l3 == int32(0) {
																				v250 = v178
																			} else {
																				v201 = v185 << (uint(int32(1)) % 32)
																				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																				if base.Ui32(v202) <= base.Ui32(v201) {
																					v241 = v201
																					v243 = int32(-132)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																					v250 = v243
																				} else {
																					v204 = F_sp_unsigned_bin_size(m, v169)
																					mBase = m.M
																					if base.Ui32(v185) < base.Ui32(v204) {
																						v250 = v178
																					} else {
																						v207 = v169 + int32(2060)
																						v208 = F_sp_unsigned_bin_size(m, v207)
																						mBase = m.M
																						if base.Ui32(v185) < base.Ui32(v208) {
																							v250 = v178
																						} else {
																							v210 = int32(4)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																							base.MemoryFill(m, v176, int32(0), int32(257))
																							v215 = F_sp_unsigned_bin_size(m, v169)
																							mBase = m.M
																							v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																							mBase = m.M
																							if v218 != 0 {
																								v250 = v218
																							} else {
																								v220 = l2 + int32(1)
																								v221 = int32(0)
																								v222 = base.B2i32(v185 == v221)
																								if v222 == v221 {
																									base.MemoryCopy(m, v220, v176, v185)
																								} else {
																								}
																								base.MemoryFill(m, v176, int32(0), int32(257))
																								v229 = F_sp_unsigned_bin_size(m, v207)
																								mBase = m.M
																								v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																								mBase = m.M
																								if v232 != 0 {
																									v250 = v232
																								} else {
																									if v222 == int32(0) {
																										base.MemoryCopy(m, v185+v220, v176, v185)
																									} else {
																									}
																									v241 = v201
																									v243 = int32(0)
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																									v250 = v243
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	if v169 == int32(0) {
																		if l2 == int32(0) {
																			v250 = v178
																		} else {
																			if v169 == int32(0) {
																				v250 = v178
																			} else {
																				if l3 == int32(0) {
																					v250 = v178
																				} else {
																					v201 = v185 << (uint(int32(1)) % 32)
																					v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																					if base.Ui32(v202) <= base.Ui32(v201) {
																						v241 = v201
																						v243 = int32(-132)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																						v250 = v243
																					} else {
																						v204 = F_sp_unsigned_bin_size(m, v169)
																						mBase = m.M
																						if base.Ui32(v185) < base.Ui32(v204) {
																							v250 = v178
																						} else {
																							v207 = v169 + int32(2060)
																							v208 = F_sp_unsigned_bin_size(m, v207)
																							mBase = m.M
																							if base.Ui32(v185) < base.Ui32(v208) {
																								v250 = v178
																							} else {
																								v210 = int32(4)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																								base.MemoryFill(m, v176, int32(0), int32(257))
																								v215 = F_sp_unsigned_bin_size(m, v169)
																								mBase = m.M
																								v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																								mBase = m.M
																								if v218 != 0 {
																									v250 = v218
																								} else {
																									v220 = l2 + int32(1)
																									v221 = int32(0)
																									v222 = base.B2i32(v185 == v221)
																									if v222 == v221 {
																										base.MemoryCopy(m, v220, v176, v185)
																									} else {
																									}
																									base.MemoryFill(m, v176, int32(0), int32(257))
																									v229 = F_sp_unsigned_bin_size(m, v207)
																									mBase = m.M
																									v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																									mBase = m.M
																									if v232 != 0 {
																										v250 = v232
																									} else {
																										if v222 == int32(0) {
																											base.MemoryCopy(m, v185+v220, v176, v185)
																										} else {
																										}
																										v241 = v201
																										v243 = int32(0)
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																										v250 = v243
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	} else {
																		if l3 == int32(0) {
																			if l2 == int32(0) {
																				v250 = v178
																			} else {
																				if v169 == int32(0) {
																					v250 = v178
																				} else {
																					if l3 == int32(0) {
																						v250 = v178
																					} else {
																						v201 = v185 << (uint(int32(1)) % 32)
																						v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																						if base.Ui32(v202) <= base.Ui32(v201) {
																							v241 = v201
																							v243 = int32(-132)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																							v250 = v243
																						} else {
																							v204 = F_sp_unsigned_bin_size(m, v169)
																							mBase = m.M
																							if base.Ui32(v185) < base.Ui32(v204) {
																								v250 = v178
																							} else {
																								v207 = v169 + int32(2060)
																								v208 = F_sp_unsigned_bin_size(m, v207)
																								mBase = m.M
																								if base.Ui32(v185) < base.Ui32(v208) {
																									v250 = v178
																								} else {
																									v210 = int32(4)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																									base.MemoryFill(m, v176, int32(0), int32(257))
																									v215 = F_sp_unsigned_bin_size(m, v169)
																									mBase = m.M
																									v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																									mBase = m.M
																									if v218 != 0 {
																										v250 = v218
																									} else {
																										v220 = l2 + int32(1)
																										v221 = int32(0)
																										v222 = base.B2i32(v185 == v221)
																										if v222 == v221 {
																											base.MemoryCopy(m, v220, v176, v185)
																										} else {
																										}
																										base.MemoryFill(m, v176, int32(0), int32(257))
																										v229 = F_sp_unsigned_bin_size(m, v207)
																										mBase = m.M
																										v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																										mBase = m.M
																										if v232 != 0 {
																											v250 = v232
																										} else {
																											if v222 == int32(0) {
																												base.MemoryCopy(m, v185+v220, v176, v185)
																											} else {
																											}
																											v241 = v201
																											v243 = int32(0)
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																											v250 = v243
																										}
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v241 = v185 << (uint(int32(1)) % 32)
																			v243 = int32(-202)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																			v250 = v243
																		}
																	}
																}
															}
															m.G0 = v176 + int32(272)
															v256 = int32(0)
															v265 = base.B2i32(v250 == v256) | base.B2i32(l2 == v256)&base.B2i32(v250 == int32(-202))
															return v265
														} else {
															v159 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
															return v159
														}
													}
												}
											}
										}
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										if v109 == int32(0) {
											v164 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v164)
											v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
											v174 = m.G0
											v176 = v174 - int32(272)
											m.G0 = v176
											v178 = int32(-170)
											if base.Ui32(int32(4)) < base.Ui32(v168) {
												v250 = v178
											} else {
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168*int32(52)+int32(18537440))), 0, 4)))
												if l2 != 0 {
													if l2 == int32(0) {
														v250 = v178
													} else {
														if v169 == int32(0) {
															v250 = v178
														} else {
															if l3 == int32(0) {
																v250 = v178
															} else {
																v201 = v185 << (uint(int32(1)) % 32)
																v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																if base.Ui32(v202) <= base.Ui32(v201) {
																	v241 = v201
																	v243 = int32(-132)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																	v250 = v243
																} else {
																	v204 = F_sp_unsigned_bin_size(m, v169)
																	mBase = m.M
																	if base.Ui32(v185) < base.Ui32(v204) {
																		v250 = v178
																	} else {
																		v207 = v169 + int32(2060)
																		v208 = F_sp_unsigned_bin_size(m, v207)
																		mBase = m.M
																		if base.Ui32(v185) < base.Ui32(v208) {
																			v250 = v178
																		} else {
																			v210 = int32(4)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																			base.MemoryFill(m, v176, int32(0), int32(257))
																			v215 = F_sp_unsigned_bin_size(m, v169)
																			mBase = m.M
																			v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																			mBase = m.M
																			if v218 != 0 {
																				v250 = v218
																			} else {
																				v220 = l2 + int32(1)
																				v221 = int32(0)
																				v222 = base.B2i32(v185 == v221)
																				if v222 == v221 {
																					base.MemoryCopy(m, v220, v176, v185)
																				} else {
																				}
																				base.MemoryFill(m, v176, int32(0), int32(257))
																				v229 = F_sp_unsigned_bin_size(m, v207)
																				mBase = m.M
																				v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																				mBase = m.M
																				if v232 != 0 {
																					v250 = v232
																				} else {
																					if v222 == int32(0) {
																						base.MemoryCopy(m, v185+v220, v176, v185)
																					} else {
																					}
																					v241 = v201
																					v243 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																					v250 = v243
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													if v169 == int32(0) {
														if l2 == int32(0) {
															v250 = v178
														} else {
															if v169 == int32(0) {
																v250 = v178
															} else {
																if l3 == int32(0) {
																	v250 = v178
																} else {
																	v201 = v185 << (uint(int32(1)) % 32)
																	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																	if base.Ui32(v202) <= base.Ui32(v201) {
																		v241 = v201
																		v243 = int32(-132)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																		v250 = v243
																	} else {
																		v204 = F_sp_unsigned_bin_size(m, v169)
																		mBase = m.M
																		if base.Ui32(v185) < base.Ui32(v204) {
																			v250 = v178
																		} else {
																			v207 = v169 + int32(2060)
																			v208 = F_sp_unsigned_bin_size(m, v207)
																			mBase = m.M
																			if base.Ui32(v185) < base.Ui32(v208) {
																				v250 = v178
																			} else {
																				v210 = int32(4)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																				base.MemoryFill(m, v176, int32(0), int32(257))
																				v215 = F_sp_unsigned_bin_size(m, v169)
																				mBase = m.M
																				v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																				mBase = m.M
																				if v218 != 0 {
																					v250 = v218
																				} else {
																					v220 = l2 + int32(1)
																					v221 = int32(0)
																					v222 = base.B2i32(v185 == v221)
																					if v222 == v221 {
																						base.MemoryCopy(m, v220, v176, v185)
																					} else {
																					}
																					base.MemoryFill(m, v176, int32(0), int32(257))
																					v229 = F_sp_unsigned_bin_size(m, v207)
																					mBase = m.M
																					v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																					mBase = m.M
																					if v232 != 0 {
																						v250 = v232
																					} else {
																						if v222 == int32(0) {
																							base.MemoryCopy(m, v185+v220, v176, v185)
																						} else {
																						}
																						v241 = v201
																						v243 = int32(0)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																						v250 = v243
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													} else {
														if l3 == int32(0) {
															if l2 == int32(0) {
																v250 = v178
															} else {
																if v169 == int32(0) {
																	v250 = v178
																} else {
																	if l3 == int32(0) {
																		v250 = v178
																	} else {
																		v201 = v185 << (uint(int32(1)) % 32)
																		v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																		if base.Ui32(v202) <= base.Ui32(v201) {
																			v241 = v201
																			v243 = int32(-132)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																			v250 = v243
																		} else {
																			v204 = F_sp_unsigned_bin_size(m, v169)
																			mBase = m.M
																			if base.Ui32(v185) < base.Ui32(v204) {
																				v250 = v178
																			} else {
																				v207 = v169 + int32(2060)
																				v208 = F_sp_unsigned_bin_size(m, v207)
																				mBase = m.M
																				if base.Ui32(v185) < base.Ui32(v208) {
																					v250 = v178
																				} else {
																					v210 = int32(4)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																					base.MemoryFill(m, v176, int32(0), int32(257))
																					v215 = F_sp_unsigned_bin_size(m, v169)
																					mBase = m.M
																					v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																					mBase = m.M
																					if v218 != 0 {
																						v250 = v218
																					} else {
																						v220 = l2 + int32(1)
																						v221 = int32(0)
																						v222 = base.B2i32(v185 == v221)
																						if v222 == v221 {
																							base.MemoryCopy(m, v220, v176, v185)
																						} else {
																						}
																						base.MemoryFill(m, v176, int32(0), int32(257))
																						v229 = F_sp_unsigned_bin_size(m, v207)
																						mBase = m.M
																						v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																						mBase = m.M
																						if v232 != 0 {
																							v250 = v232
																						} else {
																							if v222 == int32(0) {
																								base.MemoryCopy(m, v185+v220, v176, v185)
																							} else {
																							}
																							v241 = v201
																							v243 = int32(0)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																							v250 = v243
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v241 = v185 << (uint(int32(1)) % 32)
															v243 = int32(-202)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
															v250 = v243
														}
													}
												}
											}
											m.G0 = v176 + int32(272)
											v256 = int32(0)
											v265 = base.B2i32(v250 == v256) | base.B2i32(l2 == v256)&base.B2i32(v250 == int32(-202))
											return v265
										} else {
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
											if v112 == int32(0) {
												v159 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
												return v159
											} else {
												v116 = v16 + int32(4120)
												v117 = int32(0)
												v126 = base.B2i32(v112 == v117) | base.B2i32(v116 == v117)
												if v126 != 0 {
													v127 = int32(-98)
												} else {
													v127 = v117
												}
												v129 = base.B2i32(v112 == v116)
												if v112 == v116 {
													v130 = v127
												} else {
													v130 = int32(-98)
												}
												if v112 == v116 {
													v154 = v130
												} else {
													if v126 != 0 {
														v154 = v130
													} else {
														v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
														v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 2, 2))))
														if base.Ui32(v133) < base.Ui32(v132) {
															v154 = int32(-98)
														} else {
															if v132 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = int32(0)
															} else {
																v140 = v132 << (uint(int32(2)) % 32)
																if v140 == int32(0) {
																} else {
																	base.MemoryCopy(m, v16+int32(4128), v112+int32(8), v140)
																}
															}
															v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 2))) = uint16(v149)
															v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 1))) = uint8(v151)
															v154 = int32(0)
														}
													}
												}
												if v154 == int32(0) {
													v164 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v164)
													v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
													v174 = m.G0
													v176 = v174 - int32(272)
													m.G0 = v176
													v178 = int32(-170)
													if base.Ui32(int32(4)) < base.Ui32(v168) {
														v250 = v178
													} else {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168*int32(52)+int32(18537440))), 0, 4)))
														if l2 != 0 {
															if l2 == int32(0) {
																v250 = v178
															} else {
																if v169 == int32(0) {
																	v250 = v178
																} else {
																	if l3 == int32(0) {
																		v250 = v178
																	} else {
																		v201 = v185 << (uint(int32(1)) % 32)
																		v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																		if base.Ui32(v202) <= base.Ui32(v201) {
																			v241 = v201
																			v243 = int32(-132)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																			v250 = v243
																		} else {
																			v204 = F_sp_unsigned_bin_size(m, v169)
																			mBase = m.M
																			if base.Ui32(v185) < base.Ui32(v204) {
																				v250 = v178
																			} else {
																				v207 = v169 + int32(2060)
																				v208 = F_sp_unsigned_bin_size(m, v207)
																				mBase = m.M
																				if base.Ui32(v185) < base.Ui32(v208) {
																					v250 = v178
																				} else {
																					v210 = int32(4)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																					base.MemoryFill(m, v176, int32(0), int32(257))
																					v215 = F_sp_unsigned_bin_size(m, v169)
																					mBase = m.M
																					v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																					mBase = m.M
																					if v218 != 0 {
																						v250 = v218
																					} else {
																						v220 = l2 + int32(1)
																						v221 = int32(0)
																						v222 = base.B2i32(v185 == v221)
																						if v222 == v221 {
																							base.MemoryCopy(m, v220, v176, v185)
																						} else {
																						}
																						base.MemoryFill(m, v176, int32(0), int32(257))
																						v229 = F_sp_unsigned_bin_size(m, v207)
																						mBase = m.M
																						v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																						mBase = m.M
																						if v232 != 0 {
																							v250 = v232
																						} else {
																							if v222 == int32(0) {
																								base.MemoryCopy(m, v185+v220, v176, v185)
																							} else {
																							}
																							v241 = v201
																							v243 = int32(0)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																							v250 = v243
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														} else {
															if v169 == int32(0) {
																if l2 == int32(0) {
																	v250 = v178
																} else {
																	if v169 == int32(0) {
																		v250 = v178
																	} else {
																		if l3 == int32(0) {
																			v250 = v178
																		} else {
																			v201 = v185 << (uint(int32(1)) % 32)
																			v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																			if base.Ui32(v202) <= base.Ui32(v201) {
																				v241 = v201
																				v243 = int32(-132)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																				v250 = v243
																			} else {
																				v204 = F_sp_unsigned_bin_size(m, v169)
																				mBase = m.M
																				if base.Ui32(v185) < base.Ui32(v204) {
																					v250 = v178
																				} else {
																					v207 = v169 + int32(2060)
																					v208 = F_sp_unsigned_bin_size(m, v207)
																					mBase = m.M
																					if base.Ui32(v185) < base.Ui32(v208) {
																						v250 = v178
																					} else {
																						v210 = int32(4)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																						base.MemoryFill(m, v176, int32(0), int32(257))
																						v215 = F_sp_unsigned_bin_size(m, v169)
																						mBase = m.M
																						v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																						mBase = m.M
																						if v218 != 0 {
																							v250 = v218
																						} else {
																							v220 = l2 + int32(1)
																							v221 = int32(0)
																							v222 = base.B2i32(v185 == v221)
																							if v222 == v221 {
																								base.MemoryCopy(m, v220, v176, v185)
																							} else {
																							}
																							base.MemoryFill(m, v176, int32(0), int32(257))
																							v229 = F_sp_unsigned_bin_size(m, v207)
																							mBase = m.M
																							v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																							mBase = m.M
																							if v232 != 0 {
																								v250 = v232
																							} else {
																								if v222 == int32(0) {
																									base.MemoryCopy(m, v185+v220, v176, v185)
																								} else {
																								}
																								v241 = v201
																								v243 = int32(0)
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																								v250 = v243
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																if l3 == int32(0) {
																	if l2 == int32(0) {
																		v250 = v178
																	} else {
																		if v169 == int32(0) {
																			v250 = v178
																		} else {
																			if l3 == int32(0) {
																				v250 = v178
																			} else {
																				v201 = v185 << (uint(int32(1)) % 32)
																				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																				if base.Ui32(v202) <= base.Ui32(v201) {
																					v241 = v201
																					v243 = int32(-132)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																					v250 = v243
																				} else {
																					v204 = F_sp_unsigned_bin_size(m, v169)
																					mBase = m.M
																					if base.Ui32(v185) < base.Ui32(v204) {
																						v250 = v178
																					} else {
																						v207 = v169 + int32(2060)
																						v208 = F_sp_unsigned_bin_size(m, v207)
																						mBase = m.M
																						if base.Ui32(v185) < base.Ui32(v208) {
																							v250 = v178
																						} else {
																							v210 = int32(4)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																							base.MemoryFill(m, v176, int32(0), int32(257))
																							v215 = F_sp_unsigned_bin_size(m, v169)
																							mBase = m.M
																							v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																							mBase = m.M
																							if v218 != 0 {
																								v250 = v218
																							} else {
																								v220 = l2 + int32(1)
																								v221 = int32(0)
																								v222 = base.B2i32(v185 == v221)
																								if v222 == v221 {
																									base.MemoryCopy(m, v220, v176, v185)
																								} else {
																								}
																								base.MemoryFill(m, v176, int32(0), int32(257))
																								v229 = F_sp_unsigned_bin_size(m, v207)
																								mBase = m.M
																								v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																								mBase = m.M
																								if v232 != 0 {
																									v250 = v232
																								} else {
																									if v222 == int32(0) {
																										base.MemoryCopy(m, v185+v220, v176, v185)
																									} else {
																									}
																									v241 = v201
																									v243 = int32(0)
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																									v250 = v243
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v241 = v185 << (uint(int32(1)) % 32)
																	v243 = int32(-202)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																	v250 = v243
																}
															}
														}
													}
													m.G0 = v176 + int32(272)
													v256 = int32(0)
													v265 = base.B2i32(v250 == v256) | base.B2i32(l2 == v256)&base.B2i32(v250 == int32(-202))
													return v265
												} else {
													v159 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
													return v159
												}
											}
										}
									}
								}
							}
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							if v63 != 0 {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
								if v64 == int32(0) {
									v159 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
									return v159
								} else {
									v68 = v16 + int32(2060)
									v69 = int32(0)
									v78 = base.B2i32(v64 == v69) | base.B2i32(v68 == v69)
									if v78 != 0 {
										v79 = int32(-98)
									} else {
										v79 = v69
									}
									v81 = base.B2i32(v64 == v68)
									if v64 == v68 {
										v82 = v79
									} else {
										v82 = int32(-98)
									}
									if v64 == v68 {
										v106 = v82
									} else {
										if v78 != 0 {
											v106 = v82
										} else {
											v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
											v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 2, 2))))
											if base.Ui32(v85) < base.Ui32(v84) {
												v106 = int32(-98)
											} else {
												if v84 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = int32(0)
												} else {
													v92 = v84 << (uint(int32(2)) % 32)
													if v92 == int32(0) {
													} else {
														base.MemoryCopy(m, v16+int32(2068), v64+int32(8), v92)
													}
												}
												v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))) = uint16(v101)
												v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 1))) = uint8(v103)
												v106 = int32(0)
											}
										}
									}
									if v106 != 0 {
										v159 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
										return v159
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										if v109 == int32(0) {
											v164 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v164)
											v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
											v174 = m.G0
											v176 = v174 - int32(272)
											m.G0 = v176
											v178 = int32(-170)
											if base.Ui32(int32(4)) < base.Ui32(v168) {
												v250 = v178
											} else {
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168*int32(52)+int32(18537440))), 0, 4)))
												if l2 != 0 {
													if l2 == int32(0) {
														v250 = v178
													} else {
														if v169 == int32(0) {
															v250 = v178
														} else {
															if l3 == int32(0) {
																v250 = v178
															} else {
																v201 = v185 << (uint(int32(1)) % 32)
																v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																if base.Ui32(v202) <= base.Ui32(v201) {
																	v241 = v201
																	v243 = int32(-132)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																	v250 = v243
																} else {
																	v204 = F_sp_unsigned_bin_size(m, v169)
																	mBase = m.M
																	if base.Ui32(v185) < base.Ui32(v204) {
																		v250 = v178
																	} else {
																		v207 = v169 + int32(2060)
																		v208 = F_sp_unsigned_bin_size(m, v207)
																		mBase = m.M
																		if base.Ui32(v185) < base.Ui32(v208) {
																			v250 = v178
																		} else {
																			v210 = int32(4)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																			base.MemoryFill(m, v176, int32(0), int32(257))
																			v215 = F_sp_unsigned_bin_size(m, v169)
																			mBase = m.M
																			v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																			mBase = m.M
																			if v218 != 0 {
																				v250 = v218
																			} else {
																				v220 = l2 + int32(1)
																				v221 = int32(0)
																				v222 = base.B2i32(v185 == v221)
																				if v222 == v221 {
																					base.MemoryCopy(m, v220, v176, v185)
																				} else {
																				}
																				base.MemoryFill(m, v176, int32(0), int32(257))
																				v229 = F_sp_unsigned_bin_size(m, v207)
																				mBase = m.M
																				v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																				mBase = m.M
																				if v232 != 0 {
																					v250 = v232
																				} else {
																					if v222 == int32(0) {
																						base.MemoryCopy(m, v185+v220, v176, v185)
																					} else {
																					}
																					v241 = v201
																					v243 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																					v250 = v243
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													if v169 == int32(0) {
														if l2 == int32(0) {
															v250 = v178
														} else {
															if v169 == int32(0) {
																v250 = v178
															} else {
																if l3 == int32(0) {
																	v250 = v178
																} else {
																	v201 = v185 << (uint(int32(1)) % 32)
																	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																	if base.Ui32(v202) <= base.Ui32(v201) {
																		v241 = v201
																		v243 = int32(-132)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																		v250 = v243
																	} else {
																		v204 = F_sp_unsigned_bin_size(m, v169)
																		mBase = m.M
																		if base.Ui32(v185) < base.Ui32(v204) {
																			v250 = v178
																		} else {
																			v207 = v169 + int32(2060)
																			v208 = F_sp_unsigned_bin_size(m, v207)
																			mBase = m.M
																			if base.Ui32(v185) < base.Ui32(v208) {
																				v250 = v178
																			} else {
																				v210 = int32(4)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																				base.MemoryFill(m, v176, int32(0), int32(257))
																				v215 = F_sp_unsigned_bin_size(m, v169)
																				mBase = m.M
																				v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																				mBase = m.M
																				if v218 != 0 {
																					v250 = v218
																				} else {
																					v220 = l2 + int32(1)
																					v221 = int32(0)
																					v222 = base.B2i32(v185 == v221)
																					if v222 == v221 {
																						base.MemoryCopy(m, v220, v176, v185)
																					} else {
																					}
																					base.MemoryFill(m, v176, int32(0), int32(257))
																					v229 = F_sp_unsigned_bin_size(m, v207)
																					mBase = m.M
																					v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																					mBase = m.M
																					if v232 != 0 {
																						v250 = v232
																					} else {
																						if v222 == int32(0) {
																							base.MemoryCopy(m, v185+v220, v176, v185)
																						} else {
																						}
																						v241 = v201
																						v243 = int32(0)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																						v250 = v243
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													} else {
														if l3 == int32(0) {
															if l2 == int32(0) {
																v250 = v178
															} else {
																if v169 == int32(0) {
																	v250 = v178
																} else {
																	if l3 == int32(0) {
																		v250 = v178
																	} else {
																		v201 = v185 << (uint(int32(1)) % 32)
																		v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																		if base.Ui32(v202) <= base.Ui32(v201) {
																			v241 = v201
																			v243 = int32(-132)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																			v250 = v243
																		} else {
																			v204 = F_sp_unsigned_bin_size(m, v169)
																			mBase = m.M
																			if base.Ui32(v185) < base.Ui32(v204) {
																				v250 = v178
																			} else {
																				v207 = v169 + int32(2060)
																				v208 = F_sp_unsigned_bin_size(m, v207)
																				mBase = m.M
																				if base.Ui32(v185) < base.Ui32(v208) {
																					v250 = v178
																				} else {
																					v210 = int32(4)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																					base.MemoryFill(m, v176, int32(0), int32(257))
																					v215 = F_sp_unsigned_bin_size(m, v169)
																					mBase = m.M
																					v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																					mBase = m.M
																					if v218 != 0 {
																						v250 = v218
																					} else {
																						v220 = l2 + int32(1)
																						v221 = int32(0)
																						v222 = base.B2i32(v185 == v221)
																						if v222 == v221 {
																							base.MemoryCopy(m, v220, v176, v185)
																						} else {
																						}
																						base.MemoryFill(m, v176, int32(0), int32(257))
																						v229 = F_sp_unsigned_bin_size(m, v207)
																						mBase = m.M
																						v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																						mBase = m.M
																						if v232 != 0 {
																							v250 = v232
																						} else {
																							if v222 == int32(0) {
																								base.MemoryCopy(m, v185+v220, v176, v185)
																							} else {
																							}
																							v241 = v201
																							v243 = int32(0)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																							v250 = v243
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v241 = v185 << (uint(int32(1)) % 32)
															v243 = int32(-202)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
															v250 = v243
														}
													}
												}
											}
											m.G0 = v176 + int32(272)
											v256 = int32(0)
											v265 = base.B2i32(v250 == v256) | base.B2i32(l2 == v256)&base.B2i32(v250 == int32(-202))
											return v265
										} else {
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
											if v112 == int32(0) {
												v159 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
												return v159
											} else {
												v116 = v16 + int32(4120)
												v117 = int32(0)
												v126 = base.B2i32(v112 == v117) | base.B2i32(v116 == v117)
												if v126 != 0 {
													v127 = int32(-98)
												} else {
													v127 = v117
												}
												v129 = base.B2i32(v112 == v116)
												if v112 == v116 {
													v130 = v127
												} else {
													v130 = int32(-98)
												}
												if v112 == v116 {
													v154 = v130
												} else {
													if v126 != 0 {
														v154 = v130
													} else {
														v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
														v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 2, 2))))
														if base.Ui32(v133) < base.Ui32(v132) {
															v154 = int32(-98)
														} else {
															if v132 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = int32(0)
															} else {
																v140 = v132 << (uint(int32(2)) % 32)
																if v140 == int32(0) {
																} else {
																	base.MemoryCopy(m, v16+int32(4128), v112+int32(8), v140)
																}
															}
															v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 2))) = uint16(v149)
															v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 1))) = uint8(v151)
															v154 = int32(0)
														}
													}
												}
												if v154 == int32(0) {
													v164 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v164)
													v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
													v174 = m.G0
													v176 = v174 - int32(272)
													m.G0 = v176
													v178 = int32(-170)
													if base.Ui32(int32(4)) < base.Ui32(v168) {
														v250 = v178
													} else {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168*int32(52)+int32(18537440))), 0, 4)))
														if l2 != 0 {
															if l2 == int32(0) {
																v250 = v178
															} else {
																if v169 == int32(0) {
																	v250 = v178
																} else {
																	if l3 == int32(0) {
																		v250 = v178
																	} else {
																		v201 = v185 << (uint(int32(1)) % 32)
																		v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																		if base.Ui32(v202) <= base.Ui32(v201) {
																			v241 = v201
																			v243 = int32(-132)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																			v250 = v243
																		} else {
																			v204 = F_sp_unsigned_bin_size(m, v169)
																			mBase = m.M
																			if base.Ui32(v185) < base.Ui32(v204) {
																				v250 = v178
																			} else {
																				v207 = v169 + int32(2060)
																				v208 = F_sp_unsigned_bin_size(m, v207)
																				mBase = m.M
																				if base.Ui32(v185) < base.Ui32(v208) {
																					v250 = v178
																				} else {
																					v210 = int32(4)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																					base.MemoryFill(m, v176, int32(0), int32(257))
																					v215 = F_sp_unsigned_bin_size(m, v169)
																					mBase = m.M
																					v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																					mBase = m.M
																					if v218 != 0 {
																						v250 = v218
																					} else {
																						v220 = l2 + int32(1)
																						v221 = int32(0)
																						v222 = base.B2i32(v185 == v221)
																						if v222 == v221 {
																							base.MemoryCopy(m, v220, v176, v185)
																						} else {
																						}
																						base.MemoryFill(m, v176, int32(0), int32(257))
																						v229 = F_sp_unsigned_bin_size(m, v207)
																						mBase = m.M
																						v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																						mBase = m.M
																						if v232 != 0 {
																							v250 = v232
																						} else {
																							if v222 == int32(0) {
																								base.MemoryCopy(m, v185+v220, v176, v185)
																							} else {
																							}
																							v241 = v201
																							v243 = int32(0)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																							v250 = v243
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														} else {
															if v169 == int32(0) {
																if l2 == int32(0) {
																	v250 = v178
																} else {
																	if v169 == int32(0) {
																		v250 = v178
																	} else {
																		if l3 == int32(0) {
																			v250 = v178
																		} else {
																			v201 = v185 << (uint(int32(1)) % 32)
																			v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																			if base.Ui32(v202) <= base.Ui32(v201) {
																				v241 = v201
																				v243 = int32(-132)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																				v250 = v243
																			} else {
																				v204 = F_sp_unsigned_bin_size(m, v169)
																				mBase = m.M
																				if base.Ui32(v185) < base.Ui32(v204) {
																					v250 = v178
																				} else {
																					v207 = v169 + int32(2060)
																					v208 = F_sp_unsigned_bin_size(m, v207)
																					mBase = m.M
																					if base.Ui32(v185) < base.Ui32(v208) {
																						v250 = v178
																					} else {
																						v210 = int32(4)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																						base.MemoryFill(m, v176, int32(0), int32(257))
																						v215 = F_sp_unsigned_bin_size(m, v169)
																						mBase = m.M
																						v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																						mBase = m.M
																						if v218 != 0 {
																							v250 = v218
																						} else {
																							v220 = l2 + int32(1)
																							v221 = int32(0)
																							v222 = base.B2i32(v185 == v221)
																							if v222 == v221 {
																								base.MemoryCopy(m, v220, v176, v185)
																							} else {
																							}
																							base.MemoryFill(m, v176, int32(0), int32(257))
																							v229 = F_sp_unsigned_bin_size(m, v207)
																							mBase = m.M
																							v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																							mBase = m.M
																							if v232 != 0 {
																								v250 = v232
																							} else {
																								if v222 == int32(0) {
																									base.MemoryCopy(m, v185+v220, v176, v185)
																								} else {
																								}
																								v241 = v201
																								v243 = int32(0)
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																								v250 = v243
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																if l3 == int32(0) {
																	if l2 == int32(0) {
																		v250 = v178
																	} else {
																		if v169 == int32(0) {
																			v250 = v178
																		} else {
																			if l3 == int32(0) {
																				v250 = v178
																			} else {
																				v201 = v185 << (uint(int32(1)) % 32)
																				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																				if base.Ui32(v202) <= base.Ui32(v201) {
																					v241 = v201
																					v243 = int32(-132)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																					v250 = v243
																				} else {
																					v204 = F_sp_unsigned_bin_size(m, v169)
																					mBase = m.M
																					if base.Ui32(v185) < base.Ui32(v204) {
																						v250 = v178
																					} else {
																						v207 = v169 + int32(2060)
																						v208 = F_sp_unsigned_bin_size(m, v207)
																						mBase = m.M
																						if base.Ui32(v185) < base.Ui32(v208) {
																							v250 = v178
																						} else {
																							v210 = int32(4)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																							base.MemoryFill(m, v176, int32(0), int32(257))
																							v215 = F_sp_unsigned_bin_size(m, v169)
																							mBase = m.M
																							v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																							mBase = m.M
																							if v218 != 0 {
																								v250 = v218
																							} else {
																								v220 = l2 + int32(1)
																								v221 = int32(0)
																								v222 = base.B2i32(v185 == v221)
																								if v222 == v221 {
																									base.MemoryCopy(m, v220, v176, v185)
																								} else {
																								}
																								base.MemoryFill(m, v176, int32(0), int32(257))
																								v229 = F_sp_unsigned_bin_size(m, v207)
																								mBase = m.M
																								v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																								mBase = m.M
																								if v232 != 0 {
																									v250 = v232
																								} else {
																									if v222 == int32(0) {
																										base.MemoryCopy(m, v185+v220, v176, v185)
																									} else {
																									}
																									v241 = v201
																									v243 = int32(0)
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																									v250 = v243
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v241 = v185 << (uint(int32(1)) % 32)
																	v243 = int32(-202)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																	v250 = v243
																}
															}
														}
													}
													m.G0 = v176 + int32(272)
													v256 = int32(0)
													v265 = base.B2i32(v250 == v256) | base.B2i32(l2 == v256)&base.B2i32(v250 == int32(-202))
													return v265
												} else {
													v159 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
													return v159
												}
											}
										}
									}
								}
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								if v109 == int32(0) {
									v164 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v164)
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
									v174 = m.G0
									v176 = v174 - int32(272)
									m.G0 = v176
									v178 = int32(-170)
									if base.Ui32(int32(4)) < base.Ui32(v168) {
										v250 = v178
									} else {
										v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168*int32(52)+int32(18537440))), 0, 4)))
										if l2 != 0 {
											if l2 == int32(0) {
												v250 = v178
											} else {
												if v169 == int32(0) {
													v250 = v178
												} else {
													if l3 == int32(0) {
														v250 = v178
													} else {
														v201 = v185 << (uint(int32(1)) % 32)
														v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														if base.Ui32(v202) <= base.Ui32(v201) {
															v241 = v201
															v243 = int32(-132)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
															v250 = v243
														} else {
															v204 = F_sp_unsigned_bin_size(m, v169)
															mBase = m.M
															if base.Ui32(v185) < base.Ui32(v204) {
																v250 = v178
															} else {
																v207 = v169 + int32(2060)
																v208 = F_sp_unsigned_bin_size(m, v207)
																mBase = m.M
																if base.Ui32(v185) < base.Ui32(v208) {
																	v250 = v178
																} else {
																	v210 = int32(4)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																	base.MemoryFill(m, v176, int32(0), int32(257))
																	v215 = F_sp_unsigned_bin_size(m, v169)
																	mBase = m.M
																	v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																	mBase = m.M
																	if v218 != 0 {
																		v250 = v218
																	} else {
																		v220 = l2 + int32(1)
																		v221 = int32(0)
																		v222 = base.B2i32(v185 == v221)
																		if v222 == v221 {
																			base.MemoryCopy(m, v220, v176, v185)
																		} else {
																		}
																		base.MemoryFill(m, v176, int32(0), int32(257))
																		v229 = F_sp_unsigned_bin_size(m, v207)
																		mBase = m.M
																		v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																		mBase = m.M
																		if v232 != 0 {
																			v250 = v232
																		} else {
																			if v222 == int32(0) {
																				base.MemoryCopy(m, v185+v220, v176, v185)
																			} else {
																			}
																			v241 = v201
																			v243 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																			v250 = v243
																		}
																	}
																}
															}
														}
													}
												}
											}
										} else {
											if v169 == int32(0) {
												if l2 == int32(0) {
													v250 = v178
												} else {
													if v169 == int32(0) {
														v250 = v178
													} else {
														if l3 == int32(0) {
															v250 = v178
														} else {
															v201 = v185 << (uint(int32(1)) % 32)
															v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															if base.Ui32(v202) <= base.Ui32(v201) {
																v241 = v201
																v243 = int32(-132)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																v250 = v243
															} else {
																v204 = F_sp_unsigned_bin_size(m, v169)
																mBase = m.M
																if base.Ui32(v185) < base.Ui32(v204) {
																	v250 = v178
																} else {
																	v207 = v169 + int32(2060)
																	v208 = F_sp_unsigned_bin_size(m, v207)
																	mBase = m.M
																	if base.Ui32(v185) < base.Ui32(v208) {
																		v250 = v178
																	} else {
																		v210 = int32(4)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																		base.MemoryFill(m, v176, int32(0), int32(257))
																		v215 = F_sp_unsigned_bin_size(m, v169)
																		mBase = m.M
																		v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																		mBase = m.M
																		if v218 != 0 {
																			v250 = v218
																		} else {
																			v220 = l2 + int32(1)
																			v221 = int32(0)
																			v222 = base.B2i32(v185 == v221)
																			if v222 == v221 {
																				base.MemoryCopy(m, v220, v176, v185)
																			} else {
																			}
																			base.MemoryFill(m, v176, int32(0), int32(257))
																			v229 = F_sp_unsigned_bin_size(m, v207)
																			mBase = m.M
																			v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																			mBase = m.M
																			if v232 != 0 {
																				v250 = v232
																			} else {
																				if v222 == int32(0) {
																					base.MemoryCopy(m, v185+v220, v176, v185)
																				} else {
																				}
																				v241 = v201
																				v243 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																				v250 = v243
																			}
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												if l3 == int32(0) {
													if l2 == int32(0) {
														v250 = v178
													} else {
														if v169 == int32(0) {
															v250 = v178
														} else {
															if l3 == int32(0) {
																v250 = v178
															} else {
																v201 = v185 << (uint(int32(1)) % 32)
																v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																if base.Ui32(v202) <= base.Ui32(v201) {
																	v241 = v201
																	v243 = int32(-132)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																	v250 = v243
																} else {
																	v204 = F_sp_unsigned_bin_size(m, v169)
																	mBase = m.M
																	if base.Ui32(v185) < base.Ui32(v204) {
																		v250 = v178
																	} else {
																		v207 = v169 + int32(2060)
																		v208 = F_sp_unsigned_bin_size(m, v207)
																		mBase = m.M
																		if base.Ui32(v185) < base.Ui32(v208) {
																			v250 = v178
																		} else {
																			v210 = int32(4)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																			base.MemoryFill(m, v176, int32(0), int32(257))
																			v215 = F_sp_unsigned_bin_size(m, v169)
																			mBase = m.M
																			v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																			mBase = m.M
																			if v218 != 0 {
																				v250 = v218
																			} else {
																				v220 = l2 + int32(1)
																				v221 = int32(0)
																				v222 = base.B2i32(v185 == v221)
																				if v222 == v221 {
																					base.MemoryCopy(m, v220, v176, v185)
																				} else {
																				}
																				base.MemoryFill(m, v176, int32(0), int32(257))
																				v229 = F_sp_unsigned_bin_size(m, v207)
																				mBase = m.M
																				v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																				mBase = m.M
																				if v232 != 0 {
																					v250 = v232
																				} else {
																					if v222 == int32(0) {
																						base.MemoryCopy(m, v185+v220, v176, v185)
																					} else {
																					}
																					v241 = v201
																					v243 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																					v250 = v243
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v241 = v185 << (uint(int32(1)) % 32)
													v243 = int32(-202)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
													v250 = v243
												}
											}
										}
									}
									m.G0 = v176 + int32(272)
									v256 = int32(0)
									v265 = base.B2i32(v250 == v256) | base.B2i32(l2 == v256)&base.B2i32(v250 == int32(-202))
									return v265
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
									if v112 == int32(0) {
										v159 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
										return v159
									} else {
										v116 = v16 + int32(4120)
										v117 = int32(0)
										v126 = base.B2i32(v112 == v117) | base.B2i32(v116 == v117)
										if v126 != 0 {
											v127 = int32(-98)
										} else {
											v127 = v117
										}
										v129 = base.B2i32(v112 == v116)
										if v112 == v116 {
											v130 = v127
										} else {
											v130 = int32(-98)
										}
										if v112 == v116 {
											v154 = v130
										} else {
											if v126 != 0 {
												v154 = v130
											} else {
												v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
												v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 2, 2))))
												if base.Ui32(v133) < base.Ui32(v132) {
													v154 = int32(-98)
												} else {
													if v132 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = int32(0)
													} else {
														v140 = v132 << (uint(int32(2)) % 32)
														if v140 == int32(0) {
														} else {
															base.MemoryCopy(m, v16+int32(4128), v112+int32(8), v140)
														}
													}
													v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 2))) = uint16(v149)
													v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 1))) = uint8(v151)
													v154 = int32(0)
												}
											}
										}
										if v154 == int32(0) {
											v164 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v164)
											v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
											v174 = m.G0
											v176 = v174 - int32(272)
											m.G0 = v176
											v178 = int32(-170)
											if base.Ui32(int32(4)) < base.Ui32(v168) {
												v250 = v178
											} else {
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168*int32(52)+int32(18537440))), 0, 4)))
												if l2 != 0 {
													if l2 == int32(0) {
														v250 = v178
													} else {
														if v169 == int32(0) {
															v250 = v178
														} else {
															if l3 == int32(0) {
																v250 = v178
															} else {
																v201 = v185 << (uint(int32(1)) % 32)
																v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																if base.Ui32(v202) <= base.Ui32(v201) {
																	v241 = v201
																	v243 = int32(-132)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																	v250 = v243
																} else {
																	v204 = F_sp_unsigned_bin_size(m, v169)
																	mBase = m.M
																	if base.Ui32(v185) < base.Ui32(v204) {
																		v250 = v178
																	} else {
																		v207 = v169 + int32(2060)
																		v208 = F_sp_unsigned_bin_size(m, v207)
																		mBase = m.M
																		if base.Ui32(v185) < base.Ui32(v208) {
																			v250 = v178
																		} else {
																			v210 = int32(4)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																			base.MemoryFill(m, v176, int32(0), int32(257))
																			v215 = F_sp_unsigned_bin_size(m, v169)
																			mBase = m.M
																			v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																			mBase = m.M
																			if v218 != 0 {
																				v250 = v218
																			} else {
																				v220 = l2 + int32(1)
																				v221 = int32(0)
																				v222 = base.B2i32(v185 == v221)
																				if v222 == v221 {
																					base.MemoryCopy(m, v220, v176, v185)
																				} else {
																				}
																				base.MemoryFill(m, v176, int32(0), int32(257))
																				v229 = F_sp_unsigned_bin_size(m, v207)
																				mBase = m.M
																				v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																				mBase = m.M
																				if v232 != 0 {
																					v250 = v232
																				} else {
																					if v222 == int32(0) {
																						base.MemoryCopy(m, v185+v220, v176, v185)
																					} else {
																					}
																					v241 = v201
																					v243 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																					v250 = v243
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													if v169 == int32(0) {
														if l2 == int32(0) {
															v250 = v178
														} else {
															if v169 == int32(0) {
																v250 = v178
															} else {
																if l3 == int32(0) {
																	v250 = v178
																} else {
																	v201 = v185 << (uint(int32(1)) % 32)
																	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																	if base.Ui32(v202) <= base.Ui32(v201) {
																		v241 = v201
																		v243 = int32(-132)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																		v250 = v243
																	} else {
																		v204 = F_sp_unsigned_bin_size(m, v169)
																		mBase = m.M
																		if base.Ui32(v185) < base.Ui32(v204) {
																			v250 = v178
																		} else {
																			v207 = v169 + int32(2060)
																			v208 = F_sp_unsigned_bin_size(m, v207)
																			mBase = m.M
																			if base.Ui32(v185) < base.Ui32(v208) {
																				v250 = v178
																			} else {
																				v210 = int32(4)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																				base.MemoryFill(m, v176, int32(0), int32(257))
																				v215 = F_sp_unsigned_bin_size(m, v169)
																				mBase = m.M
																				v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																				mBase = m.M
																				if v218 != 0 {
																					v250 = v218
																				} else {
																					v220 = l2 + int32(1)
																					v221 = int32(0)
																					v222 = base.B2i32(v185 == v221)
																					if v222 == v221 {
																						base.MemoryCopy(m, v220, v176, v185)
																					} else {
																					}
																					base.MemoryFill(m, v176, int32(0), int32(257))
																					v229 = F_sp_unsigned_bin_size(m, v207)
																					mBase = m.M
																					v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																					mBase = m.M
																					if v232 != 0 {
																						v250 = v232
																					} else {
																						if v222 == int32(0) {
																							base.MemoryCopy(m, v185+v220, v176, v185)
																						} else {
																						}
																						v241 = v201
																						v243 = int32(0)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																						v250 = v243
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													} else {
														if l3 == int32(0) {
															if l2 == int32(0) {
																v250 = v178
															} else {
																if v169 == int32(0) {
																	v250 = v178
																} else {
																	if l3 == int32(0) {
																		v250 = v178
																	} else {
																		v201 = v185 << (uint(int32(1)) % 32)
																		v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																		if base.Ui32(v202) <= base.Ui32(v201) {
																			v241 = v201
																			v243 = int32(-132)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																			v250 = v243
																		} else {
																			v204 = F_sp_unsigned_bin_size(m, v169)
																			mBase = m.M
																			if base.Ui32(v185) < base.Ui32(v204) {
																				v250 = v178
																			} else {
																				v207 = v169 + int32(2060)
																				v208 = F_sp_unsigned_bin_size(m, v207)
																				mBase = m.M
																				if base.Ui32(v185) < base.Ui32(v208) {
																					v250 = v178
																				} else {
																					v210 = int32(4)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
																					base.MemoryFill(m, v176, int32(0), int32(257))
																					v215 = F_sp_unsigned_bin_size(m, v169)
																					mBase = m.M
																					v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
																					mBase = m.M
																					if v218 != 0 {
																						v250 = v218
																					} else {
																						v220 = l2 + int32(1)
																						v221 = int32(0)
																						v222 = base.B2i32(v185 == v221)
																						if v222 == v221 {
																							base.MemoryCopy(m, v220, v176, v185)
																						} else {
																						}
																						base.MemoryFill(m, v176, int32(0), int32(257))
																						v229 = F_sp_unsigned_bin_size(m, v207)
																						mBase = m.M
																						v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																						mBase = m.M
																						if v232 != 0 {
																							v250 = v232
																						} else {
																							if v222 == int32(0) {
																								base.MemoryCopy(m, v185+v220, v176, v185)
																							} else {
																							}
																							v241 = v201
																							v243 = int32(0)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																							v250 = v243
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v241 = v185 << (uint(int32(1)) % 32)
															v243 = int32(-202)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
															v250 = v243
														}
													}
												}
											}
											m.G0 = v176 + int32(272)
											v256 = int32(0)
											v265 = base.B2i32(v250 == v256) | base.B2i32(l2 == v256)&base.B2i32(v250 == int32(-202))
											return v265
										} else {
											v159 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v159)
											return v159
										}
									}
								}
							}
						}
					}
				} else {
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v174 = m.G0
					v176 = v174 - int32(272)
					m.G0 = v176
					v178 = int32(-170)
					if base.Ui32(int32(4)) < base.Ui32(v168) {
						v250 = v178
					} else {
						v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168*int32(52)+int32(18537440))), 0, 4)))
						if l2 != 0 {
							if l2 == int32(0) {
								v250 = v178
							} else {
								if v169 == int32(0) {
									v250 = v178
								} else {
									if l3 == int32(0) {
										v250 = v178
									} else {
										v201 = v185 << (uint(int32(1)) % 32)
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										if base.Ui32(v202) <= base.Ui32(v201) {
											v241 = v201
											v243 = int32(-132)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
											v250 = v243
										} else {
											v204 = F_sp_unsigned_bin_size(m, v169)
											mBase = m.M
											if base.Ui32(v185) < base.Ui32(v204) {
												v250 = v178
											} else {
												v207 = v169 + int32(2060)
												v208 = F_sp_unsigned_bin_size(m, v207)
												mBase = m.M
												if base.Ui32(v185) < base.Ui32(v208) {
													v250 = v178
												} else {
													v210 = int32(4)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
													base.MemoryFill(m, v176, int32(0), int32(257))
													v215 = F_sp_unsigned_bin_size(m, v169)
													mBase = m.M
													v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
													mBase = m.M
													if v218 != 0 {
														v250 = v218
													} else {
														v220 = l2 + int32(1)
														v221 = int32(0)
														v222 = base.B2i32(v185 == v221)
														if v222 == v221 {
															base.MemoryCopy(m, v220, v176, v185)
														} else {
														}
														base.MemoryFill(m, v176, int32(0), int32(257))
														v229 = F_sp_unsigned_bin_size(m, v207)
														mBase = m.M
														v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
														mBase = m.M
														if v232 != 0 {
															v250 = v232
														} else {
															if v222 == int32(0) {
																base.MemoryCopy(m, v185+v220, v176, v185)
															} else {
															}
															v241 = v201
															v243 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
															v250 = v243
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							if v169 == int32(0) {
								if l2 == int32(0) {
									v250 = v178
								} else {
									if v169 == int32(0) {
										v250 = v178
									} else {
										if l3 == int32(0) {
											v250 = v178
										} else {
											v201 = v185 << (uint(int32(1)) % 32)
											v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											if base.Ui32(v202) <= base.Ui32(v201) {
												v241 = v201
												v243 = int32(-132)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
												v250 = v243
											} else {
												v204 = F_sp_unsigned_bin_size(m, v169)
												mBase = m.M
												if base.Ui32(v185) < base.Ui32(v204) {
													v250 = v178
												} else {
													v207 = v169 + int32(2060)
													v208 = F_sp_unsigned_bin_size(m, v207)
													mBase = m.M
													if base.Ui32(v185) < base.Ui32(v208) {
														v250 = v178
													} else {
														v210 = int32(4)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
														base.MemoryFill(m, v176, int32(0), int32(257))
														v215 = F_sp_unsigned_bin_size(m, v169)
														mBase = m.M
														v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
														mBase = m.M
														if v218 != 0 {
															v250 = v218
														} else {
															v220 = l2 + int32(1)
															v221 = int32(0)
															v222 = base.B2i32(v185 == v221)
															if v222 == v221 {
																base.MemoryCopy(m, v220, v176, v185)
															} else {
															}
															base.MemoryFill(m, v176, int32(0), int32(257))
															v229 = F_sp_unsigned_bin_size(m, v207)
															mBase = m.M
															v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
															mBase = m.M
															if v232 != 0 {
																v250 = v232
															} else {
																if v222 == int32(0) {
																	base.MemoryCopy(m, v185+v220, v176, v185)
																} else {
																}
																v241 = v201
																v243 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																v250 = v243
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								if l3 == int32(0) {
									if l2 == int32(0) {
										v250 = v178
									} else {
										if v169 == int32(0) {
											v250 = v178
										} else {
											if l3 == int32(0) {
												v250 = v178
											} else {
												v201 = v185 << (uint(int32(1)) % 32)
												v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												if base.Ui32(v202) <= base.Ui32(v201) {
													v241 = v201
													v243 = int32(-132)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
													v250 = v243
												} else {
													v204 = F_sp_unsigned_bin_size(m, v169)
													mBase = m.M
													if base.Ui32(v185) < base.Ui32(v204) {
														v250 = v178
													} else {
														v207 = v169 + int32(2060)
														v208 = F_sp_unsigned_bin_size(m, v207)
														mBase = m.M
														if base.Ui32(v185) < base.Ui32(v208) {
															v250 = v178
														} else {
															v210 = int32(4)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v210)
															base.MemoryFill(m, v176, int32(0), int32(257))
															v215 = F_sp_unsigned_bin_size(m, v169)
															mBase = m.M
															v218 = F_sp_to_unsigned_bin(m, v169, v176+(v185-v215))
															mBase = m.M
															if v218 != 0 {
																v250 = v218
															} else {
																v220 = l2 + int32(1)
																v221 = int32(0)
																v222 = base.B2i32(v185 == v221)
																if v222 == v221 {
																	base.MemoryCopy(m, v220, v176, v185)
																} else {
																}
																base.MemoryFill(m, v176, int32(0), int32(257))
																v229 = F_sp_unsigned_bin_size(m, v207)
																mBase = m.M
																v232 = F_sp_to_unsigned_bin(m, v207, v176+(v185-v229))
																mBase = m.M
																if v232 != 0 {
																	v250 = v232
																} else {
																	if v222 == int32(0) {
																		base.MemoryCopy(m, v185+v220, v176, v185)
																	} else {
																	}
																	v241 = v201
																	v243 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
																	v250 = v243
																}
															}
														}
													}
												}
											}
										}
									}
								} else {
									v241 = v185 << (uint(int32(1)) % 32)
									v243 = int32(-202)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241 | int32(1)
									v250 = v243
								}
							}
						}
					}
					m.G0 = v176 + int32(272)
					v256 = int32(0)
					v265 = base.B2i32(v250 == v256) | base.B2i32(l2 == v256)&base.B2i32(v250 == int32(-202))
					return v265
				}
			}
		}
	}
}
func F_wolfSSL_Free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998128, 0, 4)))
	if v4 != 0 {
		m.T0[v4].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			return
		}
	} else {
		if l0 == int32(0) {
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v10 == int32(0) {
			} else {
				v14 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v17 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v14))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F_wolfSSL_GetDhKey_Sz(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 840, 2))))
		return v6 << (uint(int32(3)) % 32)
	}
}
func F_wolfSSL_GetMacSecret(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	if l0 == int32(0) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		if base.B2i32(l1 == int32(0)) == int32(base.Ui32(v9)>>(uint(int32(8))%32))&int32(3) {
			return l0 + int32(516)
		} else {
			return l0 + int32(580)
		}
	}
}
func F_wolfSSL_MakeTlsExtendedMasterSecret(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v9 = int32(15921728)
	v10 = int32(22)
	v11 = int32(0)
	v12 = int32(-2)
	v14 = m.G0
	v16 = v14 - int32(128)
	m.G0 = v16
	if l6 != 0 {
		v18 = v10 + l5
		if base.Ui32(int32(128)) < base.Ui32(v18) {
			v36 = int32(-132)
		} else {
			base.MemoryCopy(m, v16, v9, v10)
			if l5 != 0 {
				base.MemoryCopy(m, v10+v16, l4, l5)
			} else {
			}
			v24 = int32(4)
			if l7 <= v24 {
				v28 = v24
			} else {
				v28 = l7
			}
			if l7 == int32(8) {
				v31 = v24
			} else {
				v31 = v28
			}
			v32 = F_wc_PRF(m, l0, l1, l2, l3, v16, v18, v31, v11, v12)
			v36 = v32
		}
	} else {
		v33 = F_wc_PRF_TLSv1(m, l0, l1, l2, l3, v9, v10, l4, l5, v11, v12)
		v36 = v33
	}
	m.G0 = v16 + int32(128)
	return v36
}
func F_wolfSSL_RefWithMutexInc2(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v5 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	if v5 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(-1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(-106)
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v12 = v10 + int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v12
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12
		v15 = F___pthread_mutex_unlock(m, l0)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
		return
	}
}
func F_wolfSSL_SHA256_Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v94 int32
	_ = v94
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v110 int32
	_ = v110
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v154 int32
	_ = v154
	v4 = int32(-173)
	if l1 == int32(0) {
		v125 = v4
	} else {
		if l0 == int32(0) {
			v125 = v4
		} else {
			v9 = F_Sha256Final(m, l1)
			mBase = m.M
			if v9 != 0 {
				v125 = v9
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v11 = int32(16)
				v14 = int32(-16711936)
				v16 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(base.Ui32((v10^base.I32_rotr(v10, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v10, v16)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(base.Ui32((v22^base.I32_rotr(v22, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v22, v16)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(base.Ui32((v34^base.I32_rotr(v34, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v34, v16)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(base.Ui32((v46^base.I32_rotr(v46, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v46, v16)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32((v58^base.I32_rotr(v58, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v58, v16)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(base.Ui32((v70^base.I32_rotr(v70, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v70, v16)
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(base.Ui32((v82^base.I32_rotr(v82, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v82, v16)
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(base.Ui32((v94^base.I32_rotr(v94, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v94, v16)
				v110 = int32(0)
				v114, v114__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
				v117, v117__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
				base.Simd_p_fx59(m, l1, l0, v114, v114__h, v117, v117__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = v110
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = int64(0)
				v125 = v110
			}
		}
	}
	if l1 != 0 {
		v128 = base.AtomicFence(m)
		v130 = l1 & int32(3)
		if v130 == int32(0) {
			base.MemoryFill(m, l1, int32(0), int32(112))
		} else {
			v137 = int32(4) - v130
			if v137 != 0 {
				base.MemoryFill(m, l1, int32(0), v137)
			} else {
			}
			v140 = l1 + v137
			v141 = int32(0)
			base.MemoryFill(m, v140, v141, int32(108))
			if v130 == v141 {
			} else {
				if v130 == int32(0) {
				} else {
					base.MemoryFill(m, v140+int32(108), int32(0), v130)
				}
			}
		}
		v154 = base.AtomicFence(m)
	} else {
	}
	return base.B2i32(v125 == int32(0))
}
func F_wolfSSL_SetDevId(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_check_ip_address(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	v3 = int32(0)
	if l0 == v3 {
		v88 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v88
L2:
	;
	if l1 == int32(0) {
		v88 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if v9 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	F_wolfSSL_Free(m, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v16 = F_strlen(m, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v16
	v20 = F_wolfSSL_Malloc(m, v16+int32(1))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L7
	} else {
		goto L9
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 8))) = int64(0)
	goto L6
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4))) = v20
	if v20 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-303)
	return int32(0)
L11:
	;
	goto L12
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	if v29 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	base.MemoryCopy(m, v20, l1, v29)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v31 = int32(0)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v33)), 0, 1))) = uint8(v31)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 904, 4)))
	if v37 == v31 {
		v88 = v31
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v41 = v37 + int32(284)
	goto L19
L17:
	;
	v84 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 329, 1))) = uint8(v84)
	v88 = int32(1)
	goto L1
L19:
	;
	goto L20
L20:
	;
	goto L22
L22:
	;
	goto L23
L23:
	;
	v59 = int32(0)
	goto L25
L24:
	;
	v75 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v75)
	goto L17
L25:
	;
	v63 = v41 + v59
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v59)), 0, 1))))
	if v65 == int32(0) {
		goto L24
	} else {
		goto L27
	}
L26:
	;
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v70)), 0, 1))) = uint8(v73)
	goto L17
L27:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v65)
	v70 = v59 + int32(1)
	if int32(45) != v70 {
		v59 = v70
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
}
func F_wolfSSL_check_private_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v23 int32
	_ = v23
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(1424)
	m.G0 = v8
	if l0 == v2 {
		v78 = v2
		m.G0 = v8 + int32(1424)
		return v78
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
		if v12 == int32(0) {
			v78 = v2
			m.G0 = v8 + int32(1424)
			return v78
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
			if v15 == int32(0) {
				v78 = v2
				m.G0 = v8 + int32(1424)
				return v78
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
				v22, v22__h = 0x0, 0x0
				if v8 != 0 {
					v23 = int32(0)
					base.MemoryFill(m, v8, v23, int32(1420))
					v26, v26__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v8, int32(1272), v26, v26__h)
					v29 = int32(12)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1148, 1))) = uint8(v29)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1136, 1))) = uint8(v29)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1124, 1))) = uint8(v29)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1112, 1))) = uint8(v29)
					v37 = int32(19)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1100, 1))) = uint8(v37)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1088, 1))) = uint8(v29)
					v41 = int32(127)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1006, 2))) = uint16(v41)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 856, 4))) = v20
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 852, 4))) = v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 844, 4))) = v18
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 477, 1))) = uint8(v23)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 1))) = uint8(v29)
					base.Simd_p_v128_store(m, v8, int32(1256), v22, v22__h)
					base.Simd_p_v128_store(m, v8, int32(1288), v22, v22__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1304, 4))) = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1252, 4))) = v20
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1276, 4))) = v21
				} else {
				}
				v58 = int32(0)
				v62 = F_ParseCertRelative(m, v8, v58, v58, v58, v58)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return int32(0)
				} else {
					if v62 == int32(0) {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
						v71 = F_wc_CheckPrivateKeyCert(m, v68, v69, v8, int32(0), v20)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							v75 = base.B2i32(v71 == int32(1))
							F_FreeDecodedCert(m, v8)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								v78 = v75
								m.G0 = v8 + int32(1424)
								return v78
							}
						}
					} else {
						v75 = v2
						F_FreeDecodedCert(m, v8)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							v78 = v75
							m.G0 = v8 + int32(1424)
							return v78
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_clear_num_renegotiations(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4500, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4500, 4))) = int32(0)
		return v7
	}
}
func F_wolfSSL_connect(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v385 int32
	_ = v385
	v2 = int32(0)
	if l0 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v9 = int32(768)
	if v8&v9 == v9 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v14 = F_InitSSL_Side(m, l0, int32(1))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	if v32 != 0 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v14
	if v14 != int32(1) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F_WOLFSSL_ERROR_LINE(m, v14, int32(8455872), int32(6512), int32(8706838), int32(0))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
	goto L6
L12:
	;
	return int32(-1)
L13:
	;
	m.T0[v32].(func(*base.Module, int32, int32, int32))(m, l0, int32(4096), int32(1))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v39&int32(32) != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(8)
	goto L15
L17:
	;
	v42 = F_wolfSSL_connect_TLSv13(m, l0)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v47 = F_ReinitSSL(m, l0, v45, int32(0))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L7
	} else {
		goto L23
	}
L20:
	;
	return v42
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v79
	F_WOLFSSL_ERROR_LINE(m, v79, int32(8455872), int32(6616), int32(8706838), int32(0))
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L7
	} else {
		goto L144
	}
L22:
	;
	return v376
L23:
	;
	if v47 != 0 {
		v376 = v47
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v49&int32(768) != int32(256) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v54 = int32(-344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v54
	F_WOLFSSL_ERROR_LINE(m, v54, int32(8455872), int32(6562), int32(8706838), int32(0))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L7
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
	if v65 != 0 {
		v75 = v2
		goto L29
	} else {
		goto L30
	}
L28:
	;
	return int32(-1)
L29:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v76 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	switch v67 {
	case 0, 2:
		v75 = int32(1)
		goto L29
	default:
		goto L31
	}
L31:
	;
	v75 = base.B2i32(base.Ui32((v67-int32(4))&int32(255)) < base.Ui32(int32(5)))
	goto L29
L32:
	;
	v94 = F_RetrySendAlert(m, l0)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L7
	} else {
		goto L39
	}
L33:
	;
	v79 = F_SendBuffered(m, l0)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L7
	} else {
		goto L34
	}
L34:
	;
	if v79 != 0 {
		goto L21
	} else {
		goto L35
	}
L35:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
	if v81 != 0 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))))
	if v82|(v75^int32(1)) != 0 {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	v88 = v86 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v88)
	F_FreeAsyncCtx(m, l0, int32(0))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L7
	} else {
		goto L38
	}
L38:
	;
	goto L32
L39:
	;
	if v94 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v94
	F_WOLFSSL_ERROR_LINE(m, v94, int32(8455872), int32(6628), int32(8706838), int32(0))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L7
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	switch v106 {
	case 0:
		goto L54
	case 1:
		goto L53
	case 2:
		goto L52
	case 3:
		goto L51
	case 4:
		goto L50
	case 5:
		goto L49
	case 6:
		goto L48
	case 7:
		goto L47
	case 8:
		v305 = l0
		goto L46
	case 9:
		v322 = l0
		goto L45
	case 10:
		v346 = l0
		goto L44
	default:
		v376 = int32(-1)
		goto L22
	}
L43:
	;
	return int32(-1)
L44:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 160, 4)))
	if v349 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L45:
	;
	goto L129
L46:
	;
	v308 = F_SendFinished(m, v305)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L7
	} else {
		goto L123
	}
L47:
	;
	v291 = F_SendChangeCipher(m, l0)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L7
	} else {
		goto L118
	}
L48:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 810, 1))))
	if v257&int32(32) == int32(0) {
		goto L110
	} else {
		goto L111
	}
L49:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v221&int32(2097152) != 0 {
		goto L98
	} else {
		goto L99
	}
L50:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v186&int32(2) != 0 {
		goto L86
	} else {
		goto L87
	}
L51:
	;
	v181 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v181)
	goto L50
L52:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v170&int32(32) == int32(0) {
		goto L51
	} else {
		goto L84
	}
L53:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v123&int32(128) != 0 {
		goto L60
	} else {
		goto L61
	}
L54:
	;
	v107 = F_SendClientHello(m, l0)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L7
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v107
	if v107 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	F_WOLFSSL_ERROR_LINE(m, v107, int32(8455872), int32(6637), int32(8706838), int32(0))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L7
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v118 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v118)
	goto L53
L59:
	;
	return int32(-1)
L60:
	;
	v126 = int32(10)
	goto L62
L61:
	;
	v126 = int32(8)
	goto L62
L62:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if base.Ui32(v127) < base.Ui32(v126) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v130 = v126
	goto L66
L64:
	;
	goto L65
L65:
	;
	v165 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v165)
	goto L52
L66:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v132&int32(32) != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	goto L65
L68:
	;
	v135 = F_wolfSSL_connect_TLSv13(m, l0)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L7
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v138 = F_ProcessReply(m, l0)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L7
	} else {
		goto L72
	}
L71:
	;
	return v135
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v138
	if v138 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	F_WOLFSSL_ERROR_LINE(m, v138, int32(8455872), int32(6664), int32(8706838), int32(0))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L7
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	if v130 == int32(10) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	return int32(-1)
L77:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v155&int32(128) != 0 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v159 = v130
	goto L79
L79:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if base.Ui32(v160) < base.Ui32(v159) {
		v130 = v159
		goto L66
	} else {
		goto L83
	}
L80:
	;
	v158 = int32(10)
	goto L82
L81:
	;
	v158 = int32(8)
	goto L82
L82:
	;
	v159 = v158
	goto L79
L83:
	;
	goto L67
L84:
	;
	v175 = F_wolfSSL_connect_TLSv13(m, l0)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L7
	} else {
		goto L85
	}
L85:
	;
	return v175
L86:
	;
	return int32(1)
L87:
	;
	goto L88
L88:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v191&int32(2097152) != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v194 = F_wolfSSL_connect_TLSv13(m, l0)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L7
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	if v191&int32(12) == int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	return v194
L93:
	;
	v216 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v216)
	goto L49
L94:
	;
	v201 = F_SendCertificate(m, l0)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L7
	} else {
		goto L95
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v201
	if v201 == int32(0) {
		goto L93
	} else {
		goto L96
	}
L96:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v206, int32(8455872), int32(6769), int32(8706838), int32(0))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L7
	} else {
		goto L97
	}
L97:
	;
	return int32(-1)
L98:
	;
	v224 = F_wolfSSL_connect_TLSv13(m, l0)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L7
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	if v221&int32(32768) != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	return v224
L102:
	;
	v252 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v252)
	goto L48
L103:
	;
	v229 = F_SendClientKeyExchange(m, l0)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L7
	} else {
		goto L104
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v229
	if v229 == int32(0) {
		goto L102
	} else {
		goto L105
	}
L105:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	switch v234 + int32(333) {
	case 0, 17:
		goto L107
	default:
		v242 = v234
		goto L106
	}
L106:
	;
	F_WOLFSSL_ERROR_LINE(m, v242, int32(8455872), int32(6794), int32(8706838), int32(0))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L7
	} else {
		goto L109
	}
L107:
	;
	v239 = F_SendAlert(m, l0, int32(2), int32(40))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L7
	} else {
		goto L108
	}
L108:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v242 = v241
	goto L106
L109:
	;
	return int32(-1)
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-378)
	return int32(-1)
L111:
	;
	goto L112
L112:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 1))))
	if v266&int32(12) == int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v286 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v286)
	goto L47
L114:
	;
	v271 = F_SendCertificateVerify(m, l0)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L7
	} else {
		goto L115
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v271
	if v271 == int32(0) {
		goto L113
	} else {
		goto L116
	}
L116:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v276, int32(8455872), int32(6817), int32(8706838), int32(0))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L7
	} else {
		goto L117
	}
L117:
	;
	return int32(-1)
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v291
	if v291 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v294, int32(8455872), int32(6830), int32(8706838), int32(0))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L7
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v303 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v303)
	v305 = l0
	goto L46
L122:
	;
	return int32(-1)
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 448, 4))) = v308
	if v308 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v311, int32(8455872), int32(6841), int32(8706838), int32(0))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L7
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v320 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 830, 1))) = uint8(v320)
	v322 = v305
	goto L45
L127:
	;
	return int32(-1)
L128:
	;
	v344 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 830, 1))) = uint8(v344)
	v346 = v322
	goto L44
L129:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 825, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v328) {
		goto L128
	} else {
		goto L131
	}
L130:
	;
	F_WOLFSSL_ERROR_LINE(m, v331, int32(8455872), int32(6859), int32(8706838), int32(0))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L7
	} else {
		goto L134
	}
L131:
	;
	v331 = F_ProcessReply(m, v322)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L7
	} else {
		goto L132
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 448, 4))) = v331
	if int32(0) <= v331 {
		goto L129
	} else {
		goto L133
	}
L133:
	;
	goto L130
L134:
	;
	return int32(-1)
L135:
	;
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 806, 1))))
	if v361&int32(64) != 0 {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 164, 4)))
	v353 = m.T0[v349].(func(*base.Module, int32, int32) int32)(m, v346, v352)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L7
	} else {
		goto L137
	}
L137:
	;
	if int32(0) <= v353 {
		goto L135
	} else {
		goto L138
	}
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 448, 4))) = v353
	return int32(-1)
L139:
	;
	v369 = int32(1)
	F_FreeAsyncCtx(m, v346, v369)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L7
	} else {
		goto L143
	}
L140:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 810, 1))))
	if v364&int32(4) != 0 {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	F_FreeHandshakeResources(m, v346)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L7
	} else {
		goto L142
	}
L142:
	;
	goto L139
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 448, 4))) = int32(0)
	v376 = v369
	goto L22
L144:
	;
	return int32(-1)
}
func F_wolfSSL_get_client_suites_sigalgs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	v6 = int32(0)
	if l1 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	} else {
	}
	if l2 != 0 {
		v10 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v10)
	} else {
	}
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	} else {
	}
	if l4 != 0 {
		v14 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v14)
	} else {
	}
	if l0 == int32(0) {
		v43 = v6
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v18 == int32(0) {
			v43 = v6
		} else {
			if l1 == int32(0) {
			} else {
				if l2 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v18 + int32(4)
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v29)
				}
			}
			v31 = int32(1)
			if l3 == int32(0) {
				v43 = v31
			} else {
				if l4 == int32(0) {
					v43 = v31
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v36 + int32(304)
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v41)
					v43 = v31
				}
			}
		}
	}
	return v43
}
func F_wolfSSL_get_current_cipher_suite(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
		return v6 | v7<<(uint(int32(8))%32)
	}
}
func F_wolfSSL_get_keys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	v10 = int32(-1)
	if l0 == int32(0) {
		v34 = v10
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v13 == int32(0) {
			v34 = v10
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v13 + int32(165)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v19 + int32(52)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v23 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(48)
			v29 = int32(32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v29
			v34 = int32(1)
		}
	}
	return v34
}
func F_wolfSSL_get_options(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
		return v6
	}
}
func F_wolfSSL_get_peer_signature_type_nid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	v3 = int32(0)
	if l0 == v3 {
		v25 = v3
	} else {
		if l1 == int32(0) {
			v25 = v3
		} else {
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 1))))
			if base.Ui32(int32(19)) < base.Ui32(v8) {
				v25 = v3
			} else {
				if int32(base.Ui32(int32(784143))>>(uint(v8)%32))&int32(1) == int32(0) {
					v25 = v3
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8<<(uint(int32(2))%32)+int32(15930780))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v21
					v25 = int32(1)
				}
			}
		}
	}
	return v25
}
func F_wolfSSL_get_peer_tmp_key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v109 int32
	_ = v109
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v3 {
		v155 = v3
		m.G0 = v8 + int32(16)
		return v155
	} else {
		if l1 == int32(0) {
			v155 = v3
			m.G0 = v8 + int32(16)
			return v155
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
			if v14 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(0)
				v19 = v8 + int32(8)
				v27 = m.G0
				v29 = v27 - int32(272)
				m.G0 = v29
				if v14 == int32(0) {
					v109 = int32(-170)
				} else {
					if v19 == int32(0) {
						v109 = int32(-170)
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
						if v35 != 0 {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v37 = int32(1)
							v42 = v36<<(uint(v37)%32) | v37
						} else {
							v42 = int32(133)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v42
						v109 = int32(-202)
					}
				}
				m.G0 = v29 + int32(272)
				if v109 != int32(-202) {
					v155 = v3
					m.G0 = v8 + int32(16)
					return v155
				} else {
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					v122 = v120 + int32(53)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v122
					v124 = F_wolfSSL_Malloc(m, v122)
					mBase = m.M
					v127 = m.ExcPending
					if v127 != 0 {
						return int32(0)
					} else {
						if v124 == int32(0) {
							v155 = v3
							m.G0 = v8 + int32(16)
							return v155
						} else {
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
							v134 = F_SetEccPublicKey(m, v124, v130, v131, int32(1), int32(0))
							mBase = m.M
							if v134 <= int32(0) {
								F_wolfSSL_Free(m, v124)
								mBase = m.M
								v138 = m.ExcPending
								if v138 != 0 {
									return int32(0)
								} else {
									v155 = v3
									m.G0 = v8 + int32(16)
									return v155
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v124
								v143 = F_wolfSSL_d2i_PUBKEY(m, int32(0), v8+int32(12), v134)
								mBase = m.M
								v144 = m.ExcPending
								if v144 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_Free(m, v124)
									mBase = m.M
									v146 = m.ExcPending
									if v146 != 0 {
										return int32(0)
									} else {
										v149 = v143
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v149
										v155 = base.B2i32(v149 != int32(0))
										m.G0 = v8 + int32(16)
										return v155
									}
								}
							}
						}
					}
				}
			} else {
				v149 = v3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v149
				v155 = base.B2i32(v149 != int32(0))
				m.G0 = v8 + int32(16)
				return v155
			}
		}
	}
}
func F_wolfSSL_i2a_ASN1_OBJECT(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v229 int32
	_ = v229
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4))) = v3
	v12 = int32(15922048)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15922048, 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 100, 1))) = uint8(v13)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15922048, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = v15
	v17 = int32(8801347)
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8801347, 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 2))) = uint16(v18)
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8801347, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 8))) = v20
	if l0 == v3 {
		v262 = v3
		m.G0 = v8 + int32(112)
		return v262
	} else {
		if l1 == int32(0) {
			v29 = F_wolfSSL_BIO_write(m, l0, v8+int32(96), int32(4))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v262 = v29
				m.G0 = v8 + int32(112)
				return v262
			}
		} else {
			v35 = F_wolfSSL_OBJ_obj2txt(m, v8, int32(80), l1, int32(0))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				if int32(0) < v35 {
					v39 = F_wolfSSL_BIO_write(m, l0, v8, v35)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v262 = v39
						m.G0 = v8 + int32(112)
						return v262
					}
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v41 == int32(0) {
						v262 = v35
						m.G0 = v8 + int32(112)
						return v262
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = int32(1)
						v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
						if v46 != int32(6) {
							v262 = v35
							m.G0 = v8 + int32(112)
							return v262
						} else {
							v49 = int32(0)
							v51 = v8 + int32(104)
							v53 = v8 + int32(108)
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v49
							v66 = int32(-132)
							v68 = v63 + int32(1)
							if base.Ui32(v54) < base.Ui32(v68) {
								v229 = v66
								v247 = v229
							} else {
								v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v63)), 0, 1))))
								v72 = base.I32_extend8_s(v71)
								if int32(0) <= v72 {
									v207 = v71
									v210 = v68
									if base.Ui32(v54) < base.Ui32(v207+v210) {
										v229 = int32(-132)
										v247 = v229
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v210
										if v207 == int32(0) {
											v247 = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v207
											v229 = v207
											v247 = v229
										}
									}
								} else {
									v76 = v71 & int32(127)
									if v72 != int32(-128) {
										if v76 == int32(1) {
											v96 = v63 + int32(2)
											if base.Ui32(v54) < base.Ui32(v96) {
												v229 = v66
												v247 = v229
											} else {
												v98 = int32(128)
												v99 = v96
												v100 = int32(3)
												v101 = v71 & v100
												if base.Ui32(v100) <= base.Ui32(v76-int32(1)) {
													v108 = v71 & int32(124)
													v111 = v63 + v108 + int32(1)
													v116 = v108
													for {
														v125 = v116 - int32(4)
														if v125 != 0 {
															v116 = v125
															continue
														} else {
															break
														}
														break
													}
													v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v111-int32(4))), 0, 4)))
													v135 = int32(8)
													v139 = int32(base.Ui32((v129^base.I32_rotr(v129, int32(16)))&int32(-16711936))>>(uint(v135)%32)) ^ base.I32_rotr(v129, v135)
													if v101 == int32(0) {
														v179 = v139
													} else {
														v146 = v139
														v149 = v111
														v159 = v146
														v160 = v41 + v149
														v161 = v101
														for {
															v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
															v170 = v167 | v159<<(uint(int32(8))%32)
															v171 = int32(1)
															v174 = v161 - v171
															if v174 != 0 {
																v159 = v170
																v160 = v160 + v171
																v161 = v174
																continue
															} else {
																break
															}
															break
														}
														v179 = v170
													}
												} else {
													v146 = int32(0)
													v149 = v68
													v159 = v146
													v160 = v41 + v149
													v161 = v101
													for {
														v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
														v170 = v167 | v159<<(uint(int32(8))%32)
														v171 = int32(1)
														v174 = v161 - v171
														if v174 != 0 {
															v159 = v170
															v160 = v160 + v171
															v161 = v174
															continue
														} else {
															break
														}
														break
													}
													v179 = v170
												}
												v191 = v179
												v194 = v99
												v197 = v98
												v199 = int32(-140)
												if v191 < int32(0) {
													v229 = v199
													v247 = v229
												} else {
													if base.Ui32(v191) < base.Ui32(v197) {
														v229 = v199
														v247 = v229
													} else {
														v207 = v191
														v210 = v194
														if base.Ui32(v54) < base.Ui32(v207+v210) {
															v229 = int32(-132)
															v247 = v229
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v210
															if v207 == int32(0) {
																v247 = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v207
																v229 = v207
																v247 = v229
															}
														}
													}
												}
											}
										} else {
											if base.Ui32(int32(4)) < base.Ui32(v76) {
												v247 = int32(-140)
											} else {
												v90 = int32(1) << (uint(v76<<(uint(int32(3))%32)-int32(8)) % 32)
												v91 = v68 + v76
												if base.Ui32(v54) < base.Ui32(v91) {
													v229 = v66
													v247 = v229
												} else {
													if v76 != 0 {
														v98 = v90
														v99 = v91
														v100 = int32(3)
														v101 = v71 & v100
														if base.Ui32(v100) <= base.Ui32(v76-int32(1)) {
															v108 = v71 & int32(124)
															v111 = v63 + v108 + int32(1)
															v116 = v108
															for {
																v125 = v116 - int32(4)
																if v125 != 0 {
																	v116 = v125
																	continue
																} else {
																	break
																}
																break
															}
															v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v111-int32(4))), 0, 4)))
															v135 = int32(8)
															v139 = int32(base.Ui32((v129^base.I32_rotr(v129, int32(16)))&int32(-16711936))>>(uint(v135)%32)) ^ base.I32_rotr(v129, v135)
															if v101 == int32(0) {
																v179 = v139
															} else {
																v146 = v139
																v149 = v111
																v159 = v146
																v160 = v41 + v149
																v161 = v101
																for {
																	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
																	v170 = v167 | v159<<(uint(int32(8))%32)
																	v171 = int32(1)
																	v174 = v161 - v171
																	if v174 != 0 {
																		v159 = v170
																		v160 = v160 + v171
																		v161 = v174
																		continue
																	} else {
																		break
																	}
																	break
																}
																v179 = v170
															}
														} else {
															v146 = int32(0)
															v149 = v68
															v159 = v146
															v160 = v41 + v149
															v161 = v101
															for {
																v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
																v170 = v167 | v159<<(uint(int32(8))%32)
																v171 = int32(1)
																v174 = v161 - v171
																if v174 != 0 {
																	v159 = v170
																	v160 = v160 + v171
																	v161 = v174
																	continue
																} else {
																	break
																}
																break
															}
															v179 = v170
														}
														v191 = v179
														v194 = v99
														v197 = v98
													} else {
														v191 = int32(0)
														v194 = v68
														v197 = v90
													}
													v199 = int32(-140)
													if v191 < int32(0) {
														v229 = v199
														v247 = v229
													} else {
														if base.Ui32(v191) < base.Ui32(v197) {
															v229 = v199
															v247 = v229
														} else {
															v207 = v191
															v210 = v194
															if base.Ui32(v54) < base.Ui32(v207+v210) {
																v229 = int32(-132)
																v247 = v229
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v210
																if v207 == int32(0) {
																	v247 = int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v207
																	v229 = v207
																	v247 = v229
																}
															}
														}
													}
												}
											}
										}
									} else {
										v90 = v49
										v91 = v68 + v76
										if base.Ui32(v54) < base.Ui32(v91) {
											v229 = v66
											v247 = v229
										} else {
											if v76 != 0 {
												v98 = v90
												v99 = v91
												v100 = int32(3)
												v101 = v71 & v100
												if base.Ui32(v100) <= base.Ui32(v76-int32(1)) {
													v108 = v71 & int32(124)
													v111 = v63 + v108 + int32(1)
													v116 = v108
													for {
														v125 = v116 - int32(4)
														if v125 != 0 {
															v116 = v125
															continue
														} else {
															break
														}
														break
													}
													v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v111-int32(4))), 0, 4)))
													v135 = int32(8)
													v139 = int32(base.Ui32((v129^base.I32_rotr(v129, int32(16)))&int32(-16711936))>>(uint(v135)%32)) ^ base.I32_rotr(v129, v135)
													if v101 == int32(0) {
														v179 = v139
													} else {
														v146 = v139
														v149 = v111
														v159 = v146
														v160 = v41 + v149
														v161 = v101
														for {
															v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
															v170 = v167 | v159<<(uint(int32(8))%32)
															v171 = int32(1)
															v174 = v161 - v171
															if v174 != 0 {
																v159 = v170
																v160 = v160 + v171
																v161 = v174
																continue
															} else {
																break
															}
															break
														}
														v179 = v170
													}
												} else {
													v146 = int32(0)
													v149 = v68
													v159 = v146
													v160 = v41 + v149
													v161 = v101
													for {
														v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
														v170 = v167 | v159<<(uint(int32(8))%32)
														v171 = int32(1)
														v174 = v161 - v171
														if v174 != 0 {
															v159 = v170
															v160 = v160 + v171
															v161 = v174
															continue
														} else {
															break
														}
														break
													}
													v179 = v170
												}
												v191 = v179
												v194 = v99
												v197 = v98
											} else {
												v191 = int32(0)
												v194 = v68
												v197 = v90
											}
											v199 = int32(-140)
											if v191 < int32(0) {
												v229 = v199
												v247 = v229
											} else {
												if base.Ui32(v191) < base.Ui32(v197) {
													v229 = v199
													v247 = v229
												} else {
													v207 = v191
													v210 = v194
													if base.Ui32(v54) < base.Ui32(v207+v210) {
														v229 = int32(-132)
														v247 = v229
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v210
														if v207 == int32(0) {
															v247 = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v207
															v229 = v207
															v247 = v229
														}
													}
												}
											}
										}
									}
								}
							}
							if v247 < int32(0) {
								v262 = v49
								m.G0 = v8 + int32(112)
								return v262
							} else {
								v253 = F_wolfSSL_BIO_write(m, l0, v8+int32(80), int32(9))
								mBase = m.M
								v254 = m.ExcPending
								if v254 != 0 {
									return int32(0)
								} else {
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4)))
									v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4)))
									v259 = F_wolfSSL_BIO_dump(m, l0, v255+v256, v258)
									mBase = m.M
									v260 = m.ExcPending
									if v260 != 0 {
										return int32(0)
									} else {
										v262 = v253 + v259
										m.G0 = v8 + int32(112)
										return v262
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
func F_wolfSSL_load_client_CA_file(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int64
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int64
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v252 int32
	_ = v252
	var v273 int32
	_ = v273
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v351 int32
	_ = v351
	var v360 int32
	_ = v360
	var v381 int32
	_ = v381
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v461 int32
	_ = v461
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v519 int32
	_ = v519
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	v2 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v2
	v18 = F_fopen(m, l0, int32(8707663))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v252 = F_wc_LockMutex(m, int32(18998096))
	mBase = m.M
	if v252 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L2:
	;
	v235 = v2
	v239 = int32(0)
	v243 = v2
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v18 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v25 = F_wolfSSL_BIO_new(m, int32(18532764))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v25 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v29 = F_fclose(m, v18)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 1))))
	if v31 != int32(6) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L2
L11:
	;
	v34 = F_fclose(m, v18)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4))) = v18
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 81, 1))))
	v41 = v39 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 81, 1))) = uint8(v41)
	v44 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L3
	} else {
		goto L16
	}
L14:
	;
	v36 = F_wolfSSL_BIO_free(m, v25)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	goto L2
L16:
	;
	if v44 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v235 = int32(0)
	v239 = v25
	v243 = v2
	goto L1
L18:
	;
	goto L19
L19:
	;
	v49, v49__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v44, int32(0), v49, v49__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8))) = int64(38654705664)
	goto L20
L20:
	;
	v66 = int32(0)
	v69 = F_loadX509orX509REQFromPemBio(m, v25, v13+int32(12), v66, v66, v66)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L3
	} else {
		goto L22
	}
L21:
	;
	v235 = v44
	v239 = v25
	v243 = v72
	goto L1
L22:
	;
	v72 = base.B2i32(v69 == int32(0))
	if v69 == int32(0) {
		v235 = v44
		v239 = v25
		v243 = v72
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v75 == int32(0) {
		v235 = v44
		v239 = v25
		v243 = v72
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 3332, 4)))
	v79 = int32(0)
	v81 = F_wolfSSL_Malloc(m, int32(1292))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L3
	} else {
		goto L26
	}
L25:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 160, 1))))
	if v216 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L26:
	;
	if v81 == int32(0) {
		v206 = v79
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if v81 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 3332, 4)))
	if v81 != 0 {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	v88 = int32(0)
	base.MemoryFill(m, v81+int32(8), v88, int32(1280))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 1288, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v81 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v88
	goto L31
L30:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	v112 = F_wolfSSL_X509_NAME_copy(m, v75+int32(2044), v81)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L3
	} else {
		goto L36
	}
L33:
	;
	v101 = int32(0)
	base.MemoryFill(m, v81+int32(8), v101, int32(1280))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 1288, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v81 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v101
	goto L35
L34:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	if v112 != int32(1) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	F_FreeX509Name(m, v81)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L3
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v120 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 916, 4))) = v120
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v122 == v120 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	F_wolfSSL_Free(m, v81)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L3
	} else {
		goto L41
	}
L41:
	;
	v206 = v79
	goto L25
L42:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	if v125 == int32(5) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	goto L44
L44:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v136 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L3
	} else {
		goto L49
	}
L45:
	;
	v131 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v131
	v206 = v131
	goto L25
L46:
	;
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 8))) = v128
	goto L45
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v81
	goto L45
L49:
	;
	if v136 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v138, v138__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v136, int32(0), v138, v138__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4))) = v134
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4))) = v145
	if v145 == int32(5) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	goto L52
L52:
	;
	F_FreeX509Name(m, v81)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L3
	} else {
		goto L65
	}
L53:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v152 + int32(1)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	if v156 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L54:
	;
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 8))) = v149
	goto L53
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4))) = v81
	goto L53
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = v173
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4))) = v184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 4))) = v136
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if int32(0) < v188 {
		v206 = int32(1)
		goto L25
	} else {
		goto L64
	}
L58:
	;
	v173 = v144
	v179 = v44
	goto L57
L59:
	;
	goto L60
L60:
	;
	v159 = v144
	v167 = v156
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v159
	v171 = v159 - int32(1)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 4)))
	if v172 != 0 {
		v159 = v171
		v167 = v172
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v173 = v171
	v179 = v167
	goto L57
L63:
	;
	goto L62
L64:
	;
	goto L52
L65:
	;
	F_wolfSSL_Free(m, v81)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L3
	} else {
		goto L66
	}
L66:
	;
	v206 = int32(0)
	goto L25
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
	if v206 != 0 {
		goto L20
	} else {
		goto L72
	}
L68:
	;
	v221 = int32(1)
	v223 = base.AtomicRmwSub32(m, v75+int32(164), int32(0), v221)
	if v223 != v221 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	F_FreeX509(m, v75)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L3
	} else {
		goto L70
	}
L70:
	;
	F_wolfSSL_Free(m, v75)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L3
	} else {
		goto L71
	}
L71:
	;
	goto L67
L72:
	;
	goto L21
L73:
	;
	if v243 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L74:
	;
	if v303 == int32(162) {
		goto L98
	} else {
		goto L99
	}
L75:
	;
	goto L81
L76:
	;
	v303 = int32(-106)
	goto L77
L77:
	;
	goto L74
L78:
	;
	v298 = F_wc_UnLockMutex(m, int32(18998096))
	mBase = m.M
	v303 = v296
	goto L77
L79:
	;
	if v273 == int32(0) {
		v296 = int32(-192)
		goto L78
	} else {
		goto L88
	}
L81:
	;
	goto L82
L82:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
	goto L79
L88:
	;
	goto L90
L90:
	;
	goto L91
L91:
	;
	goto L93
L93:
	;
	goto L94
L94:
	;
	goto L96
L96:
	;
	goto L97
L97:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 172, 4)))
	v296 = v290
	goto L78
L98:
	;
	v306 = int32(150995451)
	goto L100
L99:
	;
	v306 = v303
	goto L100
L100:
	;
	v307 = int32(0)
	if v307 <= v303 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v310 = v306
	goto L103
L102:
	;
	v310 = v307
	goto L103
L103:
	;
	v312 = v310 & int32(16777215)
	if base.B2i32(base.Ui32(int32(4)) <= base.Ui32(v312-int32(507)))&base.B2i32(v312 != int32(162)) != 0 {
		goto L73
	} else {
		goto L104
	}
L104:
	;
	v321 = int32(0) - v310
	if base.Ui32(v310-int32(1000)) < base.Ui32(int32(9)) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v326 = v321
	goto L107
L106:
	;
	v326 = v310
	goto L107
L107:
	;
	if base.Ui32(v310-int32(97)) < base.Ui32(int32(203)) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v331 = v321
	goto L110
L109:
	;
	v331 = v326
	goto L110
L110:
	;
	if base.Ui32(v310-int32(301)) < base.Ui32(int32(217)) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v336 = v321
	goto L113
L112:
	;
	v336 = v331
	goto L113
L113:
	;
	if v336 != int32(507) {
		goto L73
	} else {
		goto L114
	}
L114:
	;
	goto L115
L115:
	;
	F_wc_RemoveErrorNode(m, int32(-1))
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L3
	} else {
		goto L117
	}
L116:
	;
	goto L73
L117:
	;
	v360 = F_wc_LockMutex(m, int32(18998096))
	mBase = m.M
	if v360 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	if v411 == int32(162) {
		goto L142
	} else {
		goto L143
	}
L119:
	;
	goto L125
L120:
	;
	v411 = int32(-106)
	goto L121
L121:
	;
	goto L118
L122:
	;
	v406 = F_wc_UnLockMutex(m, int32(18998096))
	mBase = m.M
	v411 = v404
	goto L121
L123:
	;
	if v381 == int32(0) {
		v404 = int32(-192)
		goto L122
	} else {
		goto L132
	}
L125:
	;
	goto L126
L126:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
	goto L123
L132:
	;
	goto L134
L134:
	;
	goto L135
L135:
	;
	goto L137
L137:
	;
	goto L138
L138:
	;
	goto L140
L140:
	;
	goto L141
L141:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 172, 4)))
	v404 = v398
	goto L122
L142:
	;
	v414 = int32(150995451)
	goto L144
L143:
	;
	v414 = v411
	goto L144
L144:
	;
	v415 = int32(0)
	if v415 <= v411 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v418 = v414
	goto L147
L146:
	;
	v418 = v415
	goto L147
L147:
	;
	v420 = v418 & int32(16777215)
	if base.B2i32(base.Ui32(int32(4)) <= base.Ui32(v420-int32(507)))&base.B2i32(v420 != int32(162)) != 0 {
		goto L73
	} else {
		goto L148
	}
L148:
	;
	v429 = int32(0) - v418
	if base.Ui32(v418-int32(1000)) < base.Ui32(int32(9)) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v434 = v429
	goto L151
L150:
	;
	v434 = v418
	goto L151
L151:
	;
	if base.Ui32(v418-int32(97)) < base.Ui32(int32(203)) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v439 = v429
	goto L154
L153:
	;
	v439 = v434
	goto L154
L154:
	;
	if base.Ui32(v418-int32(301)) < base.Ui32(int32(217)) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v444 = v429
	goto L157
L156:
	;
	v444 = v439
	goto L157
L157:
	;
	if v444 == int32(507) {
		goto L115
	} else {
		goto L158
	}
L158:
	;
	goto L116
L159:
	;
	if v235 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	v519 = v235
	goto L161
L161:
	;
	v528 = F_wolfSSL_BIO_free(m, v239)
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L3
	} else {
		goto L179
	}
L162:
	;
	v519 = int32(0)
	goto L161
L163:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v461) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v495 = v235
	goto L175
L165:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v461)%32))&int32(1) == int32(0) {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v476 = v235
	goto L167
L167:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 16, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 20, 4)))
	if v486 != int32(5) {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	goto L162
L169:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 4, 4)))
	m.T0[v474].(func(*base.Module, int32))(m, v489)
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L3
	} else {
		goto L172
	}
L170:
	;
	goto L171
L171:
	;
	F_wolfSSL_Free(m, v476)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L3
	} else {
		goto L173
	}
L172:
	;
	goto L171
L173:
	;
	if v485 != 0 {
		v476 = v485
		goto L167
	} else {
		goto L174
	}
L174:
	;
	goto L168
L175:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 16, 4)))
	F_wolfSSL_Free(m, v495)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L3
	} else {
		goto L177
	}
L176:
	;
	goto L162
L177:
	;
	if v504 != 0 {
		v495 = v504
		goto L175
	} else {
		goto L178
	}
L178:
	;
	goto L176
L179:
	;
	m.G0 = v13 + int32(16)
	return v519
}
func F_wolfSSL_peek(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	v5 = int32(-173)
	if l2 < int32(0) {
		v21 = v5
		return v21
	} else {
		if l0 == int32(0) {
			v21 = v5
			return v21
		} else {
			if l1 == int32(0) {
				v21 = v5
				return v21
			} else {
				v13 = F_ReceiveData(m, l0, l1, l2, int32(1))
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					v21 = v13 | v13>>(uint(int32(31))%32)
					return v21
				}
			}
		}
	}
}
func F_wolfSSL_preferred_group(m *base.Module, l0 int32) int32 {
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
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(-173)
	if l0 == int32(0) {
		v78 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v6 + int32(16)
	return v78
L2:
	;
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 14, 2))) = uint16(v11)
	v14 = v6 + int32(14)
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v16 = int32(3)
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	goto L3
L3:
	;
	if base.B2i32(v15 == v16)&base.B2i32(base.Ui32(v16) < base.Ui32(v18)) == int32(0) {
		v78 = v8
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v24&int32(3) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v78 = int32(-344)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v30 != int32(16) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v78 = int32(-324)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v36 = int32(-173)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v37 == int32(0) {
		v77 = v36
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v78 = v77
	goto L1
L12:
	;
	goto L11
L13:
	;
	v40 = v37
	goto L15
L14:
	;
	v77 = v54 & int32(65535)
	goto L12
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v43 == int32(10) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	goto L21
L19:
	;
	goto L20
L20:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	if v65 != 0 {
		v40 = v65
		goto L15
	} else {
		goto L30
	}
L21:
	;
	v48 = v40
	goto L22
L22:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v51 == int32(0) {
		v77 = v36
		goto L12
	} else {
		goto L24
	}
L23:
	;
	goto L14
L24:
	;
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	if int32(1)<<(uint(v54)%32)&int32(60817408) != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v62 = base.B2i32(base.Ui32(v54) <= base.Ui32(int32(25)))
	goto L27
L26:
	;
	v62 = int32(0)
	goto L27
L27:
	;
	if v62 != 0 {
		goto L14
	} else {
		goto L28
	}
L28:
	;
	if v54 != int32(256) {
		v48 = v51
		goto L22
	} else {
		goto L29
	}
L29:
	;
	goto L23
L30:
	;
	v77 = v36
	goto L12
}
func F_wolfSSL_set0_CA_list(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4))) = l1
	goto L3
L5:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
	if v6 == v10 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v12) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v42 = v6
	goto L19
L8:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v12)%32))&int32(1) == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v28 = v6
	goto L10
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	if v32 != int32(5) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L4
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	m.T0[v25].(func(*base.Module, int32))(m, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	F_wolfSSL_Free(m, v28)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L15
	} else {
		goto L17
	}
L15:
	;
	return
L16:
	;
	goto L14
L17:
	;
	if v31 != 0 {
		v28 = v31
		goto L10
	} else {
		goto L18
	}
L18:
	;
	goto L11
L19:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	F_wolfSSL_Free(m, v42)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L15
	} else {
		goto L21
	}
L20:
	;
	goto L4
L21:
	;
	if v45 != 0 {
		v42 = v45
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
}
func F_wolfSSL_set1_sigalgs_list(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
			v8 = F_AllocateSuites(m, l0)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				if v8 != 0 {
					v14 = v3
				} else {
					v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v13 = F_SetSuitesHashSigAlgo(m, v12, l1)
					mBase = m.M
					v14 = v13
				}
				return v14
			}
		}
	}
}
func F_wolfSSL_set_accept_state(m *base.Module, l0 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v152 int32
	_ = v152
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	v6 = m.G0
	v8 = v6 - int32(8288)
	m.G0 = v8
	if l0 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		if v10&int32(768) != int32(256) {
		} else {
			v15 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v15
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
			if v17&int32(1) == v15 {
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
				if v22 == int32(0) {
				} else {
					v26 = v8 + int32(16)
					if v26 == int32(0) {
						v48 = int32(-173)
					} else {
						v30 = int32(0)
						base.MemoryFill(m, v26, v30, int32(8272))
						v43 = F_sp_init_multi(m, v8+int32(6224), v8+int32(40), v8+int32(2100), v8+int32(4160), v30, v30)
						mBase = m.M
						if v43 != 0 {
							v48 = int32(-125)
						} else {
							v45 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = v45
							v48 = v45
						}
					}
					if v48 < int32(0) {
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
						v54 = v8 + int32(12)
						v56 = v8 + int32(16)
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
						v58 = int32(0)
						v61 = m.G0
						v63 = v61 - int32(256)
						m.G0 = v63
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 15, 1))) = uint8(v58)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v58
						v84 = F_ToTraditionalInline_ex2(m, v52, v54, v57, v63+int32(8), v63+int32(4))
						mBase = m.M
						if v58 <= v84 {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
							v88 = int32(0)
							v90 = F_wc_ecc_get_oid(m, v87, v88, v88)
							mBase = m.M
							v91 = v90
						} else {
							v91 = v58
						}
						if base.B2i32(v52 != v58)&base.B2i32(v54 != v58)&base.B2i32(v56 != v58)&base.B2i32(v57 != v58) == int32(0) {
							v142 = int32(-173)
						} else {
							v96 = v63 + int32(16)
							base.MemoryFill(m, v96, int32(0), int32(224))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 144, 4))) = int32(3)
							v102 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 68, 1))) = uint8(v102)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 52, 4))) = v63 + int32(15)
							v112 = F_GetASN_Items(m, int32(15942176), v96, int32(8), v102, v52, v54, v57)
							mBase = m.M
							v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 15, 1))))
							if v114 != v102 {
								v117 = int32(-140)
							} else {
								v117 = v112
							}
							if v112 != 0 {
								v118 = v112
							} else {
								v118 = v117
							}
							if v118 != 0 {
								if v118 != 0 {
									v142 = v118
								} else {
									v136 = v91
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 4)))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 220, 4)))
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
									v141 = F_wc_ecc_import_private_key_ex(m, v137, v138, v139, v140, v56, v136)
									mBase = m.M
									v142 = v141
								}
							} else {
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 125, 1))))
								if v119 == int32(0) {
									if v118 != 0 {
										v142 = v118
									} else {
										v136 = v91
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4)))
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 4)))
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 220, 4)))
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
										v141 = F_wc_ecc_import_private_key_ex(m, v137, v138, v139, v140, v56, v136)
										mBase = m.M
										v142 = v141
									}
								} else {
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 153, 1))))
									if v122 == int32(0) {
										v142 = int32(-140)
									} else {
										v126 = int32(-172)
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 148, 4)))
										v128 = int32(0)
										v131 = F_wc_ecc_get_oid(m, v127, v128, v63+int32(252))
										mBase = m.M
										if v131 < v128 {
											v142 = v126
										} else {
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 252, 4)))
											if v134 != 0 {
												v136 = v131
												v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4)))
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 4)))
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 220, 4)))
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
												v141 = F_wc_ecc_import_private_key_ex(m, v137, v138, v139, v140, v56, v136)
												mBase = m.M
												v142 = v141
											} else {
												v142 = v126
											}
										}
									}
								}
							}
						}
						m.G0 = v63 + int32(256)
						if v142 != 0 {
							v147 = int32(804)
							v148, v148__h = base.Simd_p_v128_load64_zero(m, l0, v147)
							v152 = int32(0)
							__sv1, __sv1__h = base.Simd_p_v128_and(v148, v148__h, 0xfffffffe5fffffff, 0x0)
							base.Simd_p_v128_store64_lane(m, l0, v147, v152, __sv1, __sv1__h)
						} else {
						}
						if v8+int32(16) != 0 {
							F_sp_clear(m, v8+int32(40))
							mBase = m.M
							F_sp_clear(m, v8+int32(2100))
							mBase = m.M
							F_sp_clear(m, v8+int32(4160))
							mBase = m.M
							F_sp_forcezero(m, v8+int32(6224))
							mBase = m.M
						} else {
						}
					}
				}
			}
			v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			if v170&int32(1073741824) != 0 {
			} else {
				v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 126, 1))))
				if v174&int32(16) == int32(0) {
				} else {
					v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 36, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 8))) = v179
					v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 44, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v170 | int32(1073741824)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 8))) = v181
				}
			}
		}
		v190 = F_InitSSL_Side(m, l0, int32(0))
		mBase = m.M
		v191 = m.ExcPending
		if v191 != 0 {
			return
		} else {
			m.G0 = v8 + int32(8288)
			return
		}
	} else {
		m.G0 = v8 + int32(8288)
		return
	}
}
func F_wolfSSL_set_compression(m *base.Module, l0 int32) int32 {
	return int32(-174)
}
func F_wolfSSL_set_verify(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = l2
		if l1 != 0 {
			if l1 == int32(512) {
				v23 = int32(0)
			} else {
				v8 = int32(1)
				v23 = (l1<<(uint(v8)%32)&int32(4) | (l1&v8 | int32(base.Ui32(l1)>>(uint(v8)%32))&int32(8))) << (uint(int32(10)) % 32)
			}
		} else {
			v23 = int32(2048)
		}
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v23 | v24&int32(-15361)
	} else {
	}
	return
}
func F_wolfSSL_shallow_sk_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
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
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v42 int32
	_ = v42
	var v47 int64
	_ = v47
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v2
	if l0 == v2 {
		v62 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v62
L2:
	;
	v16 = l0
	v18 = v8 + int32(12)
	goto L3
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v23 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v62 = v59
	goto L1
L5:
	;
	return int32(0)
L6:
	;
	if v23 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v29 = int32(0)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if v30 == v29 {
		v62 = v29
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v41, v41__h = 0x0, 0x0
	v42 = int32(0)
	base.Simd_p_v128_store(m, v23, v42, v41, v41__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v21
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8))) = v47
	base.Simd_p_fx0(m, v16, v23)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v23
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v58 != 0 {
		v16 = v58
		v18 = v23 + int32(16)
		goto L3
	} else {
		goto L15
	}
L10:
	;
	v34 = v30
	goto L11
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	F_wolfSSL_Free(m, v34)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L13
	}
L12:
	;
	v62 = v29
	goto L1
L13:
	;
	if v38 != 0 {
		v34 = v38
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	goto L4
}
func F_wolfSSL_use_PrivateKey(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l0 == v3 {
		v32 = v3
		m.G0 = v7 + int32(16)
		return v32
	} else {
		if l1 == int32(0) {
			v32 = v3
			m.G0 = v7 + int32(16)
			return v32
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v17 = int32(1)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			v28 = F_ProcessBuffer(m, v13, v14, v15, int32(2), v17, l0, v7+int32(12), int32(0), int32(base.Ui32(v21^int32(-1))>>(uint(int32(11))%32))&v17, l0)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v32 = v28
				m.G0 = v7 + int32(16)
				return v32
			}
		}
	}
}
func F_wolfSSL_use_PrivateKey_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	v7 = m.G0
	v9 = v7 - int32(1040)
	m.G0 = v9
	if l0 == int32(0) {
		v53 = int32(-173)
		m.G0 = v9 + int32(1040)
		return v53
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
		v23 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v23 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				v44 = v27
				v45 = int32(0)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				if v46 == int32(0) {
					v53 = v45
					m.G0 = v9 + int32(1040)
					return v53
				} else {
					if v44 == int32(0) {
						v53 = v45
						m.G0 = v9 + int32(1040)
						return v53
					} else {
						F_wolfSSL_Free(m, v44)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = v45
							m.G0 = v9 + int32(1040)
							return v53
						}
					}
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				v31 = int32(1)
				v32 = int32(0)
				v40 = F_ProcessBuffer(m, v15, v29, v30, l2, v31, l0, v32, v32, int32(base.Ui32(v14^int32(-1))>>(uint(int32(11))%32))&v31, v9)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					v44 = v29
					v45 = base.B2i32(v40 == int32(1))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					if v46 == int32(0) {
						v53 = v45
						m.G0 = v9 + int32(1040)
						return v53
					} else {
						if v44 == int32(0) {
							v53 = v45
							m.G0 = v9 + int32(1040)
							return v53
						} else {
							F_wolfSSL_Free(m, v44)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = v45
								m.G0 = v9 + int32(1040)
								return v53
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfssl_make_global_rng(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v3 != 0 {
		return int32(18997860)
	} else {
		v10 = F___pthread_mutex_lock(m, int32(18998020))
		mBase = m.M
		if v10 != 0 {
			v11 = int32(-106)
		} else {
			v11 = int32(0)
		}
		if v11 == int32(0) {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
			if v15 != 0 {
				v27 = F___pthread_mutex_unlock(m, int32(18998020))
				mBase = m.M
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
				if v32 != 0 {
					v33 = int32(18997860)
				} else {
					v33 = int32(0)
				}
				return v33
			} else {
				v17 = F_wc_InitRng(m, int32(18997860))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v17 != 0 {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
					}
					v27 = F___pthread_mutex_unlock(m, int32(18998020))
					mBase = m.M
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
					if v32 != 0 {
						v33 = int32(18997860)
					} else {
						v33 = int32(0)
					}
					return v33
				}
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
			if v32 != 0 {
				v33 = int32(18997860)
			} else {
				v33 = int32(0)
			}
			return v33
		}
	}
}
func F_wolfssl_send(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_vio_write(m, l3, l1, l2)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
