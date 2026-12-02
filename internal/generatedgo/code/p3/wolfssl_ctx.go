package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CTX_EnableCRL(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	v4, v4__h = 0x0, 0x0
	v6 = int32(-173)
	if l0 == int32(0) {
		v73 = v6
		return v73
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		if v9 == int32(0) {
			v73 = v6
			return v73
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
			if v12 != 0 {
				v60 = int32(1)
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 1))))
				v63 = v61 | v60
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 1))) = uint8(v63)
				if l1&v60 == int32(0) {
					v73 = v60
				} else {
					v70 = v61 | int32(3)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 1))) = uint8(v70)
					v73 = v60
				}
				return v73
			} else {
				v14 = F_wolfSSL_Malloc(m, int32(44))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = v14
					if v14 == int32(0) {
						return int32(-125)
					} else {
						v23 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v23
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(0)
						v27, v27__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v14, int32(16), v27, v27__h)
						base.Simd_p_v128_store(m, v14, v23, v4, v4__h)
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
						if v9 != 0 {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
							v36 = v34
						} else {
							v36 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v9
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4))) = v36
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 8))) = int64(0)
						v44 = F_wc_InitMutex(m, v32+int32(12))
						mBase = m.M
						if v44 != 0 {
							v48 = int32(-106)
						} else {
							v45 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4))) = v45
							v48 = v45
						}
						if v48 == int32(0) {
							v60 = int32(1)
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 1))))
							v63 = v61 | v60
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 1))) = uint8(v63)
							if l1&v60 == int32(0) {
								v73 = v60
							} else {
								v70 = v61 | int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 1))) = uint8(v70)
								v73 = v60
							}
							return v73
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
							F_FreeCRL(m, v51, int32(1))
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								v55 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = v55
								return v55
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CTX_SetIOSend(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = l1
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))))
		v6 = v4 | int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))) = uint8(v6)
	} else {
	}
	return
}
func F_wolfSSL_CTX_SetTmpDH_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_ws_ctx_ssl_set_tmp_dh(m, l0, int32(0), l1, l2, l3)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wolfSSL_CTX_UnloadIntermediateCerts(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = l0 + int32(4)
		v12 = F___pthread_mutex_lock(m, v9)
		mBase = m.M
		if v12 != 0 {
			v13 = int32(-106)
		} else {
			v13 = int32(0)
		}
		if v13 == int32(0) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			if int32(1) < v17 {
				v45 = int32(-192)
				v48 = F___pthread_mutex_unlock(m, v9)
				mBase = m.M
				v51 = v45
				return v51
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				if v21 == int32(0) {
					v45 = int32(-173)
					v48 = F___pthread_mutex_unlock(m, v9)
					mBase = m.M
					v51 = v45
					return v51
				} else {
					v26 = v21 + int32(92)
					v29 = F___pthread_mutex_lock(m, v26)
					mBase = m.M
					if v29 != 0 {
						v45 = int32(-106)
						v48 = F___pthread_mutex_unlock(m, v9)
						mBase = m.M
						v51 = v45
						return v51
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
						F_FreeSignerTableType(m, v21, int32(11), int32(2), v33)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							v40 = F___pthread_mutex_unlock(m, v26)
							mBase = m.M
							v45 = int32(1)
							v48 = F___pthread_mutex_unlock(m, v9)
							mBase = m.M
							v51 = v45
							return v51
						}
					}
				}
			}
		} else {
			v51 = v13
			return v51
		}
	}
}
func F_wolfSSL_CTX_add_session(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	if l1 == v3 {
		v73 = v3
	} else {
		if base.Ui32(l1) < base.Ui32(int32(18978080)) {
			v73 = l1
		} else {
			if base.Ui32(int32(18995680)) <= base.Ui32(l1) {
				v73 = l1
			} else {
				v18 = F_wc_LockMutex(m, int32(18978048))
				mBase = m.M
				if v18 != 0 {
					v73 = v3
				} else {
					v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v19) {
						v67 = v3
					} else {
						v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v22) {
							v67 = v3
						} else {
							v25 = base.AtomicFence(m)
							v27 = F_wc_LockMutex(m, int32(18970800))
							mBase = m.M
							if v27 != 0 {
								v67 = v3
							} else {
								v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
								v29 = base.AtomicFence(m)
								v36 = v19*int32(656) + int32(18970832) + v28*int32(216)
								v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 108, 1))))
								if v37 == int32(0) {
									v62 = v3
								} else {
									v45 = F_wc_Md5Hash(m, v36+int32(76), int32(32), v9)
									mBase = m.M
									if v45 != 0 {
										v62 = v3
									} else {
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
										v54 = int32(8)
										if v47 == int32(base.Ui32((v48^base.I32_rotr(v48, int32(16)))&int32(-16711936))>>(uint(v54)%32))^base.I32_rotr(v48, v54) {
											v60 = v36 + int32(8)
										} else {
											v60 = int32(0)
										}
										v62 = v60
									}
								}
								v65 = F_wc_UnLockMutex(m, int32(18970800))
								mBase = m.M
								v67 = v62
							}
						}
					}
					v71 = F_wc_UnLockMutex(m, int32(18978048))
					mBase = m.M
					v73 = v67
				}
			}
		}
	}
	m.G0 = v9 - int32(-64)
	if v73 == int32(0) {
		return int32(0)
	} else {
		v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 44, 1))))
		if v83&int32(1) != 0 {
			v92 = int32(32)
			v93 = v73 + int32(12)
		} else {
			v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 100, 1))))
			v92 = v89
			v93 = v73 + int32(68)
		}
		v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 1))))
		v95 = int32(0)
		v97 = F_AddSessionToCache(m, l0, v73, v93, v92, v73, v94, v95, v95)
		mBase = m.M
		v100 = m.ExcPending
		if v100 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v97 == int32(0))
		}
	}
}
func F_wolfSSL_CTX_get_extra_chain_certs(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v105 int32
	_ = v105
	v3 = int32(0)
	if l0 == v3 {
		v105 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v105
L2:
	;
	if l1 == int32(0) {
		v105 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v105 = int32(1)
	goto L1
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v13
	goto L4
L6:
	;
	goto L7
L7:
	;
	v15 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v15
	v17 = int32(1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v18 == v15 {
		v105 = v17
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v21 == int32(0) {
		v105 = v17
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v28 = v3
	v31 = v3
	goto L10
L10:
	;
	v34 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v89
	goto L4
L12:
	;
	return int32(0)
L13:
	;
	if v34 == int32(0) {
		v105 = int32(0)
		goto L1
	} else {
		goto L14
	}
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8))) = int64(0)
	v42, v42__h = 0x0, 0x0
	v43 = int32(0)
	base.Simd_p_v128_store(m, v34, v43, v42, v42__h)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v49 = v28 + int32(3)
	v51 = v28 + v47
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 1))))
	v60 = v52<<(uint(int32(8))%32) | v55<<(uint(int32(16))%32) | v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v62 = F_wolfSSL_X509_d2i_ex(m, v43, v47+v49, v60, v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v62
	if v62 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	F_wolfSSL_Free(m, v34)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L12
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v73 = v60 + v49
	if v31 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v69
	return int32(0)
L20:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	if base.Ui32(v73) < base.Ui32(v87) {
		v28 = v73
		v31 = v34
		goto L10
	} else {
		goto L24
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34
	goto L20
L22:
	;
	goto L23
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v80 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = v34
	goto L20
L24:
	;
	goto L11
}
func F_wolfSSL_CTX_get_session_cache_mode(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		if v8&int32(16) != 0 {
			v11 = int32(0)
		} else {
			v11 = int32(2)
		}
		return v11 | int32(base.Ui32(v8)>>(uint(int32(2))%32))&int32(8) | v8<<(uint(int32(3))%32)&int32(512) | v8<<(uint(int32(1))%32)&int32(256)
	}
}
func F_wolfSSL_CTX_load_verify_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v5 = int32(0)
	v7 = F_wolfSSL_CTX_load_verify_buffer_ex(m, l0, l1, l2, l3, v5, v5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_wolfSSL_CTX_set_alpn_protos(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		if v9 != 0 {
			F_wolfSSL_Free(m, v9)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = F_wolfSSL_Malloc(m, l2)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v14
					if v14 == int32(0) {
						return int32(0)
					} else {
						if l2 != 0 {
							base.MemoryCopy(m, v14, l1, l2)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = l2
						return int32(1)
					}
				}
			}
		} else {
			v14 = F_wolfSSL_Malloc(m, l2)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v14
				if v14 == int32(0) {
					return int32(0)
				} else {
					if l2 != 0 {
						base.MemoryCopy(m, v14, l1, l2)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = l2
					return int32(1)
				}
			}
		}
	}
}
func F_wolfSSL_CTX_set_mode(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v4 = int32(2)
	switch l1 - v4 {
	case 0:
		v8 = v4
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))))
		v10 = v9 | v8
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))) = uint8(v10)
	case 1:
		v8 = int32(4)
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))))
		v10 = v9 | v8
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))) = uint8(v10)
	default:
	}
	return l1
}
func F_wolfSSL_CTX_set_session_cache_mode(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	if l0 == int32(0) {
		return int32(0)
	} else {
		if l1 != 0 {
			if l1&int32(8) != 0 {
				v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
				v11 = v9 | int32(32)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v11)
			} else {
			}
			if l1&int32(512) != 0 {
				v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
				v17 = v15 | int32(64)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v17)
			} else {
			}
			if l1&int32(256) == int32(0) {
			} else {
				v25 = int32(128)
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
				v27 = v25 | v26
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v27)
			}
		} else {
			v25 = int32(208)
			v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
			v27 = v25 | v26
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v27)
		}
		return int32(1)
	}
}
func F_wolfSSL_CTX_use_PrivateKey_ASN1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l1 == v5 {
		v29 = v5
		m.G0 = v8 + int32(16)
		return v29
	} else {
		if l2 == int32(0) {
			v29 = v5
			m.G0 = v8 + int32(16)
			return v29
		} else {
			v14 = int32(2)
			v16 = int32(0)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
			v25 = F_ProcessBuffer(m, l1, l2, l3, v14, int32(1), v16, v8+int32(12), v16, base.B2i32(v20&v14 == v16), l1)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = v25
				m.G0 = v8 + int32(16)
				return v29
			}
		}
	}
}
func F_wolfSSL_CTX_use_certificate(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	v3 = int32(0)
	if l0 == v3 {
		v69 = v3
		return v69
	} else {
		if l1 == int32(0) {
			v69 = v3
			return v69
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
			if v9 == int32(0) {
				v69 = v3
				return v69
			} else {
				v13 = l0 + int32(52)
				F_FreeDer(m, v13)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
					v23 = F_AllocCopyDer(m, v13, v19, v20, int32(0), v22)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						if v23 != 0 {
							v69 = v3
							return v69
						} else {
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
							if v25 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l1
								v46 = int32(1)
								v51 = base.AtomicRmwAdd32(m, l1+int32(164), int32(0), v46)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v46
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
								switch v54 - int32(2025223203) {
								case 0, 5:
									v63 = int32(1024)
									v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
									v65 = v64 | v63
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
									v69 = v46
								case 1, 2, 3, 4:
									v69 = v46
								default:
									v57 = int32(2048)
									if v54 == int32(826901527) {
										v63 = v57
										v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
										v65 = v64 | v63
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
										v69 = v46
									} else {
										if v54 == int32(2140104148) {
											v63 = v57
											v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
											v65 = v64 | v63
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
											v69 = v46
										} else {
											v69 = v46
										}
									}
								}
								return v69
							} else {
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
								if v28 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l1
									v46 = int32(1)
									v51 = base.AtomicRmwAdd32(m, l1+int32(164), int32(0), v46)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v46
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
									switch v54 - int32(2025223203) {
									case 0, 5:
										v63 = int32(1024)
										v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
										v65 = v64 | v63
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
										v69 = v46
									case 1, 2, 3, 4:
										v69 = v46
									default:
										v57 = int32(2048)
										if v54 == int32(826901527) {
											v63 = v57
											v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
											v65 = v64 | v63
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
											v69 = v46
										} else {
											if v54 == int32(2140104148) {
												v63 = v57
												v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
												v65 = v64 | v63
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
												v69 = v46
											} else {
												v69 = v46
											}
										}
									}
									return v69
								} else {
									v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 160, 1))))
									if v31 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l1
										v46 = int32(1)
										v51 = base.AtomicRmwAdd32(m, l1+int32(164), int32(0), v46)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v46
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
										switch v54 - int32(2025223203) {
										case 0, 5:
											v63 = int32(1024)
											v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
											v65 = v64 | v63
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
											v69 = v46
										case 1, 2, 3, 4:
											v69 = v46
										default:
											v57 = int32(2048)
											if v54 == int32(826901527) {
												v63 = v57
												v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
												v65 = v64 | v63
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
												v69 = v46
											} else {
												if v54 == int32(2140104148) {
													v63 = v57
													v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
													v65 = v64 | v63
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
													v69 = v46
												} else {
													v69 = v46
												}
											}
										}
										return v69
									} else {
										v36 = int32(1)
										v38 = base.AtomicRmwSub32(m, v25+int32(164), int32(0), v36)
										if v38 != v36 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l1
											v46 = int32(1)
											v51 = base.AtomicRmwAdd32(m, l1+int32(164), int32(0), v46)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v46
											v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
											switch v54 - int32(2025223203) {
											case 0, 5:
												v63 = int32(1024)
												v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
												v65 = v64 | v63
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
												v69 = v46
											case 1, 2, 3, 4:
												v69 = v46
											default:
												v57 = int32(2048)
												if v54 == int32(826901527) {
													v63 = v57
													v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
													v65 = v64 | v63
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
													v69 = v46
												} else {
													if v54 == int32(2140104148) {
														v63 = v57
														v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
														v65 = v64 | v63
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
														v69 = v46
													} else {
														v69 = v46
													}
												}
											}
											return v69
										} else {
											F_FreeX509(m, v25)
											mBase = m.M
											v42 = m.ExcPending
											if v42 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v25)
												mBase = m.M
												v44 = m.ExcPending
												if v44 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l1
													v46 = int32(1)
													v51 = base.AtomicRmwAdd32(m, l1+int32(164), int32(0), v46)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v46
													v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
													switch v54 - int32(2025223203) {
													case 0, 5:
														v63 = int32(1024)
														v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
														v65 = v64 | v63
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
														v69 = v46
													case 1, 2, 3, 4:
														v69 = v46
													default:
														v57 = int32(2048)
														if v54 == int32(826901527) {
															v63 = v57
															v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
															v65 = v64 | v63
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
															v69 = v46
														} else {
															if v54 == int32(2140104148) {
																v63 = v57
																v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
																v65 = v64 | v63
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v65)
																v69 = v46
															} else {
																v69 = v46
															}
														}
													}
													return v69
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
func F_wolfSSL_CTX_use_certificate_chain_buffer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	if l0 == int32(0) {
		v6 = int32(0)
		v7 = int32(1)
		v13 = F_ProcessBuffer(m, v6, l1, l2, v7, v6, v6, v6, v7, v7, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v13
		}
	} else {
		v18 = int32(1)
		v19 = int32(0)
		v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		v28 = F_ProcessBuffer(m, l0, l1, l2, v18, v19, v19, v19, v18, base.B2i32(v23&int32(2) == v19), l0)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			return v28
		}
	}
}
func F_wolfSSL_CTX_use_certificate_chain_file_format(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v31 int32
	_ = v31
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
				v31 = int32(1)
				v33 = F_ProcessBuffer(m, v26, v23, v27, l2, v26, v26, v26, v31, v31, v8)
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
				v64 = F_ProcessBuffer(m, l0, v54, v55, l2, v56, v56, v56, int32(1), base.B2i32(v43&int32(2) == v56), v8)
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
