package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_xml_norm_text(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v6) <= base.Ui32(v5) {
		v24 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v6) <= base.Ui32(v24) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v10 = v5
	goto L3
L3:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15913280, 1))))
	if v13&int32(8) == int32(0) {
		v24 = v10
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v24 = v6
	goto L1
L5:
	;
	v19 = v10 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v19
	if v6 != v19 {
		v10 = v19
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	return
L8:
	;
	v30 = v6 - int32(1)
	goto L9
L9:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 15913280, 1))))
	if v34&int32(8) == int32(0) {
		goto L7
	} else {
		goto L11
	}
L10:
	;
	goto L7
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v30
	if base.Ui32(v24) < base.Ui32(v30) {
		v30 = v30 - int32(1)
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
}
