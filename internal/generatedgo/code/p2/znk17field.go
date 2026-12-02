package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Field_new_decimal21compatible_field_sizeEjPK14Relay_log_infotPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	v9 = int32(base.Ui32(l1)>>(uint(int32(8))%32)) & int32(255)
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	if v9 != v10 {
		v23 = base.B2i32(base.Ui32(v10) < base.Ui32(v9)) - base.B2i32(base.Ui32(v9) < base.Ui32(v10))
	} else {
		v16 = l1 & int32(255)
		v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
		v23 = base.B2i32(base.Ui32(v17) < base.Ui32(v16)) - base.B2i32(base.Ui32(v16) < base.Ui32(v17))
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v23
	return int32(1)
}
func F__ZNK17Field_new_decimal25pack_length_from_metadataEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	v8 = l1 & int32(255)
	v10 = int32(base.Ui32(l1&int32(65280))>>(uint(int32(8))%32)) - v8
	v11 = int32(9)
	v12 = base.I32_div_s(v10, v11)
	v13 = int32(-36)
	v15 = int32(2)
	v18 = int32(16035104)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12*v13+v10<<(uint(v15)%32)+v18)), 0, 4)))
	v22 = base.I32_div_u_s(v8, v11)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22*v13+v8<<(uint(v15)%32)+v18)), 0, 4)))
	return v20 + (v12+v22)<<(uint(v15)%32) + v34
}
func F__ZNK17Field_new_decimal37information_schema_numeric_attributesEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(3)
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v5)
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7
	return
}
