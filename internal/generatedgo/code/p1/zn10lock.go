package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10lock_sys_t10hash_latch7releaseEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v34 int32
	_ = v34
	v3 = F___pthread_mutex_lock(m, int32(27585440))
	mBase = m.M
	v5 = int32(0)
	v6 = base.AtomicRmwSub32(m, l0, v5, int32(-2147483648))
	v7 = int32(27585464)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 0, 4)))
	if v9 == v5 {
		v13 = F___private_cond_signal(m, v7, int32(1))
		mBase = m.M
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 12, 4)))
		if v14 != 0 {
			v16 = int32(27585472)
			for {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585472, 0, 4)))
				v23 = base.AtomicRmwCmpxchg32(m, v16, int32(0), v19, v19+int32(1))
				if v19 != v23 {
					continue
				} else {
					break
				}
				break
			}
			F___wasilibc_futex_wake_wasix(m, v16, int32(1))
			mBase = m.M
		} else {
		}
	}
	v34 = F___pthread_mutex_unlock(m, int32(27585440))
	mBase = m.M
	return
}
