package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RAND_pseudo_bytes(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v13 = F___pthread_mutex_lock(m, int32(18995868))
	mBase = m.M
	if v13 != 0 {
		v14 = int32(-106)
	} else {
		v14 = int32(0)
	}
	if v14 == int32(0) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995892, 0, 4)))
		if v18 == int32(0) {
			v38 = F___pthread_mutex_unlock(m, int32(18995868))
			mBase = m.M
			v42 = F_wolfSSL_RAND_bytes(m, v8, int32(55))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				if v42 != int32(1) {
					v53 = v42
				} else {
					v48 = int32(0)
					v50 = F_wc_PRF(m, l0, l1, v8, int32(55), l0, l1, int32(6), v48, int32(-2))
					mBase = m.M
					v53 = base.B2i32(v50 == v48)
				}
				m.G0 = v8 - int32(-64)
				return v53
			}
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
			if v21 == int32(0) {
				v38 = F___pthread_mutex_unlock(m, int32(18995868))
				mBase = m.M
				v42 = F_wolfSSL_RAND_bytes(m, v8, int32(55))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					if v42 != int32(1) {
						v53 = v42
					} else {
						v48 = int32(0)
						v50 = F_wc_PRF(m, l0, l1, v8, int32(55), l0, l1, int32(6), v48, int32(-2))
						mBase = m.M
						v53 = base.B2i32(v50 == v48)
					}
					m.G0 = v8 - int32(-64)
					return v53
				}
			} else {
				v24 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, l0, l1)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v32 = F___pthread_mutex_unlock(m, int32(18995868))
					mBase = m.M
					v53 = v24
					m.G0 = v8 - int32(-64)
					return v53
				}
			}
		}
	} else {
		v42 = F_wolfSSL_RAND_bytes(m, v8, int32(55))
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return int32(0)
		} else {
			if v42 != int32(1) {
				v53 = v42
			} else {
				v48 = int32(0)
				v50 = F_wc_PRF(m, l0, l1, v8, int32(55), l0, l1, int32(6), v48, int32(-2))
				mBase = m.M
				v53 = base.B2i32(v50 == v48)
			}
			m.G0 = v8 - int32(-64)
			return v53
		}
	}
}
