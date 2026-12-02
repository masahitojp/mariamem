package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_PEM_read_X509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_wolfSSL_PEM_read_X509_ex(m, l0, l1, int32(0))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wolfSSL_PEM_read_bio_DHparams(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v24 int32
	_ = v24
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v9
	if l0 == v9 {
		v33 = v9
		m.G0 = v7 + int32(16)
		return v33
	} else {
		v24 = F_wolfssl_read_bio(m, l0, v7+int32(12), v7+int32(8), v7+int32(4))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v24 != 0 {
				v33 = v9
				m.G0 = v7 + int32(16)
				return v33
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				v31 = F_wolfssl_dhparams_read_pem(m, l1, v28, v29, v30)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v33 = v31
					m.G0 = v7 + int32(16)
					return v33
				}
			}
		}
	}
}
func F_wolfSSL_PEM_read_bio_EC_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v5
	if l0 == v5 {
		v46 = v5
		F_FreeDer(m, v11+int32(12))
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return int32(0)
		} else {
			F_wolfSSL_EC_KEY_free(m, v46)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				v60 = v5
				m.G0 = v11 + int32(16)
				return v60
			}
		}
	} else {
		v21 = F_wolfSSL_EC_KEY_new_ex(m, int32(0), int32(-2))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 == int32(0) {
				v46 = v5
				F_FreeDer(m, v11+int32(12))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					F_wolfSSL_EC_KEY_free(m, v46)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v60 = v5
						m.G0 = v11 + int32(16)
						return v60
					}
				}
			} else {
				v32 = F_pem_read_bio_key(m, l0, l2, l3, int32(16), v11+int32(8), v11+int32(12))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					if int32(0) < v32 {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
						v40 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v21, v37, v38, int32(2))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							if v40 == int32(1) {
								F_FreeDer(m, v11+int32(12))
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return int32(0)
								} else {
									if l1 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v21
									} else {
									}
									v60 = v21
									m.G0 = v11 + int32(16)
									return v60
								}
							} else {
								v46 = v21
								F_FreeDer(m, v11+int32(12))
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_EC_KEY_free(m, v46)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										v60 = v5
										m.G0 = v11 + int32(16)
										return v60
									}
								}
							}
						}
					} else {
						v46 = v21
						F_FreeDer(m, v11+int32(12))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							F_wolfSSL_EC_KEY_free(m, v46)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v60 = v5
								m.G0 = v11 + int32(16)
								return v60
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_PEM_read_bio_RSA_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v5
	if l0 == v5 {
		v77 = v5
		F_FreeDer(m, v9+int32(12))
		mBase = m.M
		v81 = m.ExcPending
		if v81 != 0 {
			return int32(0)
		} else {
			if l1 == int32(0) {
			} else {
				if v77 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
				}
			}
			m.G0 = v9 + int32(16)
			return v77
		}
	} else {
		v22 = F_pem_read_bio_key(m, l0, l2, l3, int32(14), v9+int32(8), v9+int32(12))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22 < int32(0) {
				v77 = v5
				F_FreeDer(m, v9+int32(12))
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return int32(0)
				} else {
					if l1 == int32(0) {
					} else {
						if v77 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
						}
					}
					m.G0 = v9 + int32(16)
					return v77
				}
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				if l1 != 0 {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v31 != 0 {
						v46 = F_wolfSSL_RSA_LoadDer_ex(m, v31, v30, v29, int32(2))
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							if v46 != int32(1) {
								v53 = v31
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v53 == v54 {
									v77 = int32(0)
									F_FreeDer(m, v9+int32(12))
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										if l1 == int32(0) {
										} else {
											if v77 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
											}
										}
										m.G0 = v9 + int32(16)
										return v77
									}
								} else {
									v57 = v53
									F_wolfSSL_RSA_free(m, v57)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return int32(0)
									} else {
										v62 = int32(0)
										if l1 == int32(0) {
											v70 = v62
										} else {
											v66 = v62
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v67 != 0 {
												v70 = v66
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
												v70 = v66
											}
										}
										if v70 != 0 {
											v77 = v70
										} else {
											v77 = int32(0)
										}
										F_FreeDer(m, v9+int32(12))
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											if l1 == int32(0) {
											} else {
												if v77 == int32(0) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
												}
											}
											m.G0 = v9 + int32(16)
											return v77
										}
									}
								}
							} else {
								v66 = v31
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v67 != 0 {
									v70 = v66
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
									v70 = v66
								}
								if v70 != 0 {
									v77 = v70
								} else {
									v77 = int32(0)
								}
								F_FreeDer(m, v9+int32(12))
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									if l1 == int32(0) {
									} else {
										if v77 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
										}
									}
									m.G0 = v9 + int32(16)
									return v77
								}
							}
						}
					} else {
						v33 = int32(0)
						v36 = F_wolfSSL_RSA_new_ex(m, v33, int32(-2))
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							if v36 == int32(0) {
								v62 = v33
								if l1 == int32(0) {
									v70 = v62
								} else {
									v66 = v62
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v67 != 0 {
										v70 = v66
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
										v70 = v66
									}
								}
								if v70 != 0 {
									v77 = v70
								} else {
									v77 = int32(0)
								}
								F_FreeDer(m, v9+int32(12))
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									if l1 == int32(0) {
									} else {
										if v77 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
										}
									}
									m.G0 = v9 + int32(16)
									return v77
								}
							} else {
								v41 = F_wolfSSL_RSA_LoadDer_ex(m, v36, v30, v29, int32(2))
								mBase = m.M
								v42 = m.ExcPending
								if v42 != 0 {
									return int32(0)
								} else {
									if v41 != int32(1) {
										if l1 == int32(0) {
											v57 = v36
											F_wolfSSL_RSA_free(m, v57)
											mBase = m.M
											v59 = m.ExcPending
											if v59 != 0 {
												return int32(0)
											} else {
												v62 = int32(0)
												if l1 == int32(0) {
													v70 = v62
												} else {
													v66 = v62
													v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													if v67 != 0 {
														v70 = v66
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
														v70 = v66
													}
												}
												if v70 != 0 {
													v77 = v70
												} else {
													v77 = int32(0)
												}
												F_FreeDer(m, v9+int32(12))
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
													return int32(0)
												} else {
													if l1 == int32(0) {
													} else {
														if v77 == int32(0) {
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
														}
													}
													m.G0 = v9 + int32(16)
													return v77
												}
											}
										} else {
											v53 = v36
											v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v53 == v54 {
												v77 = int32(0)
												F_FreeDer(m, v9+int32(12))
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
													return int32(0)
												} else {
													if l1 == int32(0) {
													} else {
														if v77 == int32(0) {
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
														}
													}
													m.G0 = v9 + int32(16)
													return v77
												}
											} else {
												v57 = v53
												F_wolfSSL_RSA_free(m, v57)
												mBase = m.M
												v59 = m.ExcPending
												if v59 != 0 {
													return int32(0)
												} else {
													v62 = int32(0)
													if l1 == int32(0) {
														v70 = v62
													} else {
														v66 = v62
														v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														if v67 != 0 {
															v70 = v66
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
															v70 = v66
														}
													}
													if v70 != 0 {
														v77 = v70
													} else {
														v77 = int32(0)
													}
													F_FreeDer(m, v9+int32(12))
													mBase = m.M
													v81 = m.ExcPending
													if v81 != 0 {
														return int32(0)
													} else {
														if l1 == int32(0) {
														} else {
															if v77 == int32(0) {
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
															}
														}
														m.G0 = v9 + int32(16)
														return v77
													}
												}
											}
										}
									} else {
										v62 = v36
										if l1 == int32(0) {
											v70 = v62
										} else {
											v66 = v62
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v67 != 0 {
												v70 = v66
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
												v70 = v66
											}
										}
										if v70 != 0 {
											v77 = v70
										} else {
											v77 = int32(0)
										}
										F_FreeDer(m, v9+int32(12))
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											if l1 == int32(0) {
											} else {
												if v77 == int32(0) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
												}
											}
											m.G0 = v9 + int32(16)
											return v77
										}
									}
								}
							}
						}
					}
				} else {
					v33 = int32(0)
					v36 = F_wolfSSL_RSA_new_ex(m, v33, int32(-2))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						if v36 == int32(0) {
							v62 = v33
							if l1 == int32(0) {
								v70 = v62
							} else {
								v66 = v62
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v67 != 0 {
									v70 = v66
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
									v70 = v66
								}
							}
							if v70 != 0 {
								v77 = v70
							} else {
								v77 = int32(0)
							}
							F_FreeDer(m, v9+int32(12))
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								if l1 == int32(0) {
								} else {
									if v77 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
									}
								}
								m.G0 = v9 + int32(16)
								return v77
							}
						} else {
							v41 = F_wolfSSL_RSA_LoadDer_ex(m, v36, v30, v29, int32(2))
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								if v41 != int32(1) {
									if l1 == int32(0) {
										v57 = v36
										F_wolfSSL_RSA_free(m, v57)
										mBase = m.M
										v59 = m.ExcPending
										if v59 != 0 {
											return int32(0)
										} else {
											v62 = int32(0)
											if l1 == int32(0) {
												v70 = v62
											} else {
												v66 = v62
												v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if v67 != 0 {
													v70 = v66
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
													v70 = v66
												}
											}
											if v70 != 0 {
												v77 = v70
											} else {
												v77 = int32(0)
											}
											F_FreeDer(m, v9+int32(12))
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
												return int32(0)
											} else {
												if l1 == int32(0) {
												} else {
													if v77 == int32(0) {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
													}
												}
												m.G0 = v9 + int32(16)
												return v77
											}
										}
									} else {
										v53 = v36
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v53 == v54 {
											v77 = int32(0)
											F_FreeDer(m, v9+int32(12))
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
												return int32(0)
											} else {
												if l1 == int32(0) {
												} else {
													if v77 == int32(0) {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
													}
												}
												m.G0 = v9 + int32(16)
												return v77
											}
										} else {
											v57 = v53
											F_wolfSSL_RSA_free(m, v57)
											mBase = m.M
											v59 = m.ExcPending
											if v59 != 0 {
												return int32(0)
											} else {
												v62 = int32(0)
												if l1 == int32(0) {
													v70 = v62
												} else {
													v66 = v62
													v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													if v67 != 0 {
														v70 = v66
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
														v70 = v66
													}
												}
												if v70 != 0 {
													v77 = v70
												} else {
													v77 = int32(0)
												}
												F_FreeDer(m, v9+int32(12))
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
													return int32(0)
												} else {
													if l1 == int32(0) {
													} else {
														if v77 == int32(0) {
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
														}
													}
													m.G0 = v9 + int32(16)
													return v77
												}
											}
										}
									}
								} else {
									v62 = v36
									if l1 == int32(0) {
										v70 = v62
									} else {
										v66 = v62
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v67 != 0 {
											v70 = v66
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
											v70 = v66
										}
									}
									if v70 != 0 {
										v77 = v70
									} else {
										v77 = int32(0)
									}
									F_FreeDer(m, v9+int32(12))
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										if l1 == int32(0) {
										} else {
											if v77 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
											}
										}
										m.G0 = v9 + int32(16)
										return v77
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
func F_wolfSSL_PEM_read_bio_X509_CRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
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
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v5
	if l0 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v208
L2:
	;
	F_WOLFSSL_ERROR_LINE(m, int32(-162), int32(8758284), int32(13502), int32(8707236), int32(0))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v27 = F_wolfSSL_BIO_get_len(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L12
	}
L5:
	;
	return int32(0)
L6:
	;
	v208 = v5
	goto L1
L7:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v199 == int32(0) {
		v208 = v193
		goto L1
	} else {
		goto L75
	}
L8:
	;
	v183 = int32(0)
	F_WOLFSSL_ERROR_LINE(m, int32(-162), int32(8758284), int32(13502), int32(8707236), v183)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L5
	} else {
		goto L74
	}
L9:
	;
	F_wolfSSL_Free(m, v32)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L5
	} else {
		goto L73
	}
L10:
	;
	F_wolfSSL_Free(m, v163)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L5
	} else {
		goto L71
	}
L11:
	;
	v90 = int32(0)
	v97 = F_PemToDer(m, v88, v86, int32(5), v11+int32(12), v90, v90, v90)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L5
	} else {
		goto L46
	}
L12:
	;
	if v27 <= int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v32 = F_wolfSSL_Malloc(m, int32(2048))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v72 = F_wolfSSL_Malloc(m, v27)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L5
	} else {
		goto L36
	}
L16:
	;
	if v32 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v193 = v5
	goto L7
L18:
	;
	goto L19
L19:
	;
	v37 = F_wolfSSL_BIO_read(m, l0, v32, int32(2048))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	if v37 <= int32(0) {
		goto L9
	} else {
		goto L21
	}
L21:
	;
	v45 = int32(2048)
	v46 = v32
	v47 = int32(0)
	v48 = v37
	goto L22
L22:
	;
	v51 = v47 + v48
	if v51 < v45 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v86 = v51
	v88 = v65
	goto L11
L24:
	;
	v68 = F_wolfSSL_BIO_read(m, l0, v65+v51, v64-v51)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L5
	} else {
		goto L34
	}
L25:
	;
	v64 = v45
	v65 = v46
	goto L24
L26:
	;
	goto L27
L27:
	;
	if int32(16385) <= v45 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	F_wolfSSL_Free(m, v46)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L5
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v59 = v45 << (uint(int32(1)) % 32)
	v60 = F_wolfSSL_Realloc(m, v46, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L5
	} else {
		goto L32
	}
L31:
	;
	v193 = int32(0)
	goto L7
L32:
	;
	if v60 == int32(0) {
		v162 = v45
		v163 = v46
		goto L10
	} else {
		goto L33
	}
L33:
	;
	v64 = v59
	v65 = v60
	goto L24
L34:
	;
	if int32(0) < v68 {
		v45 = v64
		v46 = v65
		v47 = v51
		v48 = v68
		goto L22
	} else {
		goto L35
	}
L35:
	;
	goto L23
L36:
	;
	if v72 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v193 = v5
	goto L7
L38:
	;
	goto L39
L39:
	;
	if v27 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	base.MemoryFill(m, v72, int32(0), v27)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v78 = F_wolfSSL_BIO_read(m, l0, v72, v27)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L5
	} else {
		goto L43
	}
L43:
	;
	if v78 <= int32(0) {
		v162 = v78
		v163 = v72
		goto L10
	} else {
		goto L44
	}
L44:
	;
	v86 = v78
	v88 = v72
	goto L11
L45:
	;
	if v86 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L46:
	;
	if v97 < int32(0) {
		v146 = v90
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if v102 == int32(0) {
		v146 = v90
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	v107 = F_wolfSSL_Malloc(m, int32(44))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L5
	} else {
		goto L49
	}
L49:
	;
	if v107 == int32(0) {
		v146 = v90
		goto L45
	} else {
		goto L50
	}
L50:
	;
	goto L54
L51:
	;
	F_FreeCRL(m, v107, int32(1))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L5
	} else {
		goto L65
	}
L52:
	;
	if v127 < int32(0) {
		goto L51
	} else {
		goto L59
	}
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 40, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 8))) = int64(0)
	v123 = F_wc_InitMutex(m, v107+int32(12))
	mBase = m.M
	if v123 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v127 = int32(-106)
	goto L58
L57:
	;
	v124 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 36, 4))) = v124
	v127 = v124
	goto L58
L58:
	;
	goto L52
L59:
	;
	v132 = F_BufferLoadCRL(m, v107, v102, v105, int32(2), int32(0))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L5
	} else {
		goto L60
	}
L60:
	;
	if l1 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	if v132 != int32(1) {
		goto L51
	} else {
		goto L64
	}
L62:
	;
	if v132 != int32(1) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v107
	v146 = v107
	goto L45
L64:
	;
	v146 = v107
	goto L45
L65:
	;
	v146 = v90
	goto L45
L66:
	;
	F_WOLFSSL_ERROR_LINE(m, int32(-162), int32(8758284), int32(13502), int32(8707236), int32(0))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L5
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	F_wolfSSL_Free(m, v88)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L5
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	v193 = v146
	goto L7
L71:
	;
	if v162 == int32(0) {
		goto L8
	} else {
		goto L72
	}
L72:
	;
	v193 = int32(0)
	goto L7
L73:
	;
	goto L8
L74:
	;
	v193 = v183
	goto L7
L75:
	;
	F_FreeDer(m, v11+int32(12))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L5
	} else {
		goto L76
	}
L76:
	;
	v208 = v193
	goto L1
}
func F_wolfSSL_PEM_write_bio(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v29 int32
	_ = v29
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
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v6
	if l0 == v6 {
		v48 = v6
		m.G0 = v11 + int32(16)
		return v48
	} else {
		if l1 == int32(0) {
			v48 = v6
			m.G0 = v11 + int32(16)
			return v48
		} else {
			if l2 == int32(0) {
				v48 = v6
				m.G0 = v11 + int32(16)
				return v48
			} else {
				if l3 == int32(0) {
					v48 = v6
					m.G0 = v11 + int32(16)
					return v48
				} else {
					v29 = F_pem_write_data(m, l1, l2, l3, l4, v11+int32(12), v11+int32(8))
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						if v29 == int32(0) {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v37 = F_wolfSSL_BIO_write(m, l0, v33, v36)
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								v41 = base.B2i32(v37 == v36)
								if v33 != 0 {
									F_wolfSSL_Free(m, v33)
									mBase = m.M
									v43 = m.ExcPending
									if v43 != 0 {
										return int32(0)
									} else {
										if v41 != 0 {
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											v48 = v46
										} else {
											v48 = int32(0)
										}
										m.G0 = v11 + int32(16)
										return v48
									}
								} else {
									if v41 != 0 {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										v48 = v46
									} else {
										v48 = int32(0)
									}
									m.G0 = v11 + int32(16)
									return v48
								}
							}
						} else {
							v41 = v6
							if v33 != 0 {
								F_wolfSSL_Free(m, v33)
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									return int32(0)
								} else {
									if v41 != 0 {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										v48 = v46
									} else {
										v48 = int32(0)
									}
									m.G0 = v11 + int32(16)
									return v48
								}
							} else {
								if v41 != 0 {
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									v48 = v46
								} else {
									v48 = int32(0)
								}
								m.G0 = v11 + int32(16)
								return v48
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_PEM_write_bio_PrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v36 int32
	_ = v36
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
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(0)
	if l0 == v12 {
		v60 = v12
		m.G0 = v10 + int32(16)
		return v60
	} else {
		if l1 == int32(0) {
			v60 = v12
			m.G0 = v10 + int32(16)
			return v60
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			switch v17 - int32(16) {
			case 0:
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				v21 = F_wolfSSL_PEM_write_bio_RSAPrivateKey(m, l0, v20, l2, l3, l4, l1, l1)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v60 = v21
					m.G0 = v10 + int32(16)
					return v60
				}
			default:
				v60 = v12
				m.G0 = v10 + int32(16)
				return v60
			case 2:
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				v26 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v26
				if v25 == v26 {
					v60 = v12
					m.G0 = v10 + int32(16)
					return v60
				} else {
					v36 = F_wolfSSL_PEM_write_mem_ECPrivateKey(m, v25, l2, l3, l4, v10+int32(12), v10+int32(8))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						if v36 == int32(0) {
							v48 = v12
							if v38 == int32(0) {
								v60 = v48
								m.G0 = v10 + int32(16)
								return v60
							} else {
								F_wolfSSL_Free(m, v38)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									v60 = v48
									m.G0 = v10 + int32(16)
									return v60
								}
							}
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v43 = F_wolfSSL_BIO_write(m, l0, v38, v42)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								if v43 == v42 {
									v48 = int32(1)
								} else {
									v48 = int32(0)
								}
								if v38 == int32(0) {
									v60 = v48
									m.G0 = v10 + int32(16)
									return v60
								} else {
									F_wolfSSL_Free(m, v38)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										v60 = v48
										m.G0 = v10 + int32(16)
										return v60
									}
								}
							}
						}
					}
				}
			case 12:
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v56 = F_der_write_to_bio_as_pem(m, v53, v54, l0, int32(25))
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return int32(0)
				} else {
					v60 = v56
					m.G0 = v10 + int32(16)
					return v60
				}
			}
		}
	}
}
func F_wolfSSL_PEM_write_bio_RSA_PUBKEY(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	if l1 != 0 {
		v13 = l0
	} else {
		v13 = v3
	}
	if v13 != 0 {
		v17 = F_wolfSSL_RSA_To_Der_ex(m, l1, v8+int32(12), int32(1))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if int32(0) <= v17 {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				if v23 == int32(0) {
					v37 = v3
					v40 = v37
					m.G0 = v8 + int32(16)
					return v40
				} else {
					v27 = F_der_write_to_bio_as_pem(m, v23, v17, l0, int32(14))
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						v32 = v23
						v33 = v27
						F_wolfSSL_Free(m, v32)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							v37 = v33
							v40 = v37
							m.G0 = v8 + int32(16)
							return v40
						}
					}
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				if v29 == int32(0) {
					v37 = v3
					v40 = v37
					m.G0 = v8 + int32(16)
					return v40
				} else {
					v32 = v29
					v33 = v3
					F_wolfSSL_Free(m, v32)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v37 = v33
						v40 = v37
						m.G0 = v8 + int32(16)
						return v40
					}
				}
			}
		}
	} else {
		v40 = v3
		m.G0 = v8 + int32(16)
		return v40
	}
}
