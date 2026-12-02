package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK22Type_handler_composite22Item_update_null_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v3)
	return
}
func F__ZNK22Type_handler_composite27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v9 int32
	_ = v9
	F_abort(m)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNK22Type_handler_long_blob16calc_pack_lengthEj(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(12)
}
func F__ZNK22Type_handler_timestamp16calc_pack_lengthEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	if base.Ui32(int32(20)) <= base.Ui32(l1) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32)+int32(18767936))), 0, 4)))
		v13 = v10 + int32(4)
	} else {
		v13 = int32(4)
	}
	return v13
}
func F__ZNK22Type_handler_timestamp32Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v10 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(base.Ui32(v5)>>(uint(int32(5))%32))&int32(1) | int32(base.Ui32(v5)>>(uint(v10)%32))&v10 ^ int32(3) | int32(56)
	return int32(0)
}
