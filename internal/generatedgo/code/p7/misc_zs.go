package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZSt17__throw_bad_allocv(m *base.Module) {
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4))) = int32(8959772)
		F___cxa_throw(m, v2, int32(8959940), int32(53))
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
func F__ZSt19uncaught_exceptionsv(m *base.Module) int32 {
	var v1 int32
	_ = v1
	var v4 int32
	_ = v4
	v1 = F___cxa_uncaught_exceptions(m)
	v4 = m.ExcPending
	if v4 != 0 {
		return int32(0)
	} else {
		return v1
	}
}
