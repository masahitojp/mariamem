package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK13Field_decimal8key_typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
	if v4 != 0 {
		v5 = int32(2)
	} else {
		v5 = int32(7)
	}
	return v5
}
func F__ZNK13Field_newdate8get_TIMEEP13st_mysql_timePKh11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	v5 = int32(0)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(2))), 0, 1))))
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v13 = v11 & int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v5
	v18, v18__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l1, int32(12), v18, v18__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v5)
	v26 = int32(base.Ui32(v11)>>(uint(int32(5))%32)) & int32(15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v26
	v30 = v11 | v10<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32(v30) >> (uint(int32(9)) % 32))
	if v30 == v5 {
		return int32(base.Ui32(l3&int32(16777216)) >> (uint(int32(24)) % 32))
	} else {
		if v26 != 0 {
			v46 = v13
		} else {
			v46 = int32(0)
		}
		if v46 != 0 {
			v47 = v5
		} else {
			v47 = int32(base.Ui32(l3&int32(8388608)) >> (uint(int32(23)) % 32))
		}
		return v47
	}
}
