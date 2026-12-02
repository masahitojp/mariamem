package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SHA512_224_Init(m *base.Module, l0 int32) int32 {
	var v7 int32
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v26 int32
	_ = v26
	if l0 == int32(0) {
		v26 = int32(-173)
	} else {
		v7 = int32(0)
		base.MemoryFill(m, l0-int32(-64), v7, int32(160))
		v10, v10__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
		base.Simd_p_v128_store(m, l0, int32(48), v10, v10__h)
		v13, v13__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
		base.Simd_p_v128_store(m, l0, int32(32), v13, v13__h)
		v16, v16__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
		base.Simd_p_v128_store(m, l0, int32(16), v16, v16__h)
		v19, v19__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
		base.Simd_p_v128_store(m, l0, v7, v19, v19__h)
		v22, v22__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v22, v22__h)
		v26 = v7
	}
	return base.B2i32(v26 == int32(0))
}
func F_wolfSSL_SHA512_256_Init(m *base.Module, l0 int32) int32 {
	var v7 int32
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v26 int32
	_ = v26
	if l0 == int32(0) {
		v26 = int32(-173)
	} else {
		v7 = int32(0)
		base.MemoryFill(m, l0-int32(-64), v7, int32(160))
		v10, v10__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
		base.Simd_p_v128_store(m, l0, int32(48), v10, v10__h)
		v13, v13__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
		base.Simd_p_v128_store(m, l0, int32(32), v13, v13__h)
		v16, v16__h = 0x2393b86b6f53b151, 0x963877195940eabd
		base.Simd_p_v128_store(m, l0, int32(16), v16, v16__h)
		v19, v19__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
		base.Simd_p_v128_store(m, l0, v7, v19, v19__h)
		v22, v22__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v22, v22__h)
		v26 = v7
	}
	return base.B2i32(v26 == int32(0))
}
func F_wolfSSL_SHA512_Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v73 int32
	_ = v73
	v4 = int32(-173)
	if l1 == int32(0) {
		v44 = v4
	} else {
		if l0 == int32(0) {
			v44 = v4
		} else {
			v9 = F_Sha512Final(m, l1)
			mBase = m.M
			if v9 != 0 {
				v44 = v9
			} else {
				v10 = int32(48)
				v14 = int32(32)
				v18 = int32(16)
				v22 = int32(0)
				v26, v26__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
				v29, v29__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
				v32, v32__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
				v35, v35__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
				base.Simd_p_fx122(m, l1, l0, v26, v26__h, v29, v29__h, v32, v32__h, v35, v35__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4))) = v22
				v41, v41__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l1, int32(200), v41, v41__h)
				v44 = v22
			}
		}
	}
	if l1 != 0 {
		v47 = base.AtomicFence(m)
		v49 = l1 & int32(3)
		if v49 == int32(0) {
			base.MemoryFill(m, l1, int32(0), int32(224))
		} else {
			v56 = int32(4) - v49
			if v56 != 0 {
				base.MemoryFill(m, l1, int32(0), v56)
			} else {
			}
			v59 = l1 + v56
			v60 = int32(0)
			base.MemoryFill(m, v59, v60, int32(220))
			if v49 == v60 {
			} else {
				if v49 == int32(0) {
				} else {
					base.MemoryFill(m, v59+int32(220), int32(0), v49)
				}
			}
		}
		v73 = base.AtomicFence(m)
	} else {
	}
	return base.B2i32(v44 == int32(0))
}
