package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt13exception_ptrD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F___cxa_decrement_exception_refcount(m, v2)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZNSt13runtime_errorD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8963436)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = base.AtomicRmwAdd32(m, v5-int32(4), v2, int32(-1))
	if v10-int32(1) < v2 {
		v16 = v5 - int32(12)
		if v16 == int32(0) {
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v20 == int32(0) {
			} else {
				v24 = F_malloc_usable_size(m, v16)
				mBase = m.M
				v27 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v24))
			}
		}
		F_dlfree(m, v16)
		mBase = m.M
	} else {
	}
	return l0
}
