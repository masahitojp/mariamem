package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_pthread_cond_destroy(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v105 int32
	_ = v105
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v4 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v7 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = l0 + int32(12)
	goto L4
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v19 = base.AtomicRmwCmpxchg32(m, v11, int32(0), v15, v15|int32(-2147483648))
	if v15 != v19 {
		goto L4
	} else {
		goto L6
	}
L5:
	;
	v22 = l0 + int32(8)
	goto L7
L6:
	;
	goto L5
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v30 = base.AtomicRmwCmpxchg32(m, v22, int32(0), v26, v26+int32(1))
	if v26 != v30 {
		goto L7
	} else {
		goto L9
	}
L8:
	;
	v32 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v22, v32)
	mBase = m.M
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v34&v32 == int32(0) {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	goto L8
L10:
	;
	v40 = v34
	goto L11
L11:
	;
	v48 = int32(-100)
	goto L17
L12:
	;
	goto L1
L13:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v105&int32(2147483647) != 0 {
		v40 = v105
		goto L11
	} else {
		goto L44
	}
L14:
	;
	goto L13
L15:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v40 == v77 {
		goto L34
	} else {
		goto L35
	}
L17:
	;
	goto L20
L18:
	;
	goto L30
L20:
	;
	goto L21
L21:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v50 != v40 {
		goto L14
	} else {
		goto L23
	}
L23:
	;
	v52 = base.AtomicFence(m)
	goto L25
L25:
	;
	goto L26
L26:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v54 != v40 {
		goto L14
	} else {
		goto L28
	}
L28:
	;
	v56 = base.AtomicFence(m)
	v58 = v48 + int32(2)
	if v58 != 0 {
		v48 = v58
		goto L17
	} else {
		goto L29
	}
L29:
	;
	goto L18
L30:
	;
	goto L15
L34:
	;
	goto L37
L35:
	;
	goto L36
L36:
	;
	goto L14
L37:
	;
	v84 = F___wasilibc_futex_wait_wasix(m, v11, v40, int64(-1))
	mBase = m.M
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v85 == v40 {
		goto L37
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	goto L38
L44:
	;
	goto L12
}
