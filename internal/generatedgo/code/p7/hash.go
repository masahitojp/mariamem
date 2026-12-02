package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_HashAlgoToType(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	v2 = int32(2)
	if base.Ui32(l0-v2) < base.Ui32(int32(5)) {
		v9 = l0 + v2
	} else {
		v9 = int32(0)
	}
	return v9
}
func F_HashOutput(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v6 = int32(-173)
	if l1 == int32(0) {
		v21 = v6
		return v21
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		if v9 == int32(0) {
			v21 = v6
			return v21
		} else {
			v13 = int32(5)
			v17 = F_HashRaw(m, l0, l1+l3+v13, l2-v13)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v21 = v17
				return v21
			}
		}
	}
}
