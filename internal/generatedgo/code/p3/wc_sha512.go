package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_Sha512_224Transform(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	v3 = F_wc_Sha512Transform(m, l0, l1)
	return v3
}
func F_wc_Sha512_256Final(m *base.Module, l0 int32, l1 int32) int32 {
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
	v4 = int32(-173)
	if l0 == int32(0) {
		v36 = v4
	} else {
		if l1 == int32(0) {
			v36 = v4
		} else {
			v9 = F_Sha512Final(m, l0)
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
				base.Simd_p_fx61(m, l0, l1, v18, v18__h, v21, v21__h, v24, v24__h, v27, v27__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v14
				v33, v33__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(200), v33, v33__h)
				v36 = v14
			}
		}
	}
	return v36
}
func F_wc_Sha512_256Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	v7 = m.G0
	v9 = v7 - int32(224)
	m.G0 = v9
	if v9 == int32(0) {
		v36 = int32(-173)
	} else {
		v16 = int32(0)
		base.MemoryFill(m, v9-int32(-64), v16, int32(160))
		v19, v19__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
		base.Simd_p_v128_store(m, v9, int32(48), v19, v19__h)
		v22, v22__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
		base.Simd_p_v128_store(m, v9, int32(32), v22, v22__h)
		v25, v25__h = 0x2393b86b6f53b151, 0x963877195940eabd
		base.Simd_p_v128_store(m, v9, int32(16), v25, v25__h)
		v28, v28__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
		base.Simd_p_v128_store(m, v9, v16, v28, v28__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 216, 4))) = l3
		v32, v32__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v9, int32(200), v32, v32__h)
		v36 = v16
	}
	if v36 == int32(0) {
		v39 = F_wc_Sha512Update(m, v9, l0, l1)
		mBase = m.M
		if v39 == int32(0) {
			v43 = int32(-173)
			if v9 == int32(0) {
				v75 = v43
			} else {
				if l2 == int32(0) {
					v75 = v43
				} else {
					v48 = F_Sha512Final(m, v9)
					mBase = m.M
					if v48 != 0 {
						v75 = v48
					} else {
						v49 = int32(16)
						v53 = int32(0)
						v57, v57__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
						v60, v60__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
						v63, v63__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
						v66, v66__h = 0x2393b86b6f53b151, 0x963877195940eabd
						base.Simd_p_fx61(m, v9, l2, v57, v57__h, v60, v60__h, v63, v63__h, v66, v66__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4))) = v53
						v72, v72__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v9, int32(200), v72, v72__h)
						v75 = v53
					}
				}
			}
			v76 = v75
		} else {
			v76 = v39
		}
		if v9 != 0 {
			v79 = base.AtomicFence(m)
			v81 = v9 & int32(3)
			if v81 == int32(0) {
				base.MemoryFill(m, v9, int32(0), int32(224))
			} else {
				v88 = int32(4) - v81
				if v88 != 0 {
					base.MemoryFill(m, v9, int32(0), v88)
				} else {
				}
				v91 = v9 + v88
				v92 = int32(0)
				base.MemoryFill(m, v91, v92, int32(220))
				if v81 == v92 {
				} else {
					base.MemoryFill(m, v91+int32(220), int32(0), v81)
				}
			}
			v103 = base.AtomicFence(m)
		} else {
		}
		v107 = v76
	} else {
		v107 = v36
	}
	m.G0 = v9 + int32(224)
	return v107
}
