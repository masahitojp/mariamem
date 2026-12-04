package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509_NAME_ENTRY_create_by_NID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v6 = int32(0)
	if l3 == v6 {
		v31 = v6
		return v31
	} else {
		if l0 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v10 != 0 {
				v27 = v10
				F_wolfssl_x509_name_entry_set(m, v27, l1, l2, l3, l4)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					v31 = v27
					return v31
				}
			} else {
				v13 = F_wolfSSL_Malloc(m, int32(20))
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					if v13 == int32(0) {
						v31 = v6
						return v31
					} else {
						v19 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v19
						v21, v21__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v13, v19, v21, v21__h)
						if l0 == v19 {
							v27 = v13
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
							v27 = v13
						}
						F_wolfssl_x509_name_entry_set(m, v27, l1, l2, l3, l4)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							v31 = v27
							return v31
						}
					}
				}
			}
		} else {
			v13 = F_wolfSSL_Malloc(m, int32(20))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 == int32(0) {
					v31 = v6
					return v31
				} else {
					v19 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v19
					v21, v21__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v13, v19, v21, v21__h)
					if l0 == v19 {
						v27 = v13
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
						v27 = v13
					}
					F_wolfssl_x509_name_entry_set(m, v27, l1, l2, l3, l4)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v31 = v27
						return v31
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_NAME_digest(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l0 == v5 {
		v99 = v5
	} else {
		if l1 == int32(0) {
			v99 = v5
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v18
			if l2 == v18 {
				v99 = v5
			} else {
				if v17 == int32(0) {
					v99 = v5
				} else {
					v25 = v10 + int32(12)
					v27 = v10 + int32(8)
					v28 = int32(0)
					v30 = F_strlen(m, l1)
					mBase = m.M
					if base.Ui32(v30) < base.Ui32(int32(3)) {
						v85 = v28
					} else {
						v33 = int32(4)
						v35 = F_strcmp(m, int32(8800273), l1)
						mBase = m.M
						if v35 == int32(0) {
							v75 = v33
							if v25 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v75
							} else {
							}
							v77 = F_wc_HashGetDigestSize(m, v75)
							mBase = m.M
							if v27 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
							} else {
							}
							v85 = int32(base.Ui32(v77^int32(-1)) >> (uint(int32(31)) % 32))
						} else {
							v39 = F_strcmp(m, int32(8819077), l1)
							mBase = m.M
							if v39 == int32(0) {
								v75 = v33
								if v25 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v75
								} else {
								}
								v77 = F_wc_HashGetDigestSize(m, v75)
								mBase = m.M
								if v27 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
								} else {
								}
								v85 = int32(base.Ui32(v77^int32(-1)) >> (uint(int32(31)) % 32))
							} else {
								v43 = F_strcmp(m, int32(8814951), l1)
								mBase = m.M
								if v43 == int32(0) {
									v75 = int32(5)
									if v25 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v75
									} else {
									}
									v77 = F_wc_HashGetDigestSize(m, v75)
									mBase = m.M
									if v27 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
									} else {
									}
									v85 = int32(base.Ui32(v77^int32(-1)) >> (uint(int32(31)) % 32))
								} else {
									v48 = F_strcmp(m, int32(8812339), l1)
									mBase = m.M
									if v48 == int32(0) {
										v75 = int32(6)
										if v25 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v75
										} else {
										}
										v77 = F_wc_HashGetDigestSize(m, v75)
										mBase = m.M
										if v27 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
										} else {
										}
										v85 = int32(base.Ui32(v77^int32(-1)) >> (uint(int32(31)) % 32))
									} else {
										v53 = F_strcmp(m, int32(8814540), l1)
										mBase = m.M
										if v53 == int32(0) {
											v75 = int32(7)
											if v25 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v75
											} else {
											}
											v77 = F_wc_HashGetDigestSize(m, v75)
											mBase = m.M
											if v27 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
											} else {
											}
											v85 = int32(base.Ui32(v77^int32(-1)) >> (uint(int32(31)) % 32))
										} else {
											v58 = F_strcmp(m, int32(8817854), l1)
											mBase = m.M
											if v58 == int32(0) {
												v75 = int32(8)
												if v25 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v75
												} else {
												}
												v77 = F_wc_HashGetDigestSize(m, v75)
												mBase = m.M
												if v27 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
												} else {
												}
												v85 = int32(base.Ui32(v77^int32(-1)) >> (uint(int32(31)) % 32))
											} else {
												v63 = F_strcmp(m, int32(8814979), l1)
												mBase = m.M
												if v63 == int32(0) {
													v75 = int32(16)
													if v25 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v75
													} else {
													}
													v77 = F_wc_HashGetDigestSize(m, v75)
													mBase = m.M
													if v27 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
													} else {
													}
													v85 = int32(base.Ui32(v77^int32(-1)) >> (uint(int32(31)) % 32))
												} else {
													v68 = F_strcmp(m, int32(8812438), l1)
													mBase = m.M
													if v68 == int32(0) {
														v75 = int32(17)
														if v25 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v75
														} else {
														}
														v77 = F_wc_HashGetDigestSize(m, v75)
														mBase = m.M
														if v27 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
														} else {
														}
														v85 = int32(base.Ui32(v77^int32(-1)) >> (uint(int32(31)) % 32))
													} else {
														v73 = F_strcmp(m, int32(8813334), l1)
														mBase = m.M
														if v73 != 0 {
															v85 = v28
														} else {
															v75 = int32(3)
															if v25 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v75
															} else {
															}
															v77 = F_wc_HashGetDigestSize(m, v75)
															mBase = m.M
															if v27 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
															} else {
															}
															v85 = int32(base.Ui32(v77^int32(-1)) >> (uint(int32(31)) % 32))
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
					if v85 == int32(0) {
						v99 = v5
					} else {
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v92 = F_wc_Hash_ex(m, v88, v17, v16, l2, v89, int32(0), int32(-2))
						mBase = m.M
						if v92 != 0 {
							v99 = v5
						} else {
							v93 = int32(1)
							if l3 == int32(0) {
								v99 = v93
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v89
								v99 = v93
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(16)
	return v99
}
func F_wolfSSL_X509_NAME_get_sz(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		return v6
	}
}
func F_wolfSSL_X509_NAME_get_text_by_NID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	v7 = m.G0
	v9 = v7 - int32(16)
	v10 = int32(-1)
	if l0 == int32(0) {
		v115 = v10
		return v115
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4)))
		if l1 == v15 {
			v77 = l0 + int32(596)
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
			if v78 == int32(0) {
				v115 = v10
				return v115
			} else {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
				if v81 == int32(0) {
					v115 = v10
					return v115
				} else {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
					if l2 == int32(0) {
						v115 = v84
						return v115
					} else {
						if l3 <= int32(0) {
							return int32(0)
						} else {
							v94 = v84 + int32(1)
							if base.Ui32(l3) <= base.Ui32(v94) {
								v96 = int32(-1)
							} else {
								v96 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v104 = v98&l3 | v94&(v100^int32(-1))
							v106 = v104 - int32(1)
							if v104 <= int32(0) {
								v115 = v106
							} else {
								if v106 != 0 {
									base.MemoryCopy(m, l2, v81, v106)
								} else {
								}
								v111 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
								v115 = v106
							}
							return v115
						}
					}
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
			if l1 == v19 {
				v77 = l0 + int32(616)
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
				if v78 == int32(0) {
					v115 = v10
					return v115
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
					if v81 == int32(0) {
						v115 = v10
						return v115
					} else {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
						if l2 == int32(0) {
							v115 = v84
							return v115
						} else {
							if l3 <= int32(0) {
								return int32(0)
							} else {
								v94 = v84 + int32(1)
								if base.Ui32(l3) <= base.Ui32(v94) {
									v96 = int32(-1)
								} else {
									v96 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								v104 = v98&l3 | v94&(v100^int32(-1))
								v106 = v104 - int32(1)
								if v104 <= int32(0) {
									v115 = v106
								} else {
									if v106 != 0 {
										base.MemoryCopy(m, l2, v81, v106)
									} else {
									}
									v111 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
									v115 = v106
								}
								return v115
							}
						}
					}
				}
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
				if l1 == v23 {
					v77 = l0 + int32(636)
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
					if v78 == int32(0) {
						v115 = v10
						return v115
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
						if v81 == int32(0) {
							v115 = v10
							return v115
						} else {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
							if l2 == int32(0) {
								v115 = v84
								return v115
							} else {
								if l3 <= int32(0) {
									return int32(0)
								} else {
									v94 = v84 + int32(1)
									if base.Ui32(l3) <= base.Ui32(v94) {
										v96 = int32(-1)
									} else {
										v96 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v104 = v98&l3 | v94&(v100^int32(-1))
									v106 = v104 - int32(1)
									if v104 <= int32(0) {
										v115 = v106
									} else {
										if v106 != 0 {
											base.MemoryCopy(m, l2, v81, v106)
										} else {
										}
										v111 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
										v115 = v106
									}
									return v115
								}
							}
						}
					}
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
					if l1 == v27 {
						v77 = l0 + int32(656)
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
						if v78 == int32(0) {
							v115 = v10
							return v115
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
							if v81 == int32(0) {
								v115 = v10
								return v115
							} else {
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
								if l2 == int32(0) {
									v115 = v84
									return v115
								} else {
									if l3 <= int32(0) {
										return int32(0)
									} else {
										v94 = v84 + int32(1)
										if base.Ui32(l3) <= base.Ui32(v94) {
											v96 = int32(-1)
										} else {
											v96 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										v104 = v98&l3 | v94&(v100^int32(-1))
										v106 = v104 - int32(1)
										if v104 <= int32(0) {
											v115 = v106
										} else {
											if v106 != 0 {
												base.MemoryCopy(m, l2, v81, v106)
											} else {
											}
											v111 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
											v115 = v106
										}
										return v115
									}
								}
							}
						}
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4)))
						if l1 == v31 {
							v77 = l0 + int32(676)
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
							if v78 == int32(0) {
								v115 = v10
								return v115
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
								if v81 == int32(0) {
									v115 = v10
									return v115
								} else {
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
									if l2 == int32(0) {
										v115 = v84
										return v115
									} else {
										if l3 <= int32(0) {
											return int32(0)
										} else {
											v94 = v84 + int32(1)
											if base.Ui32(l3) <= base.Ui32(v94) {
												v96 = int32(-1)
											} else {
												v96 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											v104 = v98&l3 | v94&(v100^int32(-1))
											v106 = v104 - int32(1)
											if v104 <= int32(0) {
												v115 = v106
											} else {
												if v106 != 0 {
													base.MemoryCopy(m, l2, v81, v106)
												} else {
												}
												v111 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
												v115 = v106
											}
											return v115
										}
									}
								}
							}
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4)))
							if l1 == v35 {
								v77 = l0 + int32(696)
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
								if v78 == int32(0) {
									v115 = v10
									return v115
								} else {
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
									if v81 == int32(0) {
										v115 = v10
										return v115
									} else {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
										if l2 == int32(0) {
											v115 = v84
											return v115
										} else {
											if l3 <= int32(0) {
												return int32(0)
											} else {
												v94 = v84 + int32(1)
												if base.Ui32(l3) <= base.Ui32(v94) {
													v96 = int32(-1)
												} else {
													v96 = int32(0)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
												v104 = v98&l3 | v94&(v100^int32(-1))
												v106 = v104 - int32(1)
												if v104 <= int32(0) {
													v115 = v106
												} else {
													if v106 != 0 {
														base.MemoryCopy(m, l2, v81, v106)
													} else {
													}
													v111 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
													v115 = v106
												}
												return v115
											}
										}
									}
								}
							} else {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4)))
								if l1 == v39 {
									v77 = l0 + int32(716)
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
									if v78 == int32(0) {
										v115 = v10
										return v115
									} else {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
										if v81 == int32(0) {
											v115 = v10
											return v115
										} else {
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
											if l2 == int32(0) {
												v115 = v84
												return v115
											} else {
												if l3 <= int32(0) {
													return int32(0)
												} else {
													v94 = v84 + int32(1)
													if base.Ui32(l3) <= base.Ui32(v94) {
														v96 = int32(-1)
													} else {
														v96 = int32(0)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
													v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													v104 = v98&l3 | v94&(v100^int32(-1))
													v106 = v104 - int32(1)
													if v104 <= int32(0) {
														v115 = v106
													} else {
														if v106 != 0 {
															base.MemoryCopy(m, l2, v81, v106)
														} else {
														}
														v111 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
														v115 = v106
													}
													return v115
												}
											}
										}
									}
								} else {
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
									if l1 == v43 {
										v77 = l0 + int32(736)
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
										if v78 == int32(0) {
											v115 = v10
											return v115
										} else {
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
											if v81 == int32(0) {
												v115 = v10
												return v115
											} else {
												v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
												if l2 == int32(0) {
													v115 = v84
													return v115
												} else {
													if l3 <= int32(0) {
														return int32(0)
													} else {
														v94 = v84 + int32(1)
														if base.Ui32(l3) <= base.Ui32(v94) {
															v96 = int32(-1)
														} else {
															v96 = int32(0)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
														v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
														v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
														v104 = v98&l3 | v94&(v100^int32(-1))
														v106 = v104 - int32(1)
														if v104 <= int32(0) {
															v115 = v106
														} else {
															if v106 != 0 {
																base.MemoryCopy(m, l2, v81, v106)
															} else {
															}
															v111 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
															v115 = v106
														}
														return v115
													}
												}
											}
										}
									} else {
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4)))
										if l1 == v47 {
											v77 = l0 + int32(756)
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
											if v78 == int32(0) {
												v115 = v10
												return v115
											} else {
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
												if v81 == int32(0) {
													v115 = v10
													return v115
												} else {
													v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
													if l2 == int32(0) {
														v115 = v84
														return v115
													} else {
														if l3 <= int32(0) {
															return int32(0)
														} else {
															v94 = v84 + int32(1)
															if base.Ui32(l3) <= base.Ui32(v94) {
																v96 = int32(-1)
															} else {
																v96 = int32(0)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
															v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
															v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
															v104 = v98&l3 | v94&(v100^int32(-1))
															v106 = v104 - int32(1)
															if v104 <= int32(0) {
																v115 = v106
															} else {
																if v106 != 0 {
																	base.MemoryCopy(m, l2, v81, v106)
																} else {
																}
																v111 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
																v115 = v106
															}
															return v115
														}
													}
												}
											}
										} else {
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
											if l1 == v51 {
												v77 = l0 + int32(776)
												v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
												if v78 == int32(0) {
													v115 = v10
													return v115
												} else {
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
													if v81 == int32(0) {
														v115 = v10
														return v115
													} else {
														v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
														if l2 == int32(0) {
															v115 = v84
															return v115
														} else {
															if l3 <= int32(0) {
																return int32(0)
															} else {
																v94 = v84 + int32(1)
																if base.Ui32(l3) <= base.Ui32(v94) {
																	v96 = int32(-1)
																} else {
																	v96 = int32(0)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
																v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																v104 = v98&l3 | v94&(v100^int32(-1))
																v106 = v104 - int32(1)
																if v104 <= int32(0) {
																	v115 = v106
																} else {
																	if v106 != 0 {
																		base.MemoryCopy(m, l2, v81, v106)
																	} else {
																	}
																	v111 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
																	v115 = v106
																}
																return v115
															}
														}
													}
												}
											} else {
												v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
												if l1 == v55 {
													v77 = l0 + int32(796)
													v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
													if v78 == int32(0) {
														v115 = v10
														return v115
													} else {
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
														if v81 == int32(0) {
															v115 = v10
															return v115
														} else {
															v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
															if l2 == int32(0) {
																v115 = v84
																return v115
															} else {
																if l3 <= int32(0) {
																	return int32(0)
																} else {
																	v94 = v84 + int32(1)
																	if base.Ui32(l3) <= base.Ui32(v94) {
																		v96 = int32(-1)
																	} else {
																		v96 = int32(0)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
																	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																	v104 = v98&l3 | v94&(v100^int32(-1))
																	v106 = v104 - int32(1)
																	if v104 <= int32(0) {
																		v115 = v106
																	} else {
																		if v106 != 0 {
																			base.MemoryCopy(m, l2, v81, v106)
																		} else {
																		}
																		v111 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
																		v115 = v106
																	}
																	return v115
																}
															}
														}
													}
												} else {
													v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
													if l1 == v59 {
														v77 = l0 + int32(816)
														v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
														if v78 == int32(0) {
															v115 = v10
															return v115
														} else {
															v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
															if v81 == int32(0) {
																v115 = v10
																return v115
															} else {
																v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
																if l2 == int32(0) {
																	v115 = v84
																	return v115
																} else {
																	if l3 <= int32(0) {
																		return int32(0)
																	} else {
																		v94 = v84 + int32(1)
																		if base.Ui32(l3) <= base.Ui32(v94) {
																			v96 = int32(-1)
																		} else {
																			v96 = int32(0)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
																		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																		v104 = v98&l3 | v94&(v100^int32(-1))
																		v106 = v104 - int32(1)
																		if v104 <= int32(0) {
																			v115 = v106
																		} else {
																			if v106 != 0 {
																				base.MemoryCopy(m, l2, v81, v106)
																			} else {
																			}
																			v111 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
																			v115 = v106
																		}
																		return v115
																	}
																}
															}
														}
													} else {
														v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4)))
														if l1 == v63 {
															v77 = l0 + int32(836)
															v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
															if v78 == int32(0) {
																v115 = v10
																return v115
															} else {
																v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
																if v81 == int32(0) {
																	v115 = v10
																	return v115
																} else {
																	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
																	if l2 == int32(0) {
																		v115 = v84
																		return v115
																	} else {
																		if l3 <= int32(0) {
																			return int32(0)
																		} else {
																			v94 = v84 + int32(1)
																			if base.Ui32(l3) <= base.Ui32(v94) {
																				v96 = int32(-1)
																			} else {
																				v96 = int32(0)
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
																			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																			v104 = v98&l3 | v94&(v100^int32(-1))
																			v106 = v104 - int32(1)
																			if v104 <= int32(0) {
																				v115 = v106
																			} else {
																				if v106 != 0 {
																					base.MemoryCopy(m, l2, v81, v106)
																				} else {
																				}
																				v111 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
																				v115 = v106
																			}
																			return v115
																		}
																	}
																}
															}
														} else {
															v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 864, 4)))
															if l1 == v67 {
																v77 = l0 + int32(856)
																v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
																if v78 == int32(0) {
																	v115 = v10
																	return v115
																} else {
																	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
																	if v81 == int32(0) {
																		v115 = v10
																		return v115
																	} else {
																		v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
																		if l2 == int32(0) {
																			v115 = v84
																			return v115
																		} else {
																			if l3 <= int32(0) {
																				return int32(0)
																			} else {
																				v94 = v84 + int32(1)
																				if base.Ui32(l3) <= base.Ui32(v94) {
																					v96 = int32(-1)
																				} else {
																					v96 = int32(0)
																				}
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
																				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																				v104 = v98&l3 | v94&(v100^int32(-1))
																				v106 = v104 - int32(1)
																				if v104 <= int32(0) {
																					v115 = v106
																				} else {
																					if v106 != 0 {
																						base.MemoryCopy(m, l2, v81, v106)
																					} else {
																					}
																					v111 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
																					v115 = v106
																				}
																				return v115
																			}
																		}
																	}
																}
															} else {
																v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
																if l1 == v71 {
																	v77 = l0 + int32(876)
																	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
																	if v78 == int32(0) {
																		v115 = v10
																		return v115
																	} else {
																		v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
																		if v81 == int32(0) {
																			v115 = v10
																			return v115
																		} else {
																			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
																			if l2 == int32(0) {
																				v115 = v84
																				return v115
																			} else {
																				if l3 <= int32(0) {
																					return int32(0)
																				} else {
																					v94 = v84 + int32(1)
																					if base.Ui32(l3) <= base.Ui32(v94) {
																						v96 = int32(-1)
																					} else {
																						v96 = int32(0)
																					}
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
																					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																					v104 = v98&l3 | v94&(v100^int32(-1))
																					v106 = v104 - int32(1)
																					if v104 <= int32(0) {
																						v115 = v106
																					} else {
																						if v106 != 0 {
																							base.MemoryCopy(m, l2, v81, v106)
																						} else {
																						}
																						v111 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
																						v115 = v106
																					}
																					return v115
																				}
																			}
																		}
																	}
																} else {
																	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 904, 4)))
																	if v73 != l1 {
																		v115 = v10
																		return v115
																	} else {
																		v77 = l0 + int32(896)
																		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
																		if v78 == int32(0) {
																			v115 = v10
																			return v115
																		} else {
																			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 4)))
																			if v81 == int32(0) {
																				v115 = v10
																				return v115
																			} else {
																				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4)))
																				if l2 == int32(0) {
																					v115 = v84
																					return v115
																				} else {
																					if l3 <= int32(0) {
																						return int32(0)
																					} else {
																						v94 = v84 + int32(1)
																						if base.Ui32(l3) <= base.Ui32(v94) {
																							v96 = int32(-1)
																						} else {
																							v96 = int32(0)
																						}
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v96
																						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																						v104 = v98&l3 | v94&(v100^int32(-1))
																						v106 = v104 - int32(1)
																						if v104 <= int32(0) {
																							v115 = v106
																						} else {
																							if v106 != 0 {
																								base.MemoryCopy(m, l2, v81, v106)
																							} else {
																							}
																							v111 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v106)), 0, 1))) = uint8(v111)
																							v115 = v106
																						}
																						return v115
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
}
func F_wolfSSL_X509_NAME_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	v3 = F_wolfSSL_Malloc(m, int32(1292))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			if v3 != 0 {
				v11 = int32(0)
				base.MemoryFill(m, v3+int32(8), v11, int32(1280))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = v3 + int32(12)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4))) = v11
			} else {
			}
		} else {
		}
		return v3
	}
}
func F_wolfSSL_X509_PUBKEY_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	v4 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8))) = int64(0)
			v13 = F_wolfSSL_Malloc(m, int32(8))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				if v13 != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = v13
					return v4
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(0)
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
					if v21 != 0 {
						F_wolfSSL_EVP_PKEY_free(m, v21)
						mBase = m.M
						v23 = m.ExcPending
						if v23 != 0 {
							return int32(0)
						} else {
							F_wolfSSL_Free(m, v4)
							mBase = m.M
							v25 = m.ExcPending
							if v25 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					} else {
						F_wolfSSL_Free(m, v4)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					}
				}
			}
		} else {
			return int32(0)
		}
	}
}
func F_wolfSSL_X509_REQ_get_attr_by_NID(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var __phi18 int32
	_ = __phi18
	var v20 int32
	_ = v20
	var __phi20 int32
	_ = __phi20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	v8 = int32(-1)
	if l0 == int32(0) {
		v73 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v73
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	if v11 == int32(0) {
		v73 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = l2 + int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v16 <= v15 {
		v73 = v8
		goto L1
	} else {
		goto L4
	}
L4:
	;
	__phi18 = v15
	__phi20 = l2
	v18 = __phi18
	v20 = __phi20
	goto L5
L5:
	;
	if v20 < int32(0) {
		v44 = v11
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v73 = int32(-1)
	goto L1
L7:
	;
	if v44 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v27 = v18
	v30 = v11
	goto L9
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	if v34 == int32(0) {
		v44 = v34
		goto L7
	} else {
		goto L11
	}
L10:
	;
	v44 = v34
	goto L7
L11:
	;
	v37 = int32(1)
	if base.Ui32(v37) < base.Ui32(v27) {
		v27 = v27 - v37
		v30 = v34
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v67 = v18 + int32(1)
	if v67 != v16 {
		__phi18 = v67
		__phi20 = v18
		v18 = __phi18
		v20 = __phi20
		goto L5
	} else {
		goto L21
	}
L14:
	;
	v51 = v44 + int32(4)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	if v52 != int32(5) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v55 == int32(0) {
		goto L13
	} else {
		goto L18
	}
L16:
	;
	v58 = v51
	goto L17
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v59 == int32(0) {
		goto L13
	} else {
		goto L19
	}
L18:
	;
	v58 = v55
	goto L17
L19:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 56, 4)))
	if v62 != l1 {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	return v18
L21:
	;
	goto L6
}
func F_wolfSSL_X509_REQ_get_extensions(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	v2 = int32(0)
	if l0 == v2 {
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
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	v12 = F_wolfSSL_X509_get_ext_count(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if int32(0) < v12 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v19 = v2
	goto L9
L7:
	;
	goto L8
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v9
	return v31
L9:
	;
	v22 = F_wolfSSL_X509_set_ext(m, l0, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v25 = v19 + int32(1)
	if v12 != v25 {
		v19 = v25
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
}
func F_wolfSSL_X509_STORE_CTX_set_flags(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	if l0 == int32(0) {
	} else {
		if l1&int32(524288) == int32(0) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v9 | int32(524288)
		}
	}
	return
}
func F_wolfSSL_X509_STORE_CTX_set_verify_cb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_X509_STORE_add_cert(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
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
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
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
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int64
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int64
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v274
L2:
	;
	v274 = int32(-1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v274 = int32(-1)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v19 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v274 = int32(-1)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	if v23 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v274 = int32(-1)
	goto L1
L12:
	;
	goto L13
L13:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 760, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2052, 4)))
	if v27 != v28 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	F_wolfSSL_X509_free(m, l1)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L51
	} else {
		goto L108
	}
L15:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v147 != 0 {
		goto L66
	} else {
		goto L67
	}
L16:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 752, 4)))
	if v30 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2044, 4)))
	if v35 != 0 {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v31 != 0 {
		v34 = v30
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v34 = l1 + int32(764)
	goto L17
L21:
	;
	goto L20
L22:
	;
	if v27 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v36 != 0 {
		v39 = v35
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v39 = l1 + int32(2056)
	goto L22
L26:
	;
	goto L25
L27:
	;
	if v91 != 0 {
		goto L15
	} else {
		goto L44
	}
L28:
	;
	v91 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v45 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v82 = F_tolower(m, v80)
	mBase = m.M
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v84 = F_tolower(m, v83)
	mBase = m.M
	v91 = v82 - v84
	goto L27
L32:
	;
	v46 = int32(1)
	v50 = v34 + v46
	v51 = v39
	v52 = v27 - v46
	v53 = v45
	goto L35
L33:
	;
	v72 = v39
	goto L34
L34:
	;
	v78 = v72
	v80 = int32(0)
	goto L31
L35:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if v55 == int32(0) {
		v78 = v51
		v80 = v53
		goto L31
	} else {
		goto L37
	}
L36:
	;
	v72 = v67
	goto L34
L37:
	;
	if v52 == int32(0) {
		v78 = v51
		v80 = v53
		goto L31
	} else {
		goto L38
	}
L38:
	;
	if v53 != v55 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v61 = F_tolower(m, v53)
	mBase = m.M
	v62 = F_tolower(m, v55)
	mBase = m.M
	if v61 != v62 {
		v78 = v51
		v80 = v53
		goto L31
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v64 = int32(1)
	v67 = v51 + v64
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v68 != 0 {
		v50 = v50 + v64
		v51 = v67
		v52 = v52 - v64
		v53 = v68
		goto L35
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	goto L36
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(0)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v94 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 22, 1))))
	if v97&int32(32) != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v102 = int32(1)
	goto L47
L47:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v108 = F_AllocDer(m, v11+int32(8), v105, v106, int32(0))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v100 = int32(5)
	goto L50
L49:
	;
	v100 = int32(1)
	goto L50
L50:
	;
	v102 = v100
	goto L47
L51:
	;
	return int32(0)
L52:
	;
	if v108 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
	if v115 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v127 = v108
	goto L55
L55:
	;
	v128 = int32(1)
	if v127 != v128 {
		goto L60
	} else {
		goto L61
	}
L56:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	base.MemoryCopy(m, v117, v118, v115)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v124 = F_AddCA(m, v120, v11+int32(8), int32(1), v102)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L51
	} else {
		goto L59
	}
L59:
	;
	v127 = v124
	goto L55
L60:
	;
	v274 = int32(-1)
	goto L1
L61:
	;
	goto L62
L62:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v132 == int32(0) {
		v274 = v128
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v139 = base.AtomicRmwAdd32(m, l1+int32(164), int32(0), int32(1))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v141 = F_wolfSSL_sk_X509_push(m, v140, l1)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L51
	} else {
		goto L64
	}
L64:
	;
	if int32(0) < v141 {
		v274 = v128
		goto L1
	} else {
		goto L65
	}
L65:
	;
	goto L14
L66:
	;
	v151 = int32(0)
	v152 = base.AtomicRmwAdd32(m, l1+int32(164), v151, int32(1))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v153 == v151 {
		goto L14
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v225 != 0 {
		goto L91
	} else {
		goto L92
	}
L69:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	if v156 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 20, 4)))
	if v159 == int32(5) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	goto L72
L72:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 12, 4)))
	v170 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L51
	} else {
		goto L77
	}
L73:
	;
	v165 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = v165
	v274 = v165
	goto L1
L74:
	;
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 8))) = v162
	goto L73
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4))) = l1
	goto L73
L77:
	;
	if v170 == int32(0) {
		goto L14
	} else {
		goto L78
	}
L78:
	;
	v174, v174__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v170, int32(0), v174, v174__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 12, 4))) = v168
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 20, 4))) = v181
	if v181 == int32(5) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v188 = int32(1)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = v189 + v188
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 16, 4)))
	if v193 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L80:
	;
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 8))) = v185
	goto L79
L81:
	;
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4))) = l1
	goto L79
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4))) = v208
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 16, 4))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 16, 4))) = v170
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	if v220 <= int32(0) {
		goto L14
	} else {
		goto L90
	}
L84:
	;
	v208 = v180
	v211 = v153
	goto L83
L85:
	;
	goto L86
L86:
	;
	v196 = v180
	v203 = v193
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v196
	v206 = v196 - int32(1)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 16, 4)))
	if v207 != 0 {
		v196 = v206
		v203 = v207
		goto L87
	} else {
		goto L89
	}
L88:
	;
	v208 = v206
	v211 = v203
	goto L83
L89:
	;
	goto L88
L90:
	;
	v274 = v188
	goto L1
L91:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 22, 1))))
	if v228&int32(32) != 0 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	v233 = int32(1)
	goto L93
L93:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v241 = F_AllocDer(m, v11+int32(12), v238, v239, int32(0))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L51
	} else {
		goto L97
	}
L94:
	;
	v231 = int32(5)
	goto L96
L95:
	;
	v231 = int32(1)
	goto L96
L96:
	;
	v233 = v231
	goto L93
L97:
	;
	if v241 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v257 = v241
	goto L100
L99:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 4)))
	if v244 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if v257 == int32(1) {
		goto L105
	} else {
		goto L106
	}
L101:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	base.MemoryCopy(m, v246, v247, v244)
	goto L103
L102:
	;
	goto L103
L103:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v253 = F_AddCA(m, v249, v11+int32(12), int32(1), v233)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L51
	} else {
		goto L104
	}
L104:
	;
	v257 = v253
	goto L100
L105:
	;
	v260 = int32(1)
	goto L107
L106:
	;
	v260 = int32(-1)
	goto L107
L107:
	;
	v274 = v260
	goto L1
L108:
	;
	v274 = int32(-1)
	goto L1
}
func F_wolfSSL_X509_VERIFY_PARAM_lookup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	if l0 == int32(0) {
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
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8448677, 0, 1))))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v11 == int32(0) {
		v34 = v10
		v35 = v11
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v35-v34 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	goto L4
L6:
	;
	if v10 != v11 {
		v34 = v10
		v35 = v11
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v19 = l0 + int32(1)
	v20 = int32(8448678)
	goto L8
L8:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v24 == int32(0) {
		v34 = v23
		v35 = v24
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v34 = v23
	v35 = v24
	goto L5
L10:
	;
	v27 = int32(1)
	if v23 == v24 {
		v19 = v19 + v27
		v20 = v20 + v27
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	return int32(18534896)
L13:
	;
	goto L14
L14:
	;
	v42 = int32(0)
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8527289, 0, 1))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v48 == v42 {
		v71 = v47
		v72 = v48
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v72-v71 != 0 {
		goto L23
	} else {
		goto L24
	}
L16:
	;
	goto L15
L17:
	;
	if v47 != v48 {
		v71 = v47
		v72 = v48
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v56 = l0 + int32(1)
	v57 = int32(8527290)
	goto L19
L19:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v61 == int32(0) {
		v71 = v60
		v72 = v61
		goto L16
	} else {
		goto L21
	}
L20:
	;
	v71 = v60
	v72 = v61
	goto L16
L21:
	;
	v64 = int32(1)
	if v60 == v61 {
		v56 = v56 + v64
		v57 = v57 + v64
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v74 = v42
	goto L25
L24:
	;
	v74 = int32(18535232)
	goto L25
L25:
	;
	return v74
}
func F_wolfSSL_X509_VERIFY_PARAM_set1_ip_asc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	if l0 == int32(0) {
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
	v9 = l0 + int32(284)
	if l1 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v12 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v12)
	return int32(1)
L5:
	;
	goto L6
L6:
	;
	goto L9
L7:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v58)
	return int32(1)
L9:
	;
	goto L10
L10:
	;
	goto L12
L12:
	;
	goto L13
L13:
	;
	v33 = int32(0)
	goto L15
L14:
	;
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v49)
	goto L7
L15:
	;
	v37 = v9 + v33
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v33)), 0, 1))))
	if v39 == int32(0) {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v47 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v44)), 0, 1))) = uint8(v47)
	goto L7
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v39)
	v44 = v33 + int32(1)
	if int32(45) != v44 {
		v33 = v44
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
}
func F_wolfSSL_X509_VERIFY_PARAM_set_flags(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v7 | l1
		return int32(1)
	}
}
func F_wolfSSL_X509_VERIFY_PARAM_set_hostflags(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_X509_cmp_time(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	if l0 == v3 {
		v101 = v3
		m.G0 = v7 + int32(112)
		return v101
	} else {
		if l1 == int32(0) {
			v14 = F_wc_Time(m, int32(0))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = v14
				v21 = v7 + int32(104)
				v24 = F_wolfSSL_ASN1_TIME_to_tm(m, l0, v7+int32(56))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v24 == int32(0) {
						v101 = v3
					} else {
						v29 = v7 + int32(8)
						v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8)))
						v31 = F___secs_to_tm(m, v30, v29)
						mBase = m.M
						if v31 < int32(0) {
							v34 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(61)
							v42 = int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4))) = int32(15921811)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 8))) = int64(0)
							v42 = v29
						}
						if v42 == int32(0) {
							v101 = int32(-337)
						} else {
							v46 = int32(1)
							v49 = v7 + int32(56)
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
							if v55 < v54 {
								v97 = v46
							} else {
								if v54 != v55 {
									v97 = int32(0)
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
									if v59 < v58 {
										v97 = v46
									} else {
										if v58 != v59 {
											v97 = int32(0)
										} else {
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
											if v63 < v62 {
												v97 = v46
											} else {
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
												if v65 == v66 {
													v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
													v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
													if v69 < v68 {
														v97 = v46
													} else {
														v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
														v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
														if v71 != v72 {
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
															v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
															if v80 != v81 {
																v97 = int32(0)
															} else {
																v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
																v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
																if v83 != v84 {
																	v97 = int32(0)
																} else {
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																	if v86 != v87 {
																		v97 = int32(0)
																	} else {
																		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																		if v90 < v89 {
																			v97 = v46
																		} else {
																			v97 = int32(0)
																		}
																	}
																}
															}
														} else {
															v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
															v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
															if v74 != v75 {
																v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
																v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
																if v80 != v81 {
																	v97 = int32(0)
																} else {
																	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
																	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
																	if v83 != v84 {
																		v97 = int32(0)
																	} else {
																		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																		if v86 != v87 {
																			v97 = int32(0)
																		} else {
																			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																			if v90 < v89 {
																				v97 = v46
																			} else {
																				v97 = int32(0)
																			}
																		}
																	}
																}
															} else {
																v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																if v78 < v77 {
																	v97 = v46
																} else {
																	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
																	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
																	if v80 != v81 {
																		v97 = int32(0)
																	} else {
																		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
																		v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
																		if v83 != v84 {
																			v97 = int32(0)
																		} else {
																			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																			if v86 != v87 {
																				v97 = int32(0)
																			} else {
																				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																				if v90 < v89 {
																					v97 = v46
																				} else {
																					v97 = int32(0)
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
													if v71 != v72 {
														v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
														if v80 != v81 {
															v97 = int32(0)
														} else {
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
															v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
															if v83 != v84 {
																v97 = int32(0)
															} else {
																v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																if v86 != v87 {
																	v97 = int32(0)
																} else {
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																	if v90 < v89 {
																		v97 = v46
																	} else {
																		v97 = int32(0)
																	}
																}
															}
														}
													} else {
														v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
														v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
														if v74 != v75 {
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
															v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
															if v80 != v81 {
																v97 = int32(0)
															} else {
																v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
																v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
																if v83 != v84 {
																	v97 = int32(0)
																} else {
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																	if v86 != v87 {
																		v97 = int32(0)
																	} else {
																		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																		if v90 < v89 {
																			v97 = v46
																		} else {
																			v97 = int32(0)
																		}
																	}
																}
															}
														} else {
															v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
															v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
															if v78 < v77 {
																v97 = v46
															} else {
																v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
																v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
																if v80 != v81 {
																	v97 = int32(0)
																} else {
																	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
																	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
																	if v83 != v84 {
																		v97 = int32(0)
																	} else {
																		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																		if v86 != v87 {
																			v97 = int32(0)
																		} else {
																			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																			if v90 < v89 {
																				v97 = v46
																			} else {
																				v97 = int32(0)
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
							if v97 != 0 {
								v98 = v46
							} else {
								v98 = int32(-1)
							}
							v101 = v98
						}
					}
					m.G0 = v7 + int32(112)
					return v101
				}
			}
		} else {
			v21 = l1
			v24 = F_wolfSSL_ASN1_TIME_to_tm(m, l0, v7+int32(56))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v24 == int32(0) {
					v101 = v3
				} else {
					v29 = v7 + int32(8)
					v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8)))
					v31 = F___secs_to_tm(m, v30, v29)
					mBase = m.M
					if v31 < int32(0) {
						v34 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(61)
						v42 = int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4))) = int32(15921811)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 8))) = int64(0)
						v42 = v29
					}
					if v42 == int32(0) {
						v101 = int32(-337)
					} else {
						v46 = int32(1)
						v49 = v7 + int32(56)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
						if v55 < v54 {
							v97 = v46
						} else {
							if v54 != v55 {
								v97 = int32(0)
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
								if v59 < v58 {
									v97 = v46
								} else {
									if v58 != v59 {
										v97 = int32(0)
									} else {
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
										if v63 < v62 {
											v97 = v46
										} else {
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
											if v65 == v66 {
												v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
												v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
												if v69 < v68 {
													v97 = v46
												} else {
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
													if v71 != v72 {
														v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
														if v80 != v81 {
															v97 = int32(0)
														} else {
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
															v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
															if v83 != v84 {
																v97 = int32(0)
															} else {
																v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																if v86 != v87 {
																	v97 = int32(0)
																} else {
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																	if v90 < v89 {
																		v97 = v46
																	} else {
																		v97 = int32(0)
																	}
																}
															}
														}
													} else {
														v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
														v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
														if v74 != v75 {
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
															v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
															if v80 != v81 {
																v97 = int32(0)
															} else {
																v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
																v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
																if v83 != v84 {
																	v97 = int32(0)
																} else {
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																	if v86 != v87 {
																		v97 = int32(0)
																	} else {
																		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																		if v90 < v89 {
																			v97 = v46
																		} else {
																			v97 = int32(0)
																		}
																	}
																}
															}
														} else {
															v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
															v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
															if v78 < v77 {
																v97 = v46
															} else {
																v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
																v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
																if v80 != v81 {
																	v97 = int32(0)
																} else {
																	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
																	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
																	if v83 != v84 {
																		v97 = int32(0)
																	} else {
																		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																		if v86 != v87 {
																			v97 = int32(0)
																		} else {
																			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																			if v90 < v89 {
																				v97 = v46
																			} else {
																				v97 = int32(0)
																			}
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
												if v71 != v72 {
													v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
													if v80 != v81 {
														v97 = int32(0)
													} else {
														v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
														v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
														if v83 != v84 {
															v97 = int32(0)
														} else {
															v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
															v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
															if v86 != v87 {
																v97 = int32(0)
															} else {
																v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																if v90 < v89 {
																	v97 = v46
																} else {
																	v97 = int32(0)
																}
															}
														}
													}
												} else {
													v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
													v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
													if v74 != v75 {
														v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
														if v80 != v81 {
															v97 = int32(0)
														} else {
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
															v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
															if v83 != v84 {
																v97 = int32(0)
															} else {
																v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																if v86 != v87 {
																	v97 = int32(0)
																} else {
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																	if v90 < v89 {
																		v97 = v46
																	} else {
																		v97 = int32(0)
																	}
																}
															}
														}
													} else {
														v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
														v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
														if v78 < v77 {
															v97 = v46
														} else {
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
															v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
															if v80 != v81 {
																v97 = int32(0)
															} else {
																v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
																v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
																if v83 != v84 {
																	v97 = int32(0)
																} else {
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
																	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
																	if v86 != v87 {
																		v97 = int32(0)
																	} else {
																		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
																		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
																		if v90 < v89 {
																			v97 = v46
																		} else {
																			v97 = int32(0)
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
						if v97 != 0 {
							v98 = v46
						} else {
							v98 = int32(-1)
						}
						v101 = v98
					}
				}
				m.G0 = v7 + int32(112)
				return v101
			}
		}
	}
}
func F_wolfSSL_X509_get1_ocsp(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
		v9 = F_x509_get1_aia_by_method(m, l0, int32(70320430), v7, v8)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v9
		}
	}
}
func F_wolfSSL_X509_get_X509_PUBKEY(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	if l0 != 0 {
		v5 = l0 + int32(3344)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wolfSSL_X509_get_ext(m *base.Module, l0 int32, l1 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = F_wolfSSL_X509_set_ext(m, l0, l1)
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			return v7
		}
	}
}
func F_wolfSSL_X509_get_extended_key_usage(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 1))))
		v8 = int32(1)
		v10 = int32(8)
		v17 = int32(base.Ui32(v7) >> (uint(v8) % 32))
		return v7&v8<<(uint(v10)%32) | (int32(base.Ui32(v7)>>(uint(int32(2))%32))&int32(4) | (v17&int32(32) | (v7<<(uint(v8)%32)&int32(64) | v7&v10)) | v17&int32(3))
	}
}
func F_wolfSSL_X509_get_issuer_name(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	if l0 != 0 {
		v5 = l0 + int32(752)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wolfSSL_X509_get_next_altname(m *base.Module, l0 int32) int32 {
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
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v2 = int32(0)
	if l0 == v2 {
		v15 = v2
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		if v6 == int32(0) {
			v15 = v2
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			if v9 == int32(0) {
				v15 = v2
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v13
				v15 = v12
			}
		}
	}
	return v15
}
func F_wolfSSL_X509_get_signature(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	v6 = int32(-1)
	if l0 == int32(0) {
		v21 = v6
	} else {
		if l2 == int32(0) {
			v21 = v6
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			if l1 != 0 {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v12 < v11 {
					v21 = v6
				} else {
					if l1 != 0 {
						if v11 != 0 {
							v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
							base.MemoryCopy(m, l1, v14, v11)
						} else {
						}
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						v17 = v16
					} else {
						v17 = v11
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v17
					v21 = int32(1)
				}
			} else {
				if l1 != 0 {
					if v11 != 0 {
						v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
						base.MemoryCopy(m, l1, v14, v11)
					} else {
					}
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					v17 = v16
				} else {
					v17 = v11
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v17
				v21 = int32(1)
			}
		}
	}
	return v21
}
func F_wolfSSL_X509_get_signature_type(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		return v6
	}
}
func F_wolfSSL_X509_get_subjectCN(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	if l0 != 0 {
		v5 = l0 + int32(388)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wolfSSL_X509_notAfter(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v7 int32
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	v2 = int32(0)
	v4, v4__h = 0x0, 0x0
	if l0 == v2 {
		v26 = v2
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		if base.Ui32(int32(30)) < base.Ui32(v7) {
			v26 = v2
		} else {
			v10, v10__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(3388), v10, v10__h)
			base.Simd_p_v128_store(m, l0, int32(3404), v4, v4__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3389, 1))) = uint8(v7)
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3388, 1))) = uint8(v16)
			if v7 != 0 {
				base.MemoryCopy(m, l0+int32(3390), l0-int32(-64), v7)
			} else {
			}
			v26 = l0 + int32(3388)
		}
	}
	return v26
}
func F_wolfSSL_X509_set_notBefore(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24 int32
	_ = v24
	v3 = int32(0)
	if l0 == v3 {
		v24 = v3
	} else {
		if l1 == int32(0) {
			v24 = v3
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if base.Ui32(int32(30)) < base.Ui32(v8) {
				v24 = v3
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v11
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v13
				base.Simd_p_fx227(m, l1, l0)
				v24 = int32(1)
			}
		}
	}
	return v24
}
func F_wolfSSL_X509_set_ns_cert_type(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = l1
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 1))) = uint8(v2)
		return int32(1)
	}
}
func F_wolfSSL_X509_set_pubkey(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	v3 = int32(0)
	if l0 == v3 {
		v185 = v3
		return v185
	} else {
		if l1 == int32(0) {
			v185 = v3
			return v185
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			switch v10 - int32(16) {
			case 0:
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				if v13 == int32(0) {
					v185 = v3
					return v185
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
					if v16 == int32(0) {
						v185 = v3
						return v185
					} else {
						v21 = m.G0
						v23 = v21 - int32(208)
						m.G0 = v23
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = int32(0)
						if v16 != 0 {
							base.MemoryFill(m, v23+int32(16), int32(0), int32(180))
							v32 = int32(8)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 1))) = uint8(v32)
							v34 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 113, 1))) = uint8(v34)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 4))) = int32(15940108)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 1))) = uint8(v32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 164, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 184, 4))) = v16 + int32(2060)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4))) = int32(9)
							v63 = F_SizeASN_Items(m, int32(15940656), v23+int32(16), int32(9), v23+int32(12))
							mBase = m.M
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
							if v63 != 0 {
								v65 = v63
							} else {
								v65 = v64
							}
							v68 = v65
						} else {
							v68 = int32(-173)
						}
						m.G0 = v23 + int32(208)
						if v68 <= int32(0) {
							v185 = v3
							return v185
						} else {
							v74 = F_wolfSSL_Malloc(m, v68)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								if v74 == int32(0) {
									v185 = v3
									return v185
								} else {
									v81 = int32(0)
									v83 = m.G0
									v85 = v83 - int32(208)
									m.G0 = v85
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = v81
									v89 = int32(-173)
									if v16 == v81 {
										v123 = v89
										v124 = v81
									} else {
										if v74 != 0 {
											if v68 < int32(6) {
												v123 = v89
												v124 = int32(0)
											} else {
												v97 = v85 + int32(16)
												base.MemoryFill(m, v97, int32(0), int32(180))
												v101 = int32(8)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 172, 1))) = uint8(v101)
												v103 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 113, 1))) = uint8(v103)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 64, 4))) = int32(15940108)
												v107 = int32(9)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 68, 4))) = v107
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 192, 1))) = uint8(v101)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 164, 4))) = v16
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 184, 4))) = v16 + int32(2060)
												v121 = F_SizeASN_Items(m, int32(15940656), v97, v107, v85+int32(12))
												mBase = m.M
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
												v123 = v121
												v124 = v122
											}
										} else {
											v97 = v85 + int32(16)
											base.MemoryFill(m, v97, int32(0), int32(180))
											v101 = int32(8)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 172, 1))) = uint8(v101)
											v103 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 113, 1))) = uint8(v103)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 64, 4))) = int32(15940108)
											v107 = int32(9)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 68, 4))) = v107
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 192, 1))) = uint8(v101)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 164, 4))) = v16
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 184, 4))) = v16 + int32(2060)
											v121 = F_SizeASN_Items(m, int32(15940656), v97, v107, v85+int32(12))
											mBase = m.M
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
											v123 = v121
											v124 = v122
										}
									}
									if base.Ui32(v68) < base.Ui32(v124) {
										v128 = int32(-132)
									} else {
										v128 = int32(0)
									}
									if v123 != 0 {
										v129 = v123
									} else {
										v129 = v128
									}
									if v74 != 0 {
										v130 = v129
									} else {
										v130 = v123
									}
									if v74 == int32(0) {
									} else {
										if v130 != 0 {
										} else {
											v137 = F_SetASN_Items(m, int32(15940656), v85+int32(16), int32(9), v74)
											mBase = m.M
										}
									}
									m.G0 = v85 + int32(208)
									if v130 != 0 {
										v141 = v130
									} else {
										v141 = v124
									}
									if int32(0) < v141 {
										v171 = v141
										v172 = v74
										v174 = int32(2025223203)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v174
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
										if v176 != 0 {
											F_wolfSSL_Free(m, v176)
											mBase = m.M
											v178 = m.ExcPending
											if v178 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v171
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v172
												v185 = int32(1)
												return v185
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v171
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v172
											v185 = int32(1)
											return v185
										}
									} else {
										F_wolfSSL_Free(m, v74)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									}
								}
							}
						}
					}
				}
			default:
				v185 = v3
				return v185
			case 2:
				v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				if v148 == int32(0) {
					v185 = v3
					return v185
				} else {
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 12, 4)))
					if v151 == int32(0) {
						v185 = v3
						return v185
					} else {
						v155 = int32(0)
						v158 = F_SetEccPublicKey(m, v155, v151, v155, int32(1), v155)
						mBase = m.M
						if v158 <= int32(0) {
							v185 = v3
							return v185
						} else {
							v161 = F_wolfSSL_Malloc(m, v158)
							mBase = m.M
							v162 = m.ExcPending
							if v162 != 0 {
								return int32(0)
							} else {
								if v161 == int32(0) {
									v185 = v3
									return v185
								} else {
									v167 = F_SetEccPublicKey(m, v161, v151, v158, int32(1), int32(0))
									mBase = m.M
									if v167 <= int32(0) {
										F_wolfSSL_Free(m, v161)
										mBase = m.M
										v188 = m.ExcPending
										if v188 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										v171 = v167
										v172 = v161
										v174 = int32(826901527)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v174
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
										if v176 != 0 {
											F_wolfSSL_Free(m, v176)
											mBase = m.M
											v178 = m.ExcPending
											if v178 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v171
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v172
												v185 = int32(1)
												return v185
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v171
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v172
											v185 = int32(1)
											return v185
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
func F_wolfSSL_X509_sign(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v654, v654__h uint64
	_, _ = v654, v654__h
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v15 = F_wolfSSL_Malloc(m, int32(4096))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(4096)
		if l0 == int32(0) {
			v735 = v4
			if v15 != 0 {
				F_wolfSSL_Free(m, v15)
				mBase = m.M
				v740 = m.ExcPending
				if v740 != 0 {
					return int32(0)
				} else {
					m.G0 = v12 + int32(32)
					return v735
				}
			} else {
				m.G0 = v12 + int32(32)
				return v735
			}
		} else {
			if l1 == int32(0) {
				v735 = v4
				if v15 != 0 {
					F_wolfSSL_Free(m, v15)
					mBase = m.M
					v740 = m.ExcPending
					if v740 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(32)
						return v735
					}
				} else {
					m.G0 = v12 + int32(32)
					return v735
				}
			} else {
				if l2 == int32(0) {
					v735 = v4
					if v15 != 0 {
						F_wolfSSL_Free(m, v15)
						mBase = m.M
						v740 = m.ExcPending
						if v740 != 0 {
							return int32(0)
						} else {
							m.G0 = v12 + int32(32)
							return v735
						}
					} else {
						m.G0 = v12 + int32(32)
						return v735
					}
				} else {
					v28 = v12 + int32(16)
					v29 = int32(0)
					v32 = F_strlen(m, l2)
					mBase = m.M
					if base.Ui32(v32) < base.Ui32(int32(3)) {
						v87 = v29
					} else {
						v35 = int32(4)
						v37 = F_strcmp(m, int32(8800273), l2)
						mBase = m.M
						if v37 == int32(0) {
							v77 = v35
							if v28 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v77
							} else {
							}
							v79 = F_wc_HashGetDigestSize(m, v77)
							mBase = m.M
							v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
						} else {
							v41 = F_strcmp(m, int32(8819077), l2)
							mBase = m.M
							if v41 == int32(0) {
								v77 = v35
								if v28 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v77
								} else {
								}
								v79 = F_wc_HashGetDigestSize(m, v77)
								mBase = m.M
								v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
							} else {
								v45 = F_strcmp(m, int32(8814951), l2)
								mBase = m.M
								if v45 == int32(0) {
									v77 = int32(5)
									if v28 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v77
									} else {
									}
									v79 = F_wc_HashGetDigestSize(m, v77)
									mBase = m.M
									v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
								} else {
									v50 = F_strcmp(m, int32(8812339), l2)
									mBase = m.M
									if v50 == int32(0) {
										v77 = int32(6)
										if v28 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v77
										} else {
										}
										v79 = F_wc_HashGetDigestSize(m, v77)
										mBase = m.M
										v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
									} else {
										v55 = F_strcmp(m, int32(8814540), l2)
										mBase = m.M
										if v55 == int32(0) {
											v77 = int32(7)
											if v28 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v77
											} else {
											}
											v79 = F_wc_HashGetDigestSize(m, v77)
											mBase = m.M
											v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
										} else {
											v60 = F_strcmp(m, int32(8817854), l2)
											mBase = m.M
											if v60 == int32(0) {
												v77 = int32(8)
												if v28 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v77
												} else {
												}
												v79 = F_wc_HashGetDigestSize(m, v77)
												mBase = m.M
												v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
											} else {
												v65 = F_strcmp(m, int32(8814979), l2)
												mBase = m.M
												if v65 == int32(0) {
													v77 = int32(16)
													if v28 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v77
													} else {
													}
													v79 = F_wc_HashGetDigestSize(m, v77)
													mBase = m.M
													v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
												} else {
													v70 = F_strcmp(m, int32(8812438), l2)
													mBase = m.M
													if v70 == int32(0) {
														v77 = int32(17)
														if v28 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v77
														} else {
														}
														v79 = F_wc_HashGetDigestSize(m, v77)
														mBase = m.M
														v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
													} else {
														v75 = F_strcmp(m, int32(8813334), l2)
														mBase = m.M
														if v75 != 0 {
															v87 = v29
														} else {
															v77 = int32(3)
															if v28 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v77
															} else {
															}
															v79 = F_wc_HashGetDigestSize(m, v77)
															mBase = m.M
															v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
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
					if v87 == int32(0) {
						v113 = v4
					} else {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						switch v90 - int32(16) {
						case 0:
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
							v95 = v93 - int32(4)
							if base.Ui32(int32(5)) <= base.Ui32(v95) {
								v113 = v4
							} else {
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95<<(uint(int32(2))%32)+int32(15930880))), 0, 4)))
								v113 = v102
							}
						default:
							v113 = v4
						case 2:
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
							v105 = v103 - int32(4)
							if base.Ui32(int32(5)) <= base.Ui32(v105) {
								v113 = v4
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105<<(uint(int32(2))%32)+int32(15930900))), 0, 4)))
								v113 = v112
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v113
					v119 = F_wolfssl_x509_make_der(m, l0, v15, v12+int32(4), int32(0))
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						return int32(0)
					} else {
						if v119 != int32(1) {
							v735 = v4
							if v15 != 0 {
								F_wolfSSL_Free(m, v15)
								mBase = m.M
								v740 = m.ExcPending
								if v740 != 0 {
									return int32(0)
								} else {
									m.G0 = v12 + int32(32)
									return v735
								}
							} else {
								m.G0 = v12 + int32(32)
								return v735
							}
						} else {
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							v125 = v12 + int32(16)
							v126 = int32(0)
							v129 = F_strlen(m, l2)
							mBase = m.M
							if base.Ui32(v129) < base.Ui32(int32(3)) {
								v184 = v126
							} else {
								v132 = int32(4)
								v134 = F_strcmp(m, int32(8800273), l2)
								mBase = m.M
								if v134 == int32(0) {
									v174 = v132
									if v125 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v174
									} else {
									}
									v176 = F_wc_HashGetDigestSize(m, v174)
									mBase = m.M
									v184 = int32(base.Ui32(v176^int32(-1)) >> (uint(int32(31)) % 32))
								} else {
									v138 = F_strcmp(m, int32(8819077), l2)
									mBase = m.M
									if v138 == int32(0) {
										v174 = v132
										if v125 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v174
										} else {
										}
										v176 = F_wc_HashGetDigestSize(m, v174)
										mBase = m.M
										v184 = int32(base.Ui32(v176^int32(-1)) >> (uint(int32(31)) % 32))
									} else {
										v142 = F_strcmp(m, int32(8814951), l2)
										mBase = m.M
										if v142 == int32(0) {
											v174 = int32(5)
											if v125 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v174
											} else {
											}
											v176 = F_wc_HashGetDigestSize(m, v174)
											mBase = m.M
											v184 = int32(base.Ui32(v176^int32(-1)) >> (uint(int32(31)) % 32))
										} else {
											v147 = F_strcmp(m, int32(8812339), l2)
											mBase = m.M
											if v147 == int32(0) {
												v174 = int32(6)
												if v125 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v174
												} else {
												}
												v176 = F_wc_HashGetDigestSize(m, v174)
												mBase = m.M
												v184 = int32(base.Ui32(v176^int32(-1)) >> (uint(int32(31)) % 32))
											} else {
												v152 = F_strcmp(m, int32(8814540), l2)
												mBase = m.M
												if v152 == int32(0) {
													v174 = int32(7)
													if v125 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v174
													} else {
													}
													v176 = F_wc_HashGetDigestSize(m, v174)
													mBase = m.M
													v184 = int32(base.Ui32(v176^int32(-1)) >> (uint(int32(31)) % 32))
												} else {
													v157 = F_strcmp(m, int32(8817854), l2)
													mBase = m.M
													if v157 == int32(0) {
														v174 = int32(8)
														if v125 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v174
														} else {
														}
														v176 = F_wc_HashGetDigestSize(m, v174)
														mBase = m.M
														v184 = int32(base.Ui32(v176^int32(-1)) >> (uint(int32(31)) % 32))
													} else {
														v162 = F_strcmp(m, int32(8814979), l2)
														mBase = m.M
														if v162 == int32(0) {
															v174 = int32(16)
															if v125 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v174
															} else {
															}
															v176 = F_wc_HashGetDigestSize(m, v174)
															mBase = m.M
															v184 = int32(base.Ui32(v176^int32(-1)) >> (uint(int32(31)) % 32))
														} else {
															v167 = F_strcmp(m, int32(8812438), l2)
															mBase = m.M
															if v167 == int32(0) {
																v174 = int32(17)
																if v125 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v174
																} else {
																}
																v176 = F_wc_HashGetDigestSize(m, v174)
																mBase = m.M
																v184 = int32(base.Ui32(v176^int32(-1)) >> (uint(int32(31)) % 32))
															} else {
																v172 = F_strcmp(m, int32(8813334), l2)
																mBase = m.M
																if v172 != 0 {
																	v184 = v126
																} else {
																	v174 = int32(3)
																	if v125 != 0 {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v174
																	} else {
																	}
																	v176 = F_wc_HashGetDigestSize(m, v174)
																	mBase = m.M
																	v184 = int32(base.Ui32(v176^int32(-1)) >> (uint(int32(31)) % 32))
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
							if v184 == int32(0) {
								v725 = int32(-1)
								v728 = int32(0)
								if v728 < v725 {
									v731 = v725
								} else {
									v731 = v728
								}
								v735 = v731
								if v15 != 0 {
									F_wolfSSL_Free(m, v15)
									mBase = m.M
									v740 = m.ExcPending
									if v740 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(32)
										return v735
									}
								} else {
									m.G0 = v12 + int32(32)
									return v735
								}
							} else {
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								switch v187 - int32(16) {
								case 0:
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
									v204 = v202 - int32(4)
									if base.Ui32(int32(5)) <= base.Ui32(v204) {
										v725 = int32(-1)
										v728 = int32(0)
										if v728 < v725 {
											v731 = v725
										} else {
											v731 = v728
										}
										v735 = v731
										if v15 != 0 {
											F_wolfSSL_Free(m, v15)
											mBase = m.M
											v740 = m.ExcPending
											if v740 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(32)
												return v735
											}
										} else {
											m.G0 = v12 + int32(32)
											return v735
										}
									} else {
										v214 = v204<<(uint(int32(2))%32) + int32(15930880)
										v215 = int32(24)
										v216 = int32(13)
										v217 = int32(36)
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v215)), 0, 4)))
										v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v219)), 0, 4)))
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
										v225 = F_wc_InitRng(m, v12+int32(16))
										mBase = m.M
										v226 = m.ExcPending
										if v226 != 0 {
											return int32(0)
										} else {
											if v225 != 0 {
												v725 = v225
												v728 = int32(0)
												if v728 < v725 {
													v731 = v725
												} else {
													v731 = v728
												}
												v735 = v731
												if v15 != 0 {
													F_wolfSSL_Free(m, v15)
													mBase = m.M
													v740 = m.ExcPending
													if v740 != 0 {
														return int32(0)
													} else {
														m.G0 = v12 + int32(32)
														return v735
													}
												} else {
													m.G0 = v12 + int32(32)
													return v735
												}
											} else {
												v230 = F_wc_SignCert_ex(m, v123, v222, v15, int32(4096), v216, v221, v12+int32(16))
												mBase = m.M
												v231 = m.ExcPending
												if v231 != 0 {
													return int32(0)
												} else {
													v234 = F_wc_FreeRng(m, v12+int32(16))
													mBase = m.M
													v235 = m.ExcPending
													if v235 != 0 {
														return int32(0)
													} else {
														if v230 < int32(0) {
															v725 = v230
															v728 = int32(0)
															if v728 < v725 {
																v731 = v725
															} else {
																v731 = v728
															}
															v735 = v731
															if v15 != 0 {
																F_wolfSSL_Free(m, v15)
																mBase = m.M
																v740 = m.ExcPending
																if v740 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v12 + int32(32)
																	return v735
																}
															} else {
																m.G0 = v12 + int32(32)
																return v735
															}
														} else {
															v238 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v238
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v238
															v243 = v12 + int32(12)
															v255 = int32(-140)
															if v15 == v238 {
																v433 = v255
															} else {
																v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
																v260 = v258 + int32(1)
																if base.Ui32(v230) < base.Ui32(v260) {
																	v433 = v255
																} else {
																	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v258)), 0, 1))))
																	if v263 != int32(48) {
																		v433 = v255
																	} else {
																		v267 = v258 + int32(2)
																		if base.Ui32(v230) < base.Ui32(v267) {
																			v433 = v255
																		} else {
																			v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v260)), 0, 1))))
																			v271 = base.I32_extend8_s(v270)
																			if int32(0) <= v271 {
																				v409 = v270
																				v411 = v267
																				if base.Ui32(v230) < base.Ui32(v409+v411) {
																					v433 = v255
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v409
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v411
																					v433 = v409
																				}
																			} else {
																				v275 = v270 & int32(127)
																				if v271 != int32(-128) {
																					if v275 == int32(1) {
																						v294 = v258 + int32(3)
																						if base.Ui32(v230) < base.Ui32(v294) {
																							v433 = v255
																						} else {
																							v296 = int32(128)
																							v297 = v294
																							v298 = int32(3)
																							v299 = v270 & v298
																							if base.Ui32(v298) <= base.Ui32(v275-int32(1)) {
																								v306 = v270 & int32(124)
																								v309 = v258 + v306 + int32(2)
																								v314 = v306
																								for {
																									v324 = v314 - int32(4)
																									if v324 != 0 {
																										v314 = v324
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v309-int32(4))), 0, 4)))
																								v334 = int32(8)
																								v338 = int32(base.Ui32((v328^base.I32_rotr(v328, int32(16)))&int32(-16711936))>>(uint(v334)%32)) ^ base.I32_rotr(v328, v334)
																								if v299 == int32(0) {
																									v380 = v338
																								} else {
																									v345 = v338
																									v347 = v309
																									v355 = v15 + v347
																									v359 = v345
																									v365 = v299
																									for {
																										v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																										v371 = v368 | v359<<(uint(int32(8))%32)
																										v372 = int32(1)
																										v375 = v365 - v372
																										if v375 != 0 {
																											v355 = v355 + v372
																											v359 = v371
																											v365 = v375
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v380 = v371
																								}
																							} else {
																								v345 = int32(0)
																								v347 = v267
																								v355 = v15 + v347
																								v359 = v345
																								v365 = v299
																								for {
																									v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																									v371 = v368 | v359<<(uint(int32(8))%32)
																									v372 = int32(1)
																									v375 = v365 - v372
																									if v375 != 0 {
																										v355 = v355 + v372
																										v359 = v371
																										v365 = v375
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v380 = v371
																							}
																							v393 = v380
																							v395 = v297
																							v398 = v296
																							if v393 < int32(0) {
																								v433 = v255
																							} else {
																								if base.Ui32(v393) < base.Ui32(v398) {
																									v433 = v255
																								} else {
																									v409 = v393
																									v411 = v395
																									if base.Ui32(v230) < base.Ui32(v409+v411) {
																										v433 = v255
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v409
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v411
																										v433 = v409
																									}
																								}
																							}
																						}
																					} else {
																						if base.Ui32(int32(4)) < base.Ui32(v275) {
																							v433 = v255
																						} else {
																							v288 = int32(1) << (uint(v275<<(uint(int32(3))%32)-int32(8)) % 32)
																							v289 = v267 + v275
																							if base.Ui32(v230) < base.Ui32(v289) {
																								v433 = v255
																							} else {
																								if v275 != 0 {
																									v296 = v288
																									v297 = v289
																									v298 = int32(3)
																									v299 = v270 & v298
																									if base.Ui32(v298) <= base.Ui32(v275-int32(1)) {
																										v306 = v270 & int32(124)
																										v309 = v258 + v306 + int32(2)
																										v314 = v306
																										for {
																											v324 = v314 - int32(4)
																											if v324 != 0 {
																												v314 = v324
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v309-int32(4))), 0, 4)))
																										v334 = int32(8)
																										v338 = int32(base.Ui32((v328^base.I32_rotr(v328, int32(16)))&int32(-16711936))>>(uint(v334)%32)) ^ base.I32_rotr(v328, v334)
																										if v299 == int32(0) {
																											v380 = v338
																										} else {
																											v345 = v338
																											v347 = v309
																											v355 = v15 + v347
																											v359 = v345
																											v365 = v299
																											for {
																												v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																												v371 = v368 | v359<<(uint(int32(8))%32)
																												v372 = int32(1)
																												v375 = v365 - v372
																												if v375 != 0 {
																													v355 = v355 + v372
																													v359 = v371
																													v365 = v375
																													continue
																												} else {
																													break
																												}
																												break
																											}
																											v380 = v371
																										}
																									} else {
																										v345 = int32(0)
																										v347 = v267
																										v355 = v15 + v347
																										v359 = v345
																										v365 = v299
																										for {
																											v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																											v371 = v368 | v359<<(uint(int32(8))%32)
																											v372 = int32(1)
																											v375 = v365 - v372
																											if v375 != 0 {
																												v355 = v355 + v372
																												v359 = v371
																												v365 = v375
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v380 = v371
																									}
																									v393 = v380
																									v395 = v297
																									v398 = v296
																								} else {
																									v393 = int32(0)
																									v395 = v267
																									v398 = v288
																								}
																								if v393 < int32(0) {
																									v433 = v255
																								} else {
																									if base.Ui32(v393) < base.Ui32(v398) {
																										v433 = v255
																									} else {
																										v409 = v393
																										v411 = v395
																										if base.Ui32(v230) < base.Ui32(v409+v411) {
																											v433 = v255
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v409
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v411
																											v433 = v409
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v288 = v238
																					v289 = v267 + v275
																					if base.Ui32(v230) < base.Ui32(v289) {
																						v433 = v255
																					} else {
																						if v275 != 0 {
																							v296 = v288
																							v297 = v289
																							v298 = int32(3)
																							v299 = v270 & v298
																							if base.Ui32(v298) <= base.Ui32(v275-int32(1)) {
																								v306 = v270 & int32(124)
																								v309 = v258 + v306 + int32(2)
																								v314 = v306
																								for {
																									v324 = v314 - int32(4)
																									if v324 != 0 {
																										v314 = v324
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v309-int32(4))), 0, 4)))
																								v334 = int32(8)
																								v338 = int32(base.Ui32((v328^base.I32_rotr(v328, int32(16)))&int32(-16711936))>>(uint(v334)%32)) ^ base.I32_rotr(v328, v334)
																								if v299 == int32(0) {
																									v380 = v338
																								} else {
																									v345 = v338
																									v347 = v309
																									v355 = v15 + v347
																									v359 = v345
																									v365 = v299
																									for {
																										v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																										v371 = v368 | v359<<(uint(int32(8))%32)
																										v372 = int32(1)
																										v375 = v365 - v372
																										if v375 != 0 {
																											v355 = v355 + v372
																											v359 = v371
																											v365 = v375
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v380 = v371
																								}
																							} else {
																								v345 = int32(0)
																								v347 = v267
																								v355 = v15 + v347
																								v359 = v345
																								v365 = v299
																								for {
																									v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																									v371 = v368 | v359<<(uint(int32(8))%32)
																									v372 = int32(1)
																									v375 = v365 - v372
																									if v375 != 0 {
																										v355 = v355 + v372
																										v359 = v371
																										v365 = v375
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v380 = v371
																							}
																							v393 = v380
																							v395 = v297
																							v398 = v296
																						} else {
																							v393 = int32(0)
																							v395 = v267
																							v398 = v288
																						}
																						if v393 < int32(0) {
																							v433 = v255
																						} else {
																							if base.Ui32(v393) < base.Ui32(v398) {
																								v433 = v255
																							} else {
																								v409 = v393
																								v411 = v395
																								if base.Ui32(v230) < base.Ui32(v409+v411) {
																									v433 = v255
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v409
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v411
																									v433 = v409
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
															if v433 < int32(0) {
																v725 = int32(-1)
																v728 = int32(0)
																if v728 < v725 {
																	v731 = v725
																} else {
																	v731 = v728
																}
																v735 = v731
																if v15 != 0 {
																	F_wolfSSL_Free(m, v15)
																	mBase = m.M
																	v740 = m.ExcPending
																	if v740 != 0 {
																		return int32(0)
																	} else {
																		m.G0 = v12 + int32(32)
																		return v735
																	}
																} else {
																	m.G0 = v12 + int32(32)
																	return v735
																}
															} else {
																v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v437 + v123
																v441 = v12 + int32(12)
																v444 = int32(0)
																v453 = int32(-140)
																if v15 == v444 {
																	v631 = v453
																} else {
																	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
																	v458 = v456 + int32(1)
																	if base.Ui32(v230) < base.Ui32(v458) {
																		v631 = v453
																	} else {
																		v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v456)), 0, 1))))
																		if v461 != int32(48) {
																			v631 = v453
																		} else {
																			v465 = v456 + int32(2)
																			if base.Ui32(v230) < base.Ui32(v465) {
																				v631 = v453
																			} else {
																				v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v458)), 0, 1))))
																				v469 = base.I32_extend8_s(v468)
																				if int32(0) <= v469 {
																					v607 = v468
																					v609 = v465
																					if base.Ui32(v230) < base.Ui32(v607+v609) {
																						v631 = v453
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v607
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v609
																						v631 = v607
																					}
																				} else {
																					v473 = v468 & int32(127)
																					if v469 != int32(-128) {
																						if v473 == int32(1) {
																							v492 = v456 + int32(3)
																							if base.Ui32(v230) < base.Ui32(v492) {
																								v631 = v453
																							} else {
																								v494 = int32(128)
																								v495 = v492
																								v496 = int32(3)
																								v497 = v468 & v496
																								if base.Ui32(v496) <= base.Ui32(v473-int32(1)) {
																									v504 = v468 & int32(124)
																									v507 = v456 + v504 + int32(2)
																									v512 = v504
																									for {
																										v522 = v512 - int32(4)
																										if v522 != 0 {
																											v512 = v522
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v507-int32(4))), 0, 4)))
																									v532 = int32(8)
																									v536 = int32(base.Ui32((v526^base.I32_rotr(v526, int32(16)))&int32(-16711936))>>(uint(v532)%32)) ^ base.I32_rotr(v526, v532)
																									if v497 == int32(0) {
																										v578 = v536
																									} else {
																										v543 = v536
																										v545 = v507
																										v553 = v15 + v545
																										v557 = v543
																										v563 = v497
																										for {
																											v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																											v569 = v566 | v557<<(uint(int32(8))%32)
																											v570 = int32(1)
																											v573 = v563 - v570
																											if v573 != 0 {
																												v553 = v553 + v570
																												v557 = v569
																												v563 = v573
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v578 = v569
																									}
																								} else {
																									v543 = int32(0)
																									v545 = v465
																									v553 = v15 + v545
																									v557 = v543
																									v563 = v497
																									for {
																										v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																										v569 = v566 | v557<<(uint(int32(8))%32)
																										v570 = int32(1)
																										v573 = v563 - v570
																										if v573 != 0 {
																											v553 = v553 + v570
																											v557 = v569
																											v563 = v573
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v578 = v569
																								}
																								v591 = v578
																								v593 = v495
																								v596 = v494
																								if v591 < int32(0) {
																									v631 = v453
																								} else {
																									if base.Ui32(v591) < base.Ui32(v596) {
																										v631 = v453
																									} else {
																										v607 = v591
																										v609 = v593
																										if base.Ui32(v230) < base.Ui32(v607+v609) {
																											v631 = v453
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v607
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v609
																											v631 = v607
																										}
																									}
																								}
																							}
																						} else {
																							if base.Ui32(int32(4)) < base.Ui32(v473) {
																								v631 = v453
																							} else {
																								v486 = int32(1) << (uint(v473<<(uint(int32(3))%32)-int32(8)) % 32)
																								v487 = v465 + v473
																								if base.Ui32(v230) < base.Ui32(v487) {
																									v631 = v453
																								} else {
																									if v473 != 0 {
																										v494 = v486
																										v495 = v487
																										v496 = int32(3)
																										v497 = v468 & v496
																										if base.Ui32(v496) <= base.Ui32(v473-int32(1)) {
																											v504 = v468 & int32(124)
																											v507 = v456 + v504 + int32(2)
																											v512 = v504
																											for {
																												v522 = v512 - int32(4)
																												if v522 != 0 {
																													v512 = v522
																													continue
																												} else {
																													break
																												}
																												break
																											}
																											v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v507-int32(4))), 0, 4)))
																											v532 = int32(8)
																											v536 = int32(base.Ui32((v526^base.I32_rotr(v526, int32(16)))&int32(-16711936))>>(uint(v532)%32)) ^ base.I32_rotr(v526, v532)
																											if v497 == int32(0) {
																												v578 = v536
																											} else {
																												v543 = v536
																												v545 = v507
																												v553 = v15 + v545
																												v557 = v543
																												v563 = v497
																												for {
																													v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																													v569 = v566 | v557<<(uint(int32(8))%32)
																													v570 = int32(1)
																													v573 = v563 - v570
																													if v573 != 0 {
																														v553 = v553 + v570
																														v557 = v569
																														v563 = v573
																														continue
																													} else {
																														break
																													}
																													break
																												}
																												v578 = v569
																											}
																										} else {
																											v543 = int32(0)
																											v545 = v465
																											v553 = v15 + v545
																											v557 = v543
																											v563 = v497
																											for {
																												v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																												v569 = v566 | v557<<(uint(int32(8))%32)
																												v570 = int32(1)
																												v573 = v563 - v570
																												if v573 != 0 {
																													v553 = v553 + v570
																													v557 = v569
																													v563 = v573
																													continue
																												} else {
																													break
																												}
																												break
																											}
																											v578 = v569
																										}
																										v591 = v578
																										v593 = v495
																										v596 = v494
																									} else {
																										v591 = int32(0)
																										v593 = v465
																										v596 = v486
																									}
																									if v591 < int32(0) {
																										v631 = v453
																									} else {
																										if base.Ui32(v591) < base.Ui32(v596) {
																											v631 = v453
																										} else {
																											v607 = v591
																											v609 = v593
																											if base.Ui32(v230) < base.Ui32(v607+v609) {
																												v631 = v453
																											} else {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v607
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v609
																												v631 = v607
																											}
																										}
																									}
																								}
																							}
																						}
																					} else {
																						v486 = v444
																						v487 = v465 + v473
																						if base.Ui32(v230) < base.Ui32(v487) {
																							v631 = v453
																						} else {
																							if v473 != 0 {
																								v494 = v486
																								v495 = v487
																								v496 = int32(3)
																								v497 = v468 & v496
																								if base.Ui32(v496) <= base.Ui32(v473-int32(1)) {
																									v504 = v468 & int32(124)
																									v507 = v456 + v504 + int32(2)
																									v512 = v504
																									for {
																										v522 = v512 - int32(4)
																										if v522 != 0 {
																											v512 = v522
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v507-int32(4))), 0, 4)))
																									v532 = int32(8)
																									v536 = int32(base.Ui32((v526^base.I32_rotr(v526, int32(16)))&int32(-16711936))>>(uint(v532)%32)) ^ base.I32_rotr(v526, v532)
																									if v497 == int32(0) {
																										v578 = v536
																									} else {
																										v543 = v536
																										v545 = v507
																										v553 = v15 + v545
																										v557 = v543
																										v563 = v497
																										for {
																											v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																											v569 = v566 | v557<<(uint(int32(8))%32)
																											v570 = int32(1)
																											v573 = v563 - v570
																											if v573 != 0 {
																												v553 = v553 + v570
																												v557 = v569
																												v563 = v573
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v578 = v569
																									}
																								} else {
																									v543 = int32(0)
																									v545 = v465
																									v553 = v15 + v545
																									v557 = v543
																									v563 = v497
																									for {
																										v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																										v569 = v566 | v557<<(uint(int32(8))%32)
																										v570 = int32(1)
																										v573 = v563 - v570
																										if v573 != 0 {
																											v553 = v553 + v570
																											v557 = v569
																											v563 = v573
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v578 = v569
																								}
																								v591 = v578
																								v593 = v495
																								v596 = v494
																							} else {
																								v591 = int32(0)
																								v593 = v465
																								v596 = v486
																							}
																							if v591 < int32(0) {
																								v631 = v453
																							} else {
																								if base.Ui32(v591) < base.Ui32(v596) {
																									v631 = v453
																								} else {
																									v607 = v591
																									v609 = v593
																									if base.Ui32(v230) < base.Ui32(v607+v609) {
																										v631 = v453
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v607
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v609
																										v631 = v607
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
																if v631 < int32(0) {
																	v725 = int32(-1)
																	v728 = int32(0)
																	if v728 < v725 {
																		v731 = v725
																	} else {
																		v731 = v728
																	}
																	v735 = v731
																	if v15 != 0 {
																		F_wolfSSL_Free(m, v15)
																		mBase = m.M
																		v740 = m.ExcPending
																		if v740 != 0 {
																			return int32(0)
																		} else {
																			m.G0 = v12 + int32(32)
																			return v735
																		}
																	} else {
																		m.G0 = v12 + int32(32)
																		return v735
																	}
																} else {
																	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v635 + v636
																	v642 = v12 + int32(8)
																	v643 = int32(0)
																	v646 = m.G0
																	v648 = v646 - int32(32)
																	m.G0 = v648
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 24, 4))) = v643
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 16, 8))) = int64(0)
																	v654, v654__h = 0x0, 0x0
																	base.Simd_p_v128_store(m, v648, v643, v654, v654__h)
																	v660 = F_GetASN_Items(m, int32(15939932), v648, int32(1), v643, v15, v12+int32(12), v230)
																	mBase = m.M
																	if v660 != 0 {
																		v676 = v660
																	} else {
																		v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 8, 4)))
																		v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661-int32(1))), 0, 1))))
																		if v642 != 0 {
																			v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 12, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 4))) = v669
																		} else {
																		}
																		v676 = int32(0)
																	}
																	m.G0 = v648 + int32(32)
																	if v676 != 0 {
																		v725 = int32(-1)
																		v728 = int32(0)
																		if v728 < v725 {
																			v731 = v725
																		} else {
																			v731 = v728
																		}
																		v735 = v731
																		if v15 != 0 {
																			F_wolfSSL_Free(m, v15)
																			mBase = m.M
																			v740 = m.ExcPending
																			if v740 != 0 {
																				return int32(0)
																			} else {
																				m.G0 = v12 + int32(32)
																				return v735
																			}
																		} else {
																			m.G0 = v12 + int32(32)
																			return v735
																		}
																	} else {
																		v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																		v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																		if v680+v681 != v230 {
																			v725 = int32(-1)
																			v728 = int32(0)
																			if v728 < v725 {
																				v731 = v725
																			} else {
																				v731 = v728
																			}
																			v735 = v731
																			if v15 != 0 {
																				F_wolfSSL_Free(m, v15)
																				mBase = m.M
																				v740 = m.ExcPending
																				if v740 != 0 {
																					return int32(0)
																				} else {
																					m.G0 = v12 + int32(32)
																					return v735
																				}
																			} else {
																				m.G0 = v12 + int32(32)
																				return v735
																			}
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(0)
																			v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
																			if v686 != 0 {
																				F_wolfSSL_Free(m, v686)
																				mBase = m.M
																				v688 = m.ExcPending
																				if v688 != 0 {
																					return int32(0)
																				} else {
																					v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																					v690 = v689
																					v691 = F_wolfSSL_Malloc(m, v690)
																					mBase = m.M
																					v692 = m.ExcPending
																					if v692 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v691
																						if v691 == int32(0) {
																							v725 = int32(-1)
																							v728 = int32(0)
																							if v728 < v725 {
																								v731 = v725
																							} else {
																								v731 = v728
																							}
																							v735 = v731
																							if v15 != 0 {
																								F_wolfSSL_Free(m, v15)
																								mBase = m.M
																								v740 = m.ExcPending
																								if v740 != 0 {
																									return int32(0)
																								} else {
																									m.G0 = v12 + int32(32)
																									return v735
																								}
																							} else {
																								m.G0 = v12 + int32(32)
																								return v735
																							}
																						} else {
																							v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																							if v696 != 0 {
																								v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																								base.MemoryCopy(m, v691, v15+v697, v696)
																							} else {
																							}
																							v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v700
																							v703 = l0 + int32(152)
																							F_FreeDer(m, v703)
																							mBase = m.M
																							v705 = m.ExcPending
																							if v705 != 0 {
																								return int32(0)
																							} else {
																								v707 = int32(0)
																								v709 = F_AllocDer(m, v703, v230, v707, v707)
																								mBase = m.M
																								v710 = m.ExcPending
																								if v710 != 0 {
																									return int32(0)
																								} else {
																									if v709 != 0 {
																										v725 = int32(-1)
																									} else {
																										if v230 != 0 {
																											v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4)))
																											v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4)))
																											base.MemoryCopy(m, v712, v15, v230)
																										} else {
																										}
																										v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4)))
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 8, 4))) = v230
																										v725 = v230
																									}
																									v728 = int32(0)
																									if v728 < v725 {
																										v731 = v725
																									} else {
																										v731 = v728
																									}
																									v735 = v731
																									if v15 != 0 {
																										F_wolfSSL_Free(m, v15)
																										mBase = m.M
																										v740 = m.ExcPending
																										if v740 != 0 {
																											return int32(0)
																										} else {
																											m.G0 = v12 + int32(32)
																											return v735
																										}
																									} else {
																										m.G0 = v12 + int32(32)
																										return v735
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v690 = v680
																				v691 = F_wolfSSL_Malloc(m, v690)
																				mBase = m.M
																				v692 = m.ExcPending
																				if v692 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v691
																					if v691 == int32(0) {
																						v725 = int32(-1)
																						v728 = int32(0)
																						if v728 < v725 {
																							v731 = v725
																						} else {
																							v731 = v728
																						}
																						v735 = v731
																						if v15 != 0 {
																							F_wolfSSL_Free(m, v15)
																							mBase = m.M
																							v740 = m.ExcPending
																							if v740 != 0 {
																								return int32(0)
																							} else {
																								m.G0 = v12 + int32(32)
																								return v735
																							}
																						} else {
																							m.G0 = v12 + int32(32)
																							return v735
																						}
																					} else {
																						v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																						if v696 != 0 {
																							v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																							base.MemoryCopy(m, v691, v15+v697, v696)
																						} else {
																						}
																						v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v700
																						v703 = l0 + int32(152)
																						F_FreeDer(m, v703)
																						mBase = m.M
																						v705 = m.ExcPending
																						if v705 != 0 {
																							return int32(0)
																						} else {
																							v707 = int32(0)
																							v709 = F_AllocDer(m, v703, v230, v707, v707)
																							mBase = m.M
																							v710 = m.ExcPending
																							if v710 != 0 {
																								return int32(0)
																							} else {
																								if v709 != 0 {
																									v725 = int32(-1)
																								} else {
																									if v230 != 0 {
																										v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4)))
																										v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4)))
																										base.MemoryCopy(m, v712, v15, v230)
																									} else {
																									}
																									v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4)))
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 8, 4))) = v230
																									v725 = v230
																								}
																								v728 = int32(0)
																								if v728 < v725 {
																									v731 = v725
																								} else {
																									v731 = v728
																								}
																								v735 = v731
																								if v15 != 0 {
																									F_wolfSSL_Free(m, v15)
																									mBase = m.M
																									v740 = m.ExcPending
																									if v740 != 0 {
																										return int32(0)
																									} else {
																										m.G0 = v12 + int32(32)
																										return v735
																									}
																								} else {
																									m.G0 = v12 + int32(32)
																									return v735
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
								default:
									v725 = int32(-1)
									v728 = int32(0)
									if v728 < v725 {
										v731 = v725
									} else {
										v731 = v728
									}
									v735 = v731
									if v15 != 0 {
										F_wolfSSL_Free(m, v15)
										mBase = m.M
										v740 = m.ExcPending
										if v740 != 0 {
											return int32(0)
										} else {
											m.G0 = v12 + int32(32)
											return v735
										}
									} else {
										m.G0 = v12 + int32(32)
										return v735
									}
								case 2:
									v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
									v192 = v190 - int32(4)
									if base.Ui32(int32(5)) <= base.Ui32(v192) {
										v725 = int32(-1)
										v728 = int32(0)
										if v728 < v725 {
											v731 = v725
										} else {
											v731 = v728
										}
										v735 = v731
										if v15 != 0 {
											F_wolfSSL_Free(m, v15)
											mBase = m.M
											v740 = m.ExcPending
											if v740 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(32)
												return v735
											}
										} else {
											m.G0 = v12 + int32(32)
											return v735
										}
									} else {
										v200 = int32(12)
										v214 = v192<<(uint(int32(2))%32) + int32(15930900)
										v215 = int32(28)
										v216 = v200
										v217 = v200
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v215)), 0, 4)))
										v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v219)), 0, 4)))
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
										v225 = F_wc_InitRng(m, v12+int32(16))
										mBase = m.M
										v226 = m.ExcPending
										if v226 != 0 {
											return int32(0)
										} else {
											if v225 != 0 {
												v725 = v225
												v728 = int32(0)
												if v728 < v725 {
													v731 = v725
												} else {
													v731 = v728
												}
												v735 = v731
												if v15 != 0 {
													F_wolfSSL_Free(m, v15)
													mBase = m.M
													v740 = m.ExcPending
													if v740 != 0 {
														return int32(0)
													} else {
														m.G0 = v12 + int32(32)
														return v735
													}
												} else {
													m.G0 = v12 + int32(32)
													return v735
												}
											} else {
												v230 = F_wc_SignCert_ex(m, v123, v222, v15, int32(4096), v216, v221, v12+int32(16))
												mBase = m.M
												v231 = m.ExcPending
												if v231 != 0 {
													return int32(0)
												} else {
													v234 = F_wc_FreeRng(m, v12+int32(16))
													mBase = m.M
													v235 = m.ExcPending
													if v235 != 0 {
														return int32(0)
													} else {
														if v230 < int32(0) {
															v725 = v230
															v728 = int32(0)
															if v728 < v725 {
																v731 = v725
															} else {
																v731 = v728
															}
															v735 = v731
															if v15 != 0 {
																F_wolfSSL_Free(m, v15)
																mBase = m.M
																v740 = m.ExcPending
																if v740 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v12 + int32(32)
																	return v735
																}
															} else {
																m.G0 = v12 + int32(32)
																return v735
															}
														} else {
															v238 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v238
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v238
															v243 = v12 + int32(12)
															v255 = int32(-140)
															if v15 == v238 {
																v433 = v255
															} else {
																v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
																v260 = v258 + int32(1)
																if base.Ui32(v230) < base.Ui32(v260) {
																	v433 = v255
																} else {
																	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v258)), 0, 1))))
																	if v263 != int32(48) {
																		v433 = v255
																	} else {
																		v267 = v258 + int32(2)
																		if base.Ui32(v230) < base.Ui32(v267) {
																			v433 = v255
																		} else {
																			v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v260)), 0, 1))))
																			v271 = base.I32_extend8_s(v270)
																			if int32(0) <= v271 {
																				v409 = v270
																				v411 = v267
																				if base.Ui32(v230) < base.Ui32(v409+v411) {
																					v433 = v255
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v409
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v411
																					v433 = v409
																				}
																			} else {
																				v275 = v270 & int32(127)
																				if v271 != int32(-128) {
																					if v275 == int32(1) {
																						v294 = v258 + int32(3)
																						if base.Ui32(v230) < base.Ui32(v294) {
																							v433 = v255
																						} else {
																							v296 = int32(128)
																							v297 = v294
																							v298 = int32(3)
																							v299 = v270 & v298
																							if base.Ui32(v298) <= base.Ui32(v275-int32(1)) {
																								v306 = v270 & int32(124)
																								v309 = v258 + v306 + int32(2)
																								v314 = v306
																								for {
																									v324 = v314 - int32(4)
																									if v324 != 0 {
																										v314 = v324
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v309-int32(4))), 0, 4)))
																								v334 = int32(8)
																								v338 = int32(base.Ui32((v328^base.I32_rotr(v328, int32(16)))&int32(-16711936))>>(uint(v334)%32)) ^ base.I32_rotr(v328, v334)
																								if v299 == int32(0) {
																									v380 = v338
																								} else {
																									v345 = v338
																									v347 = v309
																									v355 = v15 + v347
																									v359 = v345
																									v365 = v299
																									for {
																										v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																										v371 = v368 | v359<<(uint(int32(8))%32)
																										v372 = int32(1)
																										v375 = v365 - v372
																										if v375 != 0 {
																											v355 = v355 + v372
																											v359 = v371
																											v365 = v375
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v380 = v371
																								}
																							} else {
																								v345 = int32(0)
																								v347 = v267
																								v355 = v15 + v347
																								v359 = v345
																								v365 = v299
																								for {
																									v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																									v371 = v368 | v359<<(uint(int32(8))%32)
																									v372 = int32(1)
																									v375 = v365 - v372
																									if v375 != 0 {
																										v355 = v355 + v372
																										v359 = v371
																										v365 = v375
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v380 = v371
																							}
																							v393 = v380
																							v395 = v297
																							v398 = v296
																							if v393 < int32(0) {
																								v433 = v255
																							} else {
																								if base.Ui32(v393) < base.Ui32(v398) {
																									v433 = v255
																								} else {
																									v409 = v393
																									v411 = v395
																									if base.Ui32(v230) < base.Ui32(v409+v411) {
																										v433 = v255
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v409
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v411
																										v433 = v409
																									}
																								}
																							}
																						}
																					} else {
																						if base.Ui32(int32(4)) < base.Ui32(v275) {
																							v433 = v255
																						} else {
																							v288 = int32(1) << (uint(v275<<(uint(int32(3))%32)-int32(8)) % 32)
																							v289 = v267 + v275
																							if base.Ui32(v230) < base.Ui32(v289) {
																								v433 = v255
																							} else {
																								if v275 != 0 {
																									v296 = v288
																									v297 = v289
																									v298 = int32(3)
																									v299 = v270 & v298
																									if base.Ui32(v298) <= base.Ui32(v275-int32(1)) {
																										v306 = v270 & int32(124)
																										v309 = v258 + v306 + int32(2)
																										v314 = v306
																										for {
																											v324 = v314 - int32(4)
																											if v324 != 0 {
																												v314 = v324
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v309-int32(4))), 0, 4)))
																										v334 = int32(8)
																										v338 = int32(base.Ui32((v328^base.I32_rotr(v328, int32(16)))&int32(-16711936))>>(uint(v334)%32)) ^ base.I32_rotr(v328, v334)
																										if v299 == int32(0) {
																											v380 = v338
																										} else {
																											v345 = v338
																											v347 = v309
																											v355 = v15 + v347
																											v359 = v345
																											v365 = v299
																											for {
																												v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																												v371 = v368 | v359<<(uint(int32(8))%32)
																												v372 = int32(1)
																												v375 = v365 - v372
																												if v375 != 0 {
																													v355 = v355 + v372
																													v359 = v371
																													v365 = v375
																													continue
																												} else {
																													break
																												}
																												break
																											}
																											v380 = v371
																										}
																									} else {
																										v345 = int32(0)
																										v347 = v267
																										v355 = v15 + v347
																										v359 = v345
																										v365 = v299
																										for {
																											v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																											v371 = v368 | v359<<(uint(int32(8))%32)
																											v372 = int32(1)
																											v375 = v365 - v372
																											if v375 != 0 {
																												v355 = v355 + v372
																												v359 = v371
																												v365 = v375
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v380 = v371
																									}
																									v393 = v380
																									v395 = v297
																									v398 = v296
																								} else {
																									v393 = int32(0)
																									v395 = v267
																									v398 = v288
																								}
																								if v393 < int32(0) {
																									v433 = v255
																								} else {
																									if base.Ui32(v393) < base.Ui32(v398) {
																										v433 = v255
																									} else {
																										v409 = v393
																										v411 = v395
																										if base.Ui32(v230) < base.Ui32(v409+v411) {
																											v433 = v255
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v409
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v411
																											v433 = v409
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v288 = v238
																					v289 = v267 + v275
																					if base.Ui32(v230) < base.Ui32(v289) {
																						v433 = v255
																					} else {
																						if v275 != 0 {
																							v296 = v288
																							v297 = v289
																							v298 = int32(3)
																							v299 = v270 & v298
																							if base.Ui32(v298) <= base.Ui32(v275-int32(1)) {
																								v306 = v270 & int32(124)
																								v309 = v258 + v306 + int32(2)
																								v314 = v306
																								for {
																									v324 = v314 - int32(4)
																									if v324 != 0 {
																										v314 = v324
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v309-int32(4))), 0, 4)))
																								v334 = int32(8)
																								v338 = int32(base.Ui32((v328^base.I32_rotr(v328, int32(16)))&int32(-16711936))>>(uint(v334)%32)) ^ base.I32_rotr(v328, v334)
																								if v299 == int32(0) {
																									v380 = v338
																								} else {
																									v345 = v338
																									v347 = v309
																									v355 = v15 + v347
																									v359 = v345
																									v365 = v299
																									for {
																										v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																										v371 = v368 | v359<<(uint(int32(8))%32)
																										v372 = int32(1)
																										v375 = v365 - v372
																										if v375 != 0 {
																											v355 = v355 + v372
																											v359 = v371
																											v365 = v375
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v380 = v371
																								}
																							} else {
																								v345 = int32(0)
																								v347 = v267
																								v355 = v15 + v347
																								v359 = v345
																								v365 = v299
																								for {
																									v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
																									v371 = v368 | v359<<(uint(int32(8))%32)
																									v372 = int32(1)
																									v375 = v365 - v372
																									if v375 != 0 {
																										v355 = v355 + v372
																										v359 = v371
																										v365 = v375
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v380 = v371
																							}
																							v393 = v380
																							v395 = v297
																							v398 = v296
																						} else {
																							v393 = int32(0)
																							v395 = v267
																							v398 = v288
																						}
																						if v393 < int32(0) {
																							v433 = v255
																						} else {
																							if base.Ui32(v393) < base.Ui32(v398) {
																								v433 = v255
																							} else {
																								v409 = v393
																								v411 = v395
																								if base.Ui32(v230) < base.Ui32(v409+v411) {
																									v433 = v255
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v409
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v411
																									v433 = v409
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
															if v433 < int32(0) {
																v725 = int32(-1)
																v728 = int32(0)
																if v728 < v725 {
																	v731 = v725
																} else {
																	v731 = v728
																}
																v735 = v731
																if v15 != 0 {
																	F_wolfSSL_Free(m, v15)
																	mBase = m.M
																	v740 = m.ExcPending
																	if v740 != 0 {
																		return int32(0)
																	} else {
																		m.G0 = v12 + int32(32)
																		return v735
																	}
																} else {
																	m.G0 = v12 + int32(32)
																	return v735
																}
															} else {
																v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v437 + v123
																v441 = v12 + int32(12)
																v444 = int32(0)
																v453 = int32(-140)
																if v15 == v444 {
																	v631 = v453
																} else {
																	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
																	v458 = v456 + int32(1)
																	if base.Ui32(v230) < base.Ui32(v458) {
																		v631 = v453
																	} else {
																		v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v456)), 0, 1))))
																		if v461 != int32(48) {
																			v631 = v453
																		} else {
																			v465 = v456 + int32(2)
																			if base.Ui32(v230) < base.Ui32(v465) {
																				v631 = v453
																			} else {
																				v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v458)), 0, 1))))
																				v469 = base.I32_extend8_s(v468)
																				if int32(0) <= v469 {
																					v607 = v468
																					v609 = v465
																					if base.Ui32(v230) < base.Ui32(v607+v609) {
																						v631 = v453
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v607
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v609
																						v631 = v607
																					}
																				} else {
																					v473 = v468 & int32(127)
																					if v469 != int32(-128) {
																						if v473 == int32(1) {
																							v492 = v456 + int32(3)
																							if base.Ui32(v230) < base.Ui32(v492) {
																								v631 = v453
																							} else {
																								v494 = int32(128)
																								v495 = v492
																								v496 = int32(3)
																								v497 = v468 & v496
																								if base.Ui32(v496) <= base.Ui32(v473-int32(1)) {
																									v504 = v468 & int32(124)
																									v507 = v456 + v504 + int32(2)
																									v512 = v504
																									for {
																										v522 = v512 - int32(4)
																										if v522 != 0 {
																											v512 = v522
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v507-int32(4))), 0, 4)))
																									v532 = int32(8)
																									v536 = int32(base.Ui32((v526^base.I32_rotr(v526, int32(16)))&int32(-16711936))>>(uint(v532)%32)) ^ base.I32_rotr(v526, v532)
																									if v497 == int32(0) {
																										v578 = v536
																									} else {
																										v543 = v536
																										v545 = v507
																										v553 = v15 + v545
																										v557 = v543
																										v563 = v497
																										for {
																											v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																											v569 = v566 | v557<<(uint(int32(8))%32)
																											v570 = int32(1)
																											v573 = v563 - v570
																											if v573 != 0 {
																												v553 = v553 + v570
																												v557 = v569
																												v563 = v573
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v578 = v569
																									}
																								} else {
																									v543 = int32(0)
																									v545 = v465
																									v553 = v15 + v545
																									v557 = v543
																									v563 = v497
																									for {
																										v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																										v569 = v566 | v557<<(uint(int32(8))%32)
																										v570 = int32(1)
																										v573 = v563 - v570
																										if v573 != 0 {
																											v553 = v553 + v570
																											v557 = v569
																											v563 = v573
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v578 = v569
																								}
																								v591 = v578
																								v593 = v495
																								v596 = v494
																								if v591 < int32(0) {
																									v631 = v453
																								} else {
																									if base.Ui32(v591) < base.Ui32(v596) {
																										v631 = v453
																									} else {
																										v607 = v591
																										v609 = v593
																										if base.Ui32(v230) < base.Ui32(v607+v609) {
																											v631 = v453
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v607
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v609
																											v631 = v607
																										}
																									}
																								}
																							}
																						} else {
																							if base.Ui32(int32(4)) < base.Ui32(v473) {
																								v631 = v453
																							} else {
																								v486 = int32(1) << (uint(v473<<(uint(int32(3))%32)-int32(8)) % 32)
																								v487 = v465 + v473
																								if base.Ui32(v230) < base.Ui32(v487) {
																									v631 = v453
																								} else {
																									if v473 != 0 {
																										v494 = v486
																										v495 = v487
																										v496 = int32(3)
																										v497 = v468 & v496
																										if base.Ui32(v496) <= base.Ui32(v473-int32(1)) {
																											v504 = v468 & int32(124)
																											v507 = v456 + v504 + int32(2)
																											v512 = v504
																											for {
																												v522 = v512 - int32(4)
																												if v522 != 0 {
																													v512 = v522
																													continue
																												} else {
																													break
																												}
																												break
																											}
																											v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v507-int32(4))), 0, 4)))
																											v532 = int32(8)
																											v536 = int32(base.Ui32((v526^base.I32_rotr(v526, int32(16)))&int32(-16711936))>>(uint(v532)%32)) ^ base.I32_rotr(v526, v532)
																											if v497 == int32(0) {
																												v578 = v536
																											} else {
																												v543 = v536
																												v545 = v507
																												v553 = v15 + v545
																												v557 = v543
																												v563 = v497
																												for {
																													v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																													v569 = v566 | v557<<(uint(int32(8))%32)
																													v570 = int32(1)
																													v573 = v563 - v570
																													if v573 != 0 {
																														v553 = v553 + v570
																														v557 = v569
																														v563 = v573
																														continue
																													} else {
																														break
																													}
																													break
																												}
																												v578 = v569
																											}
																										} else {
																											v543 = int32(0)
																											v545 = v465
																											v553 = v15 + v545
																											v557 = v543
																											v563 = v497
																											for {
																												v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																												v569 = v566 | v557<<(uint(int32(8))%32)
																												v570 = int32(1)
																												v573 = v563 - v570
																												if v573 != 0 {
																													v553 = v553 + v570
																													v557 = v569
																													v563 = v573
																													continue
																												} else {
																													break
																												}
																												break
																											}
																											v578 = v569
																										}
																										v591 = v578
																										v593 = v495
																										v596 = v494
																									} else {
																										v591 = int32(0)
																										v593 = v465
																										v596 = v486
																									}
																									if v591 < int32(0) {
																										v631 = v453
																									} else {
																										if base.Ui32(v591) < base.Ui32(v596) {
																											v631 = v453
																										} else {
																											v607 = v591
																											v609 = v593
																											if base.Ui32(v230) < base.Ui32(v607+v609) {
																												v631 = v453
																											} else {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v607
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v609
																												v631 = v607
																											}
																										}
																									}
																								}
																							}
																						}
																					} else {
																						v486 = v444
																						v487 = v465 + v473
																						if base.Ui32(v230) < base.Ui32(v487) {
																							v631 = v453
																						} else {
																							if v473 != 0 {
																								v494 = v486
																								v495 = v487
																								v496 = int32(3)
																								v497 = v468 & v496
																								if base.Ui32(v496) <= base.Ui32(v473-int32(1)) {
																									v504 = v468 & int32(124)
																									v507 = v456 + v504 + int32(2)
																									v512 = v504
																									for {
																										v522 = v512 - int32(4)
																										if v522 != 0 {
																											v512 = v522
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v507-int32(4))), 0, 4)))
																									v532 = int32(8)
																									v536 = int32(base.Ui32((v526^base.I32_rotr(v526, int32(16)))&int32(-16711936))>>(uint(v532)%32)) ^ base.I32_rotr(v526, v532)
																									if v497 == int32(0) {
																										v578 = v536
																									} else {
																										v543 = v536
																										v545 = v507
																										v553 = v15 + v545
																										v557 = v543
																										v563 = v497
																										for {
																											v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																											v569 = v566 | v557<<(uint(int32(8))%32)
																											v570 = int32(1)
																											v573 = v563 - v570
																											if v573 != 0 {
																												v553 = v553 + v570
																												v557 = v569
																												v563 = v573
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v578 = v569
																									}
																								} else {
																									v543 = int32(0)
																									v545 = v465
																									v553 = v15 + v545
																									v557 = v543
																									v563 = v497
																									for {
																										v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
																										v569 = v566 | v557<<(uint(int32(8))%32)
																										v570 = int32(1)
																										v573 = v563 - v570
																										if v573 != 0 {
																											v553 = v553 + v570
																											v557 = v569
																											v563 = v573
																											continue
																										} else {
																											break
																										}
																										break
																									}
																									v578 = v569
																								}
																								v591 = v578
																								v593 = v495
																								v596 = v494
																							} else {
																								v591 = int32(0)
																								v593 = v465
																								v596 = v486
																							}
																							if v591 < int32(0) {
																								v631 = v453
																							} else {
																								if base.Ui32(v591) < base.Ui32(v596) {
																									v631 = v453
																								} else {
																									v607 = v591
																									v609 = v593
																									if base.Ui32(v230) < base.Ui32(v607+v609) {
																										v631 = v453
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4))) = v607
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v609
																										v631 = v607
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
																if v631 < int32(0) {
																	v725 = int32(-1)
																	v728 = int32(0)
																	if v728 < v725 {
																		v731 = v725
																	} else {
																		v731 = v728
																	}
																	v735 = v731
																	if v15 != 0 {
																		F_wolfSSL_Free(m, v15)
																		mBase = m.M
																		v740 = m.ExcPending
																		if v740 != 0 {
																			return int32(0)
																		} else {
																			m.G0 = v12 + int32(32)
																			return v735
																		}
																	} else {
																		m.G0 = v12 + int32(32)
																		return v735
																	}
																} else {
																	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v635 + v636
																	v642 = v12 + int32(8)
																	v643 = int32(0)
																	v646 = m.G0
																	v648 = v646 - int32(32)
																	m.G0 = v648
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 24, 4))) = v643
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 16, 8))) = int64(0)
																	v654, v654__h = 0x0, 0x0
																	base.Simd_p_v128_store(m, v648, v643, v654, v654__h)
																	v660 = F_GetASN_Items(m, int32(15939932), v648, int32(1), v643, v15, v12+int32(12), v230)
																	mBase = m.M
																	if v660 != 0 {
																		v676 = v660
																	} else {
																		v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 8, 4)))
																		v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661-int32(1))), 0, 1))))
																		if v642 != 0 {
																			v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 12, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 4))) = v669
																		} else {
																		}
																		v676 = int32(0)
																	}
																	m.G0 = v648 + int32(32)
																	if v676 != 0 {
																		v725 = int32(-1)
																		v728 = int32(0)
																		if v728 < v725 {
																			v731 = v725
																		} else {
																			v731 = v728
																		}
																		v735 = v731
																		if v15 != 0 {
																			F_wolfSSL_Free(m, v15)
																			mBase = m.M
																			v740 = m.ExcPending
																			if v740 != 0 {
																				return int32(0)
																			} else {
																				m.G0 = v12 + int32(32)
																				return v735
																			}
																		} else {
																			m.G0 = v12 + int32(32)
																			return v735
																		}
																	} else {
																		v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																		v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																		if v680+v681 != v230 {
																			v725 = int32(-1)
																			v728 = int32(0)
																			if v728 < v725 {
																				v731 = v725
																			} else {
																				v731 = v728
																			}
																			v735 = v731
																			if v15 != 0 {
																				F_wolfSSL_Free(m, v15)
																				mBase = m.M
																				v740 = m.ExcPending
																				if v740 != 0 {
																					return int32(0)
																				} else {
																					m.G0 = v12 + int32(32)
																					return v735
																				}
																			} else {
																				m.G0 = v12 + int32(32)
																				return v735
																			}
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(0)
																			v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
																			if v686 != 0 {
																				F_wolfSSL_Free(m, v686)
																				mBase = m.M
																				v688 = m.ExcPending
																				if v688 != 0 {
																					return int32(0)
																				} else {
																					v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																					v690 = v689
																					v691 = F_wolfSSL_Malloc(m, v690)
																					mBase = m.M
																					v692 = m.ExcPending
																					if v692 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v691
																						if v691 == int32(0) {
																							v725 = int32(-1)
																							v728 = int32(0)
																							if v728 < v725 {
																								v731 = v725
																							} else {
																								v731 = v728
																							}
																							v735 = v731
																							if v15 != 0 {
																								F_wolfSSL_Free(m, v15)
																								mBase = m.M
																								v740 = m.ExcPending
																								if v740 != 0 {
																									return int32(0)
																								} else {
																									m.G0 = v12 + int32(32)
																									return v735
																								}
																							} else {
																								m.G0 = v12 + int32(32)
																								return v735
																							}
																						} else {
																							v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																							if v696 != 0 {
																								v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																								base.MemoryCopy(m, v691, v15+v697, v696)
																							} else {
																							}
																							v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v700
																							v703 = l0 + int32(152)
																							F_FreeDer(m, v703)
																							mBase = m.M
																							v705 = m.ExcPending
																							if v705 != 0 {
																								return int32(0)
																							} else {
																								v707 = int32(0)
																								v709 = F_AllocDer(m, v703, v230, v707, v707)
																								mBase = m.M
																								v710 = m.ExcPending
																								if v710 != 0 {
																									return int32(0)
																								} else {
																									if v709 != 0 {
																										v725 = int32(-1)
																									} else {
																										if v230 != 0 {
																											v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4)))
																											v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4)))
																											base.MemoryCopy(m, v712, v15, v230)
																										} else {
																										}
																										v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4)))
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 8, 4))) = v230
																										v725 = v230
																									}
																									v728 = int32(0)
																									if v728 < v725 {
																										v731 = v725
																									} else {
																										v731 = v728
																									}
																									v735 = v731
																									if v15 != 0 {
																										F_wolfSSL_Free(m, v15)
																										mBase = m.M
																										v740 = m.ExcPending
																										if v740 != 0 {
																											return int32(0)
																										} else {
																											m.G0 = v12 + int32(32)
																											return v735
																										}
																									} else {
																										m.G0 = v12 + int32(32)
																										return v735
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v690 = v680
																				v691 = F_wolfSSL_Malloc(m, v690)
																				mBase = m.M
																				v692 = m.ExcPending
																				if v692 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v691
																					if v691 == int32(0) {
																						v725 = int32(-1)
																						v728 = int32(0)
																						if v728 < v725 {
																							v731 = v725
																						} else {
																							v731 = v728
																						}
																						v735 = v731
																						if v15 != 0 {
																							F_wolfSSL_Free(m, v15)
																							mBase = m.M
																							v740 = m.ExcPending
																							if v740 != 0 {
																								return int32(0)
																							} else {
																								m.G0 = v12 + int32(32)
																								return v735
																							}
																						} else {
																							m.G0 = v12 + int32(32)
																							return v735
																						}
																					} else {
																						v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																						if v696 != 0 {
																							v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																							base.MemoryCopy(m, v691, v15+v697, v696)
																						} else {
																						}
																						v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v700
																						v703 = l0 + int32(152)
																						F_FreeDer(m, v703)
																						mBase = m.M
																						v705 = m.ExcPending
																						if v705 != 0 {
																							return int32(0)
																						} else {
																							v707 = int32(0)
																							v709 = F_AllocDer(m, v703, v230, v707, v707)
																							mBase = m.M
																							v710 = m.ExcPending
																							if v710 != 0 {
																								return int32(0)
																							} else {
																								if v709 != 0 {
																									v725 = int32(-1)
																								} else {
																									if v230 != 0 {
																										v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4)))
																										v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4)))
																										base.MemoryCopy(m, v712, v15, v230)
																									} else {
																									}
																									v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4)))
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 8, 4))) = v230
																									v725 = v230
																								}
																								v728 = int32(0)
																								if v728 < v725 {
																									v731 = v725
																								} else {
																									v731 = v728
																								}
																								v735 = v731
																								if v15 != 0 {
																									F_wolfSSL_Free(m, v15)
																									mBase = m.M
																									v740 = m.ExcPending
																									if v740 != 0 {
																										return int32(0)
																									} else {
																										m.G0 = v12 + int32(32)
																										return v735
																									}
																								} else {
																									m.G0 = v12 + int32(32)
																									return v735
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
			}
		}
	}
}
