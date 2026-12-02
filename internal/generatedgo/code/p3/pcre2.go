package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__pcre2_strcmp_8(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	v5 = l0
	v6 = l1
	goto L1
L1:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	if v9|v10 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if base.Ui32(v10) < base.Ui32(v9) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	return int32(0)
L4:
	;
	goto L5
L5:
	;
	v16 = int32(1)
	if v9 == v10 {
		v5 = v5 + v16
		v6 = v6 + v16
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L2
L7:
	;
	v24 = int32(1)
	goto L9
L8:
	;
	v24 = int32(-1)
	goto L9
L9:
	;
	return v24
}
