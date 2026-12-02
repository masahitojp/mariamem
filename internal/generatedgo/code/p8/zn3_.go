package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3_x24_58__invokeEPcPjS0_jii(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int64
	_ = v19
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	if v15 == int32(0) {
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620696, 0, 8)))
		if v19 == int64(0) {
			m.G0 = v9 + int32(32)
			return int32(-1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8559878)
			F_my_error(m, int32(4185), int32(2112), v9)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v44 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620696, 0, 8))) = v44
				m.G0 = v9 + int32(32)
				return int32(-1)
			}
		}
	} else {
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10192, 8)))
		v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620696, 0, 8)))
		if v31 == v33 {
			m.G0 = v9 + int32(32)
			return int32(-1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(8559878)
			F_my_error(m, int32(4185), int32(2112), v9+int32(16))
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10192, 8)))
				v44 = v43
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620696, 0, 8))) = v44
				m.G0 = v9 + int32(32)
				return int32(-1)
			}
		}
	}
}
