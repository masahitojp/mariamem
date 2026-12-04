package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_trnman_get_max_trid(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19000612, 0, 4)))
	if v3 == int32(0) {
		return int64(0)
	} else {
		v8 = int32(19001208)
		v9 = F___pthread_mutex_lock(m, v8)
		mBase = m.M
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001080, 0, 8)))
		v13 = F___pthread_mutex_unlock(m, v8)
		mBase = m.M
		return v11
	}
}
func F_trnman_has_locked_tables(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	return v2
}
