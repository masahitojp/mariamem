package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZnwmSt11align_val_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	v4 = int32(1)
	if base.Ui32(l0) <= base.Ui32(v4) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = v4
	goto L3
L2:
	;
	v7 = l0
	goto L3
L3:
	;
	v8 = int32(4)
	if base.Ui32(l1) <= base.Ui32(v8) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v11 = v8
	goto L6
L5:
	;
	v11 = l1
	goto L6
L6:
	;
	v17 = (v7 + v11 - int32(1)) & (int32(0) - v11)
	if base.Ui32(v17) < base.Ui32(v7) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v19 = v7
	goto L9
L8:
	;
	v19 = v17
	goto L9
L9:
	;
	goto L11
L10:
	;
	v38 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L13
	} else {
		goto L20
	}
L11:
	;
	v23 = F_aligned_alloc(m, v11, v19)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	return v23
L13:
	;
	return int32(0)
L14:
	;
	if v23 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v30 = int32(0)
	v31 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18888168), int32(0), 4)))))
	if v31 == v30 {
		goto L10
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	goto L12
L18:
	;
	m.T0[v31].(func(*base.Module))(m)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	goto L11
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(8959772)
	goto L21
L21:
	;
	F___cxa_throw(m, v38, int32(8959940), int32(53))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
