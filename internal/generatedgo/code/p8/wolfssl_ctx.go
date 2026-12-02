package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CTX_DisableExtendedMasterSecret(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
		v8 = v6 & int32(254)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v8)
		return int32(1)
	}
}
func F_wolfSSL_CTX_SetIORecv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = l1
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))))
		v6 = v4 | int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))) = uint8(v6)
	} else {
	}
	return
}
func F_wolfSSL_CTX_clear_group_messages(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))))
		v8 = v6 & int32(239)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))) = uint8(v8)
		return int32(1)
	}
}
func F_wolfSSL_CTX_get0_certificate(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	v2 = int32(0)
	if l0 == v2 {
		v22 = v2
		return v22
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
		if v6 != 0 {
			v22 = v6
			return v22
		} else {
			v7 = int32(0)
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			if v8 == v7 {
				v22 = v7
				return v22
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
				v15 = F_wolfSSL_X509_d2i_ex(m, int32(0), v12, v13, v14)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v15
					v22 = v15
					return v22
				}
			}
		}
	}
}
func F_wolfSSL_CTX_get0_param(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
		return v6
	}
}
func F_wolfSSL_CTX_get_read_ahead(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 1))))
		return v6
	}
}
func F_wolfSSL_CTX_new(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995708, 0, 4)))
	if v5 != 0 {
		if l0 == int32(0) {
			return v2
		} else {
			v17 = F_wolfSSL_Malloc(m, int32(364))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if v17 == int32(0) {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						return v2
					}
				} else {
					v22 = F_InitSSL_Ctx(m, v17, l0, int32(0))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if int32(0) <= v22 {
							return v17
						} else {
							F_FreeSSL_Ctx(m, v17)
							mBase = m.M
							v28 = m.ExcPending
							if v28 != 0 {
								return int32(0)
							} else {
								return v2
							}
						}
					}
				}
			}
		}
	} else {
		v6 = F_wolfSSL_Init(m)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 == int32(1) {
				if l0 == int32(0) {
					return v2
				} else {
					v17 = F_wolfSSL_Malloc(m, int32(364))
					mBase = m.M
					v18 = m.ExcPending
					if v18 != 0 {
						return int32(0)
					} else {
						if v17 == int32(0) {
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return int32(0)
							} else {
								return v2
							}
						} else {
							v22 = F_InitSSL_Ctx(m, v17, l0, int32(0))
							mBase = m.M
							v23 = m.ExcPending
							if v23 != 0 {
								return int32(0)
							} else {
								if int32(0) <= v22 {
									return v17
								} else {
									F_FreeSSL_Ctx(m, v17)
									mBase = m.M
									v28 = m.ExcPending
									if v28 != 0 {
										return int32(0)
									} else {
										return v2
									}
								}
							}
						}
					}
				}
			} else {
				if l0 == int32(0) {
					return v2
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						return v2
					}
				}
			}
		}
	}
}
func F_wolfSSL_CTX_set1_curves_list(m *base.Module, l0 int32, l1 int32) int32 {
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
			v10 = F_set_curves_list(m, int32(0), l0, l1, int32(1))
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
func F_wolfSSL_CTX_set_cert_store(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	if l0 == int32(0) {
		return
	} else {
		if l1 == int32(0) {
			return
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			if v10 == v11 {
				return
			} else {
				if v10 == int32(0) {
					return
				} else {
					v18 = int32(0)
					v19 = base.AtomicRmwAdd32(m, v10+int32(128), v18, int32(1))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
					if v20 == v18 {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
						F_wolfSSL_X509_STORE_free(m, v50)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v53
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v53
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = v56
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 124, 4))) = l1
							return
						}
					} else {
						v24 = v20 + int32(128)
						v25 = int32(1)
						v27 = base.AtomicRmwSub32(m, v24, int32(0), v25)
						if v27 != v25 {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
							F_wolfSSL_X509_STORE_free(m, v50)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v53
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v53
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = v56
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 124, 4))) = l1
								return
							}
						} else {
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
							if v30 != 0 {
								F_FreeCRL(m, v30, int32(1))
								mBase = m.M
								v33 = m.ExcPending
								if v33 != 0 {
									return
								} else {
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
									F_FreeSignerTable(m, v20, int32(11), v35)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return
									} else {
										v42 = F_pthread_mutex_destroy(m, v20+int32(92))
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(0)
										F_wolfSSL_Free(m, v20)
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
											return
										} else {
											v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
											F_wolfSSL_X509_STORE_free(m, v50)
											mBase = m.M
											v52 = m.ExcPending
											if v52 != 0 {
												return
											} else {
												v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v53
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v53
												v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = v56
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 124, 4))) = l1
												return
											}
										}
									}
								}
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
								F_FreeSignerTable(m, v20, int32(11), v35)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return
								} else {
									v42 = F_pthread_mutex_destroy(m, v20+int32(92))
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(0)
									F_wolfSSL_Free(m, v20)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
										F_wolfSSL_X509_STORE_free(m, v50)
										mBase = m.M
										v52 = m.ExcPending
										if v52 != 0 {
											return
										} else {
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v53
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v53
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = v56
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 124, 4))) = l1
											return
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
func F_wolfSSL_CTX_set_client_cert_cb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_CTX_set_default_passwd_cb_userdata(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_CTX_set_msg_callback_arg(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_CTX_set_options(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
		v8 = v7 | l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v8
		return v8
	}
}
func F_wolfSSL_CTX_use_RSAPrivateKey_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfSSL_CTX_use_PrivateKey_file(m, l0, l1, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_wolfSSL_CTX_use_certificate_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v43 int32
	_ = v43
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
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	v6 = m.G0
	v8 = v6 - int32(1040)
	m.G0 = v8
	if l0 == int32(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(1024)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(16)
		v19 = F_wolfssl_read_file_static(m, l1, v8+int32(4), v8)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			if v19 == int32(0) {
				v26 = int32(0)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v33 = F_ProcessBuffer(m, v26, v23, v27, l2, v26, v26, v26, v26, int32(1), v8)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v35 = v33
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					if v36 == int32(0) {
						v76 = v35
						m.G0 = v8 + int32(1040)
						return base.B2i32(v76 == int32(1))
					} else {
						if v23 == int32(0) {
							v76 = v35
							m.G0 = v8 + int32(1040)
							return base.B2i32(v76 == int32(1))
						} else {
							F_wolfSSL_Free(m, v23)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v76 = v35
								m.G0 = v8 + int32(1040)
								return base.B2i32(v76 == int32(1))
							}
						}
					}
				}
			} else {
				v35 = v19
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				if v36 == int32(0) {
					v76 = v35
					m.G0 = v8 + int32(1040)
					return base.B2i32(v76 == int32(1))
				} else {
					if v23 == int32(0) {
						v76 = v35
						m.G0 = v8 + int32(1040)
						return base.B2i32(v76 == int32(1))
					} else {
						F_wolfSSL_Free(m, v23)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v76 = v35
							m.G0 = v8 + int32(1040)
							return base.B2i32(v76 == int32(1))
						}
					}
				}
			}
		}
	} else {
		v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(1024)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(16)
		v51 = F_wolfssl_read_file_static(m, l1, v8+int32(4), v8)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return int32(0)
		} else {
			if v51 != 0 {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				v66 = v53
				v67 = v51
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				if v68 == int32(0) {
					v76 = v67
					m.G0 = v8 + int32(1040)
					return base.B2i32(v76 == int32(1))
				} else {
					if v66 == int32(0) {
						v76 = v67
						m.G0 = v8 + int32(1040)
						return base.B2i32(v76 == int32(1))
					} else {
						F_wolfSSL_Free(m, v66)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							v76 = v67
							m.G0 = v8 + int32(1040)
							return base.B2i32(v76 == int32(1))
						}
					}
				}
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v56 = int32(0)
				v64 = F_ProcessBuffer(m, l0, v54, v55, l2, v56, v56, v56, v56, base.B2i32(v43&int32(2) == v56), v8)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return int32(0)
				} else {
					v66 = v54
					v67 = v64
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					if v68 == int32(0) {
						v76 = v67
						m.G0 = v8 + int32(1040)
						return base.B2i32(v76 == int32(1))
					} else {
						if v66 == int32(0) {
							v76 = v67
							m.G0 = v8 + int32(1040)
							return base.B2i32(v76 == int32(1))
						} else {
							F_wolfSSL_Free(m, v66)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								v76 = v67
								m.G0 = v8 + int32(1040)
								return base.B2i32(v76 == int32(1))
							}
						}
					}
				}
			}
		}
	}
}
