package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_charlen_8bit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v7 int32
	_ = v7
	if base.Ui32(l1) < base.Ui32(l2) {
		v7 = int32(1)
	} else {
		v7 = int32(-101)
	}
	return v7
}
func F_my_charlen_gbk(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v37 int32
	_ = v37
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
				v18 = v7 & int32(255)
				if v18 == int32(128) {
					v37 = int32(0)
				} else {
					if v18 == int32(255) {
						v37 = int32(0)
					} else {
						v23 = int32(2)
						v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
						if v24 < int32(-1) {
							v37 = v23
						} else {
							if base.Ui32(int32(192)) < base.Ui32((v24-int32(127))&int32(255)) {
								v37 = v23
							} else {
								v37 = int32(0)
							}
						}
					}
				}
				return v37
			}
		}
	}
}
func F_my_charlen_utf32(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
		return int32(-104)
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		if v9 != 0 {
			return int32(0)
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
			if base.Ui32(v14) < base.Ui32(int32(17)) {
				v17 = int32(4)
			} else {
				v17 = int32(0)
			}
			return v17
		}
	}
}
