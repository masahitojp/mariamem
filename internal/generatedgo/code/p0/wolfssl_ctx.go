package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CTX_GetDevId(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	if l1 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4484, 4)))
		v5 = v3
	} else {
		v5 = int32(-2)
	}
	if l0 == int32(0) {
		v11 = v5
	} else {
		if v5 != int32(-2) {
			v11 = v5
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
			v11 = v10
		}
	}
	return v11
}
func F_wolfSSL_CTX_GetObjectSize(m *base.Module) int32 {
	return int32(364)
}
func F_wolfSSL_CTX_LoadCRLFile(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		v9 = F_wolfSSL_CertManagerLoadCRLFile(m, v8, l1, l2)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v9
		}
	}
}
func F_wolfSSL_CTX_UseClientSuites(m *base.Module, l0 int32) int32 {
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
		v8 = v6 | int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v8)
		return int32(0)
	}
}
func F_wolfSSL_CTX_UseSecureRenegotiation(m *base.Module, l0 int32) int32 {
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
		v8 = v6 | int32(32)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v8)
		return int32(1)
	}
}
func F_wolfSSL_CTX_UseSupportedCurve(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v4 = int32(-173)
	if l0 == int32(0) {
		v29 = v4
		return v29
	} else {
		v11 = (l1 - int32(15)) & int32(65535)
		if base.Ui32(v11) <= base.Ui32(int32(245)) {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(15930416))), 0, 1))))
			v17 = v16
		} else {
			v17 = int32(0)
		}
		if v17 == int32(0) {
			v29 = v4
			return v29
		} else {
			v20 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 1))) = uint8(v20)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
			v25 = F_TLSX_UseSupportedCurve(m, l0+int32(344), l1, v24)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = v25
				return v29
			}
		}
	}
}
func F_wolfSSL_CTX_get_options(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
		return v6
	}
}
func F_wolfSSL_CTX_load_verify_locations_compat(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_wolfSSL_CTX_load_verify_locations_ex(m, l0, l1, l2, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_CTX_sess_set_remove_cb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_CTX_set_cipher_list(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v3 = int32(0)
	if l0 == v3 {
		v13 = v3
		return v13
	} else {
		v6 = F_AllocateCtxSuites(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 != 0 {
				v13 = v3
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
				v12 = F_wolfSSL_parse_cipher_list(m, l0, int32(0), v11, l1)
				mBase = m.M
				v13 = v12
			}
			return v13
		}
	}
}
func F_wolfSSL_CTX_set_default_passwd_cb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_CTX_set_msg_callback(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_CTX_set_tlsext_opaque_prf_input_callback_arg(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_CTX_use_PrivateKey_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == int32(0) {
		v12 = int32(0)
		v13 = int32(1)
		v19 = F_ProcessBuffer(m, v12, l1, l2, l3, v13, v12, v8+int32(12), v12, v13, l0)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v35 = v19
			m.G0 = v8 + int32(16)
			return v35
		}
	} else {
		v24 = int32(0)
		v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		v33 = F_ProcessBuffer(m, l0, l1, l2, l3, int32(1), v24, v8+int32(12), v24, base.B2i32(v28&int32(2) == v24), l0)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			v35 = v33
			m.G0 = v8 + int32(16)
			return v35
		}
	}
}
func F_wolfSSL_CTX_use_certificate_chain_file(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	v5 = m.G0
	v7 = v5 - int32(1040)
	m.G0 = v7
	if l0 == int32(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(1024)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v7 + int32(16)
		v18 = F_wolfssl_read_file_static(m, l1, v7+int32(4), v7)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			if v18 == int32(0) {
				v25 = int32(0)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				v27 = int32(1)
				v33 = F_ProcessBuffer(m, v25, v22, v26, v27, v25, v25, v25, v27, v27, v7)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v35 = v33
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					if v36 == int32(0) {
						v77 = v35
						m.G0 = v7 + int32(1040)
						return base.B2i32(v77 == int32(1))
					} else {
						if v22 == int32(0) {
							v77 = v35
							m.G0 = v7 + int32(1040)
							return base.B2i32(v77 == int32(1))
						} else {
							F_wolfSSL_Free(m, v22)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v77 = v35
								m.G0 = v7 + int32(1040)
								return base.B2i32(v77 == int32(1))
							}
						}
					}
				}
			} else {
				v35 = v18
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				if v36 == int32(0) {
					v77 = v35
					m.G0 = v7 + int32(1040)
					return base.B2i32(v77 == int32(1))
				} else {
					if v22 == int32(0) {
						v77 = v35
						m.G0 = v7 + int32(1040)
						return base.B2i32(v77 == int32(1))
					} else {
						F_wolfSSL_Free(m, v22)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v77 = v35
							m.G0 = v7 + int32(1040)
							return base.B2i32(v77 == int32(1))
						}
					}
				}
			}
		}
	} else {
		v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(1024)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v7 + int32(16)
		v51 = F_wolfssl_read_file_static(m, l1, v7+int32(4), v7)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return int32(0)
		} else {
			if v51 != 0 {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				v67 = v53
				v68 = v51
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				if v69 == int32(0) {
					v77 = v68
					m.G0 = v7 + int32(1040)
					return base.B2i32(v77 == int32(1))
				} else {
					if v67 == int32(0) {
						v77 = v68
						m.G0 = v7 + int32(1040)
						return base.B2i32(v77 == int32(1))
					} else {
						F_wolfSSL_Free(m, v67)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							v77 = v68
							m.G0 = v7 + int32(1040)
							return base.B2i32(v77 == int32(1))
						}
					}
				}
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				v56 = int32(1)
				v57 = int32(0)
				v65 = F_ProcessBuffer(m, l0, v54, v55, v56, v57, v57, v57, v56, base.B2i32(v43&int32(2) == v57), v7)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					v67 = v54
					v68 = v65
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					if v69 == int32(0) {
						v77 = v68
						m.G0 = v7 + int32(1040)
						return base.B2i32(v77 == int32(1))
					} else {
						if v67 == int32(0) {
							v77 = v68
							m.G0 = v7 + int32(1040)
							return base.B2i32(v77 == int32(1))
						} else {
							F_wolfSSL_Free(m, v67)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return int32(0)
							} else {
								v77 = v68
								m.G0 = v7 + int32(1040)
								return base.B2i32(v77 == int32(1))
							}
						}
					}
				}
			}
		}
	}
}
