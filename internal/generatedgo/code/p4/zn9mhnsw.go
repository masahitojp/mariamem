package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9MHNSW_Trx11do_rollbackEP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(0)
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18634096, 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v27<<(uint(int32(5))%32))), 7552, 4)))
	goto L13
L3:
	;
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	goto L4
L4:
	;
	if v3&int64(1572864) == int64(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18634096, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v9<<(uint(int32(5))%32))), 7552, 4)))
	goto L6
L6:
	;
	if v13 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v16 = v13
	goto L8
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	m.T0[v20].(func(*base.Module, int32, int32))(m, v16, int32(0))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L1
L10:
	;
	return int32(0)
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 500, 4)))
	if v25 != 0 {
		v16 = v25
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	if v31 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v32 = v31
	goto L17
L15:
	;
	goto L16
L16:
	;
	v41 = m.G1
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(372))), 0, 4)))
	goto L21
L17:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 500, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v32)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L10
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	if v34 != 0 {
		v32 = v34
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	F_thd_set_ha_data(m, v44, int32(18634096), int32(0))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	goto L1
}
func F__ZN9MHNSW_Trx3dupEb(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	v5 = base.AtomicRmwAdd32(m, l0, int32(256), int32(1))
	return l0
}
