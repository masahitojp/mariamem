package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN4_x24_148__invokeEPKcmPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int64
	_ = v16
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v9 = m.G1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
	if v12 == int32(0) {
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620768, 0, 8)))
		if v16 == int64(0) {
			m.G0 = v6 + int32(32)
			return int32(1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(8559527)
			F_my_error(m, int32(4185), int32(2112), v6)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v41 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620768, 0, 8))) = v41
				m.G0 = v6 + int32(32)
				return int32(1)
			}
		}
	} else {
		v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10192, 8)))
		v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620768, 0, 8)))
		if v28 == v30 {
			m.G0 = v6 + int32(32)
			return int32(1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(8559527)
			F_my_error(m, int32(4185), int32(2112), v6+int32(16))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10192, 8)))
				v41 = v40
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620768, 0, 8))) = v41
				m.G0 = v6 + int32(32)
				return int32(1)
			}
		}
	}
}
