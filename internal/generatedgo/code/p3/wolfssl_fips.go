package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_FIPS_drbg_generate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v7 = int32(0)
	if l0 == v7 {
		v22 = v7
		return v22
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v10 == int32(0) {
			v22 = v7
			return v22
		} else {
			v14 = F_wc_RNG_GenerateBlock(m, v10, l1, l2)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v14) <= base.Ui32(int32(1)) {
					v20 = int32(1)
				} else {
					v20 = v14
				}
				v22 = v20
				return v22
			}
		}
	}
}
func F_wolfSSL_FIPS_get_default_drbg(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v30 int32
	_ = v30
	v2, v2__h = 0x0, 0x0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995820, 0, 4)))
	if v4 == int32(0) {
		v8 = F_wolfSSL_Malloc(m, int32(40))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				v14 = int32(0)
				F_WOLFSSL_ERROR_LINE(m, v14, int32(8422918), int32(20439), int32(8706683), v14)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995820, 0, 4))) = v8
					v30 = v8
					return v30
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = int64(0)
				v23, v23__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v8, int32(16), v23, v23__h)
				base.Simd_p_v128_store(m, v8, int32(0), v2, v2__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995820, 0, 4))) = v8
				v30 = v8
				return v30
			}
		}
	} else {
		v30 = v4
		return v30
	}
}
