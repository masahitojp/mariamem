package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Log_eventC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int64
	_ = v5
	var v16 int32
	_ = v16
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v2
	v5 = int64(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+44)) = v5
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(l0))+40)) = uint16(v2)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+28)) = v2
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16)) = v2
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = int32(16752116)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403408, 0, 4)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = v5
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+36)) = v16
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = v5
	return l0
}
