package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F___cxa_free_dependent_exception(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F___cxa_pure_virtual(m *base.Module) {
	var v4 int32
	_ = v4
	F___abort_message(m, int32(8914503), int32(0))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F___cxa_throw(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	v5 = m.G1
	v7 = v5 + int32(348)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v8 + int32(1)
	v12 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(36))), 0, 4))) = v12
	v21 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18126552), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(72))), 0, 4))) = v21
	v25 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18126548), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(24))), 0, 4))) = int32(62)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(32))), 0, 8))) = int64(4849336966747728640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(76))), 0, 4))) = l2
	v38 = l0 - int32(80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(68))), 0, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4))) = int32(1)
	v47 = F__Unwind_RaiseException(m, v38+int32(48))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		return
	} else {
		v51 = F___cxa_begin_catch(m, v38+int32(48))
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return
		} else {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
			F__ZSt11__terminatePFvvE(m, v53)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
