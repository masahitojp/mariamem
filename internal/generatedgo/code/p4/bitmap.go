package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_bitmap_is_clear_all(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	v4 = int32(1)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v6) < base.Ui32(v5) {
		v20 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v20
L2:
	;
	v9 = v5
	goto L3
L3:
	;
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	if v11 == int64(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v20 = int32(0)
	goto L1
L5:
	;
	v15 = v9 + int32(8)
	if base.Ui32(v15) <= base.Ui32(v6) {
		v9 = v15
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v20 = v4
	goto L1
}
