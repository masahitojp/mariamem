package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ed25519_import_private_only(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v17 int32
	_ = v17
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	v5, v5__h = 0x0, 0x0
	v6 = int32(-173)
	if l1 != int32(32) {
		v48 = v6
	} else {
		if l0 == int32(0) {
			v48 = v6
		} else {
			if l2 == int32(0) {
				v48 = v6
			} else {
				v17 = int32(0)
				base.Simd_p_fx237(m, l0, l2)
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
				v23 = v21 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v23)
				if v21&int32(2) == v17 {
					v48 = v17
				} else {
					v30 = F_wc_ed25519_check_key(m, l2)
					mBase = m.M
					if v30 == int32(0) {
						v48 = v17
					} else {
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
						v35 = v33 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v35)
						v37 = base.AtomicFence(m)
						v39 = l2 + int32(32)
						v40, v40__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v39, int32(16), v40, v40__h)
						base.Simd_p_v128_store(m, v39, int32(0), v5, v5__h)
						v45 = base.AtomicFence(m)
						v48 = v30
					}
				}
			}
		}
	}
	return v48
}
