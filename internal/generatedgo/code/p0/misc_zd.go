package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZdlPvRKSt9nothrow_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	if l0 == int32(0) {
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v6 == int32(0) {
		} else {
			v10 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v13 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v10))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
