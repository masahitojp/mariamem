package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__215__thread_structD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	if v9 != v10 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return l0
L4:
	;
	v13 = v9
	goto L7
L5:
	;
	goto L6
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v37 != v38 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	F__ZNSt3__218condition_variable10notify_allEv(m, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	return int32(0)
L10:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(4))), 0, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v25)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v29 = v13 + int32(8)
	if v29 != v10 {
		v13 = v29
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L8
L13:
	;
	v41 = v37
	goto L16
L14:
	;
	goto L15
L15:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if v74 != 0 {
		goto L28
	} else {
		goto L29
	}
L16:
	;
	goto L18
L17:
	;
	goto L15
L18:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	F__ZNSt3__217__assoc_sub_state12__make_readyEv(m, v46)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v58 = base.AtomicRmwAdd32(m, v55, int32(4), int32(-1))
	if v58 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L9
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
	m.T0[v62].(func(*base.Module, int32))(m, v55)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L9
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v66 = v41 + int32(4)
	if v66 != v38 {
		v41 = v66
		goto L16
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	goto L17
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v74
	if v74 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	goto L30
L30:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v88 != 0 {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	goto L30
L32:
	;
	F_dlfree(m, v74)
	mBase = m.M
	goto L31
L33:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v79 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v83 = F_malloc_usable_size(m, v74)
	mBase = m.M
	v86 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v83))
	goto L32
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v88
	if v88 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	goto L37
L37:
	;
	if v7 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	goto L37
L39:
	;
	F_dlfree(m, v88)
	mBase = m.M
	goto L38
L40:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v93 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v97 = F_malloc_usable_size(m, v88)
	mBase = m.M
	v100 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v97))
	goto L39
L42:
	;
	goto L3
L43:
	;
	F_dlfree(m, v7)
	mBase = m.M
	goto L42
L44:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v105 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v109 = F_malloc_usable_size(m, v7)
	mBase = m.M
	v112 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v109))
	goto L43
}
func F__ZNSt3__215__throw_failureB8ne200100EPKc(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v45 int32
	_ = v45
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	v9 = F___cxa_allocate_exception(m, v5)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v11 = int32(1)
		v14 = base.AtomicLoad32_8u(m, int32(27462040), int32(0))
		if v14&v11 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18554256)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(1)
			v32 = F__ZNSt3__28ios_base7failureC2EPKcRKNS_10error_codeE(m, v9, int32(8536479), v6+int32(8))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v39 = v11
				v40 = int32(m.ExcTag)
				v41 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				if v39 != 0 {
					F___cxa_free_exception(m, v9)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
					} else {
						{
							m.ExcTag = uint32(v40)
							m.ExcVals[0] = uint64(v41)
							m.ExcPending = 1
						}
					}
				} else {
					{
						m.ExcTag = uint32(v40)
						m.ExcVals[0] = uint64(v41)
						m.ExcPending = 1
					}
				}
				return
			} else {
				F___cxa_throw(m, v9, int32(16487052), int32(6960))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					v39 = int32(0)
					v40 = int32(m.ExcTag)
					v41 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					if v39 != 0 {
						F___cxa_free_exception(m, v9)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
						} else {
							{
								m.ExcTag = uint32(v40)
								m.ExcVals[0] = uint64(v41)
								m.ExcPending = 1
							}
						}
					} else {
						{
							m.ExcTag = uint32(v40)
							m.ExcVals[0] = uint64(v41)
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
		} else {
			v18 = F___cxa_guard_acquire(m, int32(27462040))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				if v18 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18554256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(1)
					v32 = F__ZNSt3__28ios_base7failureC2EPKcRKNS_10error_codeE(m, v9, int32(8536479), v6+int32(8))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						v39 = v11
						v40 = int32(m.ExcTag)
						v41 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v6
						if v39 != 0 {
							F___cxa_free_exception(m, v9)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
							} else {
								{
									m.ExcTag = uint32(v40)
									m.ExcVals[0] = uint64(v41)
									m.ExcPending = 1
								}
							}
						} else {
							{
								m.ExcTag = uint32(v40)
								m.ExcVals[0] = uint64(v41)
								m.ExcPending = 1
							}
						}
						return
					} else {
						F___cxa_throw(m, v9, int32(16487052), int32(6960))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							v39 = int32(0)
							v40 = int32(m.ExcTag)
							v41 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v6
							if v39 != 0 {
								F___cxa_free_exception(m, v9)
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
								} else {
									{
										m.ExcTag = uint32(v40)
										m.ExcVals[0] = uint64(v41)
										m.ExcPending = 1
									}
								}
							} else {
								{
									m.ExcTag = uint32(v40)
									m.ExcVals[0] = uint64(v41)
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
				} else {
					F___cxa_guard_release(m, int32(27462040))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18554256)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(1)
						v32 = F__ZNSt3__28ios_base7failureC2EPKcRKNS_10error_codeE(m, v9, int32(8536479), v6+int32(8))
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							v39 = v11
							v40 = int32(m.ExcTag)
							v41 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v6
							if v39 != 0 {
								F___cxa_free_exception(m, v9)
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
								} else {
									{
										m.ExcTag = uint32(v40)
										m.ExcVals[0] = uint64(v41)
										m.ExcPending = 1
									}
								}
							} else {
								{
									m.ExcTag = uint32(v40)
									m.ExcVals[0] = uint64(v41)
									m.ExcPending = 1
								}
							}
							return
						} else {
							F___cxa_throw(m, v9, int32(16487052), int32(6960))
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								v39 = int32(0)
								v40 = int32(m.ExcTag)
								v41 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v6
								if v39 != 0 {
									F___cxa_free_exception(m, v9)
									mBase = m.M
									v45 = m.ExcPending
									if v45 != 0 {
									} else {
										{
											m.ExcTag = uint32(v40)
											m.ExcVals[0] = uint64(v41)
											m.ExcPending = 1
										}
									}
								} else {
									{
										m.ExcTag = uint32(v40)
										m.ExcVals[0] = uint64(v41)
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
			}
		}
	}
}
