package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_decimal_is_zero(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v2 < v7 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = int32(8)
	goto L3
L2:
	;
	v10 = v2
	goto L3
L3:
	;
	v13 = base.I32_div_s(v10+v7, int32(9))
	v18 = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v18 < v19 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v22 = int32(8)
	goto L6
L5:
	;
	v22 = v18
	goto L6
L6:
	;
	v25 = base.I32_div_s(v22+v19, int32(9))
	v30 = v4
	goto L7
L7:
	;
	if base.Ui32(v4+v13<<(uint(int32(2))%32)+v25<<(uint(int32(2))%32)) <= base.Ui32(v30) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	return int32(0)
L9:
	;
	return int32(1)
L10:
	;
	goto L11
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v35 == int32(0) {
		v30 = v30 + int32(4)
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L8
}
