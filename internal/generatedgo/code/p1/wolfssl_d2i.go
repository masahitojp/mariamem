package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_d2i_X509_bio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	v3 = int32(0)
	if l0 == v3 {
		return int32(0)
	} else {
		v10 = F_wolfSSL_BIO_get_len(m, l0)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 <= int32(0) {
				F_WOLFSSL_ERROR_LINE(m, int32(-511), int32(8544015), int32(8782), int32(8707391), int32(0))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v25 = F_wolfSSL_Malloc(m, v10)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if v25 != 0 {
						v27 = F_wolfSSL_BIO_read(m, l0, v25, v10)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							if v27 == int32(0) {
								v44 = v3
								F_wolfSSL_Free(m, v25)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return int32(0)
								} else {
									v48 = v44
									return v48
								}
							} else {
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v33 = F_wolfSSL_X509_d2i_ex(m, int32(0), v25, v27, v32)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									if v33 == int32(0) {
										F_wolfSSL_Free(m, v25)
										mBase = m.M
										v38 = m.ExcPending
										if v38 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										if l1 == int32(0) {
											v44 = v33
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v33
											v44 = v33
										}
										F_wolfSSL_Free(m, v25)
										mBase = m.M
										v46 = m.ExcPending
										if v46 != 0 {
											return int32(0)
										} else {
											v48 = v44
											return v48
										}
									}
								}
							}
						}
					} else {
						v48 = v3
						return v48
					}
				}
			}
		}
	}
}
