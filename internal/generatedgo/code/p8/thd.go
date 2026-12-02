package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_thd_create_random_password(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 float64
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	if l2 != 0 {
		v6 = l0 + int32(1776)
		v8 = l1
		for {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
			v19 = base.I32_rem_u_s(v13+v14*int32(3), v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v19
			v24 = base.I32_rem_u_s(v19+v13+int32(33), v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v24
			v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8)))
			v33 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v19), v27), float64(94)), float64(33)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v33)
			v36 = v8 + int32(1)
			if base.Ui32(v36) < base.Ui32(l1+l2) {
				v8 = v36
				continue
			} else {
				break
			}
			break
		}
		v39 = v36
	} else {
		v39 = l1
	}
	v41 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v41)
	return
}
func F_thd_progress_next_stage(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7520, 4)))
	if v3 != v4 {
		return
	} else {
		v7 = l0 + int32(5216)
		v8 = F___pthread_mutex_lock(m, v7)
		mBase = m.M
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7496, 8))) = int64(0)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7484, 4)))
		v12 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7484, 4))) = v11 + v12
		v15 = F___pthread_mutex_unlock(m, v7)
		mBase = m.M
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7481, 1))))
		if v16 != v12 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7512, 8))) = int64(0)
			F__ZL17thd_send_progressP3THD(m, l0)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F_thd_wait_begin(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	if l0 == int32(0) {
		v6 = m.G1
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
		if v9 == int32(0) {
			return
		} else {
			v12 = v9
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1208, 4)))
			if v13 == int32(0) {
				return
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
				if v16 == int32(0) {
					return
				} else {
					m.T0[v16].(func(*base.Module, int32, int32))(m, v12, l1)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	} else {
		v12 = l0
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1208, 4)))
		if v13 == int32(0) {
			return
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
			if v16 == int32(0) {
				return
			} else {
				m.T0[v16].(func(*base.Module, int32, int32))(m, v12, l1)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
