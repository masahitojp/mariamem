package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_handle_escdsw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v68 int32
	_ = v68
	v10 = l0 - int32(6)
	if base.Ui32(int32(5)) < base.Ui32(v10) {
		v24 = int32(-2145648624)
		v25 = int32(1)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10<<(uint(int32(2))%32))), 16206764, 4)))
		v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10<<(uint(int32(1))%32))), 16206752, 2))))
		v24 = v17
		v25 = base.B2i32(l3&v20 == int32(0))
	}
	if v25 != 0 {
		v26 = l2 & int32(131072)
	} else {
		v26 = int32(0)
	}
	if v26 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l0 - int32(2145648640)
		return l1 + int32(4)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
		v37 = l1 + int32(4)
		if base.Ui32(int32(11)) < base.Ui32(l0) {
			v68 = v37
			return v68
		} else {
			v41 = int32(1) << (uint(l0) % 32)
			if v41&int32(192) == int32(0) {
				if v41&int32(768) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(393216)
					v68 = l1 + int32(8)
					return v68
				} else {
					if int32(1)<<(uint(l0)%32)&int32(3072) == int32(0) {
						v68 = v37
						return v68
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(524288)
						return l1 + int32(8)
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(131085)
				return l1 + int32(8)
			}
		}
	}
}
