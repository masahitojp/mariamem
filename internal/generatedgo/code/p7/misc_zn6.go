package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN6detail10scope_exitIZ15mhnsw_read_nextP5TABLEE3_x24_1ED2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v4 == int32(1) {
		v7 = m.G0
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(4))), 0, 4)))
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 8)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
		m.T0[v23].(func(*base.Module, int32, int32, int32))(m, v9, base.B2i32(v16&int64(281474976710657) == int64(0)), v21)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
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
			return
		}
	} else {
		return
	}
}
