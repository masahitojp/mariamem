package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_well_formed_char_length_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = l1
	v16 = int32(0)
	goto L4
L2:
	;
	v43 = l1
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	return l3
L4:
	;
	v19 = v12 + int32(4)
	if base.Ui32(l2) < base.Ui32(v19) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v43 = l1 + l3<<(uint(int32(2))%32)
	goto L3
L6:
	;
	v34 = v16 + int32(1)
	if l3 != v34 {
		v12 = v19
		v16 = v34
		goto L4
	} else {
		goto L14
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v12
	if base.Ui32(v12) < base.Ui32(l2) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v21 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(1))), 0, 1))))
	if base.Ui32(v24) < base.Ui32(int32(17)) {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	v30 = v12
	goto L13
L12:
	;
	v30 = int32(0)
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v30
	return v16
L14:
	;
	goto L5
}
