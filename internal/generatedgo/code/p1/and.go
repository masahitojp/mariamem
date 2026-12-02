package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_walk_and_copy_3(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v10 float64
	_ = v10
	var v12 float64
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	if l1 != 0 {
		v6 = F_log(m, base.F64_convert_i32_u(l1))
		mBase = m.M
		v10 = base.F64_add(v6, float64(1))
	} else {
		v10 = float64(0)
	}
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v10
	v12 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8))) = base.F64_add(v10, v12)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v15 + int32(16)
	v19 = int32(0)
	base.Simd_p_fx0(m, l0, v15)
	return v19
}
