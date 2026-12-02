package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_set_thd_proc_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
		v12 = v11
	} else {
		v12 = l0
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7168, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7164, 4))) = l1
	return v15
}
func F_set_thd_stage_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	if l0 == int32(0) {
		v9 = m.G1
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
		v13 = v12
	} else {
		v13 = l0
	}
	if l2 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 7168, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v14
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 7164, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v16
	} else {
	}
	if l1 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 7168, 4))) = v18
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 7164, 4))) = v20
	} else {
	}
	return
}
func F_thd_get_autoinc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v6
	return
}
func F_thd_getspecific(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	v3 = int32(0)
	if l1 == int32(-1) {
		v55 = v3
		return v55
	} else {
		if l0 == int32(0) {
			v8 = m.G1
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
			if v11 == int32(0) {
				v55 = v3
				return v55
			} else {
				v14 = v11
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1804, 4)))
				if v15 != 0 {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1808, 4)))
					if base.Ui32(l1) <= base.Ui32(v16) {
						v51 = v15
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v51)), 0, 4)))
						v55 = v53
						return v55
					} else {
						v18 = int32(27404784)
						v19 = F___pthread_mutex_lock(m, v18)
						mBase = m.M
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v20 + int32(1)
						v24 = F___pthread_mutex_unlock(m, v18)
						mBase = m.M
						F__Z30sync_dynamic_session_variablesP3THDb(m, v14, int32(1))
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							v30 = int32(27404784)
							v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
							if v32 != 0 {
								v33 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v33)
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
								if v35 != 0 {
									v47 = F_pthread_cond_signal(m, int32(27404808))
									mBase = m.M
								} else {
								}
							} else {
								v36 = F___pthread_mutex_lock(m, v30)
								mBase = m.M
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
								v39 = v37 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v39
								if v39 != 0 {
								} else {
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
									if v41 == int32(0) {
									} else {
										v47 = F_pthread_cond_signal(m, int32(27404808))
										mBase = m.M
									}
								}
							}
							v49 = F___pthread_mutex_unlock(m, v30)
							mBase = m.M
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1804, 4)))
							v51 = v50
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v51)), 0, 4)))
							v55 = v53
							return v55
						}
					}
				} else {
					v18 = int32(27404784)
					v19 = F___pthread_mutex_lock(m, v18)
					mBase = m.M
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v20 + int32(1)
					v24 = F___pthread_mutex_unlock(m, v18)
					mBase = m.M
					F__Z30sync_dynamic_session_variablesP3THDb(m, v14, int32(1))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v30 = int32(27404784)
						v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
						if v32 != 0 {
							v33 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v33)
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
							if v35 != 0 {
								v47 = F_pthread_cond_signal(m, int32(27404808))
								mBase = m.M
							} else {
							}
						} else {
							v36 = F___pthread_mutex_lock(m, v30)
							mBase = m.M
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
							v39 = v37 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v39
							if v39 != 0 {
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
								if v41 == int32(0) {
								} else {
									v47 = F_pthread_cond_signal(m, int32(27404808))
									mBase = m.M
								}
							}
						}
						v49 = F___pthread_mutex_unlock(m, v30)
						mBase = m.M
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1804, 4)))
						v51 = v50
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v51)), 0, 4)))
						v55 = v53
						return v55
					}
				}
			}
		} else {
			v14 = l0
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1804, 4)))
			if v15 != 0 {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1808, 4)))
				if base.Ui32(l1) <= base.Ui32(v16) {
					v51 = v15
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v51)), 0, 4)))
					v55 = v53
					return v55
				} else {
					v18 = int32(27404784)
					v19 = F___pthread_mutex_lock(m, v18)
					mBase = m.M
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v20 + int32(1)
					v24 = F___pthread_mutex_unlock(m, v18)
					mBase = m.M
					F__Z30sync_dynamic_session_variablesP3THDb(m, v14, int32(1))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v30 = int32(27404784)
						v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
						if v32 != 0 {
							v33 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v33)
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
							if v35 != 0 {
								v47 = F_pthread_cond_signal(m, int32(27404808))
								mBase = m.M
							} else {
							}
						} else {
							v36 = F___pthread_mutex_lock(m, v30)
							mBase = m.M
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
							v39 = v37 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v39
							if v39 != 0 {
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
								if v41 == int32(0) {
								} else {
									v47 = F_pthread_cond_signal(m, int32(27404808))
									mBase = m.M
								}
							}
						}
						v49 = F___pthread_mutex_unlock(m, v30)
						mBase = m.M
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1804, 4)))
						v51 = v50
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v51)), 0, 4)))
						v55 = v53
						return v55
					}
				}
			} else {
				v18 = int32(27404784)
				v19 = F___pthread_mutex_lock(m, v18)
				mBase = m.M
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v20 + int32(1)
				v24 = F___pthread_mutex_unlock(m, v18)
				mBase = m.M
				F__Z30sync_dynamic_session_variablesP3THDb(m, v14, int32(1))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					v30 = int32(27404784)
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
					if v32 != 0 {
						v33 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v33)
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
						if v35 != 0 {
							v47 = F_pthread_cond_signal(m, int32(27404808))
							mBase = m.M
						} else {
						}
					} else {
						v36 = F___pthread_mutex_lock(m, v30)
						mBase = m.M
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
						v39 = v37 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v39
						if v39 != 0 {
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
							if v41 == int32(0) {
							} else {
								v47 = F_pthread_cond_signal(m, int32(27404808))
								mBase = m.M
							}
						}
					}
					v49 = F___pthread_mutex_unlock(m, v30)
					mBase = m.M
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1804, 4)))
					v51 = v50
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v51)), 0, 4)))
					v55 = v53
					return v55
				}
			}
		}
	}
}
func F_thd_strdup(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v4 = F_strdup_root(m, v3, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
