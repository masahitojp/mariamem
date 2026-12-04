package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Column_definition14set_compressedEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v6 + int32(16)
	return v52
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = l1
	F_my_error(m, int32(4098), int32(0), v6)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L15
	} else {
		goto L16
	}
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18551312, 0, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v13 == int32(0) {
		v36 = v12
		v37 = v13
		goto L7
	} else {
		goto L8
	}
L4:
	;
	goto L5
L5:
	;
	v39 = int32(24)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))) = uint8(v39)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(18551312)
	v52 = int32(0)
	goto L1
L6:
	;
	if v37-v36 != 0 {
		goto L2
	} else {
		goto L14
	}
L7:
	;
	goto L6
L8:
	;
	if v12 != v13 {
		v36 = v12
		v37 = v13
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v17 = int32(1)
	v21 = l1 + v17
	v22 = v9 + v17
	goto L10
L10:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v26 == int32(0) {
		v36 = v25
		v37 = v26
		goto L7
	} else {
		goto L12
	}
L11:
	;
	v36 = v25
	v37 = v26
	goto L7
L12:
	;
	v29 = int32(1)
	if v25 == v26 {
		v21 = v21 + v29
		v22 = v22 + v29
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
	return int32(0)
L16:
	;
	v52 = int32(1)
	goto L1
}
