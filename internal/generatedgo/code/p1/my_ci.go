package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_ci_get_collation_name_generic(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F_my_ci_get_id_uca(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l1 != int32(1) {
		v33 = v3
	} else {
		if v3&int32(-2048) != int32(2048) {
			v33 = v3
		} else {
			v17 = int32(base.Ui32(v3)>>(uint(int32(3))%32))&int32(31)*int32(20) + int32(18424464)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
			if v18 == int32(0) {
				v30 = v3
				v32 = v30
			} else {
				switch int32(base.Ui32(v3)>>(uint(int32(8))%32)) & int32(7) {
				case 0:
					v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 2))))
					v32 = v25
				case 1:
					v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10, 2))))
					v32 = v26
				case 2:
					v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 2))))
					v32 = v27
				case 3:
					v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 2))))
					v32 = v28
				case 4:
					v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 2))))
					v30 = v29
					v32 = v30
				default:
					v30 = v3
					v32 = v30
				}
			}
			v33 = v32
		}
	}
	return v33
}
