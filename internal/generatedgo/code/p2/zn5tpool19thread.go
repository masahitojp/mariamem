package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5tpool19thread_pool_generic11submit_taskEPNS_4taskE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	v8 = m.G0
	v10 = l0 + int32(184)
	F__ZNSt3__25mutex4lockEv(m, v10)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 1))))
		if v13 == int32(0) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			m.T0[v17].(func(*base.Module, int32))(m, l1)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				v60 = int32(m.ExcTag)
				v61 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				F__ZNSt3__25mutex6unlockEv(m, v10)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
				} else {
					{
						m.ExcTag = uint32(v60)
						m.ExcVals[0] = uint64(v61)
						m.ExcPending = 1
					}
				}
				return
			} else {
				v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8))) = v20 + int64(1)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v28 = base.I32_rem_u_s(v24+int32(1), v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				if v28 == v29 {
					if base.Ui32(v24) < base.Ui32(v28) {
						v36 = v27
					} else {
						v36 = int32(0)
					}
					F__ZN5tpool14circular_queueIPNS_4taskEE6resizeEm(m, l0+int32(136), v24-v28+v36+int32(1024))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						v60 = int32(m.ExcTag)
						v61 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZNSt3__25mutex6unlockEv(m, v10)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
						} else {
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v43 = v42
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v43<<(uint(int32(2))%32))), 0, 4))) = l1
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v53 = base.I32_rem_u_s(v49+int32(1), v52)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v53
						F__ZN5tpool19thread_pool_generic27maybe_wake_or_create_threadEv(m, l0)
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							v60 = int32(m.ExcTag)
							v61 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZNSt3__25mutex6unlockEv(m, v10)
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
							} else {
								{
									m.ExcTag = uint32(v60)
									m.ExcVals[0] = uint64(v61)
									m.ExcPending = 1
								}
							}
							return
						} else {
							F__ZNSt3__25mutex6unlockEv(m, v10)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return
							} else {
								return
							}
						}
					}
				} else {
					v43 = v24
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v43<<(uint(int32(2))%32))), 0, 4))) = l1
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
					v53 = base.I32_rem_u_s(v49+int32(1), v52)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v53
					F__ZN5tpool19thread_pool_generic27maybe_wake_or_create_threadEv(m, l0)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						v60 = int32(m.ExcTag)
						v61 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZNSt3__25mutex6unlockEv(m, v10)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
						} else {
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
						}
						return
					} else {
						F__ZNSt3__25mutex6unlockEv(m, v10)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		} else {
			F__ZNSt3__25mutex6unlockEv(m, v10)
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZN5tpool19thread_pool_generic11worker_mainEPNS_11worker_dataE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(376))), 0, 4))) = l0
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v18].(func(*base.Module))(m)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v21 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(380))), 0, 4))) = l1
	v25 = int32(0)
	base.AtomicStore32_8(m, l0, int32(408), v25)
	v30 = F__ZN5tpool19thread_pool_generic8get_taskEPNS_11worker_dataEPPNS_4taskE(m, l0, l1, v12+int32(12))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	m.T0[v63].(func(*base.Module))(m)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	if v30 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	goto L6
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v43 == int32(0) {
		goto L3
	} else {
		goto L8
	}
L7:
	;
	goto L3
L8:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	m.T0[v47].(func(*base.Module, int32))(m, v43)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v52 = F__ZN5tpool19thread_pool_generic8get_taskEPNS_11worker_dataEPPNS_4taskE(m, l0, l1, v12+int32(12))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if v52 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v66 = m.G0
	v68 = l0 + int32(184)
	F__ZNSt3__25mutex4lockEv(m, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v71 == l1 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v90 - int32(1)
	goto L24
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v73
	if v73 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v80 == l1 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 4))) = int32(0)
	goto L14
L19:
	;
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = int32(0)
	goto L14
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 60, 4))) = int32(0)
	goto L14
L22:
	;
	goto L23
L23:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 56, 4))) = v79
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 60, 4))) = v87
	goto L14
L24:
	;
	v95 = l0 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v95)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v107 = v105 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v107
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v107<<(uint(int32(2))%32))), 0, 4))) = l1
	v118 = base.I32_div_s(v110-v109, int32(144))
	if v118 != v105 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v98 = int32(m.ExcTag)
	v99 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v66
	F__ZNSt3__25mutex6unlockEv(m, v68)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L1
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	{
		m.ExcTag = uint32(v98)
		m.ExcVals[0] = uint64(v99)
		m.ExcPending = 1
	}
	goto L1
L29:
	;
	F__ZNSt3__25mutex6unlockEv(m, v95)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L36
	}
L30:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v120 != 0 {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(48))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v121 == int32(0) {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	goto L29
L36:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v130 != int32(0)-v132 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	F__ZNSt3__25mutex6unlockEv(m, v68)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L1
	} else {
		goto L41
	}
L38:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 1))))
	if v135 != int32(1) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(224))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L1
	} else {
		goto L40
	}
L40:
	;
	goto L37
L41:
	;
	m.G0 = v12 + int32(16)
	return
}
func F__ZN5tpool19thread_pool_generic15set_concurrencyEj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	v6 = l0 + int32(184)
	F__ZNSt3__25mutex4lockEv(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		if l1 == int32(0) {
			v11 = F__ZNSt3__26thread20hardware_concurrencyEv(m)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				v15 = v11 << (uint(int32(1)) % 32)
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
				if base.Ui32(v15) < base.Ui32(v17) {
					v19 = v15
				} else {
					v19 = v17
				}
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
				if base.Ui32(v20) < base.Ui32(v19) {
					v22 = v19
				} else {
					v22 = v20
				}
				if base.Ui32(v22) <= base.Ui32(int32(1)) {
					v25 = int32(1)
				} else {
					v25 = v22
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v25
				F__ZNSt3__25mutex6unlockEv(m, v6)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			v15 = l1
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
			if base.Ui32(v15) < base.Ui32(v17) {
				v19 = v15
			} else {
				v19 = v17
			}
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
			if base.Ui32(v20) < base.Ui32(v19) {
				v22 = v19
			} else {
				v22 = v20
			}
			if base.Ui32(v22) <= base.Ui32(int32(1)) {
				v25 = int32(1)
			} else {
				v25 = v22
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v25
			F__ZNSt3__25mutex6unlockEv(m, v6)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				return
			}
		}
	}
}
