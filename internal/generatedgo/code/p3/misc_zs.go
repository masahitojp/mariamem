package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZSt10unexpectedv(m *base.Module) {
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, base.AtomicEA(m, int32(18128728), int32(0), 4)))))
	F__ZSt12__unexpectedPFvvE(m, v3)
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZSt13set_terminatePFvvE(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	if l0 != 0 {
		v4 = l0
	} else {
		v4 = int32(12)
	}
	v6 = base.AtomicRmwXchg32(m, int32(0), int32(18128724), v4)
	return v6
}
func F__ZSt14get_unexpectedv(m *base.Module) int32 {
	var v3 int32
	_ = v3
	v3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, base.AtomicEA(m, int32(18128728), int32(0), 4)))))
	return v3
}
func F__ZSt17current_exceptionv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F___cxa_current_primary_exception(m)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v2
		return
	}
}
