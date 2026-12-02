package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__217__assoc_sub_state12__make_readyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v4 = l0 + int32(12)
	F__ZNSt3__25mutex4lockEv(m, v4)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v7 | int32(4)
		F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(36))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			F__ZNSt3__25mutex6unlockEv(m, v4)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZNSt3__217__assoc_sub_state28set_exception_at_thread_exitESt13exception_ptr(m *base.Module, l0 int32, l1 int32) {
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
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
				v51 = int32(m.ExcTag)
				v52 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				F__ZNSt3__25mutex6unlockEv(m, v11)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
				} else {
					{
						m.ExcTag = uint32(v51)
						m.ExcVals[0] = uint64(v52)
						m.ExcPending = 1
					}
				}
				return
			} else {
				if v21 == int32(0) {
					v34 = F__ZNSt13exception_ptraSERKS_(m, l0+int32(8), l1)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZNSt3__25mutex6unlockEv(m, v11)
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
						} else {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v36 = F__ZNSt3__219__thread_local_dataEv(m)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							v51 = int32(m.ExcTag)
							v52 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZNSt3__25mutex6unlockEv(m, v11)
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v39 = m.G1
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(4))), 0, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v38<<(uint(int32(2))%32))), 0, 4)))
							F__ZNSt3__215__thread_struct27__make_ready_at_thread_exitEPNS_17__assoc_sub_stateE(m, v47, l0)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								v51 = int32(m.ExcTag)
								v52 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZNSt3__25mutex6unlockEv(m, v11)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
								} else {
									{
										m.ExcTag = uint32(v51)
										m.ExcVals[0] = uint64(v52)
										m.ExcPending = 1
									}
								}
								return
							} else {
								F__ZNSt3__25mutex6unlockEv(m, v11)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return
								} else {
									m.G0 = v8 + int32(16)
									return
								}
							}
						}
					}
				} else {
					F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(2))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZNSt3__25mutex6unlockEv(m, v11)
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
						} else {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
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
				v51 = int32(m.ExcTag)
				v52 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				F__ZNSt3__25mutex6unlockEv(m, v11)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
				} else {
					{
						m.ExcTag = uint32(v51)
						m.ExcVals[0] = uint64(v52)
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
func F__ZNSt3__217__libcpp_sscanf_lEPKcP15__locale_structS1_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if l1 != 0 {
		if l1 == int32(-1) {
			v17 = int32(18769992)
		} else {
			v17 = l1
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v17
	} else {
	}
	v19 = int32(-1)
	if v12 != 0 {
		v21 = v12
	} else {
		v21 = v19
	}
	if v21 == int32(18769992) {
		v24 = v19
	} else {
		v24 = v21
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v27 = F_vsscanf(m, l0, int32(8541476), v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		if v24 != 0 {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
			if v24 != 0 {
				if v24 == int32(-1) {
					v38 = int32(18769992)
				} else {
					v38 = v24
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v38
			} else {
			}
		} else {
		}
		m.G0 = v7 + int32(16)
		return v27
	}
}
