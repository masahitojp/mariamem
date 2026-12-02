package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_charlen_big5(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v41 int32
	_ = v41
	if base.Ui32(l2) <= base.Ui32(l1) {
		return int32(-101)
	} else {
		v7 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		if int32(0) <= v7 {
			return int32(1)
		} else {
			if base.Ui32(l2) < base.Ui32(l1+int32(2)) {
				return int32(-102)
			} else {
				if base.Ui32((v7+int32(95))&int32(255)) <= base.Ui32(int32(88)) {
					v23 = int32(2)
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
					if base.Ui32(int32(192)) < base.Ui32((v24-int32(127))&int32(255)) {
						v41 = v23
					} else {
						if base.Ui32(int32(161)) < base.Ui32((v24+int32(1))&int32(255)) {
							v41 = v23
						} else {
							v41 = int32(0)
						}
					}
				} else {
					v41 = int32(0)
				}
				return v41
			}
		}
	}
}
