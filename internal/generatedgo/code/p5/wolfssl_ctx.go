package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CTX_SetMaxDhKey_Sz(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = int32(-173)
	if l0 == int32(0) {
		v15 = v4
	} else {
		if base.Ui32(int32(16000)) < base.Ui32(l1) {
			v15 = v4
		} else {
			if l1&int32(7) != 0 {
				v15 = v4
			} else {
				v12 = int32(base.Ui32(l1) >> (uint(int32(3)) % 32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 2))) = uint16(v12)
				v15 = int32(1)
			}
		}
	}
	return v15
}
func F_wolfSSL_CTX_SetMinRsaKey_Sz(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v4 = int32(-173)
	if l0 == int32(0) {
		v17 = v4
	} else {
		if l1&int32(32775) != 0 {
			v17 = v4
		} else {
			v12 = int32(base.Ui32(l1&int32(65528)) >> (uint(int32(3)) % 32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 134, 2))) = uint16(v12)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 118, 2))) = uint16(v12)
			v17 = int32(1)
		}
	}
	return v17
}
func F_wolfSSL_CTX_free(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	if l0 != 0 {
		F_FreeSSL_Ctx(m, l0)
		v3 = m.ExcPending
		if v3 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_wolfSSL_CTX_get_client_CA_list(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		return v6
	}
}
func F_wolfSSL_CTX_get_max_proto_version(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	if l0 == int32(0) {
		v33 = int32(772)
		return v33
	} else {
		v5 = int32(0)
		v6 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
		if v6 < v5 {
			v33 = v5
			return v33
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			if v10&int32(536870912) == int32(0) {
				v33 = int32(772)
				return v33
			} else {
				if v10&int32(134217728) == int32(0) {
					return int32(771)
				} else {
					if v10&int32(67108864) == int32(0) {
						return int32(770)
					} else {
						if v10&int32(8192) != 0 {
							v31 = int32(0)
						} else {
							v31 = int32(769)
						}
						v33 = v31
						return v33
					}
				}
			}
		}
	}
}
func F_wolfSSL_CTX_load_verify_locations(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_wolfSSL_CTX_load_verify_locations_ex(m, l0, l1, l2, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_CTX_sess_set_get_cb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_CTX_set_client_CA_list(m *base.Module, l0 int32, l1 int32) {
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = l1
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
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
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
func F_wolfSSL_CTX_set_default_verify_paths(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	v5 = F_getenv(m, int32(8742279))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v10 = F_wc_strdup_ex(m, v5, int32(38))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			v14 = F_getenv(m, int32(8779163))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				v17 = F_wc_strdup_ex(m, v14, int32(38))
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					if v10|v17 == int32(0) {
						return int32(1)
					} else {
						if v10 == int32(0) {
							v26 = int32(0)
							if l0 == v26 {
								v52 = v26
								if v17 == int32(0) {
									v58 = v52
									if v10 != 0 {
										F_wolfSSL_Free(m, v10)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											return v58
										}
									} else {
										return v58
									}
								} else {
									v55 = v52
									F_wolfSSL_Free(m, v17)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v58 = v55
										if v10 != 0 {
											F_wolfSSL_Free(m, v10)
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return int32(0)
											} else {
												return v58
											}
										} else {
											return v58
										}
									}
								}
							} else {
								if v17 == int32(0) {
									return int32(0)
								} else {
									v35 = int32(0)
									v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
									v43 = F_ProcessFile(m, l0, v17, int32(1), int32(6), v35, v35, v35, base.B2i32(v38&int32(2) == v35))
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return int32(0)
									} else {
										v55 = base.B2i32(v43 == int32(1))
										F_wolfSSL_Free(m, v17)
										mBase = m.M
										v57 = m.ExcPending
										if v57 != 0 {
											return int32(0)
										} else {
											v58 = v55
											if v10 != 0 {
												F_wolfSSL_Free(m, v10)
												mBase = m.M
												v60 = m.ExcPending
												if v60 != 0 {
													return int32(0)
												} else {
													return v58
												}
											} else {
												return v58
											}
										}
									}
								}
							}
						} else {
							v48 = F_wolfSSL_CTX_load_verify_locations_ex(m, l0, v17, v10, int32(5))
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								v52 = base.B2i32(v48 == int32(1))
								if v17 == int32(0) {
									v58 = v52
									if v10 != 0 {
										F_wolfSSL_Free(m, v10)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											return v58
										}
									} else {
										return v58
									}
								} else {
									v55 = v52
									F_wolfSSL_Free(m, v17)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v58 = v55
										if v10 != 0 {
											F_wolfSSL_Free(m, v10)
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return int32(0)
											} else {
												return v58
											}
										} else {
											return v58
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
func F_wolfSSL_CTX_set_quiet_shutdown(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	if l1 != 0 {
		v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))))
		v5 = v3 | int32(8)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))) = uint8(v5)
	} else {
	}
	return
}
func F_wolfSSL_CTX_set_read_ahead(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = l1
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 1))) = uint8(v2)
		return int32(1)
	}
}
