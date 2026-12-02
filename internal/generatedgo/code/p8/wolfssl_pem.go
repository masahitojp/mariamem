package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_PEM_get_EVP_CIPHER_INFO(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l0
	if l0 == v3 {
		v23 = v3
	} else {
		if l1 == int32(0) {
			v23 = v3
		} else {
			v14 = int32(0)
			base.MemoryFill(m, l1, v14, int32(140))
			v19 = F_strlen(m, l0)
			mBase = m.M
			v20 = F_wc_EncryptedInfoParse(m, l1, v7+int32(12), v19)
			mBase = m.M
			v23 = base.B2i32(v20 == v14)
		}
	}
	m.G0 = v7 + int32(16)
	return v23
}
func F_wolfSSL_PEM_read_bio_PrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v5
	if l0 == v5 {
		v76 = v5
		F_FreeDer(m, v9+int32(8))
		mBase = m.M
		v80 = m.ExcPending
		if v80 != 0 {
			return int32(0)
		} else {
			m.G0 = v9 + int32(16)
			return v76
		}
	} else {
		v24 = F_pem_read_bio_key(m, l0, l2, l3, int32(1), v9+int32(4), v9+int32(8))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v24 < int32(0) {
				v76 = v5
				F_FreeDer(m, v9+int32(8))
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(16)
					return v76
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v31
				v33 = int32(16)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				if v34 <= int32(826901526) {
					if v34 == int32(0) {
						v51 = v33
					} else {
						if v34 != int32(826901010) {
							v51 = int32(-1)
						} else {
							v51 = int32(17)
						}
					}
				} else {
					if v34 == int32(826901527) {
						v51 = int32(18)
					} else {
						if v34 == int32(2025223203) {
							v51 = v33
						} else {
							if v34 != int32(2058777635) {
								v51 = int32(-1)
							} else {
								v51 = int32(28)
							}
						}
					}
				}
				if l1 == int32(0) {
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v54 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v54
					}
				}
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
				v63 = F_d2i_evp_pkey(m, v51, v9+int32(12), v9, v61, int32(1))
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					if v63 == int32(0) {
						v76 = v5
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						if l1 == int32(0) {
							v76 = v67
						} else {
							if v67 == int32(0) {
								v76 = v67
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
								v76 = v67
							}
						}
					}
					F_FreeDer(m, v9+int32(8))
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(16)
						return v76
					}
				}
			}
		}
	}
}
func F_wolfSSL_PEM_write_X509(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v3 = int32(0)
	if l0 == v3 {
		v35 = v3
		return v35
	} else {
		if l1 == int32(0) {
			v35 = v3
			return v35
		} else {
			v10 = F_wolfSSL_BIO_new(m, int32(18530588))
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v10 == int32(0) {
					v35 = v3
					return v35
				} else {
					v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 1))))
					if v16 != int32(6) {
						v19 = F_wolfSSL_BIO_free(m, v10)
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return int32(0)
						} else {
							v22 = F_wolfSSL_PEM_write_bio_X509(m, int32(0), l1)
							mBase = m.M
							v23 = m.ExcPending
							if v23 != 0 {
								return int32(0)
							} else {
								return v22
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l0
						v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 81, 1))))
						v28 = v26 & int32(253)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 81, 1))) = uint8(v28)
						v30 = F_wolfSSL_PEM_write_bio_X509(m, v10, l1)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							v32 = F_wolfSSL_BIO_free(m, v10)
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return int32(0)
							} else {
								v35 = v30
								return v35
							}
						}
					}
				}
			}
		}
	}
}
