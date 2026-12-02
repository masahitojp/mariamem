package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_aes_ctr_iv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v30, v30__h uint64
	_, _ = v30, v30__h
	if l0 == int32(0) {
		return
	} else {
		if l2 == int32(0) {
			return
		} else {
			if l1 != 0 {
				v10 = l0 + int32(32)
				if v10 == int32(0) {
				} else {
					v16 = l0 + int32(280)
					if l2 != 0 {
						v17 = int32(0)
						base.Simd_p_fx0(m, l2, v16)
					} else {
						v21, v21__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v16, int32(0), v21, v21__h)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 328, 4))) = int32(0)
				}
				return
			} else {
				base.Simd_p_fx632(m, l0, l2)
				return
			}
		}
	}
}
