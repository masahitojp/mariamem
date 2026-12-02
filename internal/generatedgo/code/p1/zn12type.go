package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12Type_handler24get_handler_by_real_typeE16enum_field_types(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	if base.Ui32(l0) <= base.Ui32(int32(255)) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 16991688, 4)))
		v8 = v7
	} else {
		v8 = int32(0)
	}
	return v8
}
func F__ZN12Type_handler25get_handler_by_field_typeE16enum_field_types(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	if base.Ui32(l0) <= base.Ui32(int32(255)) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 16990664, 4)))
		v9 = v8
	} else {
		v9 = int32(18767864)
	}
	return v9
}
