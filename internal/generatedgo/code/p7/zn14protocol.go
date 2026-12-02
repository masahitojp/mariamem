package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Protocol_local14net_store_dataEPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4)))
	v8 = F_alloc_root(m, v5, l2+int32(5))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l2
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v8 + int32(4)
			if l2 != 0 {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				base.MemoryCopy(m, v18, l1, l2)
			} else {
			}
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+l2)), 0, 1))) = uint8(v23)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
			if base.Ui32(v26) < base.Ui32(l2) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4))) = l2
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 4)))
				v30 = v29
			} else {
				v30 = v25
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 4))) = v30 + int32(84)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4))) = v34 + int32(4)
		} else {
		}
		return base.B2i32(v8 == int32(0))
	}
}
