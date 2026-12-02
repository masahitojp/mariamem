package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10__cxxabiv112_GLOBAL__N_19run_dtorsEPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	v3 = m.G1
	v5 = v3 + int32(388)
	goto L1
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v8 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v27 = m.G1
	v30 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(384))), 0, 1))) = uint8(v30)
	return
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	m.T0[v12].(func(*base.Module, int32))(m, v11)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	return
L7:
	;
	if v8 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L1
L9:
	;
	F_dlfree(m, v8)
	mBase = m.M
	goto L8
L10:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v18 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v22 = F_malloc_usable_size(m, v8)
	mBase = m.M
	v25 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v22))
	goto L9
}
