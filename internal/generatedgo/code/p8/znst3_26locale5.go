package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__26locale5__imp7installINS_10moneypunctIcLb0EEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(27464440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464440), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464444, 0, 4)))
			v34 = int32(1)
			v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
			v38 = l0 + int32(8)
			v40 = v33 - v34
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v45 = (v41 - v42) >> (uint(int32(2)) % 32)
			if base.Ui32(v40) < base.Ui32(v45) {
				v71 = v42
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			} else {
				if base.Ui32(v45) < base.Ui32(v33) {
					F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						if l1 == int32(0) {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
							if v59 != 0 {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								m.T0[v61].(func(*base.Module, int32))(m, l1)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
								} else {
									{
										m.ExcTag = uint32(v51)
										m.ExcVals[0] = uint64(v52)
										m.ExcPending = 1
									}
								}
							}
						}
						return
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v71 = v70
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
						if v75 == int32(0) {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
							if v80 != 0 {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
								m.T0[v82].(func(*base.Module, int32))(m, v75)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								}
							}
						}
					}
				} else {
					if base.Ui32(v45) <= base.Ui32(v33) {
						v71 = v42
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
						v71 = v42
					}
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464444, 0, 4)))
		v34 = int32(1)
		v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
		v38 = l0 + int32(8)
		v40 = v33 - v34
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v45 = (v41 - v42) >> (uint(int32(2)) % 32)
		if base.Ui32(v40) < base.Ui32(v45) {
			v71 = v42
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
			if v75 == int32(0) {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
				m.G0 = v11 + int32(16)
				return
			} else {
				v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
				if v80 != 0 {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
					m.T0[v82].(func(*base.Module, int32))(m, v75)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					}
				}
			}
		} else {
			if base.Ui32(v45) < base.Ui32(v33) {
				F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					if l1 == int32(0) {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
					} else {
						v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
						if v59 != 0 {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							m.T0[v61].(func(*base.Module, int32))(m, l1)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							}
						}
					}
					return
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v71 = v70
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			} else {
				if base.Ui32(v45) <= base.Ui32(v33) {
					v71 = v42
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
					v71 = v42
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__26locale5__imp7installINS_7codecvtIDiDu11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(27464760)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464760), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464764, 0, 4)))
			v34 = int32(1)
			v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
			v38 = l0 + int32(8)
			v40 = v33 - v34
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v45 = (v41 - v42) >> (uint(int32(2)) % 32)
			if base.Ui32(v40) < base.Ui32(v45) {
				v71 = v42
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			} else {
				if base.Ui32(v45) < base.Ui32(v33) {
					F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						if l1 == int32(0) {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
							if v59 != 0 {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								m.T0[v61].(func(*base.Module, int32))(m, l1)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
								} else {
									{
										m.ExcTag = uint32(v51)
										m.ExcVals[0] = uint64(v52)
										m.ExcPending = 1
									}
								}
							}
						}
						return
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v71 = v70
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
						if v75 == int32(0) {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
							if v80 != 0 {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
								m.T0[v82].(func(*base.Module, int32))(m, v75)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								}
							}
						}
					}
				} else {
					if base.Ui32(v45) <= base.Ui32(v33) {
						v71 = v42
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
						v71 = v42
					}
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464764, 0, 4)))
		v34 = int32(1)
		v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
		v38 = l0 + int32(8)
		v40 = v33 - v34
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v45 = (v41 - v42) >> (uint(int32(2)) % 32)
		if base.Ui32(v40) < base.Ui32(v45) {
			v71 = v42
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
			if v75 == int32(0) {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
				m.G0 = v11 + int32(16)
				return
			} else {
				v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
				if v80 != 0 {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
					m.T0[v82].(func(*base.Module, int32))(m, v75)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					}
				}
			}
		} else {
			if base.Ui32(v45) < base.Ui32(v33) {
				F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					if l1 == int32(0) {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
					} else {
						v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
						if v59 != 0 {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							m.T0[v61].(func(*base.Module, int32))(m, l1)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							}
						}
					}
					return
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v71 = v70
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			} else {
				if base.Ui32(v45) <= base.Ui32(v33) {
					v71 = v42
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
					v71 = v42
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__26locale5__imp7installINS_7codecvtIDsDu11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(27464744)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464744), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464748, 0, 4)))
			v34 = int32(1)
			v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
			v38 = l0 + int32(8)
			v40 = v33 - v34
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v45 = (v41 - v42) >> (uint(int32(2)) % 32)
			if base.Ui32(v40) < base.Ui32(v45) {
				v71 = v42
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			} else {
				if base.Ui32(v45) < base.Ui32(v33) {
					F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						if l1 == int32(0) {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
							if v59 != 0 {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								m.T0[v61].(func(*base.Module, int32))(m, l1)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
								} else {
									{
										m.ExcTag = uint32(v51)
										m.ExcVals[0] = uint64(v52)
										m.ExcPending = 1
									}
								}
							}
						}
						return
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v71 = v70
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
						if v75 == int32(0) {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
							if v80 != 0 {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
								m.T0[v82].(func(*base.Module, int32))(m, v75)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								}
							}
						}
					}
				} else {
					if base.Ui32(v45) <= base.Ui32(v33) {
						v71 = v42
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
						v71 = v42
					}
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464748, 0, 4)))
		v34 = int32(1)
		v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
		v38 = l0 + int32(8)
		v40 = v33 - v34
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v45 = (v41 - v42) >> (uint(int32(2)) % 32)
		if base.Ui32(v40) < base.Ui32(v45) {
			v71 = v42
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
			if v75 == int32(0) {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
				m.G0 = v11 + int32(16)
				return
			} else {
				v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
				if v80 != 0 {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
					m.T0[v82].(func(*base.Module, int32))(m, v75)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					}
				}
			}
		} else {
			if base.Ui32(v45) < base.Ui32(v33) {
				F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					if l1 == int32(0) {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
					} else {
						v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
						if v59 != 0 {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							m.T0[v61].(func(*base.Module, int32))(m, l1)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							}
						}
					}
					return
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v71 = v70
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			} else {
				if base.Ui32(v45) <= base.Ui32(v33) {
					v71 = v42
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
					v71 = v42
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__26locale5__imp7installINS_8messagesIcEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(27464504)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464504), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464508, 0, 4)))
			v34 = int32(1)
			v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
			v38 = l0 + int32(8)
			v40 = v33 - v34
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v45 = (v41 - v42) >> (uint(int32(2)) % 32)
			if base.Ui32(v40) < base.Ui32(v45) {
				v71 = v42
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			} else {
				if base.Ui32(v45) < base.Ui32(v33) {
					F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						if l1 == int32(0) {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
							if v59 != 0 {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								m.T0[v61].(func(*base.Module, int32))(m, l1)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
								} else {
									{
										m.ExcTag = uint32(v51)
										m.ExcVals[0] = uint64(v52)
										m.ExcPending = 1
									}
								}
							}
						}
						return
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v71 = v70
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
						if v75 == int32(0) {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
							if v80 != 0 {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
								m.T0[v82].(func(*base.Module, int32))(m, v75)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								}
							}
						}
					}
				} else {
					if base.Ui32(v45) <= base.Ui32(v33) {
						v71 = v42
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
						v71 = v42
					}
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464508, 0, 4)))
		v34 = int32(1)
		v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
		v38 = l0 + int32(8)
		v40 = v33 - v34
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v45 = (v41 - v42) >> (uint(int32(2)) % 32)
		if base.Ui32(v40) < base.Ui32(v45) {
			v71 = v42
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
			if v75 == int32(0) {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
				m.G0 = v11 + int32(16)
				return
			} else {
				v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
				if v80 != 0 {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
					m.T0[v82].(func(*base.Module, int32))(m, v75)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					}
				}
			}
		} else {
			if base.Ui32(v45) < base.Ui32(v33) {
				F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					if l1 == int32(0) {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
					} else {
						v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
						if v59 != 0 {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							m.T0[v61].(func(*base.Module, int32))(m, l1)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							}
						}
					}
					return
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v71 = v70
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			} else {
				if base.Ui32(v45) <= base.Ui32(v33) {
					v71 = v42
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
					v71 = v42
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__26locale5__imp7installINS_8numpunctIcEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(27464768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464768), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464772, 0, 4)))
			v34 = int32(1)
			v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
			v38 = l0 + int32(8)
			v40 = v33 - v34
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v45 = (v41 - v42) >> (uint(int32(2)) % 32)
			if base.Ui32(v40) < base.Ui32(v45) {
				v71 = v42
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			} else {
				if base.Ui32(v45) < base.Ui32(v33) {
					F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						if l1 == int32(0) {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
							if v59 != 0 {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								m.T0[v61].(func(*base.Module, int32))(m, l1)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
								} else {
									{
										m.ExcTag = uint32(v51)
										m.ExcVals[0] = uint64(v52)
										m.ExcPending = 1
									}
								}
							}
						}
						return
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v71 = v70
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
						if v75 == int32(0) {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
							if v80 != 0 {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
								m.T0[v82].(func(*base.Module, int32))(m, v75)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								}
							}
						}
					}
				} else {
					if base.Ui32(v45) <= base.Ui32(v33) {
						v71 = v42
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
						v71 = v42
					}
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464772, 0, 4)))
		v34 = int32(1)
		v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
		v38 = l0 + int32(8)
		v40 = v33 - v34
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v45 = (v41 - v42) >> (uint(int32(2)) % 32)
		if base.Ui32(v40) < base.Ui32(v45) {
			v71 = v42
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
			if v75 == int32(0) {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
				m.G0 = v11 + int32(16)
				return
			} else {
				v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
				if v80 != 0 {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
					m.T0[v82].(func(*base.Module, int32))(m, v75)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					}
				}
			}
		} else {
			if base.Ui32(v45) < base.Ui32(v33) {
				F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					if l1 == int32(0) {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
					} else {
						v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
						if v59 != 0 {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							m.T0[v61].(func(*base.Module, int32))(m, l1)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							}
						}
					}
					return
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v71 = v70
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			} else {
				if base.Ui32(v45) <= base.Ui32(v33) {
					v71 = v42
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
					v71 = v42
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__26locale5__imp7installINS_8time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(27464408)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464408), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464412, 0, 4)))
			v34 = int32(1)
			v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
			v38 = l0 + int32(8)
			v40 = v33 - v34
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v45 = (v41 - v42) >> (uint(int32(2)) % 32)
			if base.Ui32(v40) < base.Ui32(v45) {
				v71 = v42
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			} else {
				if base.Ui32(v45) < base.Ui32(v33) {
					F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						if l1 == int32(0) {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
							if v59 != 0 {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								m.T0[v61].(func(*base.Module, int32))(m, l1)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
								} else {
									{
										m.ExcTag = uint32(v51)
										m.ExcVals[0] = uint64(v52)
										m.ExcPending = 1
									}
								}
							}
						}
						return
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v71 = v70
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
						if v75 == int32(0) {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
							if v80 != 0 {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
								m.T0[v82].(func(*base.Module, int32))(m, v75)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								}
							}
						}
					}
				} else {
					if base.Ui32(v45) <= base.Ui32(v33) {
						v71 = v42
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
						v71 = v42
					}
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464412, 0, 4)))
		v34 = int32(1)
		v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
		v38 = l0 + int32(8)
		v40 = v33 - v34
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v45 = (v41 - v42) >> (uint(int32(2)) % 32)
		if base.Ui32(v40) < base.Ui32(v45) {
			v71 = v42
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
			if v75 == int32(0) {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
				m.G0 = v11 + int32(16)
				return
			} else {
				v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
				if v80 != 0 {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
					m.T0[v82].(func(*base.Module, int32))(m, v75)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					}
				}
			}
		} else {
			if base.Ui32(v45) < base.Ui32(v33) {
				F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					if l1 == int32(0) {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
					} else {
						v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
						if v59 != 0 {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							m.T0[v61].(func(*base.Module, int32))(m, l1)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							}
						}
					}
					return
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v71 = v70
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			} else {
				if base.Ui32(v45) <= base.Ui32(v33) {
					v71 = v42
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
					v71 = v42
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__26locale5__imp7installINS_8time_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(27464432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464432), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464436, 0, 4)))
			v34 = int32(1)
			v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
			v38 = l0 + int32(8)
			v40 = v33 - v34
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v45 = (v41 - v42) >> (uint(int32(2)) % 32)
			if base.Ui32(v40) < base.Ui32(v45) {
				v71 = v42
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			} else {
				if base.Ui32(v45) < base.Ui32(v33) {
					F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						if l1 == int32(0) {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
							if v59 != 0 {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								m.T0[v61].(func(*base.Module, int32))(m, l1)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
								} else {
									{
										m.ExcTag = uint32(v51)
										m.ExcVals[0] = uint64(v52)
										m.ExcPending = 1
									}
								}
							}
						}
						return
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v71 = v70
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
						if v75 == int32(0) {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
							if v80 != 0 {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
								m.T0[v82].(func(*base.Module, int32))(m, v75)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
									m.G0 = v11 + int32(16)
									return
								}
							}
						}
					}
				} else {
					if base.Ui32(v45) <= base.Ui32(v33) {
						v71 = v42
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
						v71 = v42
					}
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464436, 0, 4)))
		v34 = int32(1)
		v36 = base.AtomicRmwAdd32(m, l1, int32(4), v34)
		v38 = l0 + int32(8)
		v40 = v33 - v34
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v45 = (v41 - v42) >> (uint(int32(2)) % 32)
		if base.Ui32(v40) < base.Ui32(v45) {
			v71 = v42
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
			if v75 == int32(0) {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
				m.G0 = v11 + int32(16)
				return
			} else {
				v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
				if v80 != 0 {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
					m.T0[v82].(func(*base.Module, int32))(m, v75)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					}
				}
			}
		} else {
			if base.Ui32(v45) < base.Ui32(v33) {
				F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m, v38, v33-v45)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					if l1 == int32(0) {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
					} else {
						v59 = base.AtomicRmwAdd32(m, l1, int32(4), int32(-1))
						if v59 != 0 {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							m.T0[v61].(func(*base.Module, int32))(m, l1)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							}
						}
					}
					return
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v71 = v70
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
					if v75 == int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
						if v80 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
							m.T0[v82].(func(*base.Module, int32))(m, v75)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			} else {
				if base.Ui32(v45) <= base.Ui32(v33) {
					v71 = v42
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v42 + v33<<(uint(int32(2))%32)
					v71 = v42
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v40<<(uint(int32(2))%32))), 0, 4)))
				if v75 == int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
					m.G0 = v11 + int32(16)
					return
				} else {
					v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
					if v80 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
						m.G0 = v11 + int32(16)
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						m.T0[v82].(func(*base.Module, int32))(m, v75)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v40<<(uint(int32(2))%32))), 0, 4))) = l1
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
