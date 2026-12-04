package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK19Type_handler_double25Item_param_set_param_funcEP10Item_paramPPhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 float64
	_ = v15
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
	if base.Ui32(l3) <= base.Ui32(int32(7)) {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 572, 1))))
		if v11&int32(1) != 0 {
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = int32(2)
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 8))) = v15
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
			v23 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(23)
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v27)
			v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
			v31 = v29 & int32(65534)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v31)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33 + int32(8)
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = int32(2)
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 8))) = v15
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
		v23 = int32(39)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v23)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(23)
		v27 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v27)
		v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
		v31 = v29 & int32(65534)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v31)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33 + int32(8)
	}
	return
}
func F__ZNK19Type_handler_string21partition_field_checkERK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN12Type_handler33partition_field_check_result_typeEP4Item11Item_result(m, l2, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK19Type_handler_vector31Item_sum_sum_fix_length_and_decEP12Item_sum_sum(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 17015752, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8))) = v8
	v12 = F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string(m, l0, v5+int32(8))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		m.G0 = v5 + int32(16)
		return v12
	}
}
