package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12With_element26check_dependencies_in_unitEP18st_select_lex_unitP17st_unit_ctxt_elembPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	v6 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = l2
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1408, 4)))
	v16 = l3 | base.B2i32(v13 != v6)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1416, 4)))
	if v17 == v6 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v44 != 0 {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v20 = F__ZN11With_clause18check_dependenciesEv(m, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1416, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v23 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = v23
	goto L6
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 124, 4)))
	F__ZN12With_element26check_dependencies_in_unitEP18st_select_lex_unitP17st_unit_ctxt_elembPy(m, l0, v32, v9+int32(8), v16, l4)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L8
	}
L7:
	;
	goto L1
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v37 != 0 {
		v28 = v37
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v47 = v44
	goto L13
L11:
	;
	goto L12
L12:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	if v62 != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	F__ZN12With_element28check_dependencies_in_selectEP13st_select_lexP17st_unit_ctxt_elembPy(m, l0, v47, v9+int32(8), v16, l4)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L3
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v55 != 0 {
		v47 = v55
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	F__ZN12With_element28check_dependencies_in_selectEP13st_select_lexP17st_unit_ctxt_elembPy(m, l0, v62, v9+int32(8), v16, l4)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L3
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	m.G0 = v9 + int32(16)
	return
L20:
	;
	goto L19
}
