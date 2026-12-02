package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_Sha512_224Free(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v28 int32
	_ = v28
	if l0 != 0 {
		v4 = base.AtomicFence(m)
		v6 = l0 & int32(3)
		if v6 == int32(0) {
			base.MemoryFill(m, l0, int32(0), int32(224))
		} else {
			v13 = int32(4) - v6
			if v13 != 0 {
				base.MemoryFill(m, l0, int32(0), v13)
			} else {
			}
			v16 = l0 + v13
			v17 = int32(0)
			base.MemoryFill(m, v16, v17, int32(220))
			if v6 == v17 {
			} else {
				base.MemoryFill(m, v16+int32(220), int32(0), v6)
			}
		}
		v28 = base.AtomicFence(m)
	} else {
	}
	return
}
func F_wc_Sha512_256Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(224)
	m.G0 = v8
	if v8 == v4 {
		v37 = int32(-173)
	} else {
		v17 = int32(0)
		base.MemoryFill(m, v8-int32(-64), v17, int32(160))
		v20, v20__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
		base.Simd_p_v128_store(m, v8, int32(48), v20, v20__h)
		v23, v23__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
		base.Simd_p_v128_store(m, v8, int32(32), v23, v23__h)
		v26, v26__h = 0x2393b86b6f53b151, 0x963877195940eabd
		base.Simd_p_v128_store(m, v8, int32(16), v26, v26__h)
		v29, v29__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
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
			v44 = int32(-173)
			if v8 == int32(0) {
				v76 = v44
			} else {
				if l2 == int32(0) {
					v76 = v44
				} else {
					v49 = F_Sha512Final(m, v8)
					mBase = m.M
					if v49 != 0 {
						v76 = v49
					} else {
						v50 = int32(16)
						v54 = int32(0)
						v58, v58__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
						v61, v61__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
						v64, v64__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
						v67, v67__h = 0x2393b86b6f53b151, 0x963877195940eabd
						base.Simd_p_fx61(m, v8, l2, v58, v58__h, v61, v61__h, v64, v64__h, v67, v67__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v54
						v73, v73__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v8, int32(200), v73, v73__h)
						v76 = v54
					}
				}
			}
			v77 = v76
		} else {
			v77 = v40
		}
		if v8 != 0 {
			v80 = base.AtomicFence(m)
			v82 = v8 & int32(3)
			if v82 == int32(0) {
				base.MemoryFill(m, v8, int32(0), int32(224))
			} else {
				v89 = int32(4) - v82
				if v89 != 0 {
					base.MemoryFill(m, v8, int32(0), v89)
				} else {
				}
				v92 = v8 + v89
				v93 = int32(0)
				base.MemoryFill(m, v92, v93, int32(220))
				if v82 == v93 {
				} else {
					base.MemoryFill(m, v92+int32(220), int32(0), v82)
				}
			}
			v104 = base.AtomicFence(m)
		} else {
		}
		v108 = v77
	} else {
		v108 = v37
	}
	m.G0 = v8 + int32(224)
	return v108
}
