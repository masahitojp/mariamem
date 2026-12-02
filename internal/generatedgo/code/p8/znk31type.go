package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK31Type_handler_temporal_with_date22Item_update_null_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int64
	_ = v17
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = m.G1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1880, 8)))
	if v17&int64(17179869184) == int64(0) {
		v22 = int32(32)
	} else {
		v22 = int32(64)
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 332, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v12, v7+int32(12), v22|base.I32_wrap_i64(v17)&int32(58720256))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return
	} else {
		m.G0 = v7 + int32(48)
		return
	}
}
