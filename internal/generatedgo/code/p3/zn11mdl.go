package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11MDL_context12release_lockEP10MDL_ticket(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(32), 4)))))
	if v8 != 0 {
		v9 = F___pthread_mutex_lock(m, v8)
		mBase = m.M
		v11 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(32), 4)))))
		if v11 != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v13
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v12
			v16 = F___pthread_mutex_unlock(m, v8)
			mBase = m.M
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v24 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v23
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v24
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			m.T0[v28].(func(*base.Module, int32))(m, l1)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return
			} else {
				return
			}
		} else {
			v17 = F___pthread_mutex_unlock(m, v8)
			mBase = m.M
			F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket(m, v6, v5, int32(484), l1)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if v24 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v23
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v24
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
				m.T0[v28].(func(*base.Module, int32))(m, l1)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket(m, v6, v5, int32(484), l1)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v24 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v23
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v24
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			m.T0[v28].(func(*base.Module, int32))(m, l1)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZN11MDL_context14get_lock_ownerEP7MDL_key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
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
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v6 == int32(0) {
		v10 = F_lf_pinbox_get_pins(m, int32(27751248))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v10
			v15 = v10
			v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
			v20 = F_lf_hash_search(m, int32(27751228), v15, l1+int32(8), v19)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				if v20 == int32(0) {
					return int32(0)
				} else {
					v27 = v20 + int32(396)
					v28 = F___pthread_mutex_lock(m, v27)
					mBase = m.M
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v29 + int32(1)
					v33 = F___pthread_mutex_unlock(m, v27)
					mBase = m.M
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 484, 4)))
					if v35 != v20+int32(484) {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 96, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
						v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v40)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 10312, 4)))
							v46 = v45
							v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 1))))
							if v49 != 0 {
								v50 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 1))) = uint8(v50)
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
								if v52 != 0 {
									v64 = F_pthread_cond_signal(m, v20+int32(420))
									mBase = m.M
								} else {
								}
							} else {
								v53 = F___pthread_mutex_lock(m, v27)
								mBase = m.M
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
								v56 = v54 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v56
								if v56 != 0 {
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
									if v58 == int32(0) {
									} else {
										v64 = F_pthread_cond_signal(m, v20+int32(420))
										mBase = m.M
									}
								}
							}
							v66 = F___pthread_mutex_unlock(m, v27)
							mBase = m.M
							v67 = int32(0)
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(8), 4))), uint32(v67))
							return v46
						}
					} else {
						v46 = int32(0)
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 1))))
						if v49 != 0 {
							v50 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 1))) = uint8(v50)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
							if v52 != 0 {
								v64 = F_pthread_cond_signal(m, v20+int32(420))
								mBase = m.M
							} else {
							}
						} else {
							v53 = F___pthread_mutex_lock(m, v27)
							mBase = m.M
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
							v56 = v54 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v56
							if v56 != 0 {
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
								if v58 == int32(0) {
								} else {
									v64 = F_pthread_cond_signal(m, v20+int32(420))
									mBase = m.M
								}
							}
						}
						v66 = F___pthread_mutex_unlock(m, v27)
						mBase = m.M
						v67 = int32(0)
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(8), 4))), uint32(v67))
						return v46
					}
				}
			}
		}
	} else {
		v15 = v6
		v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
		v20 = F_lf_hash_search(m, int32(27751228), v15, l1+int32(8), v19)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v20 == int32(0) {
				return int32(0)
			} else {
				v27 = v20 + int32(396)
				v28 = F___pthread_mutex_lock(m, v27)
				mBase = m.M
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v29 + int32(1)
				v33 = F___pthread_mutex_unlock(m, v27)
				mBase = m.M
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 484, 4)))
				if v35 != v20+int32(484) {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 96, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
					v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v40)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 10312, 4)))
						v46 = v45
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 1))))
						if v49 != 0 {
							v50 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 1))) = uint8(v50)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
							if v52 != 0 {
								v64 = F_pthread_cond_signal(m, v20+int32(420))
								mBase = m.M
							} else {
							}
						} else {
							v53 = F___pthread_mutex_lock(m, v27)
							mBase = m.M
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
							v56 = v54 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v56
							if v56 != 0 {
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
								if v58 == int32(0) {
								} else {
									v64 = F_pthread_cond_signal(m, v20+int32(420))
									mBase = m.M
								}
							}
						}
						v66 = F___pthread_mutex_unlock(m, v27)
						mBase = m.M
						v67 = int32(0)
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(8), 4))), uint32(v67))
						return v46
					}
				} else {
					v46 = int32(0)
					v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 1))))
					if v49 != 0 {
						v50 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 1))) = uint8(v50)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
						if v52 != 0 {
							v64 = F_pthread_cond_signal(m, v20+int32(420))
							mBase = m.M
						} else {
						}
					} else {
						v53 = F___pthread_mutex_lock(m, v27)
						mBase = m.M
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
						v56 = v54 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v56
						if v56 != 0 {
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
							if v58 == int32(0) {
							} else {
								v64 = F_pthread_cond_signal(m, v20+int32(420))
								mBase = m.M
							}
						}
					}
					v66 = F___pthread_mutex_unlock(m, v27)
					mBase = m.M
					v67 = int32(0)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(8), 4))), uint32(v67))
					return v46
				}
			}
		}
	}
}
func F__ZN11MDL_context27release_transactional_locksEP3THD(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	v2 = int32(0)
	F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket(m, l0, v2, v2)
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket(m, l0, int32(1), int32(0))
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			return
		}
	}
}
