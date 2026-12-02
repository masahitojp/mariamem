package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK18Type_handler_short19type_handler_signedEv(m *base.Module, l0 int32) int32 {
	return int32(18767528)
}
func F__ZNK18Type_handler_short9Item_sendEP4ItemP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v11 int32
	_ = v11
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int64)(m, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v13 == int32(0) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4)))
			v17 = m.T0[v16].(func(*base.Module, int32, int64) int32)(m, l2, v8)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return v17
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				return v21
			}
		}
	}
}
func F__ZNK18Type_handler_time216calc_pack_lengthEj(m *base.Module, l0 int32, l1 int32) int32 {
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	if base.Ui32(int32(11)) <= base.Ui32(l1) {
		v8 = int32(1)
		v14 = int32(base.Ui32(l1-int32(11)+v8)>>(uint(v8)%32)) + int32(3)
	} else {
		v14 = int32(3)
	}
	return v14
}
func F__ZNK18Type_handler_time27versionEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16949824, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
