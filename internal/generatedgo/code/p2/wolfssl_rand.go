package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RAND_Cleanup(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	v5 = F___pthread_mutex_lock(m, int32(18995868))
	mBase = m.M
	if v5 != 0 {
		v6 = int32(-106)
	} else {
		v6 = int32(0)
	}
	if v6 == int32(0) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995892, 0, 4)))
		if v10 == int32(0) {
			v22 = F___pthread_mutex_unlock(m, int32(18995868))
			mBase = m.M
			v28 = F___pthread_mutex_lock(m, int32(18995844))
			mBase = m.M
			if v28 != 0 {
				v29 = int32(-106)
			} else {
				v29 = int32(0)
			}
			if v29 == int32(0) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
				if v33 != 0 {
					v36 = F_wc_FreeRng(m, int32(18995684))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(0)
						v46 = F___pthread_mutex_unlock(m, int32(18995844))
						mBase = m.M
						return
					}
				} else {
					v46 = F___pthread_mutex_unlock(m, int32(18995844))
					mBase = m.M
					return
				}
			} else {
				return
			}
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			if v13 == int32(0) {
				v22 = F___pthread_mutex_unlock(m, int32(18995868))
				mBase = m.M
				v28 = F___pthread_mutex_lock(m, int32(18995844))
				mBase = m.M
				if v28 != 0 {
					v29 = int32(-106)
				} else {
					v29 = int32(0)
				}
				if v29 == int32(0) {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
					if v33 != 0 {
						v36 = F_wc_FreeRng(m, int32(18995684))
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(0)
							v46 = F___pthread_mutex_unlock(m, int32(18995844))
							mBase = m.M
							return
						}
					} else {
						v46 = F___pthread_mutex_unlock(m, int32(18995844))
						mBase = m.M
						return
					}
				} else {
					return
				}
			} else {
				m.T0[v13].(func(*base.Module))(m)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return
				} else {
					v22 = F___pthread_mutex_unlock(m, int32(18995868))
					mBase = m.M
					v28 = F___pthread_mutex_lock(m, int32(18995844))
					mBase = m.M
					if v28 != 0 {
						v29 = int32(-106)
					} else {
						v29 = int32(0)
					}
					if v29 == int32(0) {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
						if v33 != 0 {
							v36 = F_wc_FreeRng(m, int32(18995684))
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(0)
								v46 = F___pthread_mutex_unlock(m, int32(18995844))
								mBase = m.M
								return
							}
						} else {
							v46 = F___pthread_mutex_unlock(m, int32(18995844))
							mBase = m.M
							return
						}
					} else {
						return
					}
				}
			}
		}
	} else {
		v28 = F___pthread_mutex_lock(m, int32(18995844))
		mBase = m.M
		if v28 != 0 {
			v29 = int32(-106)
		} else {
			v29 = int32(0)
		}
		if v29 == int32(0) {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
			if v33 != 0 {
				v36 = F_wc_FreeRng(m, int32(18995684))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(0)
					v46 = F___pthread_mutex_unlock(m, int32(18995844))
					mBase = m.M
					return
				}
			} else {
				v46 = F___pthread_mutex_unlock(m, int32(18995844))
				mBase = m.M
				return
			}
		} else {
			return
		}
	}
}
func F_wolfSSL_RAND_seed(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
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
			v28 = F___pthread_mutex_unlock(m, int32(18995868))
			mBase = m.M
			v36 = F___pthread_mutex_lock(m, int32(18995844))
			mBase = m.M
			if v36 != 0 {
				v63 = int32(0)
				return v63
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
				if v39 != 0 {
					v55 = int32(1)
					v56 = int32(18995844)
					v60 = F___pthread_mutex_unlock(m, v56)
					mBase = m.M
					v63 = v55
					return v63
				} else {
					v45 = F_wc_InitRng(m, int32(18995684))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v45 != 0 {
							v55 = v45
							v56 = int32(18995844)
						} else {
							v49 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = v49
							v55 = v49
							v56 = int32(18995844)
						}
						v60 = F___pthread_mutex_unlock(m, v56)
						mBase = m.M
						v63 = v55
						return v63
					}
				}
			}
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			if v16 == int32(0) {
				v28 = F___pthread_mutex_unlock(m, int32(18995868))
				mBase = m.M
				v36 = F___pthread_mutex_lock(m, int32(18995844))
				mBase = m.M
				if v36 != 0 {
					v63 = int32(0)
					return v63
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
					if v39 != 0 {
						v55 = int32(1)
						v56 = int32(18995844)
						v60 = F___pthread_mutex_unlock(m, v56)
						mBase = m.M
						v63 = v55
						return v63
					} else {
						v45 = F_wc_InitRng(m, int32(18995684))
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							if v45 != 0 {
								v55 = v45
								v56 = int32(18995844)
							} else {
								v49 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = v49
								v55 = v49
								v56 = int32(18995844)
							}
							v60 = F___pthread_mutex_unlock(m, v56)
							mBase = m.M
							v63 = v55
							return v63
						}
					}
				}
			} else {
				v20 = m.T0[v16].(func(*base.Module, int32, int32) int32)(m, l0, l1)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					v55 = v20
					v56 = int32(18995868)
					v60 = F___pthread_mutex_unlock(m, v56)
					mBase = m.M
					v63 = v55
					return v63
				}
			}
		}
	} else {
		v36 = F___pthread_mutex_lock(m, int32(18995844))
		mBase = m.M
		if v36 != 0 {
			v63 = int32(0)
			return v63
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
			if v39 != 0 {
				v55 = int32(1)
				v56 = int32(18995844)
				v60 = F___pthread_mutex_unlock(m, v56)
				mBase = m.M
				v63 = v55
				return v63
			} else {
				v45 = F_wc_InitRng(m, int32(18995684))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					if v45 != 0 {
						v55 = v45
						v56 = int32(18995844)
					} else {
						v49 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = v49
						v55 = v49
						v56 = int32(18995844)
					}
					v60 = F___pthread_mutex_unlock(m, v56)
					mBase = m.M
					v63 = v55
					return v63
				}
			}
		}
	}
}
