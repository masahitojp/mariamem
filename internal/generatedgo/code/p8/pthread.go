package p8

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F___pthread_rwlock_trywrlock(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v3 = int32(0)
	v7 = base.AtomicRmwCmpxchg32(m, l0, v3, v3, int32(2147483647))
	if v7 != 0 {
		v8 = int32(10)
	} else {
		v8 = v3
	}
	return v8
}
