package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__219__thread_local_dataEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	v3 = m.G0
	v6 = base.AtomicLoad32_8u(m, int32(18890716), int32(0))
	if v6&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890712, 0, 4)))
	return v82
L2:
	;
	v10 = F___cxa_guard_acquire(m, int32(18890716))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v10 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L6
L6:
	;
	v21 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4)))
	if v25 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890712, 0, 4))) = int32(18890708)
	F___cxa_guard_release(m, int32(18890716))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L3
	} else {
		goto L28
	}
L8:
	;
	v66 = int32(m.ExcTag)
	v67 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3
	F___cxa_guard_abort(m, int32(18890716))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L3
	} else {
		goto L27
	}
L9:
	;
	if v60 != 0 {
		goto L23
	} else {
		goto L24
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4))) = int32(18888816)
	goto L12
L11:
	;
	goto L12
L12:
	;
	F___pthread_rwlock_wrlock(m, int32(18889328))
	mBase = m.M
	goto L13
L13:
	;
	goto L15
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889360, 0, 4)))
	v37 = v35
	goto L17
L16:
	;
	F___pthread_rwlock_unlock(m, int32(18889328))
	mBase = m.M
	goto L9
L17:
	;
	v42 = v37 << (uint(int32(2)) % 32)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 18889376, 4)))
	if v43 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v60 = int32(6)
	goto L16
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890708, 0, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(18889376))), 0, 4))) = int32(114)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889360, 0, 4))) = v37
	v60 = int32(0)
	goto L16
L20:
	;
	goto L21
L21:
	;
	v56 = (v37 + int32(1)) & int32(127)
	if v56 != v35 {
		v37 = v56
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	F__ZNSt3__220__throw_system_errorEiPKc(m, v60, int32(8684129))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L7
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	{
		m.ExcTag = uint32(v66)
		m.ExcVals[0] = uint64(v67)
		m.ExcPending = 1
	}
	goto L3
L28:
	;
	goto L1
}
