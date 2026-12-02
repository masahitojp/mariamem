package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11MHNSW_Share3dupEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	v5 = base.AtomicRmwAdd32(m, l0, int32(256), int32(1))
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = l0 + int32(424)
	v10 = F___pthread_rwlock_tryrdlock(m, v7)
	mBase = m.M
	if v10 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	return l0
L4:
	;
	goto L3
L5:
	;
	goto L4
L6:
	;
	v15 = int32(-100)
	goto L7
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v17 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v30 = F___pthread_rwlock_tryrdlock(m, v7)
	mBase = m.M
	if v30 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v20 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v21 = base.AtomicFence(m)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v22 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v25 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v26 = base.AtomicFence(m)
	v28 = v15 + int32(2)
	if v28 != 0 {
		v15 = v28
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v37 = int32(2147483647)
	if v36&v37 != v37 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v72 = F___pthread_rwlock_tryrdlock(m, v7)
	mBase = m.M
	if v72 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v48 = base.AtomicRmwCmpxchg32(m, v7, int32(4), v44, v44+int32(1))
	if v44 != v48 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v50 = int32(-1)
	v52 = base.AtomicRmwCmpxchg32(m, v7, int32(0), v36, v50)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v55 = F___timedwait(m, v7, v50)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v63 = base.AtomicRmwCmpxchg32(m, v7, int32(4), v59, v59-int32(1))
	if v59 != v63 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v55 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v55 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
}
func F__ZN11MHNSW_ShareD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v61 int32
	_ = v61
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853392)
	F_free_root(m, l0+int32(260), int32(0))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v61 = m.ExcPending
		if v61 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
		v24 = int32(0)
		for {
			if base.Ui32(int32(8)) <= base.Ui32(v24) {
				break
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32)+v24*int32(28))), 0, 4)))
				v24 = v24 + int32(1)
				continue
			}
			break
		}
		F_my_hash_free(m, l0+int32(352))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return l0
		}
	}
}
