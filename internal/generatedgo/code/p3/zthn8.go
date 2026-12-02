package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZThn8_NSt3__214basic_iostreamIcNS_11char_traitsIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	v4 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(4))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		v7 = l0 - int32(8)
		if v7 == int32(0) {
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v11 == int32(0) {
			} else {
				v15 = F_malloc_usable_size(m, v7)
				mBase = m.M
				v18 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v15))
			}
		}
		F_dlfree(m, v7)
		mBase = m.M
		return
	}
}
func F__ZThn8_NSt3__218basic_stringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(16854928)
	v7 = l0 - int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16854888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853964)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16854908)
	v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
	if v14 < int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		if v18 == int32(0) {
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v22 == int32(0) {
			} else {
				v26 = F_malloc_usable_size(m, v18)
				mBase = m.M
				v29 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v26))
			}
		}
		F_dlfree(m, v18)
		mBase = m.M
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853556)
	v37 = F__ZNSt3__26localeD1Ev(m, l0+int32(8))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return
	} else {
		v39 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(56))
		mBase = m.M
		v40 = m.ExcPending
		if v40 != 0 {
			return
		} else {
			if v7 == int32(0) {
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v44 == int32(0) {
				} else {
					v48 = F_malloc_usable_size(m, v7)
					mBase = m.M
					v51 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v48))
				}
			}
			F_dlfree(m, v7)
			mBase = m.M
			return
		}
	}
}
