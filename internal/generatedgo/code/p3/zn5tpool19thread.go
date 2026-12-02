package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5tpool19thread_pool_generic13timer_generic7executeEPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	v5 = m.G0
	v8 = base.AtomicRmwAdd32(m, l0, int32(200), int32(1))
	if int32(0) < v8 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	goto L3
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	m.T0[v16].(func(*base.Module, int32))(m, v15)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v24 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L5:
	;
	return
L6:
	;
	v19 = int32(1)
	v21 = base.AtomicRmwSub32(m, l0, int32(200), v19)
	if v21 != v19 {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v27 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v31 = l0 + int32(172)
	F__ZNSt3__25mutex4lockEv(m, v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
	if v34 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	goto L14
L12:
	;
	goto L13
L13:
	;
	F__ZNSt3__25mutex6unlockEv(m, v31)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L20
	}
L14:
	;
	v38 = l0 + int32(8)
	F_thr_timer_end(m, v38)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v46 = int32(m.ExcTag)
	v47 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v5
	F__ZNSt3__25mutex6unlockEv(m, v31)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L19
	}
L17:
	;
	v41 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))))
	F_thr_timer_settime(m, v38, v41*int64(1000))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	goto L15
L19:
	;
	{
		m.ExcTag = uint32(v46)
		m.ExcVals[0] = uint64(v47)
		m.ExcPending = 1
	}
	goto L5
L20:
	;
	goto L1
}
func F__ZN5tpool19thread_pool_generic13timer_generic8set_timeEii(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	v7 = m.G0
	v9 = l0 + int32(172)
	F__ZNSt3__25mutex4lockEv(m, v9)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
		if v12 == int32(1) {
			v16 = l0 + int32(8)
			F_thr_timer_end(m, v16)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				v32 = int32(m.ExcTag)
				v33 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZNSt3__25mutex6unlockEv(m, v9)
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
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				if v19 == int32(0) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = base.I64_extend_i32_s(l2) * int64(1000)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = l2
				}
				F_thr_timer_settime(m, v16, base.I64_extend_i32_s(l1)*int64(1000))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					v32 = int32(m.ExcTag)
					v33 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZNSt3__25mutex6unlockEv(m, v9)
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
					F__ZNSt3__25mutex6unlockEv(m, v9)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			F__ZNSt3__25mutex6unlockEv(m, v9)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return
			} else {
				return
			}
		}
	}
}
