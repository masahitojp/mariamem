package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214__locale_guardD2B8ne200100Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
		if v3 != 0 {
			if v3 == int32(-1) {
				v12 = int32(18772168)
			} else {
				v12 = v3
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v12
		} else {
		}
	} else {
	}
	return
}
