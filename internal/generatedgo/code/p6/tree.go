package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_tree_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 != int32(18539800) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v14 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, l2, v17, l1)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v17 = v12 + v14
	goto L6
L8:
	;
	goto L9
L9:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v17 = v16
	goto L6
L10:
	;
	return int32(0)
L11:
	;
	if v19 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v25 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(base.Ui32(v19)>>(uint(int32(29))%32))&int32(4))), 0, 4)))
	if v35 != int32(18539800) {
		v12 = v35
		goto L4
	} else {
		goto L18
	}
L15:
	;
	return v25 + v12
L16:
	;
	goto L17
L17:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	return v28
L18:
	;
	goto L5
}
func F_tree_walk(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = F_tree_walk_left_root_right(m, l0, v4, l1, l2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_tree_walk_left_root_right(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v37
L2:
	;
	v8 = l1
	v11 = v6
	goto L5
L3:
	;
	goto L4
L4:
	;
	v37 = int32(0)
	goto L1
L5:
	;
	v12 = F_tree_walk_left_root_right(m, l0, v11, l2, l3)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v12 != 0 {
		v37 = v12
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v16 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v23 = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, v19, v20&int32(2147483647), l3)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L7
	} else {
		goto L14
	}
L11:
	;
	v19 = v8 + v16
	goto L10
L12:
	;
	goto L13
L13:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v19 = v18
	goto L10
L14:
	;
	if v23 != 0 {
		v37 = v23
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v26 != 0 {
		v8 = v25
		v11 = v26
		goto L5
	} else {
		goto L16
	}
L16:
	;
	goto L6
}
