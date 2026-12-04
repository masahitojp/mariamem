package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Sys_var_vers_asof19global_save_defaultEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(27402856))), 0, 4))) = int32(0)
	return
}
func F__ZN17sys_var_pluginvar14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	v7 = F___pthread_mutex_lock(m, int32(27406416))
	mBase = m.M
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1, 1))))
	if v9&int32(1) != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
		if l1 == int32(0) {
			v53 = int32(27402860)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
			v59 = v54 + v12
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v62 != 0 {
				v73 = l2 + int32(16)
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
				if v64&int32(1) != 0 {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
					v73 = v68 + v69
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
					v73 = v71
				}
			}
			v75 = F___pthread_mutex_unlock(m, int32(27406416))
			mBase = m.M
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
			m.T0[v77].(func(*base.Module, int32, int32, int32, int32))(m, l1, v76, v59, v73)
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		} else {
			v17 = l1 + int32(1804)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1804, 4)))
			if v18 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1808, 4)))
				if base.Ui32(v12) <= base.Ui32(v19) {
					v53 = v17
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
					v59 = v54 + v12
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					if v62 != 0 {
						v73 = l2 + int32(16)
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
						if v64&int32(1) != 0 {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
							v73 = v68 + v69
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
							v73 = v71
						}
					}
					v75 = F___pthread_mutex_unlock(m, int32(27406416))
					mBase = m.M
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
					m.T0[v77].(func(*base.Module, int32, int32, int32, int32))(m, l1, v76, v59, v73)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					v21 = int32(27406960)
					v22 = F___pthread_mutex_lock(m, v21)
					mBase = m.M
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v23 + int32(1)
					v27 = F___pthread_mutex_unlock(m, v21)
					mBase = m.M
					F__Z30sync_dynamic_session_variablesP3THDb(m, l1, int32(0))
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v33 = int32(27406960)
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
						if v35 != 0 {
							v36 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v36)
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
							if v38 != 0 {
								v50 = F_pthread_cond_signal(m, int32(27406984))
								mBase = m.M
							} else {
							}
						} else {
							v39 = F___pthread_mutex_lock(m, v33)
							mBase = m.M
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
							v42 = v40 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v42
							if v42 != 0 {
							} else {
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
								if v44 == int32(0) {
								} else {
									v50 = F_pthread_cond_signal(m, int32(27406984))
									mBase = m.M
								}
							}
						}
						v52 = F___pthread_mutex_unlock(m, v33)
						mBase = m.M
						v53 = v17
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
						v59 = v54 + v12
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						if v62 != 0 {
							v73 = l2 + int32(16)
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
							if v64&int32(1) != 0 {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4)))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
								v73 = v68 + v69
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
								v73 = v71
							}
						}
						v75 = F___pthread_mutex_unlock(m, int32(27406416))
						mBase = m.M
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
						m.T0[v77].(func(*base.Module, int32, int32, int32, int32))(m, l1, v76, v59, v73)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					}
				}
			} else {
				v21 = int32(27406960)
				v22 = F___pthread_mutex_lock(m, v21)
				mBase = m.M
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v23 + int32(1)
				v27 = F___pthread_mutex_unlock(m, v21)
				mBase = m.M
				F__Z30sync_dynamic_session_variablesP3THDb(m, l1, int32(0))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v33 = int32(27406960)
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
					if v35 != 0 {
						v36 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v36)
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
						if v38 != 0 {
							v50 = F_pthread_cond_signal(m, int32(27406984))
							mBase = m.M
						} else {
						}
					} else {
						v39 = F___pthread_mutex_lock(m, v33)
						mBase = m.M
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
						v42 = v40 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v42
						if v42 != 0 {
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
							if v44 == int32(0) {
							} else {
								v50 = F_pthread_cond_signal(m, int32(27406984))
								mBase = m.M
							}
						}
					}
					v52 = F___pthread_mutex_unlock(m, v33)
					mBase = m.M
					v53 = v17
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
					v59 = v54 + v12
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					if v62 != 0 {
						v73 = l2 + int32(16)
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
						if v64&int32(1) != 0 {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
							v73 = v68 + v69
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
							v73 = v71
						}
					}
					v75 = F___pthread_mutex_unlock(m, int32(27406416))
					mBase = m.M
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
					m.T0[v77].(func(*base.Module, int32, int32, int32, int32))(m, l1, v76, v59, v73)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		}
	} else {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
		v59 = v56
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		if v62 != 0 {
			v73 = l2 + int32(16)
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
			if v64&int32(1) != 0 {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
				v73 = v68 + v69
			} else {
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
				v73 = v71
			}
		}
		v75 = F___pthread_mutex_unlock(m, int32(27406416))
		mBase = m.M
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
		m.T0[v77].(func(*base.Module, int32, int32, int32, int32))(m, l1, v76, v59, v73)
		mBase = m.M
		v79 = m.ExcPending
		if v79 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
