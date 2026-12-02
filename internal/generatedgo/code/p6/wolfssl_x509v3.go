package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509v3_get_ext(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v3 = int32(0)
	if l0 == v3 {
		v36 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v36
L2:
	;
	if l1 < int32(0) {
		v36 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 <= l1 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L6
L6:
	;
	if l1 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v12 = l0
	v13 = l1
	goto L10
L8:
	;
	v25 = l0
	goto L9
L9:
	;
	v29 = v25 + int32(4)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	if v30 == int32(5) {
		v36 = v29
		goto L1
	} else {
		goto L17
	}
L10:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	if v15 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v22 = int32(0)
	if v15 == v22 {
		v36 = v22
		goto L1
	} else {
		goto L16
	}
L12:
	;
	v16 = int32(1)
	if base.Ui32(v16) < base.Ui32(v13) {
		v12 = v15
		v13 = v13 - v16
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	goto L14
L16:
	;
	v25 = v15
	goto L9
L17:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v36 = v33
	goto L1
}
