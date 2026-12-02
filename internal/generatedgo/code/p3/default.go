package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_default_local_infile_error(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l2 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	goto L3
L3:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
	v35 = F___stpcpy(m, l1, v34)
	mBase = m.M
	goto L13
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	return v31
L5:
	;
	goto L4
L6:
	;
	v7 = l1
	v8 = l0 + int32(12)
	v9 = l2
	goto L9
L7:
	;
	v21 = l1
	goto L8
L8:
	;
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v25)
	goto L5
L9:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))) = uint8(v11)
	if v11 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	v21 = v16
	goto L8
L11:
	;
	v15 = int32(1)
	v16 = v7 + v15
	v20 = v9 - v15
	if v20 != 0 {
		v7 = v16
		v8 = v8 + v15
		v9 = v20
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	return int32(2008)
}
