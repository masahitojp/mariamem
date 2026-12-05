package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_tailoring_none(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913592, 0, 8)))
	if l2 != 0 {
		v7 = int64(0)
	} else {
		v7 = v6
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v7
	return
}
func F_my_tailoring_sjis_bin(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v8 int64
	_ = v8
	var v15 int64
	_ = v15
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913600, 0, 8)))
	switch l2 {
	case 0:
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913592, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		return
	case 1:
		v28 = v6
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v28
		return
	default:
		if l2&int32(-194) == int32(0) {
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913608, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v15
			return
		} else {
			if base.Ui32(l2) < base.Ui32(int32(8)) {
				v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913616, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v20
				return
			} else {
				v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913624, 0, 8)))
				if base.Ui32(l2) <= base.Ui32(int32(15)) {
					v27 = v23
				} else {
					v27 = int64(0)
				}
				v28 = v27
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v28
				return
			}
		}
	}
}
