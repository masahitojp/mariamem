package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3_x24_08__invokeEPyjPK14lzma_allocatorPKhPmmPhS6_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v15 = m.G1
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
	if v18 == int32(0) {
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622832, 0, 8)))
		if v22 == int64(0) {
			m.G0 = v12 + int32(32)
			return int32(11)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8559864)
			F_my_error(m, int32(4185), int32(2112), v12)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v47 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622832, 0, 8))) = v47
				m.G0 = v12 + int32(32)
				return int32(11)
			}
		}
	} else {
		v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10192, 8)))
		v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622832, 0, 8)))
		if v34 == v36 {
			m.G0 = v12 + int32(32)
			return int32(11)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(8559864)
			F_my_error(m, int32(4185), int32(2112), v12+int32(16))
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10192, 8)))
				v47 = v46
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622832, 0, 8))) = v47
				m.G0 = v12 + int32(32)
				return int32(11)
			}
		}
	}
}
