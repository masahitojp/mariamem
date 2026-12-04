package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5tpool19thread_pool_generic13timer_generic11submit_taskEPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	m.T0[v7].(func(*base.Module, int32, int32))(m, v3, l0+int32(60))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		return
	}
}
func F__ZN5tpool19thread_pool_generic13timer_generic6disarmEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v110 int32
	_ = v110
	v9 = m.G0
	v11 = l0 + int32(172)
	F__ZNSt3__25mutex4lockEv(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v14 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))) = uint8(v14)
	v16 = int32(1)
	goto L3
L3:
	;
	F_thr_timer_end(m, l0+int32(8))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		v99 = v16
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return
L5:
	;
	v105 = int32(m.ExcTag)
	v106 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	if v99 != 0 {
		goto L32
	} else {
		goto L33
	}
L6:
	;
	F__ZNSt3__25mutex6unlockEv(m, v11)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		v99 = v16
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v24 = l0 + int32(60)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v25 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	F__ZN5tpool10task_group14cancel_pendingEPNS_4taskE(m, v25, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v99 = int32(0)
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v30 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L10
L12:
	;
	v33 = v30 + int32(184)
	F__ZNSt3__25mutex4lockEv(m, v33)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		v99 = int32(0)
		goto L5
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	F__ZN5tpool13waitable_task4waitEv(m, v24)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		v99 = int32(0)
		goto L5
	} else {
		goto L31
	}
L15:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 156, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 152, 4)))
	if v36 != v37 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v39 = v36
	v41 = v37
	goto L19
L17:
	;
	v78 = v37
	goto L18
L18:
	;
	F__ZNSt3__25mutex6unlockEv(m, v33)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		v99 = v78
		goto L5
	} else {
		goto L30
	}
L19:
	;
	v48 = v39 << (uint(int32(2)) % 32)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 140, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v49)), 0, 4)))
	if v24 == v51 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v78 = v70
	goto L18
L21:
	;
	goto L24
L22:
	;
	v70 = v41
	goto L23
L23:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 136, 4)))
	v74 = base.I32_rem_u_s(v39+int32(1), v73)
	if v74 != v70 {
		v39 = v74
		v41 = v70
		goto L19
	} else {
		goto L29
	}
L24:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	m.T0[v54].(func(*base.Module, int32))(m, v24)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v48)), 0, 4))) = int32(0)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 152, 4)))
	v70 = v69
	goto L23
L26:
	;
	v57 = int32(m.ExcTag)
	v58 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	F__ZNSt3__25mutex6unlockEv(m, v33)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		v99 = v41
		goto L5
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	{
		m.ExcTag = uint32(v57)
		m.ExcVals[0] = uint64(v58)
		m.ExcPending = 1
	}
	v99 = int32(0)
	goto L5
L29:
	;
	goto L20
L30:
	;
	goto L14
L31:
	;
	goto L4
L32:
	;
	F__ZNSt3__25mutex6unlockEv(m, v11)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	{
		m.ExcTag = uint32(v105)
		m.ExcVals[0] = uint64(v106)
		m.ExcPending = 1
	}
	goto L1
L35:
	;
	goto L34
}
func F__ZN5tpool19thread_pool_genericD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = F__ZN5tpool19thread_pool_genericD2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if v2 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, v2)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, v2)
		mBase = m.M
		return
	}
}
