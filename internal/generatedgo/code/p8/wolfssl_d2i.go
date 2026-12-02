package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_d2i_ASN1_OCTET_STRING(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_d2i_ASN1_STRING(m, l0, l1, l2, int32(4))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_d2i_ECPKParameters(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfssl_ec_group_d2i(m, l0, l1, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_wolfSSL_d2i_X509_NAME(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v19 int32
	_ = v19
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(1424)
	m.G0 = v8
	if l1 == v4 {
		v93 = v4
		m.G0 = v8 + int32(1424)
		return v93
	} else {
		if l2 <= int32(0) {
			v93 = v4
			m.G0 = v8 + int32(1424)
			return v93
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v14 == int32(0) {
				v93 = v4
				m.G0 = v8 + int32(1424)
				return v93
			} else {
				v17 = int32(0)
				v18, v18__h = 0x0, 0x0
				if v8 != 0 {
					v19 = int32(0)
					base.MemoryFill(m, v8, v19, int32(1420))
					v22, v22__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v8, int32(1272), v22, v22__h)
					v25 = int32(12)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1148, 1))) = uint8(v25)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1136, 1))) = uint8(v25)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1124, 1))) = uint8(v25)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1112, 1))) = uint8(v25)
					v33 = int32(19)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1100, 1))) = uint8(v33)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1088, 1))) = uint8(v25)
					v37 = int32(127)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1006, 2))) = uint16(v37)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 856, 4))) = v17
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 852, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 844, 4))) = v14
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 1))) = uint8(v25)
					base.Simd_p_v128_store(m, v8, int32(1256), v18, v18__h)
					base.Simd_p_v128_store(m, v8, int32(1288), v18, v18__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1304, 4))) = v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1252, 4))) = v17
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1276, 4))) = int32(-2)
				} else {
				}
				v54 = F_GetName(m, v8, int32(1), l2)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return int32(0)
				} else {
					if v54 != 0 {
						v88 = v4
						F_FreeDecodedCert(m, v8)
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							return int32(0)
						} else {
							v93 = v88
							m.G0 = v8 + int32(1424)
							return v93
						}
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 856, 4)))
						v60 = F_wolfSSL_Malloc(m, int32(1292))
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							if v60 == int32(0) {
								v88 = v4
								F_FreeDecodedCert(m, v8)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									return int32(0)
								} else {
									v93 = v88
									m.G0 = v8 + int32(1424)
									return v93
								}
							} else {
								if v60 != 0 {
									v67 = int32(0)
									base.MemoryFill(m, v60+int32(8), v67, int32(1280))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1288, 4))) = v58
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v60 + int32(12)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v67
								} else {
								}
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1240, 4)))
								v77 = F_wolfSSL_X509_NAME_copy(m, v76, v60)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									if v77 != int32(1) {
										F_FreeX509Name(m, v60)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v60)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												return int32(0)
											} else {
												v88 = v4
												F_FreeDecodedCert(m, v8)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													return int32(0)
												} else {
													v93 = v88
													m.G0 = v8 + int32(1424)
													return v93
												}
											}
										}
									} else {
										if l0 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v60
										} else {
										}
										v88 = v60
										F_FreeDecodedCert(m, v8)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return int32(0)
										} else {
											v93 = v88
											m.G0 = v8 + int32(1424)
											return v93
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
