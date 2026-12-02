package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11Field_short12type_handlerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	if v4&int32(32) != 0 {
		v7 = int32(18767600)
	} else {
		v7 = int32(18767528)
	}
	return v7
}
func F__ZNK11Field_short3cmpEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	if v6 == int32(1) {
		v9 = int32(65535)
		v10 = v5 & v9
		v12 = v4 & v9
		return base.B2i32(base.Ui32(v12) < base.Ui32(v10)) - base.B2i32(base.Ui32(v10) < base.Ui32(v12))
	} else {
		v17 = base.I32_extend16_s(v5)
		v18 = base.I32_extend16_s(v4)
		return base.B2i32(v18 < v17) - base.B2i32(v17 < v18)
	}
}
