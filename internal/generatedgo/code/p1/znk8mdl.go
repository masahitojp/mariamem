package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK8MDL_lock15MDL_backup_lock33incompatible_waiting_types_bitmapEv(m *base.Module, l0 int32) int32 {
	return int32(16944032)
}
func F__ZNK8MDL_lock15MDL_object_lock17conflicting_locksEPK10MDL_ticket(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	return base.B2i32(v3 < int32(5))
}
