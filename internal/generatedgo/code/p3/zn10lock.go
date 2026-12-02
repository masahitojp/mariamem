package p3

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN10lock_sys_t10hash_latch4waitEv(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v3 = F___pthread_mutex_lock(m, int32(27585440))
	v4 = int32(0)
	v7 = base.AtomicRmwCmpxchg32(m, l0, v4, v4, int32(-2147483648))
	if v7 != 0 {
		for {
			v12 = F___pthread_cond_timedwait(m, int32(27585464), int32(27585440), int32(0))
			v13 = int32(0)
			v16 = base.AtomicRmwCmpxchg32(m, l0, v13, v13, int32(-2147483648))
			if v16 != 0 {
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v19 = F___pthread_mutex_unlock(m, int32(27585440))
	return
}
