package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__28ios_base16__call_callbacksENS0_5eventE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if v6&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v12 = v6 - int32(1)
	v14 = v12 << (uint(int32(2)) % 32)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v15)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v14)), 0, 4)))
	m.T0[v20].(func(*base.Module, int32, int32, int32))(m, l1, l0, v17)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v23 = v6
	goto L5
L5:
	;
	if v6 == int32(1) {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	return
L7:
	;
	v23 = v12
	goto L5
L8:
	;
	v33 = v23<<(uint(int32(2))%32) - int32(4)
	v34 = v23
	goto L9
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v33)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v33)), 0, 4)))
	m.T0[v41].(func(*base.Module, int32, int32, int32))(m, l1, l0, v38)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L6
	} else {
		goto L11
	}
L10:
	;
	goto L1
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v46 = int32(4)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v33-v46)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v33-v46)), 0, 4)))
	m.T0[v53].(func(*base.Module, int32, int32, int32))(m, l1, l0, v48)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v59 = v34 - int32(2)
	if v59 != 0 {
		v33 = v33 - int32(8)
		v34 = v59
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L10
}
func F__ZNSt3__28ios_baseD0Ev(m *base.Module, l0 int32) {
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
	v2 = F__ZNSt3__28ios_baseD2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
