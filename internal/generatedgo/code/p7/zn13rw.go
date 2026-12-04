package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN13rw_trx_hash_t23rw_trx_hash_initializerEP10st_lf_hashPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = l2
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1768, 4))) = l1
	return
}
func F__ZN13rw_trx_hash_t4findEP5trx_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = l2
	if l1 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1772, 4)))
		if v13 != 0 {
			v32 = v13
			v33 = int32(8)
			v36 = F_lf_hash_search(m, l0, v32, v10+v33, v33)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				if v36 == int32(0) {
					v73 = int32(0)
				} else {
					v42 = v36 + int32(12)
					v43 = F___pthread_mutex_lock(m, v42)
					mBase = m.M
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
					v48 = int32(0)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v32, int32(8), 4))), uint32(v48))
					if l3 == v48 {
						v63 = v47
					} else {
						if v47 == int32(0) {
							v63 = v47
						} else {
							v57 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(112), 4)))))
							if v57 == int32(5) {
								v63 = int32(0)
							} else {
								v62 = base.AtomicRmwAdd32(m, v47, int32(64), int32(1))
								v63 = v47
							}
						}
					}
					v64 = F___pthread_mutex_unlock(m, v42)
					mBase = m.M
					v73 = v63
				}
				if l1 == int32(0) {
					F_lf_pinbox_put_pins(m, v32)
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(16)
						return v73
					}
				} else {
					m.G0 = v10 + int32(16)
					return v73
				}
			}
		} else {
			v16 = F_lf_pinbox_get_pins(m, l0+int32(20))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1772, 4))) = v16
				if v16 != 0 {
					v32 = v16
					v33 = int32(8)
					v36 = F_lf_hash_search(m, l0, v32, v10+v33, v33)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						if v36 == int32(0) {
							v73 = int32(0)
						} else {
							v42 = v36 + int32(12)
							v43 = F___pthread_mutex_lock(m, v42)
							mBase = m.M
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
							v48 = int32(0)
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v32, int32(8), 4))), uint32(v48))
							if l3 == v48 {
								v63 = v47
							} else {
								if v47 == int32(0) {
									v63 = v47
								} else {
									v57 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(112), 4)))))
									if v57 == int32(5) {
										v63 = int32(0)
									} else {
										v62 = base.AtomicRmwAdd32(m, v47, int32(64), int32(1))
										v63 = v47
									}
								}
							}
							v64 = F___pthread_mutex_unlock(m, v42)
							mBase = m.M
							v73 = v63
						}
						if l1 == int32(0) {
							F_lf_pinbox_put_pins(m, v32)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(16)
								return v73
							}
						} else {
							m.G0 = v10 + int32(16)
							return v73
						}
					}
				} else {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477196), int32(8594914), int32(456))
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		}
	} else {
		v28 = F_lf_pinbox_get_pins(m, l0+int32(20))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			if v28 == int32(0) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477221), int32(8594914), int32(599))
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v32 = v28
				v33 = int32(8)
				v36 = F_lf_hash_search(m, l0, v32, v10+v33, v33)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					if v36 == int32(0) {
						v73 = int32(0)
					} else {
						v42 = v36 + int32(12)
						v43 = F___pthread_mutex_lock(m, v42)
						mBase = m.M
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
						v48 = int32(0)
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v32, int32(8), 4))), uint32(v48))
						if l3 == v48 {
							v63 = v47
						} else {
							if v47 == int32(0) {
								v63 = v47
							} else {
								v57 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(112), 4)))))
								if v57 == int32(5) {
									v63 = int32(0)
								} else {
									v62 = base.AtomicRmwAdd32(m, v47, int32(64), int32(1))
									v63 = v47
								}
							}
						}
						v64 = F___pthread_mutex_unlock(m, v42)
						mBase = m.M
						v73 = v63
					}
					if l1 == int32(0) {
						F_lf_pinbox_put_pins(m, v32)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							m.G0 = v10 + int32(16)
							return v73
						}
					} else {
						m.G0 = v10 + int32(16)
						return v73
					}
				}
			}
		}
	}
}
func F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	if l1 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1772, 4)))
		if v6 != 0 {
			v28 = v6
			v29 = F_lf_hash_iterate(m, l0, v28, l2, l3)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				return v29
			}
		} else {
			v9 = F_lf_pinbox_get_pins(m, l0+int32(20))
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1772, 4))) = v9
				if v9 != 0 {
					v28 = v9
					v29 = F_lf_hash_iterate(m, l0, v28, l2, l3)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						return v29
					}
				} else {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477196), int32(8594914), int32(456))
					mBase = m.M
					v18 = m.ExcPending
					if v18 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		}
	} else {
		v21 = F_lf_pinbox_get_pins(m, l0+int32(20))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v32 = F_lf_hash_iterate(m, l0, v21, l2, l3)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					F_lf_pinbox_put_pins(m, v21)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						return v32
					}
				}
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477221), int32(8594914), int32(734))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
