package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZThn80_N26Item_user_var_as_out_param18load_data_set_nullEP3THDPK15Load_data_param(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(18770124)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4)))
	if v7 == int32(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 8))) = int64(0)
		return int32(0)
	} else {
		if v7 == v4+int32(40) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 8))) = int64(0)
			return int32(0)
		} else {
			F_my_free(m, v7)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 8))) = int64(0)
				return int32(0)
			}
		}
	}
}
