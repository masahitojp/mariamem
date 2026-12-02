package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_thd_get_error_message(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	return v2 + int32(18)
}
func F_thd_key_delete(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(-1)
	return
}
func F_thd_kill_timeout(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	v5 = m.G0
	v7 = v5 - int32(320)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3772, 4)))
	v10 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3772, 4))) = v9 + v10
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v13 == v10 {
		v17 = l0 + int32(5244)
		v18 = F___pthread_mutex_lock(m, v17)
		mBase = m.M
		v20 = l0 + int32(5216)
		v21 = F___pthread_mutex_lock(m, v20)
		mBase = m.M
		v23 = int32(0)
		F__ZN3THD14awake_no_mutexE12killed_stateiPKc(m, l0, int32(8), v23, v23)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return
		} else {
			v27 = F___pthread_mutex_unlock(m, v20)
			mBase = m.M
			v28 = F___pthread_mutex_unlock(m, v17)
			mBase = m.M
			m.G0 = v7 + int32(320)
			return
		}
	} else {
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16512, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = base.F64_div(base.F64_convert_i64_u(v29), float64(1e+06))
		v34 = int32(32)
		v40 = F_my_snprintf(m, v7+v34, v34, int32(8608952), v7+int32(16))
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return
		} else {
			v44 = int32(46)
			v45 = F___strchrnul(m, v7+int32(32), v44)
			mBase = m.M
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
			if v47 == v44 {
				v51 = v45
			} else {
				v51 = int32(0)
			}
			if v51 != 0 {
				v72 = v40
				v73 = int32(32)
				v80 = F_my_snprintf(m, v7+v73+v72, v73-v72, int32(8699846), int32(0))
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 3876, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v7 + int32(32)
					v91 = F_my_snprintf(m, v7-int32(-64), int32(256), v84, v7)
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return
					} else {
						v94 = l0 + int32(5244)
						v95 = F___pthread_mutex_lock(m, v94)
						mBase = m.M
						v97 = l0 + int32(5216)
						v98 = F___pthread_mutex_lock(m, v97)
						mBase = m.M
						F__ZN3THD14awake_no_mutexE12killed_stateiPKc(m, l0, int32(8), int32(1969), v7-int32(-64))
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return
						} else {
							v105 = F___pthread_mutex_unlock(m, v97)
							mBase = m.M
							v106 = F___pthread_mutex_unlock(m, v94)
							mBase = m.M
							m.G0 = v7 + int32(320)
							return
						}
					}
				}
			} else {
				v54 = int32(101)
				v55 = F___strchrnul(m, v7+int32(32), v54)
				mBase = m.M
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
				if v57 == v54 {
					v61 = v55
				} else {
					v61 = int32(0)
				}
				if v61 != 0 {
					v72 = v40
					v73 = int32(32)
					v80 = F_my_snprintf(m, v7+v73+v72, v73-v72, int32(8699846), int32(0))
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 3876, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v7 + int32(32)
						v91 = F_my_snprintf(m, v7-int32(-64), int32(256), v84, v7)
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return
						} else {
							v94 = l0 + int32(5244)
							v95 = F___pthread_mutex_lock(m, v94)
							mBase = m.M
							v97 = l0 + int32(5216)
							v98 = F___pthread_mutex_lock(m, v97)
							mBase = m.M
							F__ZN3THD14awake_no_mutexE12killed_stateiPKc(m, l0, int32(8), int32(1969), v7-int32(-64))
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return
							} else {
								v105 = F___pthread_mutex_unlock(m, v97)
								mBase = m.M
								v106 = F___pthread_mutex_unlock(m, v94)
								mBase = m.M
								m.G0 = v7 + int32(320)
								return
							}
						}
					}
				} else {
					v62 = int32(32)
					v69 = F_my_snprintf(m, v7+v62+v40, v62-v40, int32(8820976), int32(0))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return
					} else {
						v72 = v69 + v40
						v73 = int32(32)
						v80 = F_my_snprintf(m, v7+v73+v72, v73-v72, int32(8699846), int32(0))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return
						} else {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 3876, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v7 + int32(32)
							v91 = F_my_snprintf(m, v7-int32(-64), int32(256), v84, v7)
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return
							} else {
								v94 = l0 + int32(5244)
								v95 = F___pthread_mutex_lock(m, v94)
								mBase = m.M
								v97 = l0 + int32(5216)
								v98 = F___pthread_mutex_lock(m, v97)
								mBase = m.M
								F__ZN3THD14awake_no_mutexE12killed_stateiPKc(m, l0, int32(8), int32(1969), v7-int32(-64))
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return
								} else {
									v105 = F___pthread_mutex_unlock(m, v97)
									mBase = m.M
									v106 = F___pthread_mutex_unlock(m, v94)
									mBase = m.M
									m.G0 = v7 + int32(320)
									return
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_thd_memdup(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v5 = F_memdup_root(m, v4, l1, l2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_thd_progress_init(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v30 int32
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7520, 4)))
	if v4 == int32(0) {
		v7 = int32(0)
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7196, 1))))
		if v8&int32(1) == v7 {
			v20 = v7
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7480, 1))))
			if v14 != int32(1) {
				v20 = int32(0)
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
				v20 = base.B2i32(v17 == int32(0))
			}
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7496, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7484, 4))) = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7481, 1))) = uint8(v20)
		v26, v26__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(7504), v26, v26__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7488, 4))) = l1
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7520, 4))) = v30
	} else {
	}
	return
}
