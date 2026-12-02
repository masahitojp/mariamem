package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8Filesort7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v3 == int32(0) {
		return
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
		if v6&int32(1) == int32(0) {
			return
		} else {
			F__ZN10SQL_SELECT7cleanupEv(m, v3)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
				return
			}
		}
	}
}
