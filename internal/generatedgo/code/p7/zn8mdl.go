package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8MDL_lock9Fast_roadD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v4 != 0 {
		v6 = v4 + int32(-64)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4-int32(4))), 0, 4)))
		if v9 != 0 {
			v13 = v9 << (uint(int32(6)) % 32)
			for {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v6)), 0, 4)))
				v27 = v13 + int32(-64)
				if v27 != 0 {
					v13 = v27
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		if v6 == int32(0) {
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v34 == int32(0) {
			} else {
				v38 = F_malloc_usable_size(m, v6)
				mBase = m.M
				v41 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v38))
			}
		}
		F_dlfree(m, v6)
		mBase = m.M
	} else {
	}
	return
}
func F__ZN8MDL_wait10timed_waitEP17MDL_context_ownerP8timespecbPK19PSI_stage_info_none(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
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
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	v14 = l0 + int32(28)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	m.T0[v21].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l1, v14, l0, l4, v10+int32(4), int32(8800430), int32(8704156), int32(1857))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	F_thd_wait_begin(m, int32(0), int32(5))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	F_tpool_wait_begin(m)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	F_tpool_wait_end(m)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L14
	}
L6:
	;
	v38 = int32(0)
	goto L7
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	goto L5
L9:
	;
	if v43 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	if v38 == int32(73) {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	if v38 == int32(218) {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v49 = F___pthread_cond_timedwait(m, v14, l0, l2)
	mBase = m.M
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v50 == int32(0) {
		v38 = v49
		goto L7
	} else {
		goto L13
	}
L13:
	;
	goto L8
L14:
	;
	F_thd_wait_end(m, int32(0))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v65 != 0 {
		v77 = v65
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
	m.T0[v84].(func(*base.Module, int32, int32, int32, int32, int32))(m, l1, v10+int32(4), int32(8800430), int32(8704156), int32(1901))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L1
	} else {
		goto L25
	}
L17:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if v68 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v75 = int32(4)
	goto L21
L20:
	;
	if l3 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v75
	v77 = v75
	goto L16
L22:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v77 = v73
	goto L16
L23:
	;
	goto L24
L24:
	;
	v75 = int32(3)
	goto L21
L25:
	;
	m.G0 = v10 + int32(16)
	return v77
}
