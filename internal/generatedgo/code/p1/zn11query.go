package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Query_cache16set_min_res_unitEm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405516, 0, 4)))
	if base.Ui32(l0) < base.Ui32(v5) {
		v11 = (v5 + int32(7)) & int32(-8)
	} else {
		v11 = l0
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405520, 0, 4))) = v11
	return v11
}
