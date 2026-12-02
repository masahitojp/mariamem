package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_net_field_length_ll(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int64
	_ = v11
	var v23 int64
	_ = v23
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v39 int64
	_ = v39
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	if base.Ui32(v5) <= base.Ui32(int32(250)) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4 + int32(1)
		v11 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		return v11
	} else {
		switch v5 - int32(251) {
		case 0:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4 + int32(1)
			return int64(4294967295)
		case 1:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4 + int32(3)
			v23 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 2))))
			return v23
		case 2:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4 + int32(4)
			v28 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 2))))
			v31 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(3))), 0, 1))))
			return v28 | v31<<(uint(int64(16))%64)
		default:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4 + int32(9)
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 8)))
			return v39
		}
	}
}
