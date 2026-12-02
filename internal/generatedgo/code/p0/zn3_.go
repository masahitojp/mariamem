package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3_x24_04findEj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616644, 0, 4)))
	if v6 != 0 {
		v9 = int32(27616644)
		v10 = v6
		for {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
			v13 = base.B2i32(base.Ui32(v12) < base.Ui32(l0))
			if base.Ui32(v12) < base.Ui32(l0) {
				v14 = v9
			} else {
				v14 = v10
			}
			if base.Ui32(v12) < base.Ui32(l0) {
				v17 = int32(4)
			} else {
				v17 = int32(0)
			}
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v17)), 0, 4)))
			if v19 != 0 {
				v9 = v14
				v10 = v19
				continue
			} else {
				break
			}
			break
		}
		if v14 == int32(27616644) {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
			if base.Ui32(v27) <= base.Ui32(l0) {
				v29 = v14 + int32(20)
			} else {
				v29 = int32(0)
			}
			v34 = v29
			return v34
		}
	} else {
		v34 = int32(0)
		return v34
	}
}
func F__ZN3_x24_28__invokeEPKhmPhPmPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620672, 0, 8)))
		if v18 == int64(0) {
			m.G0 = v8 + int32(32)
			return int32(-99)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8559791)
			F_my_error(m, int32(4185), int32(2112), v8)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v43 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620672, 0, 8))) = v43
				m.G0 = v8 + int32(32)
				return int32(-99)
			}
		}
	} else {
		v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10192, 8)))
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620672, 0, 8)))
		if v30 == v32 {
			m.G0 = v8 + int32(32)
			return int32(-99)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(8559791)
			F_my_error(m, int32(4185), int32(2112), v8+int32(16))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10192, 8)))
				v43 = v42
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18620672, 0, 8))) = v43
				m.G0 = v8 + int32(32)
				return int32(-99)
			}
		}
	}
}
