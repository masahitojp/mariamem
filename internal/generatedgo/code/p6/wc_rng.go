package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_RNG_DRBG_Reseed(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v63 = v12
	} else {
		if l1 == int32(0) {
			v63 = v12
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v17 == int32(0) {
				v63 = int32(1)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 47, 8))) = int64(0)
				v23, v23__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v10, int32(32), v23, v23__h)
				base.Simd_p_v128_store(m, v10, int32(16), v7, v7__h)
				base.Simd_p_v128_store(m, v10, int32(0), v7, v7__h)
				v30 = int32(1)
				v33 = v17 + int32(8)
				v35 = F_Hash_df(m, v17, v10, v30, v33, int32(55), l1, l2)
				mBase = m.M
				if v35 != 0 {
					v63 = v30
				} else {
					v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 47, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 47, 8))) = v36
					v38 = int32(32)
					v42 = int32(16)
					v46 = int32(0)
					base.Simd_p_fx38(m, v10, v33)
					v50 = base.AtomicFence(m)
					v57 = F_Hash_df(m, v17, v17+int32(63), v46, v33, int32(55), v46, v46)
					mBase = m.M
					if v57 != 0 {
						v63 = v30
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = int64(1)
						v63 = int32(0)
					}
				}
			}
		}
	}
	m.G0 = v10 - int32(-64)
	return v63
}
func F_wc_rng_new(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	v6 = F_wolfSSL_Malloc(m, int32(16))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v10 = F__InitRng(m, v6, l0, l1, l2)
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				if v10 == int32(0) {
					return v6
				} else {
					F_wolfSSL_Free(m, v6)
					v16 = m.ExcPending
					if v16 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		} else {
			return int32(0)
		}
	}
}
