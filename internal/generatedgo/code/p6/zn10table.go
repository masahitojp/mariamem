package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10TABLE_LIST13is_active_sjmEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v2 != 0 {
		v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 48, 1))))
		v5 = v3
	} else {
		v5 = int32(0)
	}
	return v5 & int32(1)
}
func F__ZN10TABLE_LIST13is_with_tableEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v2 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1420, 4)))
		return base.B2i32(v7 != int32(0))
	}
}
func F__ZN10TABLE_LIST14handle_derivedEP3LEXj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v5 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(0)
L2:
	;
	v9 = v5 + int32(120)
	goto L4
L3:
	;
	v9 = v8
	goto L4
L4:
	;
	if v9 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
	if v13 == int64(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v44 = F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj(m, l1, l0, l2)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L15
	} else {
		goto L18
	}
L7:
	;
	if v22 != 0 {
		goto L6
	} else {
		goto L11
	}
L8:
	;
	v22 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8)))
	v22 = base.B2i32(v18&v13 != int64(0))
	goto L7
L11:
	;
	v28 = v9 + int32(12)
	goto L12
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v29 == int32(0) {
		goto L6
	} else {
		goto L14
	}
L13:
	;
	return int32(1)
L14:
	;
	v32 = F__ZN13st_select_lex14handle_derivedEP3LEXj(m, v29, l1, l2)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	if v32 == int32(0) {
		v28 = v29
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	if v44 == int32(0) {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	return int32(1)
}
func F__ZN10TABLE_LIST17get_single_selectEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v3 != 0 {
		v7 = v3 + int32(120)
	} else {
		v7 = v6
	}
	if v7 == int32(0) {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		return v12
	}
}
func F__ZN10TABLE_LIST17set_insert_valuesEP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v4 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(0)
L2:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 52, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
	v20 = v17 + int32(324)
	goto L9
L5:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 640, 4)))
	v8 = F_alloc_root(m, l1, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v8
	if v8 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	return int32(1)
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v23 == int32(0) {
		goto L1
	} else {
		goto L11
	}
L10:
	;
	return int32(1)
L11:
	;
	v26 = F__ZN10TABLE_LIST17set_insert_valuesEP11st_mem_root(m, v23, l1)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	if v26 == int32(0) {
		v20 = v23
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L10
}
func F__ZN10TABLE_LIST22single_table_updatableEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 1))))
	if v2 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v21
L2:
	;
	v5 = l0
	goto L5
L3:
	;
	goto L4
L4:
	;
	v21 = int32(0)
	goto L1
L5:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 244, 4)))
	if v6 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(1)
L8:
	;
	goto L9
L9:
	;
	v11 = int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 320, 4)))
	if v13 != v11 {
		v21 = v11
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 324, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 576, 1))))
	if v17 != 0 {
		v5 = v16
		goto L5
	} else {
		goto L11
	}
L11:
	;
	goto L6
}
