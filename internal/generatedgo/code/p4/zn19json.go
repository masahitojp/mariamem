package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Json_schema_keyword21validate_schema_itemsEPK16st_json_engine_tP11st_mem_rootP4ListIS_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	base.MemoryCopy(m, v7+int32(8), l1, int32(104))
	v16 = l3
	goto L1
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	m.G0 = v7 + int32(112)
	return base.B2i32(v18 != int32(0))
L3:
	;
	v21 = int32(0)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v18, v7+int32(8), l2, v21, v21)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	return int32(0)
L7:
	;
	if v25 == int32(0) {
		v16 = v17
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
