package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_thd_calloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v4 = F_alloc_root(m, v3, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 == int32(0) {
		} else {
			if l1 == int32(0) {
			} else {
				base.MemoryFill(m, v4, int32(0), l1)
			}
		}
		return v4
	}
}
func F_thd_key_create(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	v5 = m.G0
	v7 = v5 - int32(272)
	m.G0 = v7
	v9 = int32(18620648)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620648, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620648, 0, 4))) = v11 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v11
	v20 = F_snprintf(m, v7+int32(16), int32(256), int32(8432008), v7)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = int32(27404784)
		v26 = F___pthread_mutex_lock(m, v24)
		mBase = m.M
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
		if v27 != 0 {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4))) = v28 + int32(1)
			for {
				v36 = F_pthread_cond_wait(m, int32(27404808), v24)
				mBase = m.M
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
				if v37 != 0 {
					continue
				} else {
					break
				}
				break
			}
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4))) = v38 - int32(1)
		} else {
		}
		v44 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v44)
		v50 = F__ZL12register_varPKcS0_i(m, int32(8929516), v7+int32(16), int32(3333))
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			return int32(0)
		} else {
			v52 = int32(27404784)
			v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
			if v54 != 0 {
				v55 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v55)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
				if v57 != 0 {
					v69 = F_pthread_cond_signal(m, int32(27404808))
					mBase = m.M
				} else {
				}
			} else {
				v58 = F___pthread_mutex_lock(m, v52)
				mBase = m.M
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
				v61 = v59 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v61
				if v61 != 0 {
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
					if v63 == int32(0) {
					} else {
						v69 = F_pthread_cond_signal(m, int32(27404808))
						mBase = m.M
					}
				}
			}
			v71 = F___pthread_mutex_unlock(m, v52)
			mBase = m.M
			if v50 == int32(0) {
				v77 = int32(48)
			} else {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v75
				v77 = int32(0)
			}
			m.G0 = v7 + int32(272)
			return v77
		}
	}
}
func F_thd_setspecific(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	v5 = int32(28)
	if l1 == int32(-1) {
		v58 = v5
		return v58
	} else {
		if l0 == int32(0) {
			v10 = m.G1
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
			if v13 == int32(0) {
				v58 = v5
				return v58
			} else {
				v16 = v13
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1804, 4)))
				if v17 != 0 {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1808, 4)))
					if base.Ui32(l1) <= base.Ui32(v18) {
						v53 = v17
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v53)), 0, 4))) = l2
						v58 = int32(0)
						return v58
					} else {
						v20 = int32(27404784)
						v21 = F___pthread_mutex_lock(m, v20)
						mBase = m.M
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v22 + int32(1)
						v26 = F___pthread_mutex_unlock(m, v20)
						mBase = m.M
						F__Z30sync_dynamic_session_variablesP3THDb(m, v16, int32(1))
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							v32 = int32(27404784)
							v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
							if v34 != 0 {
								v35 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v35)
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
								if v37 != 0 {
									v49 = F_pthread_cond_signal(m, int32(27404808))
									mBase = m.M
								} else {
								}
							} else {
								v38 = F___pthread_mutex_lock(m, v32)
								mBase = m.M
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
								v41 = v39 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v41
								if v41 != 0 {
								} else {
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
									if v43 == int32(0) {
									} else {
										v49 = F_pthread_cond_signal(m, int32(27404808))
										mBase = m.M
									}
								}
							}
							v51 = F___pthread_mutex_unlock(m, v32)
							mBase = m.M
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1804, 4)))
							v53 = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v53)), 0, 4))) = l2
							v58 = int32(0)
							return v58
						}
					}
				} else {
					v20 = int32(27404784)
					v21 = F___pthread_mutex_lock(m, v20)
					mBase = m.M
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v22 + int32(1)
					v26 = F___pthread_mutex_unlock(m, v20)
					mBase = m.M
					F__Z30sync_dynamic_session_variablesP3THDb(m, v16, int32(1))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v32 = int32(27404784)
						v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
						if v34 != 0 {
							v35 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v35)
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
							if v37 != 0 {
								v49 = F_pthread_cond_signal(m, int32(27404808))
								mBase = m.M
							} else {
							}
						} else {
							v38 = F___pthread_mutex_lock(m, v32)
							mBase = m.M
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
							v41 = v39 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v41
							if v41 != 0 {
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
								if v43 == int32(0) {
								} else {
									v49 = F_pthread_cond_signal(m, int32(27404808))
									mBase = m.M
								}
							}
						}
						v51 = F___pthread_mutex_unlock(m, v32)
						mBase = m.M
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1804, 4)))
						v53 = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v53)), 0, 4))) = l2
						v58 = int32(0)
						return v58
					}
				}
			}
		} else {
			v16 = l0
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1804, 4)))
			if v17 != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1808, 4)))
				if base.Ui32(l1) <= base.Ui32(v18) {
					v53 = v17
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v53)), 0, 4))) = l2
					v58 = int32(0)
					return v58
				} else {
					v20 = int32(27404784)
					v21 = F___pthread_mutex_lock(m, v20)
					mBase = m.M
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v22 + int32(1)
					v26 = F___pthread_mutex_unlock(m, v20)
					mBase = m.M
					F__Z30sync_dynamic_session_variablesP3THDb(m, v16, int32(1))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v32 = int32(27404784)
						v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
						if v34 != 0 {
							v35 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v35)
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
							if v37 != 0 {
								v49 = F_pthread_cond_signal(m, int32(27404808))
								mBase = m.M
							} else {
							}
						} else {
							v38 = F___pthread_mutex_lock(m, v32)
							mBase = m.M
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
							v41 = v39 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v41
							if v41 != 0 {
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
								if v43 == int32(0) {
								} else {
									v49 = F_pthread_cond_signal(m, int32(27404808))
									mBase = m.M
								}
							}
						}
						v51 = F___pthread_mutex_unlock(m, v32)
						mBase = m.M
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1804, 4)))
						v53 = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v53)), 0, 4))) = l2
						v58 = int32(0)
						return v58
					}
				}
			} else {
				v20 = int32(27404784)
				v21 = F___pthread_mutex_lock(m, v20)
				mBase = m.M
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v22 + int32(1)
				v26 = F___pthread_mutex_unlock(m, v20)
				mBase = m.M
				F__Z30sync_dynamic_session_variablesP3THDb(m, v16, int32(1))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v32 = int32(27404784)
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
					if v34 != 0 {
						v35 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v35)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
						if v37 != 0 {
							v49 = F_pthread_cond_signal(m, int32(27404808))
							mBase = m.M
						} else {
						}
					} else {
						v38 = F___pthread_mutex_lock(m, v32)
						mBase = m.M
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
						v41 = v39 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v41
						if v41 != 0 {
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
							if v43 == int32(0) {
							} else {
								v49 = F_pthread_cond_signal(m, int32(27404808))
								mBase = m.M
							}
						}
					}
					v51 = F___pthread_mutex_unlock(m, v32)
					mBase = m.M
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1804, 4)))
					v53 = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v53)), 0, 4))) = l2
					v58 = int32(0)
					return v58
				}
			}
		}
	}
}
