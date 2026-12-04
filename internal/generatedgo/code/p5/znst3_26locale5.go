package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__26locale5__imp7installINS_10moneypunctIcLb1EEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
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
	v13 = int32(27464448)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464448), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464452, 0, 4)))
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
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464452, 0, 4)))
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
func F__ZNSt3__26locale5__imp7installINS_5ctypeIwEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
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
	v13 = int32(27464704)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464704), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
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
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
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
func F__ZNSt3__26locale5__imp7installINS_8messagesIwEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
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
	v13 = int32(27464512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464512), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464516, 0, 4)))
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
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464516, 0, 4)))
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
func F__ZNSt3__26locale5__imp7installINS_8time_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEEEEEvPT_(m *base.Module, l0 int32, l1 int32) {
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
	v13 = int32(27464424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v13, int32(0), 4)))))
	if v17 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464424), v11+int32(8), int32(6967))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464428, 0, 4)))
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
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464428, 0, 4)))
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
func F__ZNSt3__26locale5__impD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int64
	_ = v78
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502124)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v7 != v8 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = v7
	v12 = v2
	v13 = v2
	goto L4
L2:
	;
	v38 = v7
	goto L3
L3:
	;
	v41 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 155, 1))))
	if v41 < int32(0) {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v12)), 0, 4)))
	if v15 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v38 = v32
	goto L3
L6:
	;
	v30 = v13 + int32(1)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v30) < base.Ui32((v31-v32)>>(uint(int32(2))%32)) {
		v11 = v32
		v12 = v12 + int32(4)
		v13 = v30
		goto L4
	} else {
		goto L11
	}
L7:
	;
	v20 = base.AtomicRmwAdd32(m, v15, int32(4), int32(-1))
	if v20 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	m.T0[v22].(func(*base.Module, int32))(m, v15)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L6
L11:
	;
	goto L5
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v45 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v59 = v38
	goto L14
L14:
	;
	if v59 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v59 = v58
	goto L14
L16:
	;
	F_dlfree(m, v45)
	mBase = m.M
	goto L15
L17:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v49 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v53 = F_malloc_usable_size(m, v45)
	mBase = m.M
	v56 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v53))
	goto L16
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v59
	if l0+int32(20) == v59 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	return l0
L22:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))) = uint8(v64)
	return l0
L23:
	;
	goto L24
L24:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v59 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L21
L26:
	;
	F_dlfree(m, v59)
	mBase = m.M
	goto L25
L27:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v71 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v75 = F_malloc_usable_size(m, v59)
	mBase = m.M
	v78 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v75))
	goto L26
}
