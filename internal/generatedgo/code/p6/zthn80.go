package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZThn80_N12Item_decimalD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16267440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(80))), 0, 4))) = int32(16258368)
	v11 = l0 - int32(32)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	if v12 == int32(1) {
		v15 = m.G0
		v16 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v16)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(48))), 0, 4)))
		F_my_free(m, v20)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			m.ExcPending = 0
			m.G0 = v15
			F__ZSt9terminatev(m)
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
			return
		}
	} else {
		return
	}
}
