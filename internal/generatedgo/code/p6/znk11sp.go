package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11sp_pcontext11find_cursorEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	v4 = l0
	goto L1
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 48, 4)))
	if base.Ui32(l1) < base.Ui32(v7) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return int32(0)
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
	if v18 != 0 {
		v4 = v18
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 148, 4)))
	if base.Ui32(v9+v7) <= base.Ui32(l1) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4)))
	return v12 + (l1-v7)<<(uint(int32(4))%32)
L6:
	;
	goto L2
}
func F__ZNK11sp_pcontext13diff_handlersEPKS_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 176, 4)))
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
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 176, 4)))
	v28 = v15 - v26
	goto L12
}
func F__ZNK11sp_pcontext25default_context_var_countEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v5 == v2 {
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
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v11 = v10
	v12 = v2
	v13 = v5
	goto L4
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v15 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v25
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v21 = v12 + base.B2i32(v18 != int32(0))
	v23 = v13 - int32(1)
	if v23 != 0 {
		v11 = v11 + int32(4)
		v12 = v21
		v13 = v23
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v25 = v12
	goto L8
L8:
	;
	goto L5
L9:
	;
	v25 = v21
	goto L8
}
