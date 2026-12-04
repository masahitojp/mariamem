package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3_x24_38__invokeEPKhmPhPmPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int64
	_ = v18
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	if v14 == int32(0) {
		v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622856, 0, 8)))
		if v18 == int64(0) {
			m.G0 = v8 + int32(32)
			return int32(-99)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8559810)
			F_my_error(m, int32(4185), int32(2112), v8)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v43 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622856, 0, 8))) = v43
				m.G0 = v8 + int32(32)
				return int32(-99)
			}
		}
	} else {
		v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10192, 8)))
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622856, 0, 8)))
		if v30 == v32 {
			m.G0 = v8 + int32(32)
			return int32(-99)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(8559810)
			F_my_error(m, int32(4185), int32(2112), v8+int32(16))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10192, 8)))
				v43 = v42
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622856, 0, 8))) = v43
				m.G0 = v8 + int32(32)
				return int32(-99)
			}
		}
	}
}
