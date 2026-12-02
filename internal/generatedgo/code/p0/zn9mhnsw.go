package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9MHNSW_Trx21do_savepoint_rollbackEP3THDPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18631920, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v4<<(uint(int32(5))%32))), 7552, 4)))
	goto L1
L1:
	;
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v9 = v8
	goto L5
L3:
	;
	goto L4
L4:
	;
	return int32(0)
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	m.T0[v13].(func(*base.Module, int32, int32))(m, v9, int32(0))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 500, 4)))
	if v18 != 0 {
		v9 = v18
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
}
