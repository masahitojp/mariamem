package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_has_path(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	v2 = int32(47)
	v3 = F___strchrnul(m, l0, v2)
	mBase = m.M
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	if v5 == v2 {
		v9 = v3
	} else {
		v9 = int32(0)
	}
	return base.B2i32(v9 != int32(0))
}
