package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9sp_cursor5closeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v3 == int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1304, 4)))
		F_my_message(m, int32(1326), v9, int32(0))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return int32(-1)
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4))) = v17 - int32(1)
		v21 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v21)
		v23, v23__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(8), v23, v23__h)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		F__Z8cdestroyP18Server_side_cursor(m, v26)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v29
			return v29
		}
	}
}
