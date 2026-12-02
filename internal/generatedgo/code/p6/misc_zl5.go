package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL5inet6v(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	v3 = base.AtomicLoad32_8u(m, int32(27748728), int32(0))
	if v3&int32(1) != 0 {
		return int32(27748716)
	} else {
		v7 = F___cxa_guard_acquire(m, int32(27748728))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(27748716)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748716, 0, 4))) = int32(16916312)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748720, 0, 8))) = int64(0)
				F___cxa_guard_release(m, int32(27748728))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					return int32(27748716)
				}
			}
		}
	}
}
