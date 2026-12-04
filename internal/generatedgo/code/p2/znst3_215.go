package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__215__thread_structC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	v4 = F__Znwm(m, int32(24))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v8 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(16))), 0, 8))) = v8
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(8))), 0, 8))) = v8
		return l0
	}
}
func F__ZNSt3__215__time_get_tempIcED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503336)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.B2i32(v6 != int32(0))&base.B2i32(v6 != int32(8962632))&base.B2i32(v6 != int32(8962656))&base.B2i32(v6 != int32(27464304))&base.B2i32(v6 != int32(27464328)) != 0 {
		F_dlfree(m, v6)
		mBase = m.M
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v27 == int32(0) {
	} else {
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v30&int32(1) == int32(0) {
		} else {
			if v27 == int32(0) {
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v38 == int32(0) {
				} else {
					v42 = F_malloc_usable_size(m, v27)
					mBase = m.M
					v45 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v42))
				}
			}
			F_dlfree(m, v27)
			mBase = m.M
		}
	}
	if l0 == int32(0) {
	} else {
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v50 == int32(0) {
		} else {
			v54 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v57 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v54))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
