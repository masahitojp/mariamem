package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11Item_string12type_handlerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(int32(16777215)) < base.Ui32(v2) {
		v14 = int32(18767948)
	} else {
		if base.Ui32(int32(65535)) < base.Ui32(v2) {
			v14 = int32(18767936)
		} else {
			if base.Ui32(int32(65531)) < base.Ui32(v2) {
				v13 = int32(18767960)
			} else {
				v13 = int32(18767888)
			}
			v14 = v13
		}
	}
	return v14
}
