package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_tailoring_bin_generic(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v25 int64
	_ = v25
	var v29 int64
	_ = v29
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913584, 0, 8)))
	switch l2 {
	case 0:
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913576, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		return
	case 1:
		v33 = v6
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v33
		return
	default:
		if l2&int32(-194) == int32(0) {
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913592, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v15
			return
		} else {
			if base.Ui32(l2) < base.Ui32(int32(8)) {
				v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913600, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v20
				return
			} else {
				if base.Ui32(l2) < base.Ui32(int32(16)) {
					v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913608, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v25
					return
				} else {
					v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913616, 0, 8)))
					if l2&int32(-224) != 0 {
						v32 = int64(0)
					} else {
						v32 = v29
					}
					v33 = v32
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v33
					return
				}
			}
		}
	}
}
func F_my_tailoring_latin2_czech_cs(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v13 int64
	_ = v13
	var v17 int64
	_ = v17
	var v27 int64
	_ = v27
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913584, 0, 8)))
	switch l2 {
	case 0:
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913576, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v13
	case 1:
		v27 = v7
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v27
	default:
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913592, 0, 8)))
		v27 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v27
	}
	return
}
