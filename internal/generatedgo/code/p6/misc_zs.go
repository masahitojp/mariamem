package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZSt13get_terminatev(m *base.Module) int32 {
	var v3 int32
	_ = v3
	v3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, base.AtomicEA(m, int32(18126548), int32(0), 4)))))
	return v3
}
func F__ZSt18uncaught_exceptionv(m *base.Module) int32 {
	var v1 int32
	_ = v1
	var v4 int32
	_ = v4
	v1 = F___cxa_uncaught_exceptions(m)
	v4 = m.ExcPending
	if v4 != 0 {
		return int32(0)
	} else {
		return base.B2i32(int32(0) < v1)
	}
}
func F__ZSt9terminatev(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int64
	_ = v14
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v4 = m.G1
	v6 = v4 + int32(348)
	if v6 == int32(0) {
		v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18126548), int32(0), 4)))))
		F__ZSt11__terminatePFvvE(m, v26)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		if v9 == int32(0) {
			v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18126548), int32(0), 4)))))
			F__ZSt11__terminatePFvvE(m, v26)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(48))), 0, 8)))
			if v14&int64(-256) == int64(4849336966747728640) {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				F__ZSt11__terminatePFvvE(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18126548), int32(0), 4)))))
				F__ZSt11__terminatePFvvE(m, v26)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
