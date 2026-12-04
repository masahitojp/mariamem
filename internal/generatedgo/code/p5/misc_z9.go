package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z9deletefrmPKc(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	v2 = int32(0)
	v3 = m.G0
	v5 = v3 - int32(528)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(27401568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v2
	v11 = int32(16)
	v12 = v5 + v11
	v15 = m.G0
	v17 = v15 - v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v5
	if l0 == v2 {
		v47 = v12
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v57 = F_my_delete(m, v5+int32(16), int32(0))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v52 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v52)
	goto L1
L3:
	;
	v21 = v5 + int32(527)
	v22 = v12
	v24 = l0
	goto L4
L4:
	;
	if v22 == v21 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v47 = v28
	goto L2
L6:
	;
	v47 = v21
	goto L2
L7:
	;
	goto L8
L8:
	;
	v28 = v22
	v30 = v24
	goto L10
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v42 + int32(4)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v46 != 0 {
		v22 = v28
		v24 = v46
		goto L4
	} else {
		goto L14
	}
L10:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v33)
	if v33 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L11:
	;
	v47 = v21
	goto L2
L12:
	;
	v37 = int32(1)
	v40 = v28 + v37
	if v40 != v21 {
		v28 = v40
		v30 = v30 + v37
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	goto L5
L15:
	;
	return
L16:
	;
	m.G0 = v5 + int32(528)
	return
}
