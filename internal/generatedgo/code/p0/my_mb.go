package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_mb_wc_utf8mb4_quick(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v96 int32
	_ = v96
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	v4 = int32(0)
	if base.Ui32(l2) <= base.Ui32(l1) {
		return int32(-101)
	} else {
		v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v13 = v11 & int32(255)
		if int32(0) <= v11 {
			v116 = v13
			v118 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v116
			v123 = v118
			return v123
		} else {
			if base.Ui32(v11) < base.Ui32(int32(-62)) {
				v123 = v4
				return v123
			} else {
				if base.Ui32(v11) <= base.Ui32(int32(-33)) {
					if base.Ui32(l2) < base.Ui32(l1+int32(2)) {
						return int32(-102)
					} else {
						v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
						v30 = (v26 ^ int32(-128)) & int32(255)
						if base.Ui32(int32(63)) < base.Ui32(v30) {
							v123 = v4
						} else {
							v116 = v13<<(uint(int32(6))%32)&int32(1984) | v30
							v118 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v116
							v123 = v118
						}
						return v123
					}
				} else {
					if base.Ui32(v11) <= base.Ui32(int32(-17)) {
						if base.Ui32(l2) < base.Ui32(l1+int32(3)) {
							return int32(-103)
						} else {
							v46 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
							if int32(-65) < v46 {
								v123 = v4
							} else {
								v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
								if int32(-65) < v49 {
									v123 = v4
								} else {
									if base.B2i32(v11 == int32(-32))&base.B2i32(base.Ui32(v46) < base.Ui32(int32(-96))) != 0 {
										v123 = v4
									} else {
										v57 = int32(63)
										v116 = v49&v57 | (v13<<(uint(int32(12))%32)&int32(61440) | v46&v57<<(uint(int32(6))%32))
										v118 = int32(3)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v116
										v123 = v118
									}
								}
							}
							return v123
						}
					} else {
						if base.Ui32(int32(-12)) < base.Ui32(v11) {
							v123 = v4
							return v123
						} else {
							if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
								return int32(-104)
							} else {
								v77 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
								if int32(-65) < v77 {
									v123 = v4
								} else {
									v80 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
									if int32(-65) < v80 {
										v123 = v4
									} else {
										v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
										if int32(-65) < v83 {
											v123 = v4
										} else {
											if base.B2i32(v11 == int32(-16))&base.B2i32(base.Ui32(v77) < base.Ui32(int32(-112))) != 0 {
												v123 = v4
											} else {
												if base.B2i32(v11 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v77)) != 0 {
													v123 = v4
												} else {
													v96 = int32(63)
													v116 = v83&v96 | (v13<<(uint(int32(18))%32)&int32(1835008) | v77&v96<<(uint(int32(12))%32) | v80&v96<<(uint(int32(6))%32))
													v118 = int32(4)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v116
													v123 = v118
												}
											}
										}
									}
								}
								return v123
							}
						}
					}
				}
			}
		}
	}
}
