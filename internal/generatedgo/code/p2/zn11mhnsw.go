package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11MHNSW_Share12add_to_statsERK5Stats(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 float32
	_ = v20
	var v21 float32
	_ = v21
	var v23 float32
	_ = v23
	var v25 float64
	_ = v25
	var v26 float64
	_ = v26
	var v28 float64
	_ = v28
	var v30 int64
	_ = v30
	var v33 float64
	_ = v33
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v37 float64
	_ = v37
	var v38 float64
	_ = v38
	var v40 float64
	_ = v40
	var v41 float64
	_ = v41
	var v45 float64
	_ = v45
	var v58 int32
	_ = v58
	v14 = l0 + int32(4)
	v15 = F___pthread_mutex_lock(m, v14)
	mBase = m.M
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v16 + v17
	v20 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v21 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if base.F32_gt(v20, v21) != 0 {
		v23 = v20
	} else {
		v23 = v21
	}
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4))) = v23
	v25 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v26 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 8)))
	if base.F64_gt(v25, v26) != 0 {
		v28 = v25
	} else {
		v28 = v26
	}
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 8))) = v28
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if v30 != int64(0) {
		v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
		v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8)))
		v35 = v34 + v30
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8))) = v35
		v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8)))
		v38 = base.F64_sub(v33, v37)
		v40 = base.F64_div(v38, base.F64_convert_i64_u(v35))
		v41 = base.F64_convert_i64_u(v30)
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8))) = base.F64_add(base.F64_mul(v40, v41), v37)
		v45 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8))) = base.F64_add(v45, base.F64_mul(base.F64_mul(base.F64_mul(v38, v40), base.F64_convert_i64_u(v34)), v41))
	} else {
	}
	v58 = F___pthread_mutex_unlock(m, v14)
	mBase = m.M
	return
}
func F__ZN11MHNSW_Share5resetEP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
	if v4 == int32(0) {
		v9 = F___pthread_mutex_lock(m, l1+int32(176))
		mBase = m.M
	} else {
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 280, 4)))
	if l0 == v11 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 280, 4))) = int32(0)
		v17 = base.AtomicRmwSub32(m, l0, int32(256), int32(1))
	} else {
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
	if v18 == int32(0) {
		v23 = F___pthread_mutex_unlock(m, l1+int32(176))
		mBase = m.M
	} else {
	}
	return
}
