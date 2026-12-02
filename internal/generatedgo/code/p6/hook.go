package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_write_hook_for_undo(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v7 int64
	_ = v7
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v5
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	if v7&int64(72057594037927935) == int64(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v5 | v7
	} else {
	}
	return int32(0)
}
func F_write_hook_for_undo_bulk_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v8 int32
	_ = v8
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v11 int32
	_ = v11
	var v23 int64
	_ = v23
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	v6 = int64(0)
	v8 = int32(0)
	v10, v10__h = 0x0, 0x0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 336, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 8))) = v6
	base.Simd_p_v128_store(m, v11, int32(24), v10, v10__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 328, 8))) = int64(65535)
	v23 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 200, 8))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v8
	base.Simd_p_v128_store(m, v11, int32(40), v10, v10__h)
	v29 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1534, 2))) = uint16(v29)
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 8))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 48, 8))) = v34
	base.Simd_p_fx647(m, v33, v11, v10, v10__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 264, 8))) = v23
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 892, 4)))
	if v46 != 0 {
		v48 = int32(0)
		v50 = v8
		for {
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 260, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v50)), 0, 8))) = int64(-1)
			v59 = v48 + int32(1)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 892, 4)))
			if base.Ui32(v59) < base.Ui32(v60) {
				v48 = v59
				v50 = v50 + int32(8)
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v66
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8)))
	if v68&int64(72057594037927935) == int64(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v66 | v68
	} else {
	}
	return int32(0)
}
