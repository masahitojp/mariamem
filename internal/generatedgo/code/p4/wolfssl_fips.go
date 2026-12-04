package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_FIPS_drbg_new(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	v4, v4__h = 0x0, 0x0
	v6 = F_wolfSSL_Malloc(m, int32(40))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			v12 = int32(0)
			F_WOLFSSL_ERROR_LINE(m, v12, int32(8422918), int32(20439), int32(8706838), v12)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 8))) = int64(0)
			v23, v23__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v6, int32(16), v23, v23__h)
			base.Simd_p_v128_store(m, v6, int32(0), v4, v4__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = l0
			if l0 != 0 {
				v30 = int32(0)
				v33 = F_wc_rng_new(m, v30, v30, v30)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v33
					if v33 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4))) = int32(1)
						return v6
					} else {
						v39 = int32(0)
						F_WOLFSSL_ERROR_LINE(m, v39, int32(8422918), int32(20439), int32(8706838), v39)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997996, 0, 4)))
							if v49 == v6 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997996, 0, 4))) = int32(0)
							} else {
							}
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
							if v54 != 0 {
								F_wc_rng_free(m, v54)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return int32(0)
								} else {
									v57 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4))) = v57
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v57
									F_wolfSSL_Free(m, v6)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										v65 = int32(0)
										return v65
									}
								}
							} else {
								F_wolfSSL_Free(m, v6)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									v65 = int32(0)
									return v65
								}
							}
						}
					}
				}
			} else {
				v65 = v6
				return v65
			}
		}
	}
}
