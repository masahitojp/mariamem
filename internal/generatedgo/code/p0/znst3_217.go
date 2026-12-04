package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = l0 + int32(12)
	F__ZNSt3__25mutex4lockEv(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
		if v14&int32(1) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(0)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v24 = F__ZNSt13exception_ptrD2Ev(m, v8+int32(12))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				if v21 == int32(0) {
					v41 = F__ZNSt13exception_ptraSERKS_(m, l0+int32(8), l1)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v43 | int32(4)
						F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(36))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return
						} else {
							F__ZNSt3__25mutex6unlockEv(m, v11)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return
							} else {
								m.G0 = v8 + int32(16)
								return
							}
						}
					}
				} else {
					F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(2))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						v32 = int32(m.ExcTag)
						v33 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZNSt3__25mutex6unlockEv(m, v11)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
						} else {
							{
								m.ExcTag = uint32(v32)
								m.ExcVals[0] = uint64(v33)
								m.ExcPending = 1
							}
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		} else {
			F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(2))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				v32 = int32(m.ExcTag)
				v33 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				F__ZNSt3__25mutex6unlockEv(m, v11)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
				} else {
					{
						m.ExcTag = uint32(v32)
						m.ExcVals[0] = uint64(v33)
						m.ExcPending = 1
					}
				}
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__217__assoc_sub_state16__on_zero_sharedEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	m.T0[v3].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
func F__ZNSt3__217__assoc_sub_state9set_valueEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v10 = l0 + int32(12)
	F__ZNSt3__25mutex4lockEv(m, v10)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
		if v13&int32(1) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(0)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v23 = F__ZNSt13exception_ptrD2Ev(m, v7+int32(12))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				if v20 == int32(0) {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v38 | int32(5)
					F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(36))
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return
					} else {
						F__ZNSt3__25mutex6unlockEv(m, v10)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return
						} else {
							m.G0 = v7 + int32(16)
							return
						}
					}
				} else {
					F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(2))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						v31 = int32(m.ExcTag)
						v32 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__25mutex6unlockEv(m, v10)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
						} else {
							{
								m.ExcTag = uint32(v31)
								m.ExcVals[0] = uint64(v32)
								m.ExcPending = 1
							}
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		} else {
			F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(2))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				v31 = int32(m.ExcTag)
				v32 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZNSt3__25mutex6unlockEv(m, v10)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
				} else {
					{
						m.ExcTag = uint32(v31)
						m.ExcVals[0] = uint64(v32)
						m.ExcPending = 1
					}
				}
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__217__assoc_sub_stateD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8965500)
	v6 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(36))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v12 = F__ZNSt3__25mutexD2Ev(m, l0+int32(12))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v16 = F__ZNSt13exception_ptrD2Ev(m, l0+int32(8))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				return l0
			}
		}
	}
}
func F__ZNSt3__217__call_once_proxyB8ne200100INS_5tupleIJOZNS_6locale2id5__getEvE3_x24_0EEEEEvPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v6 = int32(1)
	v8 = base.AtomicRmwAdd32(m, int32(0), int32(27464700), v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v8 + v6
	return
}
