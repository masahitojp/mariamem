package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___pthread_detach(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	v3 = int32(2)
	v6 = base.AtomicRmwCmpxchg32(m, l0, int32(28), v3, int32(3))
	if v6 != v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	F___pthread_setcancelstate(m, int32(1), v15+int32(12))
	mBase = m.M
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v21 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v90 = int32(0)
	goto L3
L3:
	;
	return v90
L4:
	;
	v90 = v83
	goto L3
L5:
	;
	v24 = int32(0)
	F___pthread_setcancelstate(m, v24, v24)
	mBase = m.M
	goto L7
L6:
	;
	goto L7
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	m.G0 = v15 + int32(16)
	goto L4
L9:
	;
	v62 = base.AtomicFence(m)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v64 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L10:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L11:
	;
	v29 = l0 + int32(28)
	v33 = v27
	goto L14
L12:
	;
	goto L13
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F___pthread_setcancelstate(m, v54, int32(0))
	mBase = m.M
	goto L9
L14:
	;
	if int32(3) <= v33 {
		goto L10
	} else {
		goto L16
	}
L15:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F___pthread_setcancelstate(m, v47, int32(0))
	mBase = m.M
	if v39 == int32(28) {
		v83 = v39
		goto L8
	} else {
		goto L21
	}
L16:
	;
	v37 = int32(0)
	v39 = F___timedwait_cp(m, v29, v33, v37, v37)
	mBase = m.M
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v40 == v37 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	if v39 == int32(73) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if v39 != int32(28) {
		v33 = v40
		goto L14
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	if v39 == int32(73) {
		v83 = v39
		goto L8
	} else {
		goto L22
	}
L22:
	;
	goto L9
L23:
	;
	v77 = int32(0)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v78 == v77 {
		v83 = v77
		goto L8
	} else {
		goto L26
	}
L24:
	;
	v68 = int32(18889924)
	F___wait(m, int32(18888808), v68, v64)
	mBase = m.M
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	if v71 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	F___wasilibc_futex_wake_wasix(m, int32(18888808), int32(1))
	mBase = m.M
	goto L23
L26:
	;
	F___wrap_free(m, v78)
	mBase = m.M
	v83 = v77
	goto L8
}
func F_pthread_attr_setdetachstate(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if base.Ui32(l1) <= base.Ui32(int32(1)) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
	} else {
	}
	return
}
func F_pthread_cond_wait(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	v4 = F___pthread_cond_timedwait(m, l0, l1, int32(0))
	return v4
}
