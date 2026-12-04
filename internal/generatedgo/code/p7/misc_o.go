package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_OSSL_Realloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998012, 0, 4)))
	if v5 == int32(0) {
		return int32(0)
	} else {
		v10 = int32(0)
		v12 = m.T0[v5].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, v10, v10)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
func F___ofl_lock(m *base.Module) int32 {
	F___lock(m, int32(18772196))
	return int32(18772200)
}
