package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZSt15set_new_handlerPFvvE(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	v4 = base.AtomicRmwXchg32(m, int32(0), int32(18890344), l0)
	return v4
}
func F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	v2 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4))) = int32(8961928)
		F___cxa_throw(m, v2, int32(8962036), int32(53))
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
