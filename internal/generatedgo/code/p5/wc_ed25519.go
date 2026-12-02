package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ed25519_export_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v29 int32
	_ = v29
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v33 int32
	_ = v33
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v66 int32
	_ = v66
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v70 int32
	_ = v70
	v8 = int32(-173)
	if l0 == int32(0) {
		v70 = v8
		return v70
	} else {
		if l2 == int32(0) {
			v70 = v8
			return v70
		} else {
			if l1 == int32(0) {
				v70 = v8
				return v70
			} else {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
				if v15&int32(1) == int32(0) {
					v70 = v8
					return v70
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v21 = int32(64)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v21
					if base.Ui32(v20) < base.Ui32(v21) {
						return int32(-132)
					} else {
						v29 = int32(48)
						v33 = int32(32)
						v41 = int32(0)
						base.Simd_p_fx732(m, l0, l1)
						if l3 == v41 {
							v70 = v8
							return v70
						} else {
							if l4 == int32(0) {
								v70 = v8
								return v70
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if base.Ui32(v47) <= base.Ui32(int32(31)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(32)
									return int32(-132)
								} else {
									v54 = int32(0)
									v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
									if v55&int32(2) == v54 {
										v70 = v54
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(32)
										v62 = int32(16)
										v66 = int32(0)
										base.Simd_p_fx42(m, l0, l3)
										v70 = v54
									}
									return v70
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wc_ed25519_export_private(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v26 int32
	_ = v26
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v30 int32
	_ = v30
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	v6 = int32(-173)
	if l0 == int32(0) {
		v41 = v6
	} else {
		if l2 == int32(0) {
			v41 = v6
		} else {
			if l1 == int32(0) {
				v41 = v6
			} else {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
				if v13&int32(1) == int32(0) {
					v41 = v6
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v19 = int32(64)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v19
					if base.Ui32(v18) < base.Ui32(v19) {
						v41 = int32(-132)
					} else {
						v26 = int32(48)
						v30 = int32(32)
						v38 = int32(0)
						base.Simd_p_fx732(m, l0, l1)
						v41 = v38
					}
				}
			}
		}
	}
	return v41
}
