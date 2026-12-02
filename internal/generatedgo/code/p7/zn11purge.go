package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11purge_sys_t10view_guardC2ENS0_5guardE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
	goto L1
L1:
	;
	v8 = int32(27584832)
	goto L7
L2:
	;
	if v29 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	goto L2
L5:
	;
	v29 = v27
	goto L4
L6:
	;
	v27 = int32(10)
	goto L5
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584832, 0, 4)))
	switch v15&int32(2147483647) - int32(2147483646) {
	case 0:
		v27 = int32(6)
		goto L5
	case 1:
		goto L6
	default:
		goto L9
	}
L8:
	;
	v29 = int32(0)
	goto L4
L9:
	;
	v23 = base.AtomicRmwCmpxchg32(m, v8, int32(0), v15, v15+int32(1))
	if v23 != v15 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	return l0
L12:
	;
	goto L11
L13:
	;
	goto L14
L14:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27584832))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	goto L11
}
