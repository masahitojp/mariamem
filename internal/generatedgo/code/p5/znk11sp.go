package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11sp_pcontext12diff_cursorsEPKS_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	if l0 == l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v9 = l0
	v12 = int32(0)
	goto L4
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4)))
	v15 = v14 + v12
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
	if v16 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v16 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L5
L7:
	;
	if v16 != l1 {
		v9 = v16
		v12 = v15
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v21 = v15
	goto L11
L10:
	;
	v21 = int32(0)
	goto L11
L11:
	;
	if v16 == int32(0) {
		v28 = v21
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return v28
L13:
	;
	if l2 == int32(0) {
		v28 = v21
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4)))
	v28 = v15 - v26
	goto L12
}
