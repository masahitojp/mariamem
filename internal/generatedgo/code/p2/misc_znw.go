package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Znwm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	v3 = int32(1)
	if base.Ui32(l0) <= base.Ui32(v3) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = v3
	goto L3
L2:
	;
	v6 = l0
	goto L3
L3:
	;
	goto L5
L4:
	;
	v24 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L7
	} else {
		goto L14
	}
L5:
	;
	v9 = F___wrap_malloc(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return v9
L7:
	;
	return int32(0)
L8:
	;
	if v9 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v16 = int32(0)
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18888168), int32(0), 4)))))
	if v17 == v16 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L6
L12:
	;
	m.T0[v17].(func(*base.Module))(m)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	goto L5
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(8959772)
	goto L15
L15:
	;
	F___cxa_throw(m, v24, int32(8959940), int32(53))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
