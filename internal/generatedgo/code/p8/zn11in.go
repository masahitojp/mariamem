package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11in_longlong3setEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = v4 + l1<<(uint(int32(4))%32)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = v10
		v15 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = v15
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
		return v17
	}
}
func F__ZN11in_temporal11create_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v29 int32
	_ = v29
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(136))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = F__ZN4ItemC2EP3THD(m, v6, l1)
			mBase = m.M
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8))) = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(11)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = int32(16282984)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16282108)
			v29 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10, 1))) = uint8(v29)
		} else {
		}
		return v6
	}
}
