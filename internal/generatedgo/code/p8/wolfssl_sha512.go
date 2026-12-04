package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SHA512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58 int32
	_ = v58
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v62 int32
	_ = v62
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v66 int32
	_ = v66
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(224)
	m.G0 = v8
	if v8 == v4 {
		v37 = int32(-173)
	} else {
		v17 = int32(0)
		base.MemoryFill(m, v8-int32(-64), v17, int32(160))
		v20, v20__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
		base.Simd_p_v128_store(m, v8, int32(48), v20, v20__h)
		v23, v23__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
		base.Simd_p_v128_store(m, v8, int32(32), v23, v23__h)
		v26, v26__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
		base.Simd_p_v128_store(m, v8, int32(16), v26, v26__h)
		v29, v29__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
		base.Simd_p_v128_store(m, v8, v17, v29, v29__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4))) = v4
		v33, v33__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v8, int32(200), v33, v33__h)
		v37 = v17
	}
	if v37 == int32(0) {
		v40 = F_wc_Sha512Update(m, v8, l0, l1)
		mBase = m.M
		if v40 == int32(0) {
			if l2 != 0 {
				v46 = l2
			} else {
				v46 = int32(18972912)
			}
			v48 = int32(-173)
			if v8 == int32(0) {
				v88 = v48
			} else {
				if v46 == int32(0) {
					v88 = v48
				} else {
					v53 = F_Sha512Final(m, v8)
					mBase = m.M
					if v53 != 0 {
						v88 = v53
					} else {
						v54 = int32(48)
						v58 = int32(32)
						v62 = int32(16)
						v66 = int32(0)
						v70, v70__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
						v73, v73__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
						v76, v76__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
						v79, v79__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
						base.Simd_p_fx122(m, v8, v46, v70, v70__h, v73, v73__h, v76, v76__h, v79, v79__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v66
						v85, v85__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v8, int32(200), v85, v85__h)
						v88 = v66
					}
				}
			}
			if v88 != 0 {
				v89 = int32(0)
			} else {
				v89 = v46
			}
			v90 = v89
		} else {
			v90 = v4
		}
		if v8 != 0 {
			v93 = base.AtomicFence(m)
			v95 = v8 & int32(3)
			if v95 == int32(0) {
				base.MemoryFill(m, v8, int32(0), int32(224))
			} else {
				v102 = int32(4) - v95
				if v102 != 0 {
					base.MemoryFill(m, v8, int32(0), v102)
				} else {
				}
				v105 = v8 + v102
				v106 = int32(0)
				base.MemoryFill(m, v105, v106, int32(220))
				if v95 == v106 {
				} else {
					if v95 == int32(0) {
					} else {
						base.MemoryFill(m, v105+int32(220), int32(0), v95)
					}
				}
			}
			v119 = base.AtomicFence(m)
		} else {
		}
		v123 = v90
	} else {
		v123 = v4
	}
	m.G0 = v8 + int32(224)
	return v123
}
