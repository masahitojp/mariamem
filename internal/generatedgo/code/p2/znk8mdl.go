package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK8MDL_lock15MDL_object_lock18needs_notificationEPK10MDL_ticket(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	return base.B2i32(int32(1)<<(uint(v4)%32)&int32(896) != int32(0))
}
