package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN24Mrr_ordered_index_reader12compare_keysEPvPKvS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 388, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v8*int32(120))), 72, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))))
	if v13 == int32(1) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v18 = v16
		v19 = v17
	} else {
		v18 = l2
		v19 = l1
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v21 = F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j(m, v12, v19, v18, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		return v21
	}
}
