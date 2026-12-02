package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_tailoring_cp1250_czech_cs(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v13 int64
	_ = v13
	var v17 int64
	_ = v17
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15911456, 0, 8)))
	switch l2 {
	case 0:
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15911448, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v13
	case 1:
		v27 = v7
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v27
	default:
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15911464, 0, 8)))
		if l2&int32(-194) != 0 {
			v26 = int64(0)
		} else {
			v26 = v17
		}
		v27 = v26
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v27
	}
	return
}
