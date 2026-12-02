package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_well_formed_char_length_gb2312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	if base.Ui32(l2) <= base.Ui32(l1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v56
	return l3 - v51
L2:
	;
	v51 = l3
	v56 = l1
	goto L1
L3:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v13 = l1
	v18 = l3
	goto L5
L5:
	;
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if int32(0) <= v20 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v51 = v47
	v56 = v45
	goto L1
L7:
	;
	v47 = v18 - int32(1)
	if base.Ui32(l2) <= base.Ui32(v45) {
		v51 = v47
		v56 = v45
		goto L1
	} else {
		goto L15
	}
L8:
	;
	v45 = v13 + int32(1)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v26 = v13 + int32(2)
	if base.Ui32(l2) < base.Ui32(v26) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v13
	return l3 - v18
L12:
	;
	if base.Ui32(int32(86)) < base.Ui32((v20+int32(95))&int32(255)) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if base.Ui32(int32(161)) < base.Ui32((v34+int32(1))&int32(255)) {
		v45 = v26
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	if v18 != int32(1) {
		v13 = v45
		v18 = v47
		goto L5
	} else {
		goto L16
	}
L16:
	;
	goto L6
}
