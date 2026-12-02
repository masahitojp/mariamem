package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SHA512_256_Final(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	v4 = int32(-173)
	if l1 == int32(0) {
		v36 = v4
	} else {
		if l0 == int32(0) {
			v36 = v4
		} else {
			v9 = F_Sha512Final(m, l1)
			mBase = m.M
			if v9 != 0 {
				v36 = v9
			} else {
				v10 = int32(16)
				v14 = int32(0)
				v18, v18__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
				v21, v21__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
				v24, v24__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
				v27, v27__h = 0x2393b86b6f53b151, 0x963877195940eabd
				base.Simd_p_fx61(m, l1, l0, v18, v18__h, v21, v21__h, v24, v24__h, v27, v27__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4))) = v14
				v33, v33__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l1, int32(200), v33, v33__h)
				v36 = v14
			}
		}
	}
	if l1 != 0 {
		v39 = base.AtomicFence(m)
		v41 = l1 & int32(3)
		if v41 == int32(0) {
			base.MemoryFill(m, l1, int32(0), int32(224))
		} else {
			v48 = int32(4) - v41
			if v48 != 0 {
				base.MemoryFill(m, l1, int32(0), v48)
			} else {
			}
			v51 = l1 + v48
			v52 = int32(0)
			base.MemoryFill(m, v51, v52, int32(220))
			if v41 == v52 {
			} else {
				base.MemoryFill(m, v51+int32(220), int32(0), v41)
			}
		}
		v63 = base.AtomicFence(m)
	} else {
	}
	return base.B2i32(v36 == int32(0))
}
func F_wolfSSL_SHA512_Init(m *base.Module, l0 int32) int32 {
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
		v10, v10__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
		base.Simd_p_v128_store(m, l0, int32(48), v10, v10__h)
		v13, v13__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
		base.Simd_p_v128_store(m, l0, int32(32), v13, v13__h)
		v16, v16__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
		base.Simd_p_v128_store(m, l0, int32(16), v16, v16__h)
		v19, v19__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
		base.Simd_p_v128_store(m, l0, v7, v19, v19__h)
		v22, v22__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v22, v22__h)
		v26 = v7
	}
	return base.B2i32(v26 == int32(0))
}
