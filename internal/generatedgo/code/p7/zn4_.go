package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN4_x24_158__invokeEPKcmPcPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int64
	_ = v17
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	if v13 == int32(0) {
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620776, 0, 8)))
		if v17 == int64(0) {
			m.G0 = v7 + int32(32)
			return int32(1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8559527)
			F_my_error(m, int32(4185), int32(2112), v7)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v42 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620776, 0, 8))) = v42
				m.G0 = v7 + int32(32)
				return int32(1)
			}
		}
	} else {
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10192, 8)))
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620776, 0, 8)))
		if v29 == v31 {
			m.G0 = v7 + int32(32)
			return int32(1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(8559527)
			F_my_error(m, int32(4185), int32(2112), v7+int32(16))
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10192, 8)))
				v42 = v41
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620776, 0, 8))) = v42
				m.G0 = v7 + int32(32)
				return int32(1)
			}
		}
	}
}
func F__ZN4_x24_178__invokeEPKcPcii(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int64
	_ = v17
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	if v13 == int32(0) {
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620792, 0, 8)))
		if v17 == int64(0) {
			m.G0 = v7 + int32(32)
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8559862)
			F_my_error(m, int32(4185), int32(2112), v7)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v42 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620792, 0, 8))) = v42
				m.G0 = v7 + int32(32)
				return int32(0)
			}
		}
	} else {
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10192, 8)))
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620792, 0, 8)))
		if v29 == v31 {
			m.G0 = v7 + int32(32)
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(8559862)
			F_my_error(m, int32(4185), int32(2112), v7+int32(16))
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10192, 8)))
				v42 = v41
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620792, 0, 8))) = v42
				m.G0 = v7 + int32(32)
				return int32(0)
			}
		}
	}
}
