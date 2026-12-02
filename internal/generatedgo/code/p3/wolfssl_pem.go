package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_PEM_read_RSAPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_wolfSSL_PEM_read_RSA_PUBKEY(m, l0, l1, l2, l3)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_PEM_read_bio_X509_AUX(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_loadX509orX509REQFromPemBio(m, l0, l1, l2, l3, int32(44))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wolfSSL_PEM_write_RSAPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v12
	if l0 == v12 {
		v52 = v12
		m.G0 = v10 + int32(16)
		return v52
	} else {
		if l1 == int32(0) {
			v52 = v12
			m.G0 = v10 + int32(16)
			return v52
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			if v21 == int32(0) {
				v52 = v12
				m.G0 = v10 + int32(16)
				return v52
			} else {
				v28 = F_wolfSSL_PEM_write_mem_RSAPrivateKey(m, l1, l2, l3, l4, v10+int32(12), v10+int32(8))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v28 == int32(0) {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						v43 = v34
						v45 = v12
						if v43 == int32(0) {
							v52 = v45
							m.G0 = v10 + int32(16)
							return v52
						} else {
							F_wolfSSL_Free(m, v43)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								v52 = v45
								m.G0 = v10 + int32(16)
								return v52
							}
						}
					} else {
						v35 = int32(1)
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v39 = F_fwrite(m, v36, v35, v38, l0)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							if v39 == v38 {
								v43 = v36
								v45 = v35
							} else {
								v43 = v36
								v45 = int32(0)
							}
							if v43 == int32(0) {
								v52 = v45
								m.G0 = v10 + int32(16)
								return v52
							} else {
								F_wolfSSL_Free(m, v43)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									v52 = v45
									m.G0 = v10 + int32(16)
									return v52
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_PEM_write_RSAPublicKey(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfssl_pem_write_rsa_public_key(m, l0, l1, int32(15))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_wolfSSL_PEM_write_RSA_PUBKEY(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfssl_pem_write_rsa_public_key(m, l0, l1, int32(14))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_wolfSSL_PEM_write_bio_RSAPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v12
	if l0 == v12 {
		v50 = v12
		m.G0 = v10 + int32(16)
		return v50
	} else {
		if l1 == int32(0) {
			v50 = v12
			m.G0 = v10 + int32(16)
			return v50
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			if v21 == int32(0) {
				v50 = v12
				m.G0 = v10 + int32(16)
				return v50
			} else {
				v28 = F_wolfSSL_PEM_write_mem_RSAPrivateKey(m, l1, l2, l3, l4, v10+int32(12), v10+int32(8))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v28 == int32(0) {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						v43 = v34
						v44 = v12
						if v43 == int32(0) {
							v50 = v44
							m.G0 = v10 + int32(16)
							return v50
						} else {
							F_wolfSSL_Free(m, v43)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int32(0)
							} else {
								v50 = v44
								m.G0 = v10 + int32(16)
								return v50
							}
						}
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v38 = F_wolfSSL_BIO_write(m, l0, v36, v37)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							if int32(0) < v38 {
								v42 = int32(1)
							} else {
								v42 = v12
							}
							v43 = v36
							v44 = v42
							if v43 == int32(0) {
								v50 = v44
								m.G0 = v10 + int32(16)
								return v50
							} else {
								F_wolfSSL_Free(m, v43)
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return int32(0)
								} else {
									v50 = v44
									m.G0 = v10 + int32(16)
									return v50
								}
							}
						}
					}
				}
			}
		}
	}
}
