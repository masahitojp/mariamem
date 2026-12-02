package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_bitmap_is_subset(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = v8
	v10 = v7
	goto L1
L1:
	;
	if base.Ui32(v6) < base.Ui32(v9) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return int32(0)
L3:
	;
	return int32(1)
L4:
	;
	goto L5
L5:
	;
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	v19 = int32(8)
	if v18&(v17^int64(-1)) == int64(0) {
		v9 = v9 + v19
		v10 = v10 + v19
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L2
}
