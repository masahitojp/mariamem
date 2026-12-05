package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_mb_wc_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	if base.Ui32(l2) < base.Ui32(l3) {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v7
		v10 = int32(1)
	} else {
		v10 = int32(-101)
	}
	return v10
}
func F_my_mb_wc_gbk(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v11 = v9 & int32(255)
		if int32(0) <= v9 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v11
			return int32(1)
		} else {
			if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
				return int32(-102)
			} else {
				v22 = int32(0)
				if v11 == int32(128) {
					v57 = v22
					return v57
				} else {
					if v11 == int32(255) {
						v57 = v22
						return v57
					} else {
						v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						if int32(-1) <= v27 {
							if base.Ui32((v27-int32(127))&int32(255)) < base.Ui32(int32(193)) {
								v57 = v22
								return v57
							} else {
								v40 = v27&int32(255) | v11<<(uint(int32(8))%32)
								if base.Ui32(int32(32016)) <= base.Ui32(v40-int32(33088)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
									return int32(-2)
								} else {
									v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40<<(uint(int32(1))%32)+int32(15345248))), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v51
									if v51 == int32(0) {
										return int32(-2)
									} else {
										v57 = int32(2)
										return v57
									}
								}
							}
						} else {
							v40 = v27&int32(255) | v11<<(uint(int32(8))%32)
							if base.Ui32(int32(32016)) <= base.Ui32(v40-int32(33088)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
								return int32(-2)
							} else {
								v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40<<(uint(int32(1))%32)+int32(15345248))), 0, 2))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v51
								if v51 == int32(0) {
									return int32(-2)
								} else {
									v57 = int32(2)
									return v57
								}
							}
						}
					}
				}
			}
		}
	}
}
