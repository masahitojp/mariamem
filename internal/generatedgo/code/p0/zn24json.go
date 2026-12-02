package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN24Json_writer_temp_disableC2EP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(10272))), 28, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v7 + int32(1)
	} else {
	}
	return l0
}
