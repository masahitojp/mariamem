package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_AES_set_decrypt_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v5 = int32(-1)
	if l0 == int32(0) {
		v39 = v5
	} else {
		if l2 == int32(0) {
			v39 = v5
		} else {
			v10 = int32(0)
			base.MemoryFill(m, l2, v10, int32(340))
			if l2 == v10 {
				v23 = int32(-173)
			} else {
				v18 = int32(0)
				base.MemoryFill(m, l2, v18, int32(332))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 332, 4))) = v10
				v23 = v18
			}
			if v23 != 0 {
				v39 = v5
			} else {
				v25 = int32(0)
				v27 = base.I32_div_s(l1, int32(8))
				v31 = int32(-173)
				if l2 == v25 {
					v37 = v31
				} else {
					if base.Ui32(int32(240)) < base.Ui32(v27) {
						v37 = v31
					} else {
						v36 = F_wc_AesSetKeyLocal(m, l2, l0, v27, v25, int32(1))
						mBase = m.M
						v37 = v36
					}
				}
				if v37 != 0 {
					v38 = int32(-1)
				} else {
					v38 = v25
				}
				v39 = v38
			}
		}
	}
	return v39
}
