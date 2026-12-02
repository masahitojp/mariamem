package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN22subselect_union_engine17force_reexecutionEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1472, 1))))
	v5 = v3 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1472, 1))) = uint8(v5)
	return
}
func F__ZN22subselect_union_engine7no_rowsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int64
	_ = v10
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1432, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4)))
		if v5 == int32(0) {
			return int32(0)
		} else {
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 176, 8)))
			return base.B2i32(v10 == int64(0))
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1352, 4)))
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 8)))
		return base.B2i32(v15 == int64(0))
	}
}
