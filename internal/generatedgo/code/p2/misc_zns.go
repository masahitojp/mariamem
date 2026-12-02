package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt11logic_errorC2EPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8961272)
	v8 = F_strlen(m, l1)
	mBase = m.M
	v11 = F__Znwm(m, v8+int32(13))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		v13 = int32(m.ExcTag)
		v14 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		{
			m.ExcTag = uint32(v13)
			m.ExcVals[0] = uint64(v14)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v8
		v25 = v11 + int32(12)
		v27 = v8 + int32(1)
		if v27 != 0 {
			base.MemoryCopy(m, v25, l1, v27)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
		return l0
	}
}
func F__ZNSt13exception_ptr31__from_native_exception_pointerEPv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	if l1 != 0 {
		v8 = base.AtomicRmwAdd32(m, l1-int32(36), int32(0), int32(1))
	} else {
	}
	return
}
