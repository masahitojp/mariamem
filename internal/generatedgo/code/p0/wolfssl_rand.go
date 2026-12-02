package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RAND_Init(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v1 = int32(0)
	v5 = F___pthread_mutex_lock(m, int32(18995844))
	mBase = m.M
	if v5 != 0 {
		v6 = int32(-106)
	} else {
		v6 = v1
	}
	if v6 == int32(0) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
		if v11 != 0 {
			v21 = int32(1)
			v25 = F___pthread_mutex_unlock(m, int32(18995844))
			mBase = m.M
			v27 = v21
			return v27
		} else {
			v13 = F_wc_InitRng(m, int32(18995684))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 != 0 {
					v21 = v13
				} else {
					v17 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = v17
					v21 = v17
				}
				v25 = F___pthread_mutex_unlock(m, int32(18995844))
				mBase = m.M
				v27 = v21
				return v27
			}
		}
	} else {
		v27 = v1
		return v27
	}
}
func F_wolfSSL_RAND_add(m *base.Module, l0 int32, l1 int32, l2 float64) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	v8 = F___pthread_mutex_lock(m, int32(18995868))
	mBase = m.M
	if v8 != 0 {
		v9 = int32(-106)
	} else {
		v9 = int32(0)
	}
	if v9 == int32(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995892, 0, 4)))
		if v13 == int32(0) {
			v25 = F___pthread_mutex_unlock(m, int32(18995868))
			mBase = m.M
			return
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			if v16 == int32(0) {
				v25 = F___pthread_mutex_unlock(m, int32(18995868))
				mBase = m.M
				return
			} else {
				v19 = m.T0[v16].(func(*base.Module, int32, int32, float64) int32)(m, l0, l1, l2)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					v25 = F___pthread_mutex_unlock(m, int32(18995868))
					mBase = m.M
					return
				}
			}
		}
	} else {
		return
	}
}
