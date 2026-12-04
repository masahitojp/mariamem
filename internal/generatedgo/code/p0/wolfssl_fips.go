package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_FIPS_drbg_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	if l0 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997996, 0, 4)))
		if v4 == l0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997996, 0, 4))) = int32(0)
		} else {
		}
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v9 != 0 {
			F_wc_rng_free(m, v9)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return
			} else {
				v12 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v12
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_FIPS_drbg_instantiate(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	v4 = int32(0)
	if l0 == v4 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v9 == int32(0) {
			v13 = F_wc_rng_new(m, l1, l2, int32(0))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
				if v13 == int32(0) {
					v25 = v4
				} else {
					v21 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v21
					v25 = v21
				}
				return v25
			}
		} else {
			v21 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v21
			v25 = v21
			return v25
		}
	}
}
func F_wolfSSL_FIPS_drbg_reseed(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v48 int32
	_ = v48
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v52 int32
	_ = v52
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	v4 = int32(0)
	if l0 == v4 {
		v76 = v4
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v7 == int32(0) {
			v76 = v4
		} else {
			v13, v13__h = 0x0, 0x0
			v14 = m.G0
			v16 = v14 + int32(-64)
			m.G0 = v16
			v18 = int32(-173)
			if v7 == int32(0) {
				v69 = v18
			} else {
				if l1 == int32(0) {
					v69 = v18
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					if v23 == int32(0) {
						v69 = int32(1)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 47, 8))) = int64(0)
						v29, v29__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v16, int32(32), v29, v29__h)
						base.Simd_p_v128_store(m, v16, int32(16), v13, v13__h)
						base.Simd_p_v128_store(m, v16, int32(0), v13, v13__h)
						v36 = int32(1)
						v39 = v23 + int32(8)
						v41 = F_Hash_df(m, v23, v16, v36, v39, int32(55), l1, l2)
						mBase = m.M
						if v41 != 0 {
							v69 = v36
						} else {
							v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 47, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 47, 8))) = v42
							v44 = int32(32)
							v48 = int32(16)
							v52 = int32(0)
							base.Simd_p_fx38(m, v16, v39)
							v56 = base.AtomicFence(m)
							v63 = F_Hash_df(m, v23, v23+int32(63), v52, v39, int32(55), v52, v52)
							mBase = m.M
							if v63 != 0 {
								v69 = v36
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = int64(1)
								v69 = int32(0)
							}
						}
					}
				}
			}
			m.G0 = v16 - int32(-64)
			v76 = base.B2i32(v69 == int32(0))
		}
	}
	return v76
}
func F_wolfSSL_FIPS_mode_set(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0 == int32(0))
}
