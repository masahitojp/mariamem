package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214collate_bynameIcED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502144)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.B2i32(v6 != int32(0))&base.B2i32(v6 != int32(8962648))&base.B2i32(v6 != int32(8962672))&base.B2i32(v6 != int32(27464304))&base.B2i32(v6 != int32(27464328)) != 0 {
		F_dlfree(m, v6)
		mBase = m.M
	} else {
	}
	return l0
}
