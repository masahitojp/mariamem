package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_PEM_read_DHparams(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v9
	v18 = F_wolfssl_read_file(m, l0, v7+int32(12), v7+int32(8))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 == int32(0) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
			v27 = F_wolfssl_dhparams_read_pem(m, l1, v24, v25, int32(1))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = v27
				m.G0 = v7 + int32(16)
				return v29
			}
		} else {
			v29 = v9
			m.G0 = v7 + int32(16)
			return v29
		}
	}
}
func F_wolfSSL_PEM_read_bio_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v5
	if l0 == v5 {
		v54 = v5
		F_FreeDer(m, v9+int32(8))
		mBase = m.M
		v58 = m.ExcPending
		if v58 != 0 {
			return int32(0)
		} else {
			m.G0 = v9 + int32(16)
			return v54
		}
	} else {
		v21 = F_pem_read_bio_key(m, l0, l2, l3, int32(14), int32(0), v9+int32(8))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 < int32(0) {
				v54 = v5
				F_FreeDer(m, v9+int32(8))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(16)
					return v54
				}
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v28
				if l1 == int32(0) {
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v32 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v32
					}
				}
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
				v42 = F_wolfSSL_d2i_PUBKEY(m, v9+int32(12), v9+int32(4), v41)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					if v42 == int32(0) {
						v54 = v5
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						if l1 == int32(0) {
							v54 = v46
						} else {
							if v46 == int32(0) {
								v54 = v46
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v46
								v54 = v46
							}
						}
					}
					F_FreeDer(m, v9+int32(8))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(16)
						return v54
					}
				}
			}
		}
	}
}
func F_wolfSSL_PEM_read_bio_RSAPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		v22 = F_pem_read_bio_key(m, l0, l2, l3, int32(1), v9+int32(8), v9+int32(12))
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
						v46 = F_wolfSSL_RSA_LoadDer_ex(m, v31, v30, v29, int32(1))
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
								v41 = F_wolfSSL_RSA_LoadDer_ex(m, v36, v30, v29, int32(1))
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
							v41 = F_wolfSSL_RSA_LoadDer_ex(m, v36, v30, v29, int32(1))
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
func F_wolfSSL_PEM_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v6
	if l0 == v6 {
		v49 = v6
		m.G0 = v10 + int32(16)
		return v49
	} else {
		if l1 == int32(0) {
			v49 = v6
			m.G0 = v10 + int32(16)
			return v49
		} else {
			if l2 == int32(0) {
				v49 = v6
				m.G0 = v10 + int32(16)
				return v49
			} else {
				if l3 == int32(0) {
					v49 = v6
					m.G0 = v10 + int32(16)
					return v49
				} else {
					v28 = F_pem_write_data(m, l1, l2, l3, l4, v10+int32(12), v10+int32(8))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						if v28 == int32(0) {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v38 = F_fwrite(m, v32, int32(1), v35, l0)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								if v38 == v35 {
									v41 = v35
								} else {
									v41 = int32(0)
								}
								v42 = v41
								if v32 == int32(0) {
									v49 = v42
									m.G0 = v10 + int32(16)
									return v49
								} else {
									F_wolfSSL_Free(m, v32)
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return int32(0)
									} else {
										v49 = v42
										m.G0 = v10 + int32(16)
										return v49
									}
								}
							}
						} else {
							v42 = v6
							if v32 == int32(0) {
								v49 = v42
								m.G0 = v10 + int32(16)
								return v49
							} else {
								F_wolfSSL_Free(m, v32)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return int32(0)
								} else {
									v49 = v42
									m.G0 = v10 + int32(16)
									return v49
								}
							}
						}
					}
				}
			}
		}
	}
}
