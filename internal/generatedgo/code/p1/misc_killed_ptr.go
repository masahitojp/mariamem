package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_killed_ptr(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v3 = F_thd_kill_level(m, v2)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != int32(100) {
			return int32(0)
		} else {
			v11 = m.G1
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(188)
			return int32(1)
		}
	}
}
