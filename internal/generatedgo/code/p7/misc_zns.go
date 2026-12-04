package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v6 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8963400)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v10 < int32(0) {
		v13 = v9
	} else {
		v13 = l1
	}
	v14 = F_strlen(m, v13)
	mBase = m.M
	v17 = F__Znwm(m, v14+int32(13))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		v19 = int32(m.ExcTag)
		v20 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		{
			m.ExcTag = uint32(v19)
			m.ExcVals[0] = uint64(v20)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v14
		v31 = v17 + int32(12)
		v33 = v14 + int32(1)
		if v33 != 0 {
			base.MemoryCopy(m, v31, v13, v33)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v31
		return l0
	}
}
func F__ZNSt13runtime_errorC2EPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8963420)
	v8 = F_strlen(m, l1)
	mBase = m.M
	v11 = F__Znwm(m, v8+int32(13))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		v13 = int32(m.ExcTag)
		v14 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		{
			m.ExcTag = uint32(v13)
			m.ExcVals[0] = uint64(v14)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v8
		v25 = v11 + int32(12)
		v27 = v8 + int32(1)
		if v27 != 0 {
			base.MemoryCopy(m, v25, l1, v27)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
		return l0
	}
}
func F__ZNSt13runtime_errorD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8963420)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = base.AtomicRmwAdd32(m, v5-int32(4), v2, int32(-1))
	if v10-int32(1) < v2 {
		F___wrap_free(m, v5-int32(12))
		mBase = m.M
	} else {
	}
	if l0 == int32(0) {
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v21 == int32(0) {
		} else {
			v25 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v28 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v25))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
