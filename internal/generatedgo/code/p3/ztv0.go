package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZTv0_n12_NSt3__213basic_istreamIcNS_11char_traitsIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2-int32(12))), 0, 4)))
	v6 = l0 + v5
	v9 = F__ZNSt3__28ios_baseD2Ev(m, v6+int32(8))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		if v6 == int32(0) {
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v14 == int32(0) {
			} else {
				v18 = F_malloc_usable_size(m, v6)
				mBase = m.M
				v21 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v18))
			}
		}
		F_dlfree(m, v6)
		mBase = m.M
		return
	}
}
func F__ZTv0_n12_NSt3__213basic_istreamIcNS_11char_traitsIcEEED1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2-int32(12))), 0, 4)))
	v6 = l0 + v5
	v9 = F__ZNSt3__28ios_baseD2Ev(m, v6+int32(8))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZTv0_n12_NSt3__213basic_ostreamIcNS_11char_traitsIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2-int32(12))), 0, 4)))
	v6 = l0 + v5
	v9 = F__ZNSt3__28ios_baseD2Ev(m, v6+int32(4))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		if v6 == int32(0) {
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v14 == int32(0) {
			} else {
				v18 = F_malloc_usable_size(m, v6)
				mBase = m.M
				v21 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v18))
			}
		}
		F_dlfree(m, v6)
		mBase = m.M
		return
	}
}
func F__ZTv0_n12_NSt3__214basic_iostreamIcNS_11char_traitsIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = int32(12)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2-v3)), 0, 4)))
	v6 = l0 + v5
	v9 = F__ZNSt3__28ios_baseD2Ev(m, v6+v3)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		if v6 == int32(0) {
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v14 == int32(0) {
			} else {
				v18 = F_malloc_usable_size(m, v6)
				mBase = m.M
				v21 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v18))
			}
		}
		F_dlfree(m, v6)
		mBase = m.M
		return
	}
}
func F__ZTv0_n12_NSt3__214basic_iostreamIcNS_11char_traitsIcEEED1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = int32(12)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2-v3)), 0, 4)))
	v6 = l0 + v5
	v9 = F__ZNSt3__28ios_baseD2Ev(m, v6+v3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
