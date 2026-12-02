package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3_x24_48__invokeEPcPjS0_jiii(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int64
	_ = v20
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v13 = m.G1
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
	if v16 == int32(0) {
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620688, 0, 8)))
		if v20 == int64(0) {
			m.G0 = v10 + int32(32)
			return int32(-1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8559878)
			F_my_error(m, int32(4185), int32(2112), v10)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v45 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620688, 0, 8))) = v45
				m.G0 = v10 + int32(32)
				return int32(-1)
			}
		}
	} else {
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10192, 8)))
		v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620688, 0, 8)))
		if v32 == v34 {
			m.G0 = v10 + int32(32)
			return int32(-1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8559878)
			F_my_error(m, int32(4185), int32(2112), v10+int32(16))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10192, 8)))
				v45 = v44
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620688, 0, 8))) = v45
				m.G0 = v10 + int32(32)
				return int32(-1)
			}
		}
	}
}
func F__ZN3_x24_88__invokeEP9bz_streamiii(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620720, 0, 8)))
		if v17 == int64(0) {
			m.G0 = v7 + int32(32)
			return int32(-1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8559878)
			F_my_error(m, int32(4185), int32(2112), v7)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v42 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620720, 0, 8))) = v42
				m.G0 = v7 + int32(32)
				return int32(-1)
			}
		}
	} else {
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10192, 8)))
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620720, 0, 8)))
		if v29 == v31 {
			m.G0 = v7 + int32(32)
			return int32(-1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(8559878)
			F_my_error(m, int32(4185), int32(2112), v7+int32(16))
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10192, 8)))
				v42 = v41
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620720, 0, 8))) = v42
				m.G0 = v7 + int32(32)
				return int32(-1)
			}
		}
	}
}
