package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_trnman_get_any_trn(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19000660, 0, 4)))
	if v3 != int32(19000728) {
		v7 = v3
	} else {
		v7 = int32(0)
	}
	return v7
}
