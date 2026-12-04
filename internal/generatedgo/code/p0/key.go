package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DecodeKeyUsage(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v18 int32
	_ = v18
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v4
	v13, v13__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(24), v13, v13__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(0)
	v18 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v18)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v7 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v7 + int32(10)
	v37 = F_GetASN_Items(m, int32(15940814), v7+int32(16), int32(1), v4, l0, v7+int32(12), l1)
	mBase = m.M
	if v37 != 0 {
	} else {
		v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10, 1))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v38)
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		if v40 != int32(2) {
		} else {
			v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 11, 1))))
			v46 = v43<<(uint(int32(8))%32) | v38
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v46)
		}
	}
	m.G0 = v7 + int32(48)
	return v37
}
func F_FreeKey(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	if l0 == int32(0) {
		return
	} else {
		if l2 == int32(0) {
			return
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			if v8 == int32(0) {
				return
			} else {
				switch l1 - int32(10) {
				case 0:
					v47 = F_wc_FreeRsaKey(m, v8)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v70 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
							return
						} else {
							v73 = v70
							F_wolfSSL_Free(m, v73)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
								return
							}
						}
					}
				case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
					v73 = v8
					F_wolfSSL_Free(m, v73)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
						return
					}
				case 5:
					if v8 != 0 {
						F_sp_clear(m, v8)
						mBase = m.M
						F_sp_clear(m, v8+int32(2060))
						mBase = m.M
						F_sp_clear(m, v8+int32(4120))
						mBase = m.M
					} else {
					}
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					if v70 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
						return
					} else {
						v73 = v70
						F_wolfSSL_Free(m, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
							return
						}
					}
				case 27:
					if v8 != 0 {
						F_sp_clear(m, v8+int32(24))
						mBase = m.M
						F_sp_clear(m, v8+int32(2084))
						mBase = m.M
						F_sp_clear(m, v8+int32(4144))
						mBase = m.M
						F_sp_forcezero(m, v8+int32(6208))
						mBase = m.M
					} else {
					}
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					if v70 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
						return
					} else {
						v73 = v70
						F_wolfSSL_Free(m, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
							return
						}
					}
				default:
					if l1 != int32(70) {
						v73 = v8
						F_wolfSSL_Free(m, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
							return
						}
					} else {
						if v8 != 0 {
							v17 = base.AtomicFence(m)
							v19 = v8 & int32(3)
							if v19 == int32(0) {
								base.MemoryFill(m, v8, int32(0), int32(104))
							} else {
								v26 = int32(4) - v19
								if v26 != 0 {
									base.MemoryFill(m, v8, int32(0), v26)
								} else {
								}
								v29 = v8 + v26
								v30 = int32(0)
								base.MemoryFill(m, v29, v30, int32(100))
								if v19 == v30 {
								} else {
									if v19 == int32(0) {
									} else {
										base.MemoryFill(m, v29+int32(100), int32(0), v19)
									}
								}
							}
							v43 = base.AtomicFence(m)
						} else {
						}
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v70 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
							return
						} else {
							v73 = v70
							F_wolfSSL_Free(m, v73)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
								return
							}
						}
					}
				}
			}
		}
	}
}
func F_reset_key_cache_counters(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 1))))
	if v4 == int32(0) {
		return int32(0)
	} else {
		v10 = l1 + int32(76)
		v11 = F___pthread_mutex_lock(m, v10)
		mBase = m.M
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, l0, v12)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = F___pthread_mutex_unlock(m, v10)
			mBase = m.M
			return v15
		}
	}
}
func F_sort_key_cmp_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v16 = F_ha_key_cmp(m, v9, v10, v11, int32(2416), int32(4), v7+int32(8))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v16
	}
}
