package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN4_x24_108__invokeEP9bz_stream(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int64
	_ = v15
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	v3 = m.G0
	v5 = v3 - int32(32)
	m.G0 = v5
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	if v11 == int32(0) {
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622912, 0, 8)))
		if v15 == int64(0) {
			m.G0 = v5 + int32(32)
			return int32(-1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(8559897)
			F_my_error(m, int32(4185), int32(2112), v5)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v40 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622912, 0, 8))) = v40
				m.G0 = v5 + int32(32)
				return int32(-1)
			}
		}
	} else {
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10192, 8)))
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622912, 0, 8)))
		if v27 == v29 {
			m.G0 = v5 + int32(32)
			return int32(-1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4))) = int32(8559897)
			F_my_error(m, int32(4185), int32(2112), v5+int32(16))
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10192, 8)))
				v40 = v39
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622912, 0, 8))) = v40
				m.G0 = v5 + int32(32)
				return int32(-1)
			}
		}
	}
}
func F__ZN4_x24_128__invokeEm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int64
	_ = v15
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	v3 = m.G0
	v5 = v3 - int32(32)
	m.G0 = v5
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	if v11 == int32(0) {
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622928, 0, 8)))
		if v15 == int64(0) {
			m.G0 = v5 + int32(32)
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(8559546)
			F_my_error(m, int32(4185), int32(2112), v5)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v40 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622928, 0, 8))) = v40
				m.G0 = v5 + int32(32)
				return int32(0)
			}
		}
	} else {
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10192, 8)))
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622928, 0, 8)))
		if v27 == v29 {
			m.G0 = v5 + int32(32)
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4))) = int32(8559546)
			F_my_error(m, int32(4185), int32(2112), v5+int32(16))
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10192, 8)))
				v40 = v39
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18622928, 0, 8))) = v40
				m.G0 = v5 + int32(32)
				return int32(0)
			}
		}
	}
}
