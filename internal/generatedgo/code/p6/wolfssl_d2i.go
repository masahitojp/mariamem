package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_d2i_ASN1_UTF8STRING(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_d2i_ASN1_STRING(m, l0, l1, l2, int32(12))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_d2i_PKCS12_bio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	v3 = int32(0)
	if l0 == v3 {
		v47 = v3
		return v47
	} else {
		v8 = F_wolfSSL_BIO_get_len(m, l0)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 <= int32(0) {
				v47 = v3
				return v47
			} else {
				v14 = F_wolfSSL_Malloc(m, v8)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					if v14 == int32(0) {
						v47 = v3
						return v47
					} else {
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v19 = F_wc_PKCS12_new_ex(m, v18)
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return int32(0)
						} else {
							if v19 == int32(0) {
								F_wolfSSL_Free(m, v14)
								mBase = m.M
								v24 = m.ExcPending
								if v24 != 0 {
									return int32(0)
								} else {
									v42 = int32(0)
									if l1 == int32(0) {
										v47 = v42
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v42
										v47 = v42
									}
									return v47
								}
							} else {
								v25 = F_wolfSSL_BIO_read(m, l0, v14, v8)
								mBase = m.M
								v26 = m.ExcPending
								if v26 != 0 {
									return int32(0)
								} else {
									if v25 != v8 {
										F_wolfSSL_Free(m, v14)
										mBase = m.M
										v29 = m.ExcPending
										if v29 != 0 {
											return int32(0)
										} else {
											F_wc_PKCS12_free(m, v19)
											mBase = m.M
											v38 = m.ExcPending
											if v38 != 0 {
												return int32(0)
											} else {
												v42 = int32(0)
												if l1 == int32(0) {
													v47 = v42
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v42
													v47 = v42
												}
												return v47
											}
										}
									} else {
										v30 = F_wc_d2i_PKCS12(m, v14, v8, v19)
										mBase = m.M
										v31 = m.ExcPending
										if v31 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v14)
											mBase = m.M
											v33 = m.ExcPending
											if v33 != 0 {
												return int32(0)
											} else {
												if int32(0) <= v30 {
													v42 = v19
													if l1 == int32(0) {
														v47 = v42
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v42
														v47 = v42
													}
													return v47
												} else {
													F_wc_PKCS12_free(m, v19)
													mBase = m.M
													v38 = m.ExcPending
													if v38 != 0 {
														return int32(0)
													} else {
														v42 = int32(0)
														if l1 == int32(0) {
															v47 = v42
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v42
															v47 = v42
														}
														return v47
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
